package service

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"math/big"
	"net/url"
	"time"

	"github.com/Sownix21/xS-UI/database/model"
	"gorm.io/gorm"
)

// Reserve a unique payable amount while holding the SQLite write lock.
// Different base prices can still collide after rounding or adding a suffix.
func uniqueAmount(tx *gorm.DB, i *model.Invoice, card bool) error {
	base := i.Amount
	for attempts := 0; attempts < 20; attempts++ {
		var n int64
		query := tx.Model(&model.Invoice{}).Where("method=? AND expires>=?", i.Method, i.CreatedAt)
		if card {
			if e := query.Where("amount=?", i.Amount).Count(&n).Error; e != nil {
				return e
			}
		} else if e := query.Where("address=? AND units=?", i.Address, i.Units).Count(&n).Error; e != nil {
			return e
		}
		if n == 0 {
			return nil
		}
		delta, err := rand.Int(rand.Reader, big.NewInt(20))
		if err != nil {
			return err
		}
		if card {
			// Never silently increase a quoted price. Discounts are capped at 20 toman.
			i.Amount = base - 1 - delta.Int64()
			if i.Amount <= 0 {
				return errCheckout
			}
		} else {
			i.Units += 1 + delta.Int64()
		}
	}
	return errCheckout
}

// Address history supplies candidate hashes only. Recheck the selected
// transaction independently, exactly as if the customer had submitted it.
func discoverTransfer(i model.Invoice, g Gateway) string {
	var rows []any
	if i.Method == "ton" {
		h := map[string]string{}
		if g.Key != "" {
			h["X-API-Key"] = g.Key
		}
		r := provider("https://toncenter.com/api/v3/transactions?limit=50&account="+url.QueryEscape(i.Address)+"&start_utime="+decimal(i.CreatedAt), nil, h)
		rows, _ = r["transactions"].([]any)
	} else {
		r := provider("https://api.trongrid.io/v1/accounts/"+url.PathEscape(i.Address)+"/transactions?only_confirmed=true&only_to=true&limit=50&min_timestamp="+decimal(i.CreatedAt*1000), nil, nil)
		rows, _ = r["data"].([]any)
	}
	var candidate string
	for _, item := range rows {
		raw, _ := item.(map[string]any)
		row := fields(raw)
		var hash string
		if i.Method == "ton" {
			if !row.obj("in_msg").amount("value", i.Units) {
				continue
			}
			b, e := base64.StdEncoding.DecodeString(row.str("hash"))
			if e != nil || len(b) != 32 {
				continue
			}
			hash = hex.EncodeToString(b)
		} else {
			contract := row.obj("raw_data").first("contract")
			if contract.str("type") != "TransferContract" || !contract.obj("parameter").obj("value").amount("amount", i.Units) {
				continue
			}
			hash = row.str("txID")
		}
		if candidate != "" {
			return ""
		}
		candidate = hash
	}
	return candidate
}

// Do not retain receipt images indefinitely. Audit details and bank references
// stay on the invoice, without forwarding original images to other services.
func cleanPayments(db *gorm.DB, now int64) {
	db.Model(&model.Invoice{}).Where("state='creating' AND created_at<?", now-300).Update("state", "failed")
	db.Model(&model.Invoice{}).Where("state='open' AND method IN ('manual','card') AND expires<=?", now).Update("state", "expired")
	db.Model(&model.Invoice{}).Where("has_receipt=? AND closed>0 AND closed<?", true, now-int64((30*24*time.Hour).Seconds())).Updates(map[string]any{"has_receipt": false, "receipt": nil})
}
