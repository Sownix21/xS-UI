package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"gorm.io/gorm"
)

type Gateway struct {
	Enabled                bool
	RateSource             string
	Margin                 int
	Key, Merchant, Address string
	Rate                   int64 // toman per whole currency unit
}

var webMethods = []string{"kartik", "zarinpal", "zibal", "nextpay", "aqaye", "vandar", "paystar", "bitpay", "nowpayments", "plisio", "trx", "ton"}

const hiddenKey = "••••••••"

func (p PaymentConfig) hasExternal() bool {
	for _, m := range webMethods {
		if p.Gateways[m].Enabled {
			return true
		}
	}
	return false
}
func (p PaymentConfig) validateMethods() error {
	needsBase := false
	for _, o := range p.Offers {
		if o.InboundIDs != "" {
			needsBase = true
		}
	}
	if p.SMSEnabled && (!p.CardEnabled || len(p.SMSKey) < 32) {
		return errors.New("SMS matching needs card transfers and a random 32+ character token")
	}
	if p.AIEnabled && (!p.CardEnabled || len(p.AIKey) < 10) {
		return errors.New("receipt assistance needs card transfers and an OpenAI key")
	}
	for name, g := range p.Gateways {
		if g.Margin < 0 || g.Margin > 50 || g.RateSource != "" && g.RateSource != "feed" {
			return errors.New("invalid rate settings")
		}
		if !slices.Contains(webMethods, name) && name != "stars" {
			return errors.New("unknown payment method")
		}
		if !g.Enabled {
			continue
		}
		if name == "stars" || name == "trx" || name == "ton" || name == "nowpayments" || name == "plisio" {
			if g.Rate < 1 || g.Rate > 1e11 {
				return fmt.Errorf("%s requires a positive rate in toman", name)
			}
		}
		switch name {
		case "kartik":
			needsBase = true
			if !strings.HasPrefix(g.Key, "kartik_live_") || len(g.Key) <= len("kartik_live_") {
				return errors.New("Kartik requires a live website API key")
			}
		case "stars":
		case "trx":
			if !validTron(g.Address) {
				return errors.New("enter a valid TRON mainnet address")
			}
		case "ton":
			if !regexp.MustCompile("^0:[0-9a-fA-F]{64}$").MatchString(g.Address) {
				return errors.New("TON needs the raw 0: address")
			}
		default:
			needsBase = true
			if len(strings.TrimSpace(g.Key)) < 4 || name == "paystar" && strings.TrimSpace(g.Merchant) == "" {
				return fmt.Errorf("missing %s credentials", name)
			}
			if g.Key == "zibal" || g.Key == "sandbox" {
				return errors.New("test merchants cannot grant live service")
			}
		}
	}
	if needsBase || p.Base != "" {
		u, err := url.Parse(p.Base)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return errors.New("enter the public HTTPS subscription base including its path")
		}
	}
	return nil
}
func validTron(address string) bool {
	if len(address) != 34 {
		return false
	}
	n := new(big.Int)
	for _, c := range address {
		pos := strings.IndexRune("123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz", c)
		if pos < 0 {
			return false
		}
		n.Mul(n, big.NewInt(58))
		n.Add(n, big.NewInt(int64(pos)))
	}
	b := n.Bytes()
	if len(b) != 25 || b[0] != 65 {
		return false
	}
	first := sha256.Sum256(b[:21])
	second := sha256.Sum256(first[:])
	return string(second[:4]) == string(b[21:])
}
func (p *PaymentConfig) mask() {
	for name, g := range p.Gateways {
		if g.Key != "" {
			g.Key = hiddenKey
			p.Gateways[name] = g
		}
	}
	if p.SMSKey != "" {
		p.SMSKey = hiddenKey
	}
	if p.AIKey != "" {
		p.AIKey = hiddenKey
	}
}
func (p *PaymentConfig) restoreSecrets(old PaymentConfig) {
	for name, g := range p.Gateways {
		if g.Key == hiddenKey {
			g.Key = old.Gateways[name].Key
			p.Gateways[name] = g
		}
	}
	if p.SMSKey == hiddenKey {
		p.SMSKey = old.SMSKey
	}
	if p.AIKey == hiddenKey {
		p.AIKey = old.AIKey
	}
}
func gatewayHash(g Gateway) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(g.Key+"\x00"+g.Merchant+"\x00"+g.Address)))
}
func scaled(amount, scale, rate int64) (int64, error) {
	if rate <= 0 {
		return 0, errCheckout
	}
	n := new(big.Int).Mul(big.NewInt(amount), big.NewInt(scale))
	n.Add(n, big.NewInt(rate-1))
	n.Quo(n, big.NewInt(rate))
	if !n.IsInt64() || n.Sign() <= 0 || n.Int64() > 9e15 {
		return 0, errCheckout
	}
	return n.Int64(), nil
}
func prepareExternal(i *model.Invoice, p PaymentConfig) error {
	g := p.Gateways[i.Method]
	g.Rate = quoteRate(i.Method, g)
	if !g.Enabled {
		return errCheckout
	}
	i.Callback = model.NewAccessToken()
	i.ProviderHash = gatewayHash(g)
	i.State = "creating"
	var err error
	switch i.Method {
	case "ton", "trx":
		scale := int64(1000000)
		if i.Method == "ton" {
			scale = 1e9
		}
		i.Units, err = scaled(i.Amount, scale, g.Rate)
		if err != nil {
			return err
		}
		// A per-invoice amount distinguishes simultaneous equal-priced payments.
		extra, e := rand.Int(rand.Reader, big.NewInt(999))
		if e != nil {
			return e
		}
		i.Units += extra.Int64() + 1
		i.Address = g.Address
		i.State = "open"
	case "nowpayments", "plisio":
		i.Units, err = scaled(i.Amount, 100, g.Rate)
	}
	return err
}
func openGateway(i model.Invoice, p PaymentConfig) error {
	db := database.GetDB()
	ref, link, err := createPayment(&i, p)
	reportGateway(i.Method, err == nil && ref != "" && link != "")
	if err != nil || ref == "" || link == "" {
		db.Model(&model.Invoice{}).Where("id=? AND state='creating'", i.ID).Update("state", "failed")
		return errors.New("gateway did not open")
	}
	res := db.Model(&model.Invoice{}).Where("id=? AND state='creating' AND expires>?", i.ID, time.Now().Unix()).Updates(map[string]any{"provider_ref": ref, "payment_url": link, "state": "open", "units": i.Units, "expires": i.Expires})
	if res.Error != nil || res.RowsAffected != 1 {
		return errCheckout
	}
	return nil
}
func submitHash(tx *gorm.DB, c *model.Client, r CheckoutRequest, now int64) error {
	hash := strings.TrimSpace(r.Claim)
	var i model.Invoice
	if buyer(tx, c).Where("id=? AND method IN ('ton','trx') AND state='open' AND expires>?", r.ID, now).Take(&i).Error != nil {
		return errCheckout
	}
	b, e := hex.DecodeString(hash)
	if e != nil && i.Method == "ton" {
		b, e = base64.RawStdEncoding.DecodeString(strings.NewReplacer("-", "+", "_", "/").Replace(strings.TrimRight(hash, "=")))
	}
	if e != nil || len(b) != 32 {
		return errors.New("invalid transaction hash")
	}
	return tx.Model(&i).Update("tx_hash", hex.EncodeToString(b)).Error
}

// The redirect is a hint. Only an authenticated provider response for this
// exact order can reserve a reference. Fulfilment can then retry independently.
func VerifyPayment(callback string, fields url.Values) error {
	if len(callback) != 32 {
		return errCheckout
	}
	var i model.Invoice
	db := database.GetDB()
	if db.Where("callback=?", callback).Take(&i).Error != nil {
		return errCheckout
	}
	if i.State == "delivered" || i.State == "paid" {
		return nil
	}
	if i.State != "open" || i.Method == "stars" || i.Method == "card" || i.Method == "manual" {
		return errCheckout
	}
	return verifyPending(i, fields)
}
func verifyPending(i model.Invoice, fields url.Values) error {
	p, _, e := paymentConfig(database.GetDB())
	if e != nil {
		return e
	}
	g := p.Gateways[i.Method]
	if gatewayHash(g) != i.ProviderHash {
		return errCheckout
	}
	now := time.Now().Unix()
	db := database.GetDB()
	// These gateways require data only present on the initial redirect. Keep
	// the derived signature, never the card number. Neither proves settlement.
	if fields != nil {
		var value string
		if i.Method == "paystar" && fields.Get("status") == "1" && fields.Get("ref_num") == i.ProviderRef && fields.Get("order_id") == orderNumber(i) && fields.Get("card_number") != "" && fields.Get("tracking_code") != "" {
			value = signPaystar(g.Key, decimal(i.Amount*10), i.ProviderRef, fields.Get("card_number"), fields.Get("tracking_code"))
		}
		if i.Method == "bitpay" && fields.Get("id_get") == i.ProviderRef && len(fields.Get("trans_id")) <= 128 {
			value = fields.Get("trans_id")
		}
		if value != "" {
			if err := db.Model(&model.Invoice{}).Where("id=? AND state='open'", i.ID).Update("verification", value).Error; err != nil {
				return err
			}
			i.Verification = value
		}
	}
	res := db.Model(&model.Invoice{}).Where("id=? AND state='open' AND checked<?", i.ID, now-8).Update("checked", now)
	if res.Error != nil || res.RowsAffected != 1 {
		return errCheckout
	}
	if (i.Method == "trx" || i.Method == "ton") && i.TxHash == "" {
		i.TxHash = discoverTransfer(i, g)
		if i.TxHash == "" {
			return errCheckout
		}
	}
	ref, e := checkPayment(i, g, fields)
	if e != nil || ref == "" {
		return errCheckout
	}
	reportGateway(i.Method, true)
	return recordPayment(i.ID, i.Method+":"+ref)
}
func recordPayment(id, reference string) error {
	db := database.GetDB()
	result := db.Model(&model.Invoice{}).Where("id=? AND state='open'", id).Updates(map[string]any{"state": "paid", "paid_ref": reference, "failure_code": "", "verification": ""})
	if result.Error != nil {
		return errCheckout
	}
	if result.RowsAffected == 0 {
		var n int64
		if db.Model(&model.Invoice{}).Where("id=? AND paid_ref=? AND state IN ('paid','delivered')", id, reference).Count(&n).Error != nil || n != 1 {
			return errCheckout
		}
	}
	if result.RowsAffected == 0 {
		return nil
	}
	return grantPaid(id)
}
func ReleaseInvoice(id, actor string) error {
	if actor == "" {
		return errCheckout
	}
	res := database.GetDB().Model(&model.Invoice{}).Where("id=? AND state='paid' AND hold_delivery=true AND refund_pending=''", id).Updates(map[string]any{"hold_delivery": false, "released_by": actor})
	if res.Error != nil || res.RowsAffected != 1 {
		return errCheckout
	}
	return grantPaid(id)
}

func grantPaid(id string) error {
	defer wakeCommerce()
	reason := "storage"
	err := database.GetDB().Transaction(func(tx *gorm.DB) error {
		var inv model.Invoice
		if e := tx.Where("id=?", id).Take(&inv).Error; e != nil {
			return e
		}
		if inv.State == "delivered" || (inv.State == "paid" && inv.HoldDelivery) {
			return nil
		}
		if inv.State != "paid" || inv.RefundPending != "" {
			return errCheckout
		}
		var c model.Client
		newBuyer := inv.ClientID == 0 && inv.InboundIDs != ""
		if !newBuyer && tx.Where("id=? AND created_at=?", inv.ClientID, inv.ClientCreated).First(&c).Error != nil {
			reason = "buyer"
			return errCheckout
		}
		inv.NextRetry = 0
		inv.FailureCode = ""
		if e := deliver(tx, &c, &inv, time.Now().Unix()); e != nil {
			reason = "policy"
			if inv.InboundIDs != "" {
				reason = "provision"
			}
			return e
		}
		return tx.Save(&inv).Error
	})
	if err != nil {
		result := database.GetDB().Model(&model.Invoice{}).Where("id=? AND state='paid' AND refund_pending=''", id).Updates(map[string]any{"failures": gorm.Expr("failures+1"), "next_retry": gorm.Expr("? + MIN(21600,60 << MIN(failures,9))", time.Now().Unix()), "failure_code": reason})
		if result.RowsAffected > 0 {
			noteFailure(id)
		}
	}
	if err == nil {
		syncPayments()
	}
	return err
}
func ReconcilePayments() {
	db := database.GetDB()
	now := time.Now().Unix()
	cleanPayments(db, now)
	// A slow gateway must not starve already paid orders. Each query has
	// its own budget. Backoff and failure counters survive a panel restart.
	var pending []model.Invoice
	if db.Select("id").Where("state='paid' AND hold_delivery=false AND next_retry<=? AND refund_pending=''", now).Order("next_retry,created_at").Limit(32).Find(&pending).Error == nil {
		for _, i := range pending {
			if db.Model(&model.Invoice{}).Where("id=? AND state='paid' AND next_retry<=?", i.ID, now).Update("next_retry", now+120).RowsAffected == 1 {
				_ = grantPaid(i.ID)
			}
		}
	}
	var open []model.Invoice
	if db.Omit("receipt").Where(`state='open' AND expires>? AND checked<? AND (
 method IN ('kartik','plisio','trx','ton') OR (method='nowpayments' AND tx_hash<>'')
 OR (method IN ('paystar','bitpay') AND verification<>'')
 OR (method IN ('zarinpal','zibal','nextpay','aqaye','vandar') AND created_at<? AND checked<?))`, now-86400, now-45, now-120, now-300).Order("checked,created_at").Limit(16).Find(&open).Error == nil {
		for _, i := range open {
			_ = verifyPending(i, nil)
		}
	}
	var n int64
	if db.Model(&model.Invoice{}).Where("sync=?", true).Count(&n).Error == nil && n > 0 {
		syncPayments()
	}
}
