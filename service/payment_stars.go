package service

import (
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"gorm.io/gorm"
	"slices"
	"strconv"
	"strings"
	"time"
)

type BotPayment struct {
	Method, Claim, Language, Receipt       string
	Approve                                bool
	Mini                                   bool `json:"-"`
	Action, ID, Charge, Currency, Revision string
	ClientID                               uint
	UID, Stars, Born                       int64
	Index                                  int
	Device                                 uint
}
type StarOffer struct {
	Renew, TopUp bool
	New          bool
	Policy       *Policy
	Days, GiB    int64
	Title        string
	Index        int
	Stars        int64
}
type StarMenu struct {
	Wallet   bool
	Balance  int64
	Store    string
	Name     string
	Revision string
	Offers   []StarOffer
}

// Available only on the worker's private bearer-authenticated loopback API.
// The worker authenticates Telegram users and enforces client assignments.
func BotPayments(r BotPayment) (any, error) {
	db := database.GetDB()
	switch r.Action {
	case "schedule", "options", "synced", "job", "contact", "preferences":
		return workerRequest(r)
	case "gatewayCreate", "manualMenu", "manualPending", "manualSubmit", "manualCancel", "manualCreate", "release", "review", "receipt", "history":
		return manualTelegram(r)
	case "sales":
		p, _, e := paymentConfig(db)
		return p.workerCatalog(), e
	case "status":
		p, _, e := paymentConfig(db)
		return p.Gateways["stars"].Enabled && slices.ContainsFunc(p.Offers, func(o Offer) bool {
			return allows(o.Allowed, "stars") && allows(o.Channels, "telegram") && (o.InboundIDs == "" || p.botStars())
		}), e
	case "reminders":
		var items []struct {
			ClientID     uint
			Born         int64
			Status, Name string
		}
		err := db.Table("renewals").Select("renewals.client_id, renewals.born, renewals.status, clients.name").Joins("JOIN clients ON clients.id=renewals.client_id AND clients.created_at=renewals.born").Where("renewals.status<>renewals.notified").Order("renewals.next").Limit(32).Scan(&items).Error
		return items, err
	case "reminded":
		return true, db.Model(&model.Renewal{}).Where("client_id=? AND born=? AND status=?", r.ClientID, r.Born, r.Revision).Update("notified", r.Revision).Error
	case "events":
		var events []model.Invoice
		e := db.Select("id,state,name,title,assignment_done,issued_at,hold_delivery,amount,currency,method,telegram_id,issued_id,has_receipt,claim,similar,admin_notice,buyer_notice").Where("state IN ('review','paid','delivered','rejected','failed') AND notified<>state AND notice_after<=?", time.Now().Unix()).Order("created_at ASC").Limit(16).Find(&events).Error
		if e != nil {
			return nil, e
		}
		prefs, e := AlertSettings()
		if e != nil {
			return nil, e
		}
		type notice struct {
			model.Invoice
			Silent, BuyerDone bool
		}
		out := make([]notice, 0, len(events))
		for _, event := range events {
			kind := "payment"
			switch event.State {
			case "failed", "rejected":
				kind = "failure"
			case "review":
				kind = "receipt"
			}
			if event.IssuedID > 0 && event.TelegramID > 0 && !event.AssignmentDone {
				var n int64
				if e := db.Model(&model.Client{}).Where("id=? AND created_at=?", event.IssuedID, event.IssuedAt).Count(&n).Error; e != nil {
					return nil, e
				}
				if n == 0 {
					event.TelegramID = 0
				}
			}
			var contact model.BotContact
			if event.TelegramID > 0 {
				db.Where("uid=?", event.TelegramID).Limit(1).Find(&contact)
			}
			out = append(out, notice{event, event.AdminNotice == event.State || (!prefs.Allow(kind) && event.State != "review" && !event.HoldDelivery), event.BuyerNotice == event.State || contact.MutePayments})
		}
		return out, nil
	case "sentAdmin", "sentBuyer", "retry", "assigned":
		q := db.Model(&model.Invoice{}).Where("id=? AND state=?", r.ID, r.Revision)
		if r.Action == "retry" {
			return true, q.Updates(map[string]any{"notice_attempts": gorm.Expr("notice_attempts+1"), "notice_after": gorm.Expr("? + min(3600,15 << min(8,notice_attempts))", time.Now().Unix())}).Error
		}
		if r.Action == "assigned" {
			return true, q.Update("assignment_done", true).Error
		}
		if r.Action == "sentBuyer" {
			return true, q.Update("buyer_notice", r.Revision).Error
		}
		return true, q.Update("admin_notice", r.Revision).Error
	case "ack":
		return true, db.Model(&model.Invoice{}).Where("id=? AND state=?", r.ID, r.Revision).Updates(map[string]any{"notified": r.Revision, "notice_attempts": 0, "notice_after": 0}).Error
	}
	if r.UID <= 0 {
		return nil, errCheckout
	}
	if r.Action == "devices" || r.Action == "forget" {
		var client model.Client
		if r.ClientID == 0 || db.First(&client, r.ClientID).Error != nil {
			return nil, errCheckout
		}
		if r.Action == "forget" {
			if !SelfManage() || r.Device == 0 {
				return nil, errCheckout
			}
			if e := ForgetDevice(&client, r.Device, false); e != nil {
				return nil, e
			}
		}
		items, e := Devices(&client, false)
		return map[string]any{"devices": items, "forget": SelfManage(), "name": client.Name, "limit": client.DeviceLimit}, e
	}
	if r.Action == "check" || r.Action == "paid" {
		var inv model.Invoice
		if r.Currency != "XTR" || r.Stars <= 0 || db.Where("id=? AND telegram_id=? AND method='stars' AND units=?", r.ID, r.UID, r.Stars).Take(&inv).Error != nil {
			return nil, errCheckout
		}
		if r.Action == "paid" {
			if r.Charge == "" || len(r.Charge) > 512 {
				return nil, errCheckout
			}
			// Telegram may report a completed payment after expiry or an admin change.
			e := recordPayment(inv.ID, "stars:"+r.Charge)
			return true, e
		}
		p, _, e := paymentConfig(db)
		if e != nil || !p.Gateways["stars"].Enabled || inv.State != "open" || inv.Expires <= time.Now().Unix() {
			return nil, errCheckout
		}
		if r.ClientID != inv.ClientID {
			return nil, errCheckout
		}
		if inv.ClientID > 0 {
			var c model.Client
			if db.Where("id=? AND created_at=?", inv.ClientID, inv.ClientCreated).First(&c).Error != nil || !c.Enable && (!c.Depleted || !inv.Renew) {
				return nil, errCheckout
			}
		}
		if inv.InboundIDs != "" {
			if _, e = saleInbounds(db, inv.InboundIDs); e != nil {
				return nil, e
			}
		}
		return true, nil
	}
	if r.Action != "menu" && r.Action != "invoice" {
		return nil, errCheckout
	}
	var result any
	e := db.Transaction(func(tx *gorm.DB) error {
		cfg, v, err := paymentConfig(tx)
		if err != nil {
			return err
		}
		g := cfg.Gateways["stars"]
		if !g.Enabled || r.Mini && !cfg.miniEnabled() {
			return errCheckout
		}
		c := model.Client{Enable: true, Name: "Telegram " + strconv.FormatInt(r.UID, 10)}
		if r.ClientID != 0 {
			if tx.First(&c, r.ClientID).Error != nil || r.Born != 0 && c.CreatedAt != r.Born {
				return errCheckout
			}
		}
		if len(v) < 16 {
			return errCheckout
		}
		menu := StarMenu{Revision: v[:16], Name: c.Name}
		if c.Id > 0 && cfg.WalletEnabled {
			menu.Wallet = true
			menu.Balance, err = balance(tx, &c)
			if err != nil {
				return err
			}
		}
		if cfg.miniEnabled() && cfg.Base != "" {
			menu.Store = strings.TrimRight(cfg.Base, "/") + "/store/mini"
		}
		// Use the same eligibility rules as the web store, without exposing other methods.
		for _, o := range eligibleOffers(cfg, &c, 0, true) {
			channel := "telegram"
			if r.Mini {
				channel = "mini"
			}
			if !allows(o.Allowed, "stars") || !allows(o.Channels, channel) {
				continue
			}
			if (c.Id == 0 && o.InboundIDs == "") || (o.InboundIDs != "" && !r.Mini && !cfg.botStars()) {
				continue
			}
			stars, e := scaled(o.Amount, 1, quoteRate("stars", g))
			if e != nil || stars > 10000 {
				continue
			}
			menu.Offers = append(menu.Offers, StarOffer{New: o.InboundIDs != "", Renew: o.Renew, TopUp: o.TopUp, Policy: o.Policy, Days: o.Days, GiB: o.GiB, Title: o.Title, Index: o.Index, Stars: stars})
			if r.Action != "invoice" || r.Stars != 0 && r.Stars != stars || r.Index != o.Index || menu.Revision != r.Revision {
				continue
			}
			now := time.Now().Unix()
			inv := model.Invoice{HoldDelivery: o.HoldDelivery, ID: model.NewAccessToken(), ClientID: c.Id, ClientCreated: c.CreatedAt, Name: c.Name, CreatedAt: now, Expires: now + 60*cfg.Minutes, Origin: channel, Method: "stars", Title: o.Title, Amount: o.Amount, Days: o.Days, GiB: o.GiB, TopUp: o.TopUp, Renew: o.Renew, InboundIDs: o.InboundIDs, Plan: encodePolicy(o.Policy), State: "open", Units: stars, TelegramID: r.UID, Reward: o.Reward}
			result = inv
			return tx.Create(&inv).Error
		}
		if r.Action == "invoice" {
			return errCheckout
		}
		result = menu
		return nil
	})
	return result, e
}

func StoreEnabled(mini bool) bool {
	p, _, e := paymentConfig(database.GetDB())
	return e == nil && p.Base != "" && (mini && p.miniEnabled() || !mini && p.webEnabled())
}
func StarLink(i model.Invoice, token string) string {
	title := []rune(i.Title)
	if len(title) > 32 {
		title = title[:32]
	}
	data := fields{"title": string(title), "description": i.Title, "payload": "xsp:" + strconv.FormatUint(uint64(i.ClientID), 10) + ":" + i.ID, "currency": "XTR", "provider_token": "", "prices": []fields{{"label": "Subscription", "amount": i.Units}}}
	res := provider("https://api.telegram.org/bot"+token+"/createInvoiceLink", data, nil)
	if s := res.str("result"); strings.HasPrefix(s, "https://t.me/") {
		return s
	}
	return ""
}
