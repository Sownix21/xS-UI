package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"gorm.io/gorm"
	"image/jpeg"
	"math/bits"
	"strconv"
	"time"
)

func encodePolicy(p *Policy) string {
	if p == nil {
		return ""
	}
	b, _ := json.Marshal(p)
	return string(b)
}
func invoicePolicy(i *model.Invoice) *Policy {
	var p *Policy
	json.Unmarshal([]byte(i.Plan), &p)
	return p
}
func applyPolicy(c *model.Client, p *Policy, days, now int64) {
	c.IPLimit = p.IPLimit
	c.ConnectionLimit = p.ConnectionLimit
	c.DeviceLimit = p.DeviceLimit
	c.DeviceStrict = p.DeviceStrict
	c.UploadMbps = p.UploadMbps
	c.DownloadMbps = p.DownloadMbps
	c.AutoReset = p.ResetDays > 0
	c.ResetDays = p.ResetDays
	c.NextReset = 0
	c.ResetMonthDay = 0
	if c.AutoReset {
		c.NextReset = now + int64(c.ResetDays)*86400
	}
	if p.FirstUse {
		c.DelayStart = true
		c.Expiry = 0
		c.ResetDays = int(days)
	}
}

// Exact duplicates use a unique DB index. A similar image never decides payment.
func receiptFingerprint(tx *gorm.DB, data []byte) (model.Invoice, error) {
	var fp model.Invoice
	if len(data) == 0 {
		return fp, nil
	}
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return fp, err
	}
	hash := digest(string(data))
	fp.ReceiptDigest = &hash
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	var cells [8][9]uint64
	for y := 0; y < 72; y++ {
		for x := 0; x < 81; x++ {
			r, g, b, _ := img.At(x*w/81, y*h/72).RGBA()
			cells[y/9][x/9] += uint64(r*3 + g*6 + b)
		}
	}
	var v uint64
	for _, row := range cells {
		for x := 0; x < 8; x++ {
			v <<= 1
			if row[x] > row[x+1] {
				v++
			}
		}
	}
	fp.Visual = fmt.Sprintf("%016x", v)
	var candidates []model.Invoice
	if err = tx.Select("id,visual").Where("visual<>'' AND has_receipt=true").Order("created_at desc").Limit(3000).Find(&candidates).Error; err != nil {
		return fp, err
	}
	best := 6
	for _, other := range candidates {
		n, e := strconv.ParseUint(other.Visual, 16, 64)
		if d := bits.OnesCount64(n ^ v); e == nil && d < best {
			best = d
			fp.Similar = other.ID
		}
	}
	return fp, nil
}
func planID(o Offer) string {
	o.ManualPrice = 0
	o.Allowed = nil
	o.Channels = nil
	data, _ := json.Marshal(o)
	return digest(string(data))
}
func setRenewal(tx *gorm.DB, c *model.Client, p PaymentConfig, index int) error {
	if index < 0 {
		return tx.Where("client_id=? AND born=?", c.Id, c.CreatedAt).Delete(&model.Renewal{}).Error
	}
	if !p.AutoRenew || !p.WalletEnabled || index >= len(p.Offers) || !p.Offers[index].Renew || !allows(p.Offers[index].Allowed, "wallet") || !allows(p.Offers[index].Channels, "dashboard") || c.DelayStart || c.Expiry <= 0 || !c.Enable {
		return errCheckout
	}
	return tx.Save(&model.Renewal{ClientID: c.Id, Born: c.CreatedAt, Plan: planID(p.Offers[index]), Status: "Scheduled"}).Error
}
func processRenewal(id uint, now int64) error {
	return database.GetDB().Transaction(func(tx *gorm.DB) error {
		var r model.Renewal
		if tx.Where("client_id=? AND next<=?", id, now).Take(&r).Error != nil {
			return nil
		}
		var c model.Client
		if tx.Where("id=? AND created_at=?", id, r.Born).Take(&c).Error != nil {
			return errCheckout
		}
		p, _, e := paymentConfig(tx)
		if e != nil {
			return e
		}
		previous := r.Status
		r.Next = now + 3600
		r.Status = "Paused · confirm plan again"
		for _, o := range p.Offers {
			if !o.Renew || !allows(o.Allowed, "wallet") || !allows(o.Channels, "dashboard") || planID(o) != r.Plan || !p.AutoRenew || !p.WalletEnabled || c.DelayStart || !c.Enable && !c.Depleted || c.Expiry <= 0 {
				continue
			}
			r.Status = "Scheduled"
			if c.Expiry > now+86400 {
				r.Next = c.Expiry - 86400
				break
			}
			credit, e := balance(tx, &c)
			if e != nil {
				return e
			}
			if credit < o.Amount {
				r.Status = "Insufficient wallet funds"
				break
			}
			if c.Expiry > now {
				r.Status = "Renews within 24 hours"
				r.Next = min(c.Expiry, r.Next)
				break
			}
			inv := model.Invoice{ID: model.NewAccessToken(), ClientID: id, ClientCreated: c.CreatedAt, Name: c.Name, CreatedAt: now, Origin: "auto", Method: "wallet", Renew: true, Title: o.Title, Days: o.Days, GiB: o.GiB, Amount: o.Amount, Plan: encodePolicy(o.Policy)}
			if e = deliver(tx, &c, &inv, now); e != nil {
				return e
			}
			if e = tx.Create(&inv).Error; e != nil {
				return e
			}
			r.Last = now
			RecordEvent(tx, "renewal.paid", c.Name)
			break
		}
		if r.Status != previous {
			r.Notified = ""
			RecordEvent(tx, "renewal.status", c.Name+" · "+r.Status)
		}
		return tx.Save(&r).Error
	})
}
func noteFailure(id string) {
	db := database.GetDB()
	var i model.Invoice
	if db.Select("failures,inbound_ids").Where("id=?", id).Take(&i).Error == nil && i.Failures == 5 {
		RecordEvent(db, "payment.failed", "Delivery needs review · "+id)
		if i.InboundIDs != "" {
			pauseSales()
		}
	}
}
func RefundInvoice(id, request, mode, reason, reference, actor string, amount int64) error {
	if amount < 1 || len(request) < 16 || len(request) > 80 || len(reason) < 3 || len(reason) > 300 || actor == "" {
		return errCheckout
	}
	if mode == "stars" {
		return startStarRefund(id, actor, reason, amount)
	}
	return database.GetDB().Transaction(func(tx *gorm.DB) error {
		var i model.Invoice
		if tx.Where("id=? AND state IN ('paid','delivered')", id).Take(&i).Error != nil || amount > i.Amount-i.Refunded || i.Method == "refund" || i.Sync || i.RefundPending != "" {
			return errCheckout
		}
		if i.Currency != "" && i.Currency != "TOMAN" && mode != "external" {
			return errCheckout
		}
		if i.State == "paid" && amount != i.Amount {
			return errCheckout
		}
		// External settlements are recorded only after the provider confirms them.
		if mode == "external" {
			if len(reference) < 4 || len(reference) > 128 || i.Method == "wallet" {
				return errCheckout
			}
			var n int64
			if tx.Model(&model.Refund{}).Where("reference=?", reference).Count(&n).Error != nil || n != 0 {
				return errCheckout
			}
		} else if mode != "wallet" || i.ClientID == 0 || i.TopUp {
			return errCheckout
		} else {
			cfg, _, e := paymentConfig(tx)
			if e != nil || !cfg.WalletEnabled {
				return errCheckout
			}
			reference = ""
		}
		prior := i.Refunded
		i.Refunded += amount
		correction := int64(0)
		if mode == "wallet" {
			correction = amount
		}
		if i.State == "delivered" {
			if i.TopUp {
				correction -= amount
			} else if i.Reward > 0 {
				// Reverse only the proportional reward. Avoid multiplying monetary integers.
				a, _ := scaled(i.Refunded, i.Reward, i.Amount)
				b, _ := scaled(prior, i.Reward, i.Amount)
				correction -= a - b
			}
		}
		if correction != 0 {
			var c model.Client
			if tx.Where("id=? AND created_at=?", i.ClientID, i.ClientCreated).First(&c).Error != nil {
				return errCheckout
			}
			b, e := balance(tx, &c)
			if e != nil || b+correction < 0 {
				return errCheckout
			}
			adjustment := model.Invoice{ID: model.NewAccessToken(), ClientID: c.Id, ClientCreated: c.CreatedAt, Name: c.Name, Title: "Refund · " + i.Title, Method: "refund", State: "delivered", CreatedAt: time.Now().Unix(), WalletDelta: correction, Amount: amount}
			if e = tx.Create(&adjustment).Error; e != nil {
				return e
			}
		}
		if i.State == "paid" {
			i.State = "refunded"
		}
		if err := tx.Save(&i).Error; err != nil {
			return err
		}
		return tx.Create(&model.Refund{ID: request, Invoice: id, Actor: actor, Mode: mode, Reason: reason, Reference: reference, Amount: amount, Created: time.Now().Unix()}).Error
	})
}

func RetryInvoice(id string) error {
	var inv model.Invoice
	if database.GetDB().Where("id=?", id).First(&inv).Error != nil {
		return errCheckout
	}
	if inv.State == "paid" && inv.RefundPending == "" {
		return grantPaid(id)
	}
	if inv.State == "open" && inv.ProviderRef != "" {
		return verifyPending(inv, nil)
	}
	if inv.Sync {
		syncPayments()
		return nil
	}
	return errCheckout
}

func Plans() ([]Offer, error) { p, _, err := paymentConfig(database.GetDB()); return p.Offers, err }

func LinkDeposit(id uint, invoice string) error {
	return database.GetDB().Transaction(func(tx *gorm.DB) error {
		var d model.Deposit
		if id == 0 || tx.Where("id=? AND result='unmatched'", id).Take(&d).Error != nil {
			return errCheckout
		}
		result := tx.Model(&model.Invoice{}).Where("id=? AND method='card' AND state IN ('review','open') AND amount=? AND created_at<=? AND created_at>?", invoice, d.Amount, d.Created, d.Created-86400).Update("sms_match", true)
		if result.Error != nil || result.RowsAffected != 1 {
			return errCheckout
		}
		d.Invoice = invoice
		d.Result = "linked for review"
		return tx.Save(&d).Error
	})
}
