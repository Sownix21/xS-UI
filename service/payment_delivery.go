package service

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/logger"
	"github.com/gofrs/uuid/v5"
	"gorm.io/gorm"
)

func offerIDs(raw string) ([]uint, error) {
	ids := []uint{}
	seen := map[uint]bool{}
	for _, s := range strings.Split(raw, ",") {
		n, e := strconv.ParseUint(strings.TrimSpace(s), 10, 32)
		if e != nil || n == 0 || seen[uint(n)] || len(ids) >= 100 {
			return nil, errors.New("use distinct numeric inbound IDs")
		}
		seen[uint(n)] = true
		ids = append(ids, uint(n))
	}
	return ids, nil
}
func saleInbounds(tx *gorm.DB, raw string) ([]uint, error) {
	ids, e := offerIDs(raw)
	if e != nil {
		return nil, e
	}
	var in []model.Inbound
	if tx.Where("id IN ? AND enable=?", ids, true).Find(&in).Error != nil || len(ids) != len(in) {
		return nil, errors.New("check enabled inbound IDs")
	}
	for _, i := range in {
		switch i.Type {
		case "mixed", "socks", "http", "naive", "shadowsocks", "shadowtls", "vmess", "vless", "anytls", "trojan", "hysteria", "hysteria2", "snell", "tuic":
		default:
			return nil, errors.New("inbound does not support this sales preset")
		}
	}
	return ids, nil
}
func issueSubscription(tx *gorm.DB, i *model.Invoice, now int64) error {
	ids, e := saleInbounds(tx, i.InboundIDs)
	if e != nil {
		return e
	}
	cfg, _, e := paymentConfig(tx)
	if e != nil {
		return e
	}
	u, e := url.Parse(cfg.Base)
	if e != nil || u.Hostname() == "" {
		return errCheckout
	}
	name := "xs_" + model.NewAccessToken()[:14]
	secrets := map[string]map[string]string{}
	for _, kind := range []string{"mixed", "socks", "http", "naive", "shadowsocks", "shadowsocks16", "shadowtls", "vmess", "vless", "anytls", "trojan", "hysteria", "hysteria2", "snell", "tuic"} {
		data := map[string]string{"name": name}
		switch kind {
		case "socks", "mixed", "http", "naive":
			data = map[string]string{"username": name, "password": rand.Text()}
		case "shadowsocks", "shadowsocks16", "shadowtls":
			n := 32
			if kind == "shadowsocks16" {
				n = 16
			}
			b := make([]byte, n)
			rand.Read(b)
			data["password"] = base64.StdEncoding.EncodeToString(b)
		case "vmess", "vless", "tuic":
			id, err := uuid.NewV4()
			if err != nil {
				return err
			}
			data["uuid"] = id.String()
			if kind == "tuic" {
				data["password"] = rand.Text()
			}
		case "snell":
			data["userkey"] = model.NewAccessToken()[:32]
		case "hysteria":
			data["auth_str"] = rand.Text()
		default:
			data["password"] = rand.Text()
		}
		secrets[kind] = data
	}
	config, _ := json.Marshal(secrets)
	inbounds, _ := json.Marshal(ids)
	client := model.Client{Name: name, Enable: true, Config: config, Links: json.RawMessage("[]"), Inbounds: inbounds, Volume: i.GiB << 30, Expiry: now + i.Days*86400}
	if p := invoicePolicy(i); p != nil {
		applyPolicy(&client, p, i.Days, now)
	}
	raw, _ := json.Marshal(client)
	if _, e = (&ClientService{}).Save(tx, "new", raw, u.Hostname()); e != nil {
		return e
	}
	var c model.Client
	if e = tx.Where("name=?", name).Take(&c).Error; e != nil {
		return e
	}
	i.IssuedID = c.Id
	i.IssuedAt = c.CreatedAt
	i.Sync = true
	return nil
}

// An explicit renewal starts a fresh quota and extends any remaining time.
// A manual suspension always wins over a payment.
func renewSubscription(tx *gorm.DB, c *model.Client, i *model.Invoice, now int64) error {
	if !c.Enable && !c.Depleted || c.DelayStart || c.Expiry > 253402300799-i.Days*86400 {
		return errCheckout
	}
	i.NextVolume = i.GiB << 30
	if i.KeepQuota {
		i.NextVolume = c.Volume
	}
	i.NextExpiry = max(now, c.Expiry) + i.Days*86400
	i.Sync = !c.Enable
	if p := invoicePolicy(i); p != nil {
		// Changing a limit resets its strike cycle. Never clear a live suspension by selling a plan.
		if c.IPLimit != p.IPLimit {
			var n int64
			if tx.Model(&model.IPPenalty{}).Where("client_id=? AND born=? AND strike=? AND until>?", c.Id, c.CreatedAt, strikeLimit, now).Count(&n).Error != nil || n != 0 {
				return errCheckout
			}
		}
		applyPolicy(c, p, i.Days, now)
		if e := tx.Model(c).Select("IPLimit", "ConnectionLimit", "DeviceLimit", "DeviceStrict", "UploadMbps", "DownloadMbps", "AutoReset", "ResetDays", "NextReset", "ResetMonthDay").Updates(c).Error; e != nil {
			return e
		}
		i.Sync = true
	}
	return tx.Model(c).Updates(map[string]any{"enable": true, "depleted": false, "expiry": max(now, c.Expiry) + i.Days*86400,
		"volume": i.NextVolume, "up": 0, "down": 0, "total_up": c.TotalUp + c.Up, "total_down": c.TotalDown + c.Down}).Error
}

// The DB commits the entitlement exactly once. Retry only core synchronization.
func syncPayments() {
	markConfigChanged(time.Now().Unix())
	lifecycleMu.Lock()
	defer lifecycleMu.Unlock()
	if corePtr == nil {
		return
	}
	db := database.GetDB()
	var invoices []model.Invoice
	if db.Select("id,issued_id,client_id,issued_at,client_created").Where("sync=?", true).Limit(100).Find(&invoices).Error != nil || len(invoices) == 0 {
		return
	}
	var ids []uint
	var keys []string
	for _, i := range invoices {
		id, born := i.IssuedID, i.IssuedAt
		if id == 0 {
			id, born = i.ClientID, i.ClientCreated
		}
		var c model.Client
		err := db.Select("inbounds").Where("created_at=?", born).First(&c, id).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return
		}
		if err != nil {
			continue
		}
		var arr []uint
		if err == nil && json.Unmarshal(c.Inbounds, &arr) != nil {
			continue
		}
		ids = append(ids, arr...)
		keys = append(keys, i.ID)
	}
	if len(ids) > 0 {
		if err := (&InboundService{}).SyncInboundsUsers(ids); err != nil {
			logger.Warning("xS-Pay will retry updating inbound users: ", err)
			return
		}
	}
	if err := syncClientLimits(); err != nil {
		return
	}
	db.Model(&model.Invoice{}).Where("id IN ?", keys).Update("sync", false)
}
