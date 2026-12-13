package service

import (
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"gorm.io/gorm"
	"strconv"
	"time"
)

type BotPayment struct {
	Action, ID, Charge, Currency, Revision string
	ClientID                               uint
	UID, Stars                             int64
	Index                                  int
}
type StarOffer struct {
	Title string
	Index int
	Stars int64
}
type StarMenu struct {
	Name     string
	Revision string
	Offers   []StarOffer
}

// Available only on the worker's private bearer-authenticated loopback API.
// The worker authenticates Telegram users and enforces client assignments.
func BotPayments(r BotPayment) (any, error) {
	db := database.GetDB()
	switch r.Action {
	case "status":
		p, _, e := paymentConfig(db)
		return p.Gateways["stars"].Enabled && len(p.Offers) > 0, e
	case "events":
		var events []model.Invoice
		e := db.Select("id,state,name,title,amount,method,telegram_id,issued_id,has_receipt").Where("state IN ('review','paid','delivered','rejected','failed') AND notified<>state").Order("created_at ASC").Limit(16).Find(&events).Error
		return events, e
	case "ack":
		return true, db.Model(&model.Invoice{}).Where("id=? AND state=?", r.ID, r.Revision).Update("notified", r.Revision).Error
	}
	if r.UID <= 0 {
		return nil, errCheckout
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
		if !g.Enabled {
			return errCheckout
		}
		c := model.Client{Enable: true, Name: "Telegram " + strconv.FormatInt(r.UID, 10)}
		if r.ClientID != 0 {
			if tx.First(&c, r.ClientID).Error != nil {
				return errCheckout
			}
		}
		menu := StarMenu{Revision: v[:16], Name: c.Name}
		// Use the same eligibility rules as the web store, without exposing other methods.
		for _, o := range eligibleOffers(cfg, &c, 0, true) {
			if c.Id == 0 && o.InboundIDs == "" {
				continue
			}
			stars, e := scaled(o.Amount, 1, g.Rate)
			if e != nil || stars > 10000 {
				continue
			}
			menu.Offers = append(menu.Offers, StarOffer{Title: o.Title, Index: o.Index, Stars: stars})
			if r.Action != "invoice" || r.Index != o.Index || menu.Revision != r.Revision {
				continue
			}
			now := time.Now().Unix()
			inv := model.Invoice{ID: model.NewAccessToken(), ClientID: c.Id, ClientCreated: c.CreatedAt, Name: c.Name, CreatedAt: now, Expires: now + 60*cfg.Minutes, Method: "stars", Title: o.Title, Amount: o.Amount, Days: o.Days, GiB: o.GiB, TopUp: o.TopUp, Renew: o.Renew, InboundIDs: o.InboundIDs, State: "open", Units: stars, TelegramID: r.UID, Reward: o.Reward}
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
