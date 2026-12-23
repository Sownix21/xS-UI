package service

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/internal/botstate"
	"gorm.io/gorm"
)

type ManualSettings struct {
	Enabled, Preferred                  bool
	Card, Holder, IBAN, Currency, Proof string
	InstructionLanguage                 string
	Instructions                        map[string]string
	Monthly, Hours                      int64
	Months, Days                        []int64
	Channels, Kinds                     []string
}

func legacySettings() map[string]any {
	var v map[string]any
	raw, _ := os.ReadFile(filepath.Join(assignmentDir(), "runtime_settings.json"))
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.UseNumber() // Keep large monthly prices in decimal notation during migration.
	_ = decoder.Decode(&v)
	if v == nil {
		v = map[string]any{}
	}
	return v
}
func legacyManual() *ManualSettings {
	v := legacySettings()
	m := &ManualSettings{Currency: "TOMAN", Proof: "image", Hours: 48, Monthly: 100000, Channels: []string{"telegram"}, Kinds: []string{"renew"}, Instructions: map[string]string{}, Days: []int64{}}
	for _, key := range []string{"PAYMENT_CARD_NUMBER", "PAYMENT_CARD_HOLDER", "RENEWAL_MONTHLY_PRICE", "RENEWAL_MONTH_OPTIONS"} {

		if _, ok := v[key]; !ok && os.Getenv(key) != "" {
			v[key] = os.Getenv(key)
		}
	}
	m.Card, _ = v["PAYMENT_CARD_NUMBER"].(string)
	m.Holder, _ = v["PAYMENT_CARD_HOLDER"].(string)
	m.Enabled = strings.Trim(m.Card, "0- ") != ""
	if !m.Enabled {
		m.Card = ""
	}
	if c, ok := v["PAYMENT_CURRENCY"].(string); ok {
		m.Currency = strings.ToUpper(c)
	}
	if n, e := strconv.ParseInt(fmt.Sprint(v["RENEWAL_MONTHLY_PRICE"]), 10, 64); e == nil {
		m.Monthly = n
	}
	for _, s := range strings.Split(fmt.Sprint(v["RENEWAL_MONTH_OPTIONS"]), ",") {
		if n, e := strconv.ParseInt(strings.TrimSpace(s), 10, 64); e == nil && n > 0 {
			m.Months = append(m.Months, n)
		}
	}
	if len(m.Months) == 0 {
		m.Months = []int64{1, 2, 3}
	}
	return m
}
func allows(a []string, s string) bool { return len(a) == 0 || slices.Contains(a, s) }

var manualRef = regexp.MustCompile(`^[a-zA-Z0-9_-]{4,64}$`)

func (p PaymentConfig) validateManual() error {
	bad := errors.New("check manual destination, currency, proof, channels and prices")
	for _, o := range p.Offers {
		if o.ManualPrice < 0 || o.ManualPrice > 1e11 || o.TopUp && o.ManualPrice != 0 && o.ManualPrice != o.Amount {
			return bad
		}
		for _, s := range o.Allowed {
			if !slices.Contains(webMethods, s) && !slices.Contains([]string{"wallet", "manual", "card", "stars"}, s) {
				return bad
			}
		}
		for _, s := range o.Channels {
			if !slices.Contains([]string{"dashboard", "store", "telegram", "mini"}, s) {
				return bad
			}
		}
	}
	m := p.Manual
	if m == nil {
		return nil
	}
	if len(m.Card) > 80 || len(m.Holder) > 160 || len(m.IBAN) > 80 || len(m.Instructions) > 12 || m.Monthly < 0 || m.Monthly > 1e11 || len(m.Months)+len(m.Days) > 24 {
		return bad
	}
	for _, s := range m.Instructions {
		if len([]rune(s)) > 1500 {
			return bad
		}
	}
	if m.InstructionLanguage != "" && !slices.Contains(instructionLanguages, m.InstructionLanguage) {
		return bad
	}
	if !m.Enabled {
		return nil
	}
	if len(m.Channels) == 0 || len(m.Kinds) == 0 || m.Hours < 1 || m.Hours > 720 || strings.TrimSpace(m.Card+m.IBAN+m.instructionsFor("")) == "" || !slices.Contains([]string{"TOMAN", "IRR", "USD", "EUR", "RUB", "CNY"}, m.Currency) || !slices.Contains([]string{"both", "image", "reference"}, m.Proof) {
		return bad
	}
	for _, n := range m.Months {
		if n < 1 || n > 120 {
			return bad
		}
	}
	for _, n := range m.Days {
		if n < 1 || n > 3650 {
			return bad
		}
	}
	return nil
}
func (m *ManualSettings) price(o Offer) int64 {
	if o.ManualPrice > 0 {
		return o.ManualPrice
	}
	if m.Currency == "TOMAN" {
		return o.Amount
	}
	return 0
}
func (m *ManualSettings) available(o Offer, ch string) bool {
	if m == nil || !m.Enabled || !slices.Contains(m.Channels, ch) || !allows(o.Allowed, "manual") || !allows(o.Channels, ch) || m.price(o) <= 0 {
		return false
	}
	kind := "addon"
	switch {
	case o.Renew:
		kind = "renew"
	case o.TopUp:
		kind = "wallet"
		if m.Currency != "TOMAN" {
			return false
		}
	case o.InboundIDs != "":
		kind = "new"
	}
	return slices.Contains(m.Kinds, kind)
}

var instructionLanguages = []string{"en", "fa", "ru", "vi", "zh", "zh-Hant"}

func (m *ManualSettings) instructionsFor(lang string) string {
	// Previously only the translation map was persisted, without an editor language.
	fallback := m.InstructionLanguage
	if fallback == "" {
		for _, key := range instructionLanguages {
			if strings.TrimSpace(m.Instructions[key]) != "" {
				fallback = key
				break
			}
		}
	}
	for _, key := range []string{lang, fallback, "en"} {
		if text := strings.TrimSpace(m.Instructions[key]); key != "" && text != "" {
			return text
		}
	}
	return ""
}

func (m *ManualSettings) apply(i *model.Invoice, o Offer, lang string) {
	i.Amount = m.price(o)
	i.Proof, i.Currency, i.Card, i.Holder, i.IBAN = m.Proof, m.Currency, m.Card, m.Holder, m.IBAN
	i.Instructions = m.instructionsFor(lang)
	i.Expires = i.CreatedAt + m.Hours*3600
	if i.Amount != o.Amount || m.Currency != "TOMAN" {
		i.Reward = 0
	}
}
func manualProof(tx *gorm.DB, i *model.Invoice, ref, encoded string, now int64) error {
	ref = strings.TrimSpace(ref)
	if i.State != "open" || i.Expires <= now || i.Method != "manual" || (ref != "" || i.Proof != "image") && !manualRef.MatchString(ref) || encoded == "" && i.Proof != "reference" {
		return errCheckout
	}
	receipt, e := decodeReceipt(encoded)
	if e != nil {
		return e
	}
	fp, e := receiptFingerprint(tx, receipt)
	if e != nil {
		return e
	}
	if ref != "" {
		var n int64
		if tx.Model(&model.Invoice{}).Where("bank_ref=? OR (claim=? AND state='review')", ref, ref).Count(&n).Error != nil || n != 0 {
			return errCheckout
		}
	}
	res := tx.Model(&model.Invoice{}).Where("id=? AND state='open'", i.ID).Updates(map[string]any{"claim": ref, "submitted": now, "receipt_digest": fp.ReceiptDigest, "visual": fp.Visual, "similar": fp.Similar, "state": "review", "receipt": receipt, "has_receipt": len(receipt) > 0})
	if res.Error != nil || res.RowsAffected != 1 {
		return errCheckout
	}
	return nil
}

type manualMenu struct {
	Revision  string
	Offers    []model.Invoice
	Pending   *model.Invoice
	Preferred bool
}

func manualTelegram(r BotPayment) (any, error) {
	if r.UID <= 0 || r.Mini {
		return nil, errCheckout
	}
	db := database.GetDB()
	if r.Action == "release" || r.Action == "review" || r.Action == "receipt" {
		_, admin := BotCredentials()
		if admin != strconv.FormatInt(r.UID, 10) {
			return nil, errCheckout
		}
		if r.Action == "release" {
			return true, ReleaseInvoice(r.ID, "telegram:"+admin)
		}
		if r.Action == "receipt" {
			return PaymentReceipt(r.ID)
		}
		return true, ReviewInvoice(r.ID, r.Claim, "telegram:"+admin, r.Approve)
	}
	ids, e := botstate.Assigned(assignmentDir(), r.UID)
	if e != nil {
		return nil, e
	}
	if r.Action == "history" {
		var rows []model.Invoice
		q := db.Model(&model.Invoice{}).Select("id,title,amount,currency,method,state,created_at")
		if len(ids) > 0 {
			q = q.Where("telegram_id=? OR EXISTS (SELECT 1 FROM clients c WHERE c.id=invoices.client_id AND c.created_at=invoices.client_created AND c.id IN ?)", r.UID, ids)
		} else {
			q = q.Where("telegram_id=?", r.UID)
		}
		e = q.Order("created_at DESC").Limit(15).Find(&rows).Error
		return rows, e
	}
	var result manualMenu
	var gatewayConfig PaymentConfig
	now := time.Now().Unix()
	e = db.Transaction(func(tx *gorm.DB) error {
		var inv model.Invoice
		q := tx.Omit("receipt").Where("telegram_id=? AND method='manual' AND state='open' AND expires>?", r.UID, now).Take(&inv)
		if q.Error == nil {
			if inv.ClientID > 0 {
				var count int64
				if !slices.Contains(ids, inv.ClientID) || tx.Model(&model.Client{}).Where("id=? AND created_at=?", inv.ClientID, inv.ClientCreated).Count(&count).Error != nil || count != 1 {
					return errCheckout
				}
			}
			result.Pending = &inv
		} else if !errors.Is(q.Error, gorm.ErrRecordNotFound) {
			return q.Error
		}
		if r.Action == "manualPending" {
			return nil
		}
		if r.Action == "manualSubmit" || r.Action == "manualCancel" {
			if result.Pending == nil || inv.ID != r.ID {
				return errCheckout
			}
			if r.Action == "manualCancel" {
				return tx.Model(&inv).Where("state='open'").Updates(map[string]any{"state": "cancelled", "closed": now}).Error
			}
			return manualProof(tx, &inv, r.Claim, r.Receipt, now)
		}
		if r.Action != "manualMenu" && r.Action != "manualCreate" && r.Action != "gatewayCreate" {
			return errCheckout
		}
		p, v, e := paymentConfig(tx)
		if e != nil {
			return e
		}
		m := p.Manual
		if m == nil {
			m = legacyManual()
		}
		result.Preferred = m.Preferred
		var c model.Client
		if r.ClientID != 0 {
			if !slices.Contains(ids, r.ClientID) || tx.First(&c, r.ClientID).Error != nil {
				return errCheckout
			}
			if !c.Enable && !c.Depleted {
				if r.Action != "manualMenu" {
					return errCheckout
				}
				return nil
			}
		} else if p.Base == "" || p.PublicSales == nil || !p.PublicSales.Enabled || !p.PublicSales.Telegram || salesPaused() {
			if r.Action != "manualMenu" {
				return errCheckout
			}
			return nil
		}
		// Only the linked buyer can resume a hosted checkout. Never give a
		// gateway invoice to the manual proof or cancellation handlers.
		if r.Action == "manualMenu" && result.Pending == nil {
			var pending model.Invoice
			q := tx.Omit("receipt").Where("origin='telegram' AND telegram_id=? AND client_id=? AND client_created=? AND state='open' AND expires>? AND payment_url<>''", r.UID, c.Id, c.CreatedAt, now).Take(&pending)
			if q.Error == nil {
				result.Pending = &pending
				return nil
			}
			if !errors.Is(q.Error, gorm.ErrRecordNotFound) {
				return q.Error
			}
		}
		// An entitlement change can reorder the eligible offers. Bind the button
		// index to the client state that determined those choices.
		raw, _ := json.Marshal([]any{v, m, c.Id, c.CreatedAt, c.Name, c.Enable, c.Depleted, c.Volume, c.Expiry, c.DelayStart})
		add := func(o Offer, keep bool) {
			if !m.available(o, "telegram") {
				return
			}
			i := model.Invoice{HoldDelivery: o.HoldDelivery, Origin: "telegram", Name: c.Name, ClientID: c.Id, ClientCreated: c.CreatedAt, State: "open", Method: "manual", CreatedAt: now, TelegramID: r.UID, Title: o.Title, Days: o.Days, GiB: o.GiB, Plan: encodePolicy(o.Policy), Renew: o.Renew, TopUp: o.TopUp, InboundIDs: o.InboundIDs, KeepQuota: keep}
			if !keep && !o.TopUp && c.Id != 0 && o.Amount >= p.Minimum {
				i.Reward = o.Amount * p.Cashback / 100
			}
			m.apply(&i, o, r.Language)
			result.Offers = append(result.Offers, i)
		}
		if c.Id > 0 && !c.DelayStart && m.Monthly > 0 {
			var days []int64
			for _, n := range m.Months {
				days = append(days, n*30)
			}
			for _, d := range append(days, m.Days...) {
				add(Offer{Title: fmt.Sprintf("%s · %dd", c.Name, d), ManualPrice: (m.Monthly*d + 29) / 30, Days: d, Renew: true}, true)
			}
		}
		for _, o := range p.Offers {
			if (c.Id == 0) != (o.InboundIDs != "") || !c.Enable && c.Id != 0 && !o.Renew || o.Renew && c.DelayStart || o.TopUp && !p.WalletEnabled {
				continue
			}
			if !o.Renew && !o.TopUp && c.Id != 0 && (o.GiB > 0 && c.Volume <= 0 || o.Days > 0 && (c.Expiry <= 0 || c.DelayStart)) {
				continue
			}
			if !allows(o.Channels, "telegram") {
				continue
			}
			if m.Preferred {
				add(o, false)
			}
			for _, method := range p.gatewayMethods(o, true) {
				item := model.Invoice{HoldDelivery: o.HoldDelivery, Origin: "telegram", Name: c.Name, ClientID: c.Id, ClientCreated: c.CreatedAt, Method: method, CreatedAt: now, Expires: now + p.Minutes*60, TelegramID: r.UID, Title: o.Title, Days: o.Days, GiB: o.GiB, Plan: encodePolicy(o.Policy), Renew: o.Renew, TopUp: o.TopUp, InboundIDs: o.InboundIDs, Amount: o.Amount}
				if c.Id != 0 && !o.TopUp && o.Amount >= p.Minimum {
					item.Reward = o.Amount * p.Cashback / 100
				}
				result.Offers = append(result.Offers, item)
			}
			if !m.Preferred {
				add(o, false)
			}
		}
		// Health changes can remove choices without a settings revision.
		for _, offer := range result.Offers {
			raw = append(raw, 0)
			raw = append(raw, offer.Method...)
		}
		result.Revision = fmt.Sprintf("%x", sha256.Sum256(raw))[:16]
		if r.Action == "manualMenu" {
			return nil
		}
		if result.Pending != nil || r.Revision != result.Revision || r.Index < 0 || r.Index >= len(result.Offers) {
			return errCheckout
		}
		i := result.Offers[r.Index]
		if i.Method == "manual" {
			if r.Action != "manualCreate" || r.Method != "" && r.Method != "manual" {
				return errCheckout
			}
		} else if r.Action != "gatewayCreate" || i.Method != r.Method {
			return errCheckout
		}
		i.ID = model.NewAccessToken()
		if i.InboundIDs != "" {
			if _, e := saleInbounds(tx, i.InboundIDs); e != nil {
				return e
			}
		}
		var count int64
		if tx.Model(&model.Invoice{}).Where("method<>'stars' AND ((telegram_id=? AND (method='manual' OR client_id=0)) OR (client_id<>0 AND client_id=? AND client_created=?)) AND (state IN ('paid','review') OR (state IN ('creating','open') AND expires>?))", r.UID, c.Id, c.CreatedAt, now).Count(&count).Error != nil || count != 0 {
			return errCheckout
		}
		if i.Method != "manual" {
			if err := prepareExternal(&i, p); err != nil {
				return err
			}
			gatewayConfig = p
		}
		result.Pending = &i
		result.Offers = nil
		return tx.Create(&i).Error
	})
	// Release the SQLite transaction before contacting the provider.
	if e == nil && r.Action == "gatewayCreate" {
		if result.Pending == nil || result.Pending.State != "creating" {
			return nil, errCheckout
		}
		if err := openGateway(*result.Pending, gatewayConfig); err != nil {
			return nil, err
		}
		var opened model.Invoice
		if err := db.Omit("receipt").Where("id=? AND state='open' AND payment_url<>''", result.Pending.ID).Take(&opened).Error; err != nil {
			return nil, err
		}
		result.Pending = &opened
	}
	if e == nil && r.Action == "manualSubmit" {
		wakeCommerce()
	}
	return result, e
}
