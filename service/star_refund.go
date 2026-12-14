package service

import (
	"errors"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"gorm.io/gorm"
	"strings"
	"time"
)

// Persist the reservation before contacting Telegram. An ambiguous response
// stays reserved until the operator reconciles the original charge.
func startStarRefund(id, actor, reason string, amount int64) error {
	token, _ := BotCredentials()
	if token == "" {
		return errCheckout
	}
	db := database.GetDB()
	var i model.Invoice
	key := model.NewAccessToken()
	err := db.Transaction(func(tx *gorm.DB) error {
		if tx.Where("id=? AND state IN ('paid','delivered') AND method='stars' AND refunded=0 AND refund_pending='' AND sync=false", id).Take(&i).Error != nil || i.Amount != amount || i.PaidRef == nil || !strings.HasPrefix(*i.PaidRef, "stars:") || i.TelegramID <= 0 {
			return errCheckout
		}
		if i.State == "delivered" && i.WalletDelta != 0 {
			return errors.New("reconcile wallet credit before refunding through Telegram")
		}
		if tx.Model(&i).Where("refund_pending=''").Update("refund_pending", key).RowsAffected != 1 {
			return errCheckout
		}
		return tx.Create(&model.Refund{ID: key, Actor: actor, Reason: reason, Mode: "stars-pending", Amount: amount, Invoice: id, Created: time.Now().Unix()}).Error
	})
	if err != nil {
		return err
	}
	res := provider("https://api.telegram.org/bot"+token+"/refundStarPayment", fields{"user_id": i.TelegramID, "telegram_payment_charge_id": strings.TrimPrefix(*i.PaidRef, "stars:")}, nil)
	if res["ok"] != true || res["result"] != true {
		return errors.New("refund unconfirmed; check Telegram before reconciling")
	}
	return ResolveStarRefund(id, key, actor, "Telegram API", true)
}
func ResolveStarRefund(id, key, user, reference string, confirmed bool) error {
	if key == "" || user == "" || len(reference) < 4 || len(reference) > 128 {
		return errCheckout
	}
	return database.GetDB().Transaction(func(tx *gorm.DB) error {
		var i model.Invoice
		if tx.Where("id=? AND refund_pending=? AND method='stars'", id, key).Take(&i).Error != nil {
			return errCheckout
		}
		mode := "stars-refused"
		if confirmed {
			mode = "stars"
			i.Refunded = i.Amount
			if i.State == "paid" {
				i.State = "refunded"
			}
		}
		i.RefundPending = ""
		if tx.Model(&model.Refund{}).Where("id=? AND mode='stars-pending'", key).Updates(map[string]any{"mode": mode, "reference": reference + " · " + user}).RowsAffected != 1 {
			return errCheckout
		}
		return tx.Save(&i).Error
	})
}
