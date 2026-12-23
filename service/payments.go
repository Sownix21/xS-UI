package service

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"gorm.io/gorm"
)

type PayCard struct{ Number, Holder string }
type Policy struct {
	IPLimit, ConnectionLimit, DeviceLimit, UploadMbps, DownloadMbps uint32
	DeviceStrict, FirstUse                                          bool
	ResetDays                                                       int
}
type Offer struct {
	HoldDelivery      bool     `json:",omitempty"`
	Channels, Allowed []string `json:",omitempty"`
	ManualPrice       int64    `json:",omitempty"`
	Policy            *Policy
	Title             string
	Amount, Days, GiB int64
	TopUp, Renew      bool
	InboundIDs        string
}
type PaymentConfig struct {
	Manual                               *ManualSettings `json:",omitempty"`
	PublicSales                          *PublicSales    `json:",omitempty"`
	Storefront, AutoRenew                bool
	CardEnabled, WalletEnabled           bool
	Cashback, Minimum, Minutes           int64
	Base                                 string
	Gateways                             map[string]Gateway
	SMSKey, AIKey                        string
	AIEnabled, SMSEnabled, MatchDiscount bool
	Cards                                []PayCard
	Offers                               []Offer
}

var paymentDigits = regexp.MustCompile("^[0-9]{16}$")
var bankReference = regexp.MustCompile("^[0-9]{4,40}$")
var errCheckout = errors.New("payment unavailable or changed, reload and retry")

func (p PaymentConfig) validate() error {
	if e := p.validateManual(); e != nil {
		return e
	}
	if e := p.validateMethods(); e != nil {
		return e
	}
	if len(p.Cards) > 32 || len(p.Offers) > 100 || p.Minutes < 5 || p.Minutes > 1440 || p.Minimum < 0 || p.Minimum > 1e11 || p.Cashback < 0 || p.Cashback > 100 || (p.Cashback > 0 && !p.WalletEnabled) {
		return errors.New("check invoice duration, cashback and wallet settings")
	}
	if p.CardEnabled && len(p.Cards) == 0 {
		return errors.New("add a destination card")
	}
	for _, c := range p.Cards {
		if !paymentDigits.MatchString(c.Number) || strings.TrimSpace(c.Holder) == "" || len(c.Holder) > 160 {
			return errors.New("enter 16 card digits and a holder")
		}
	}
	for _, o := range p.Offers {
		if o.HoldDelivery && o.InboundIDs == "" {
			return errors.New("manual delivery requires a new subscription")
		}
		if o.Policy != nil && (o.Policy.ResetDays < 0 || o.Policy.ResetDays > 3650 || o.Policy.FirstUse && (o.Renew || o.Policy.ResetDays > 0)) {
			return errors.New("first-use duration needs a new, non-periodic plan")
		}
		if (o.Renew || o.InboundIDs != "") && (o.TopUp || o.Days <= 0 || o.Renew && o.InboundIDs != "") {
			return errors.New("renewals and new plans require a positive duration in days")
		}
		if o.InboundIDs != "" {
			if _, err := offerIDs(o.InboundIDs); err != nil {
				return err
			}
		}
		if strings.TrimSpace(o.Title) == "" || len(o.Title) > 120 || o.Amount < 1 || o.Amount > 1e11 || o.Days < 0 || o.Days > 3650 || o.GiB < 0 || o.GiB > 100000 || o.TopUp != (o.Days == 0 && o.GiB == 0) {
			return errors.New("offers need a title, price and days or GiB, except wallet deposits")
		}
	}
	return nil
}

func paymentConfig(db *gorm.DB) (PaymentConfig, string, error) {
	p := PaymentConfig{Gateways: map[string]Gateway{}, Minutes: 30, Cards: []PayCard{}, Offers: []Offer{}}
	var row model.PaymentSettings
	err := db.First(&row, 1).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return p, "initial", nil
	}
	if err != nil {
		return p, "", err
	}
	if err = json.Unmarshal(row.Payload, &p); err != nil {
		return p, "", err
	}
	return p, fmt.Sprintf("%x", sha256.Sum256(row.Payload)), p.validate()
}

func SavePaymentConfig(p PaymentConfig, revision string, actors ...string) error {
	defer wakeCommerce()
	return database.GetDB().Transaction(func(tx *gorm.DB) error {
		old, v, e := paymentConfig(tx)
		if e != nil {
			return e
		}
		if v != revision {
			return errCheckout
		}
		p.restoreSecrets(old)
		// An older cached client must not silently erase the channel policy.
		if old.Manual != nil && p.Manual == nil || old.PublicSales != nil && p.PublicSales == nil {
			return errCheckout
		}
		if err := p.validateSales(tx); err != nil {
			return err
		}
		if err := p.validate(); err != nil {
			return err
		}
		for _, o := range p.Offers {
			if o.InboundIDs != "" {
				if _, e := saleInbounds(tx, o.InboundIDs); e != nil {
					return e
				}
			}
		}
		raw, e := json.Marshal(p)
		if e != nil {
			return e
		}
		// Stop advertising disabled methods even on already-open invoice URLs.
		// Keep review claims and external settlement records for late confirmations.
		var disabled []string
		if p.Manual != nil && !p.Manual.Enabled {
			disabled = append(disabled, "manual")
		}
		if old.CardEnabled && !p.CardEnabled {
			disabled = append(disabled, "card")
		}
		for _, name := range webMethods {
			if old.Gateways[name].Enabled && !p.Gateways[name].Enabled {
				disabled = append(disabled, name)
			}
		}
		if len(disabled) > 0 {
			now := time.Now().Unix()
			if e := tx.Model(&model.Invoice{}).Where("method IN ? AND state IN ('creating','open') AND expires>?", disabled, now).Update("expires", now).Error; e != nil {
				return e
			}
		}
		if len(actors) > 0 {
			if e := logPrices(tx, actors[0], old, p); e != nil {
				return e
			}
		}
		return tx.Save(&model.PaymentSettings{ID: 1, Payload: raw}).Error
	})
}

type PaymentAdmin struct {
	BotOrders   map[string]BotOrder
	LedgerError bool
	Config      PaymentConfig
	Revision    string
	Invoices    []model.Invoice
	Deposits    []model.Deposit
	Refunds     []model.Refund
	Health      map[string]health
	Paused      bool
}

func PaymentOverview() (a PaymentAdmin, err error) {
	db := database.GetDB()
	a.Config, a.Revision, err = paymentConfig(db)
	if err == nil {
		ledger, e := readLedger(assignmentDir())
		a.LedgerError = e != nil
		if e == nil {
			a.BotOrders = ledger.Orders
			if a.Config.PublicSales == nil {
				a.Config.PublicSales = a.Config.fromLegacy(ledger.BotCatalog)
			}
		}
		if a.Config.Manual == nil {
			a.Config.Manual = legacyManual()
		}
		a.Config.mask()
		a.Health = healthView()
		a.Paused = salesPaused()
		db.Order("id DESC").Limit(100).Find(&a.Deposits)
		db.Order("created DESC").Limit(100).Find(&a.Refunds)
		err = db.Omit("receipt").Order("CASE WHEN state = 'paid' OR sync=true THEN 0 WHEN state = 'review' THEN 1 ELSE 2 END, created_at DESC").Limit(200).Find(&a.Invoices).Error
	}
	return
}

func buyer(db *gorm.DB, c *model.Client) *gorm.DB {
	q := db.Model(&model.Invoice{}).Where("client_id=? AND client_created=?", c.Id, c.CreatedAt)
	if c.Id == 0 {
		return q.Where("guest=?", digest(c.PortalKey))
	}
	return q
}
func balance(db *gorm.DB, c *model.Client) (int64, error) {
	var amount int64
	err := buyer(db, c).Where("state='delivered'").Select("COALESCE(SUM(wallet_delta),0)").Scan(&amount).Error
	return amount, err
}

type Choice struct {
	ManualCurrency string
	Offer
	Index   int
	Methods []string
	Reward  int64
}

func choices(p PaymentConfig, c *model.Client, credit int64) []Choice {
	return eligibleOffers(p, c, credit, false)
}

// gatewayMethods applies the same provider limits and health checks to
// dashboard and Telegram orders. Direct wallet transfers have no hosted URL.
func (p PaymentConfig) gatewayMethods(o Offer, hostedOnly bool) []string {
	var methods []string
	for _, name := range webMethods {
		if hostedOnly && (name == "ton" || name == "trx") {
			continue
		}
		if allows(o.Allowed, name) && p.Gateways[name].Enabled && available(name) && (name != "kartik" || o.Amount >= 1000 && o.Amount <= 100000000) {
			methods = append(methods, name)
		}
	}
	return methods
}

func eligibleOffers(p PaymentConfig, c *model.Client, credit int64, stars bool) []Choice {
	// A top-up must never bypass an administrative suspension.
	if !c.Enable && !c.Depleted {
		return nil
	}
	var out []Choice
	for i, o := range p.Offers {
		if c.Id == 0 && !stars && (o.InboundIDs == "" || !p.webEnabled()) {
			continue
		}
		if o.InboundIDs != "" && (salesPaused() || !p.publicEnabled()) {
			continue
		}
		if o.Renew && c.DelayStart || !c.Enable && !o.Renew {
			continue
		}
		if o.InboundIDs == "" && !o.Renew && (o.TopUp && !p.WalletEnabled || o.GiB > 0 && c.Volume <= 0 || o.Days > 0 && (c.Expiry <= 0 || c.DelayStart)) {
			continue
		}
		channel := "dashboard"
		if c.Id == 0 {
			channel = "store"
		}
		if !stars && !allows(o.Channels, channel) {
			continue
		}
		choice := Choice{Offer: o, Index: i}
		if !stars && p.CardEnabled && len(p.Cards) > 0 {
			choice.Methods = append(choice.Methods, "card")
		}
		choice.Methods = append(choice.Methods, p.gatewayMethods(o, false)...)
		if c.Id != 0 && !o.TopUp && o.Amount >= p.Minimum {
			choice.Reward = o.Amount * p.Cashback / 100
		}
		if !o.HoldDelivery && c.Id != 0 && p.WalletEnabled && !o.TopUp && credit >= o.Amount {
			choice.Methods = append(choice.Methods, "wallet")
		}
		if !stars && p.Manual.available(o, channel) {
			choice.ManualPrice, choice.ManualCurrency = p.Manual.price(o), p.Manual.Currency
			choice.Methods = append(choice.Methods, "manual")
			if p.Manual.Preferred {
				choice.Methods = append([]string{"manual"}, choice.Methods[:len(choice.Methods)-1]...)
			}
		}
		choice.Methods = slices.DeleteFunc(choice.Methods, func(m string) bool { return !allows(o.Allowed, m) })
		if c.Id == 0 && !stars {
			choice.Methods = slices.DeleteFunc(choice.Methods, func(m string) bool { return !p.webAllows(m) })
		}
		if stars || len(choice.Methods) > 0 {
			out = append(out, choice)
		}
	}
	return out
}

// These shortcuts advertise additional gateways only. Manual card renewals,
// wallet credit and Telegram Stars have their own entry points.
func extraGateways(offers []Choice, renewal bool) []string {
	var methods []string
	for _, gateway := range append([]string{"manual"}, webMethods...) {
		for _, offer := range offers {
			if offer.Renew == renewal && slices.Contains(offer.Methods, gateway) {
				methods = append(methods, gateway)
				break
			}
		}
	}
	return methods
}

func (p PaymentConfig) storefrontURL() string {
	if !p.webEnabled() || p.Base == "" || (!p.hasExternal() && p.Manual == nil) {
		return ""
	}
	// The public store issues new subscriptions and never receives a portal key.
	if len(extraGateways(choices(p, &model.Client{Enable: true}, 0), false)) == 0 {
		return ""
	}
	return strings.TrimRight(p.Base, "/") + "/store/"
}

// SetSubscriptionPayments adds display metadata to an authenticated subscription
// lookup. Payment configuration errors must not block subscription access.
func SetSubscriptionPayments(clients []model.Client) {
	p, _, err := paymentConfig(database.GetDB())
	if err != nil || (!p.hasExternal() && p.Manual == nil) {
		return
	}
	store := p.storefrontURL()
	for i := range clients {
		c := &clients[i]
		c.StorefrontURL = store
		c.RenewalMethods = extraGateways(choices(p, c, 0), true)
	}
}

type Shop struct {
	StorefrontURL string `json:",omitempty"`
	AutoRenew     bool
	Renewal       string
	WalletQuote   string
	Revision      string
	Balance       int64
	Wallet        bool
	Offers        []Choice
	History       []model.Invoice
	Issued        map[string]string
	AI            bool
	Exact         bool
}

// A wallet quote becomes stale on every posted entry, even if a later
// deposit happens to restore the previous balance.
func walletQuote(db *gorm.DB, c *model.Client, revision string, credit int64) (string, error) {
	var n int64
	if err := buyer(db, c).Where("state='delivered'").Count(&n).Error; err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%d/%d/%d/%d/%s", c.Id, c.CreatedAt, n, credit, revision)))), nil
}

// ClearDashboardHistory hides completed rows only for this client incarnation.
// Pending payments, undelivered orders and wallet accounting remain intact.
func ClearDashboardHistory(c *model.Client, actor string) (int64, error) {
	if c.Id == 0 || actor == "" {
		return 0, errCheckout
	}
	var count int64
	err := database.GetDB().Transaction(func(tx *gorm.DB) error {
		q := buyer(tx, c).Where("dashboard_hidden_state<>state AND refund_pending='' AND sync=false").
			Where("state IN ('delivered','refunded','cancelled','rejected','expired','failed') OR (state='open' AND expires<=?)", time.Now().Unix()).
			UpdateColumn("dashboard_hidden_state", gorm.Expr("state"))
		if q.Error != nil {
			return q.Error
		}
		count = q.RowsAffected
		if count > 0 {
			RecordEvent(tx, "payment.history.cleared", fmt.Sprintf("%s · %s · %d", actor, c.Name, count))
		}
		return nil
	})
	return count, err
}

func SubscriberShop(db *gorm.DB, c *model.Client) (*Shop, error) {
	p, v, e := paymentConfig(db)
	if e != nil || c.Id != 0 && !p.CardEnabled && !p.WalletEnabled && !p.hasExternal() && p.Manual == nil {
		return nil, e
	}
	credit, e := balance(db, c)
	if e != nil {
		return nil, e
	}
	s := &Shop{Issued: map[string]string{}, AI: p.AIEnabled, Exact: p.SMSEnabled && p.MatchDiscount, Revision: v, Wallet: p.WalletEnabled, Offers: choices(p, c, credit)}
	if c.Id != 0 {
		s.StorefrontURL = p.storefrontURL()
	}
	s.AutoRenew = c.Id != 0 && p.WalletEnabled && p.AutoRenew
	var subscription model.Renewal
	if db.Where("client_id=? AND born=?", c.Id, c.CreatedAt).Take(&subscription).Error == nil {
		s.Renewal = subscription.Status
	}
	if c.Id == 0 {
		s.Wallet = false
	}
	if c.Id != 0 && p.WalletEnabled {
		s.Balance = credit
		s.WalletQuote, e = walletQuote(db, c, v, credit)
		if e != nil {
			return nil, e
		}
	}
	now := time.Now().Unix()
	e = buyer(db, c).Where("dashboard_hidden_state<>state OR refund_pending<>''").Select("id,title,amount,method,currency,proof,instructions,iban,state,expires,created_at,wallet_delta,card,holder,reward,issued_id,issued_at,payment_url,address,units,tx_hash,renew,inbound_ids").Order("CASE WHEN state IN ('open','review','creating','paid') THEN 0 ELSE 1 END, created_at DESC, rowid DESC").Limit(30).Find(&s.History).Error
	if e != nil {
		return nil, e
	}
	for i := range s.History {
		inv := &s.History[i]
		if inv.IssuedID != 0 {
			var nc model.Client
			if db.Select("portal_key").Where("id=? AND created_at=?", inv.IssuedID, inv.IssuedAt).Take(&nc).Error == nil {
				s.Issued[inv.ID] = nc.PortalKey
			}
		}
		if (inv.State == "open" || inv.State == "creating") && (inv.Expires <= now || inv.Method == "card" && !p.CardEnabled) {
			inv.State = "expired"
		}
		if inv.State != "open" {
			inv.PaymentURL = ""
			inv.Address = ""
			inv.Card = ""
			inv.Holder = ""
		}
	}
	if len(s.History) == 0 && len(s.Offers) == 0 && credit == 0 && s.StorefrontURL == "" {
		return nil, nil
	}
	return s, nil
}

type CheckoutRequest struct {
	Language                    string
	Analyze                     bool
	Device                      uint
	Revision, Method, ID, Claim string
	Index                       int
	Receipt                     string
}

func Checkout(key string, r CheckoutRequest) error      { return checkout(key, r, false) }
func StoreCheckout(key string, r CheckoutRequest) error { return checkout(key, r, true) }
func checkout(key string, r CheckoutRequest, guest bool) error {
	defer wakeCommerce()
	var created model.Invoice
	var config PaymentConfig
	err := database.GetDB().Transaction(func(tx *gorm.DB) error {
		var c model.Client
		if guest {
			if len(key) != 32 || r.Method == "renewal" || r.Method == "wallet" {
				return errCheckout
			}
			c = model.Client{Enable: true, Name: "Store", PortalKey: key}
		} else if key == "" || tx.Where("portal_key=? OR legacy_portal_key=?", key, key).Take(&c).Error != nil {
			return errCheckout
		}
		p, v, e := paymentConfig(tx)
		if e != nil {
			return e
		}
		now := time.Now().Unix()
		if r.ID != "" {
			if r.Method == "tx" {
				return submitHash(tx, &c, r, now)
			}
			if r.Method == "manual" {
				var i model.Invoice
				if buyer(tx, &c).Where("id=? AND method='manual'", r.ID).Take(&i).Error != nil {
					return errCheckout
				}
				return manualProof(tx, &i, r.Claim, r.Receipt, now)
			}
			if !p.CardEnabled || !bankReference.MatchString(r.Claim) {
				return errCheckout
			}
			receipt, e := decodeReceipt(r.Receipt)
			if e != nil {
				return e
			}
			fp, err := receiptFingerprint(tx, receipt)
			if err != nil {
				return err
			}
			res := buyer(tx, &c).Where("id=? AND method='card' AND state='open' AND expires>?", r.ID, now).Updates(map[string]any{"claim": r.Claim, "submitted": now, "notice_after": 0, "receipt_digest": fp.ReceiptDigest, "visual": fp.Visual, "similar": fp.Similar, "state": "review", "receipt": receipt, "has_receipt": len(receipt) > 0})
			if res.Error != nil || res.RowsAffected != 1 {
				return errCheckout
			}
			return nil
		}
		if r.Method == "forget" && !guest && SelfManage() && r.Device != 0 {
			return tx.Where("client_id=? AND born=? AND id=?", c.Id, c.CreatedAt, r.Device).Delete(&model.Device{}).Error
		}
		if r.Method == "renewal" && v == r.Revision {
			return setRenewal(tx, &c, p, r.Index)
		}
		if v != r.Revision {
			return errCheckout
		}
		b, e := balance(tx, &c)
		if e != nil {
			return e
		}
		for _, o := range choices(p, &c, b) {
			if o.Index != r.Index {
				continue
			}
			for _, m := range o.Methods {
				if r.Method != m {
					continue
				}
				inv := model.Invoice{HoldDelivery: o.HoldDelivery, ID: model.NewAccessToken(), ClientID: c.Id, ClientCreated: c.CreatedAt, Name: c.Name, CreatedAt: now, Expires: now + p.Minutes*60, Method: m, Title: o.Title, Amount: o.Amount, Days: o.Days, GiB: o.GiB, TopUp: o.TopUp, Renew: o.Renew, InboundIDs: o.InboundIDs, Plan: encodePolicy(o.Policy), State: "open"}
				if guest {
					inv.Origin = "store"
					inv.Guest = digest(key)
				} else {
					inv.Origin = "dashboard"
				}
				if o.InboundIDs != "" {
					if _, e = saleInbounds(tx, o.InboundIDs); e != nil {
						return e
					}
				}
				if m == "wallet" {
					quote, err := walletQuote(tx, &c, v, b)
					if err != nil || r.Claim != quote {
						return errCheckout
					}
					if e := deliver(tx, &c, &inv, now); e != nil {
						return e
					}
				} else {
					var count int64
					if e = buyer(tx, &c).Where("method <> 'stars'").Where("(state IN ('open','creating') AND expires>?) OR state IN ('review','paid')", now).Count(&count).Error; e != nil {
						return e
					}
					if count > 0 {
						return errors.New("finish the current invoice first")
					}
					inv.Reward = o.Reward
					if m == "manual" {
						p.Manual.apply(&inv, o.Offer, r.Language)
						return tx.Create(&inv).Error
					}
					if m != "card" {
						if e = prepareExternal(&inv, p); e != nil {
							return e
						}
						if inv.Address != "" {
							if e = uniqueAmount(tx, &inv, false); e != nil {
								return e
							}
						}
						created = inv
						config = p
						return tx.Create(&inv).Error
					}
					if e = tx.Model(&model.Invoice{}).Where("method='card'").Count(&count).Error; e != nil {
						return e
					}
					card := p.Cards[count%int64(len(p.Cards))]
					inv.Card, inv.Holder, inv.Reward = card.Number, card.Holder, o.Reward
					if p.SMSEnabled && p.MatchDiscount && !inv.TopUp {
						if e = uniqueAmount(tx, &inv, true); e != nil {
							return e
						}
						if inv.Amount < p.Minimum {
							inv.Reward = 0
						} else {
							if !guest {
								inv.Reward = inv.Amount * p.Cashback / 100
							}
						}
					}
				}
				return tx.Create(&inv).Error
			}
		}
		return errCheckout
	})
	if err == nil && created.State == "creating" {
		return openGateway(created, config)
	}
	if err == nil && r.Method == "wallet" {
		syncPayments()
	}
	if err == nil && r.Analyze && r.Receipt != "" && r.ID != "" && r.Method == "" {
		inspectReceipt(r.ID)
	}
	return err
}

// Caller holds an immediate SQLite transaction. Only an explicit renewal
// resets traffic or reactivates a depleted subscription.
func deliver(tx *gorm.DB, c *model.Client, inv *model.Invoice, now int64) error {
	inv.PreviousExpiry, inv.PreviousVolume = c.Expiry, c.Volume
	inv.NextExpiry, inv.NextVolume = c.Expiry, c.Volume
	inv.State = "delivered"
	inv.Closed = now
	inv.WalletDelta = inv.Reward
	if inv.TopUp {
		inv.WalletDelta = inv.Amount
		return nil
	}
	if inv.Method == "wallet" {
		inv.WalletDelta = -inv.Amount
	}
	if inv.InboundIDs != "" {
		return issueSubscription(tx, inv, now)
	}
	if inv.Renew {
		return renewSubscription(tx, c, inv, now)
	}
	changes := map[string]any{}
	if inv.Days > 0 {
		if c.Expiry <= 0 || c.DelayStart || c.Expiry > 253402300799-inv.Days*86400 {
			return errCheckout
		}
		inv.NextExpiry = max(now, c.Expiry) + inv.Days*86400
		changes["expiry"] = inv.NextExpiry
	}
	if inv.GiB > 0 {
		if c.Volume <= 0 || c.Volume > (1<<63-1)-(inv.GiB<<30) {
			return errCheckout
		}
		inv.NextVolume = c.Volume + (inv.GiB << 30)
		changes["volume"] = inv.NextVolume
	}
	return tx.Model(c).Updates(changes).Error
}

func ReviewInvoice(id, ref, actor string, accept bool) error {
	defer wakeCommerce()
	pending := false
	err := database.GetDB().Transaction(func(tx *gorm.DB) error {
		var inv model.Invoice
		if actor == "" || tx.Where("id=? AND state='review' AND method IN ('card','manual')", id).Take(&inv).Error != nil {
			return errCheckout
		}
		inv.NoticeAfter = 0
		inv.NoticeAttempts = 0
		inv.Reviewer = actor
		now := time.Now().Unix()
		if !accept {
			inv.State = "rejected"
			inv.Closed = now
			return tx.Save(&inv).Error
		}
		if inv.Method == "manual" && inv.Proof != "image" && ref != "" && ref != inv.Claim {
			return errCheckout
		}
		if inv.Method == "manual" && ref == "" {
			ref = inv.Claim
		}
		if inv.Method == "card" && !bankReference.MatchString(ref) || inv.Method == "manual" && ref != "" && !manualRef.MatchString(ref) {
			return errors.New("enter the verified bank reference")
		}
		var c model.Client
		if !(inv.ClientID == 0 && inv.InboundIDs != "") && tx.Where("id=? AND created_at=?", inv.ClientID, inv.ClientCreated).Take(&c).Error != nil {
			return errCheckout
		}
		if ref != "" {
			inv.BankRef = &ref
		}
		if inv.InboundIDs != "" {
			// Capture the verified payment even if provisioning must wait.
			inv.State = "paid"
			pending = true
		} else if e := deliver(tx, &c, &inv, now); e != nil {
			return e
		}
		if tx.Save(&inv).Error != nil {
			return errors.New("cannot record payment, check for duplicate bank reference")
		}
		return nil
	})
	if err == nil && pending {
		return grantPaid(id)
	}
	if err == nil {
		syncPayments()
	}
	return err
}
