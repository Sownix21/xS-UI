package service

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"
)

// Public sales affect new subscriptions only. Renewals, paid orders and
// subscriber balances have their own rules. A nil policy preserves old installs.
type PublicSales struct {
	Enabled, Telegram, MiniApp, Stars bool
	WebMethods                        []string // nil follows global methods, [] explicitly permits none
	Card                              string   // empty keeps the bot's existing transfer destination
	Bot                               BotCatalog
}

// The worker owns orders. Only the catalogue moves into the versioned payment settings.
type BotCatalog struct {
	Enabled       bool               `json:"enabled"`
	Mode          string             `json:"mode"`
	Plans         map[string]BotPlan `json:"plans"`
	CustomEnabled bool               `json:"custom_enabled"`
	Custom        *BotPlan           `json:"custom"`
}
type BotPlan struct {
	Title           string `json:"title"`
	Currency        string `json:"currency"`
	Price           int64  `json:"price"`
	Volume          int64  `json:"volume"`
	Days            int    `json:"days"`
	ResetDays       int    `json:"reset_days"`
	Delayed         bool   `json:"delayed"`
	Active          bool   `json:"active"`
	Inbounds        []uint `json:"inbounds"`
	Group           string `json:"group"`
	Desc            string `json:"desc"`
	Remark          string `json:"remark"`
	PriceGB         int64  `json:"price_gb"`
	PriceDay        int64  `json:"price_day"`
	MaxGB           int64  `json:"max_gb"`
	MaxDays         int64  `json:"max_days"`
	IPLimit         uint32 `json:"ipLimit"`
	ConnectionLimit uint32 `json:"connectionLimit"`
	DeviceLimit     uint32 `json:"deviceLimit"`
	DeviceStrict    bool   `json:"deviceStrict"`
	UploadMbps      uint32 `json:"uploadMbps"`
	DownloadMbps    uint32 `json:"downloadMbps"`
}
type BotOrder struct {
	User     int64  `json:"user_id"`
	Created  int64  `json:"created"`
	Status   string `json:"status"`
	Name     string `json:"name"`
	Notified bool   `json:"notified"`
	ClientID uint   `json:"client_id"`
	Plan     struct {
		Title    string `json:"title"`
		Price    int64  `json:"price"`
		Currency string `json:"currency"`
	} `json:"plan"`
}
type botLedger struct {
	BotCatalog
	Version int                 `json:"version"`
	Orders  map[string]BotOrder `json:"orders"`
}

// Read the worker's atomic snapshot. Never rewrite its ledger or return receipt
// identifiers, private configurations or payment destinations from orders.
func readLedger(dir string) (botLedger, error) {
	var l botLedger
	f, e := os.Open(filepath.Join(dir, "sales.json"))
	if errors.Is(e, os.ErrNotExist) {
		l.Mode = "manual"
		l.Plans = map[string]BotPlan{}
		return l, nil
	}
	if e != nil {
		return l, e
	}
	defer f.Close()
	const max = 8 << 20
	data, e := io.ReadAll(io.LimitReader(f, max+1))
	if e != nil || len(data) > max || json.Unmarshal(data, &l) != nil || l.Version != 1 || l.Plans == nil || l.Orders == nil {
		return botLedger{}, errors.New("could not load Telegram sales ledger")
	}
	return l, nil
}
func (p PaymentConfig) fromLegacy(bot BotCatalog) *PublicSales {
	stars := p.Gateways["stars"].Enabled
	// Existing subscriber dashboards also sell new plans without a guest store.
	enabled := bot.Enabled || p.Storefront || stars || slices.ContainsFunc(p.Offers, func(o Offer) bool { return o.InboundIDs != "" })
	return &PublicSales{Enabled: enabled, Telegram: bot.Enabled || stars, MiniApp: p.Storefront, Stars: stars, Bot: bot}
}
func (p PaymentConfig) publicEnabled() bool { return p.PublicSales == nil || p.PublicSales.Enabled }
func (p PaymentConfig) webEnabled() bool    { return p.Storefront && p.publicEnabled() }
func (p PaymentConfig) miniEnabled() bool {
	if p.PublicSales == nil {
		return p.Storefront
	}
	return p.PublicSales.Enabled && p.PublicSales.MiniApp
}
func (p PaymentConfig) botStars() bool {
	s := p.PublicSales
	return s == nil || s.Enabled && s.Telegram && s.Stars
}
func (p PaymentConfig) webAllows(method string) bool {
	s := p.PublicSales
	return s == nil || s.WebMethods == nil || slices.Contains(s.WebMethods, method)
}

type botSettings struct {
	Catalog *BotCatalog
	Card    *PayCard
	Paused  bool
}

func (p PaymentConfig) workerCatalog() botSettings {
	out := botSettings{Paused: salesPaused()}
	if s := p.PublicSales; s != nil {
		c := s.Bot
		c.Enabled = c.Enabled && s.Telegram && s.Enabled
		out.Catalog = &c
		if s.Card != "" {
			c.Enabled = false
			for _, card := range p.Cards {
				if card.Number == s.Card && p.CardEnabled {
					out.Card = &card
					c.Enabled = s.Bot.Enabled && s.Telegram && s.Enabled
					break
				}
			}
		}
	}
	return out
}

var planKey = regexp.MustCompile("^[0-9a-f]{16}$")

func (p PaymentConfig) validateSales(tx *gorm.DB) error {
	s := p.PublicSales
	if s == nil {
		return nil
	}
	if (s.MiniApp || p.Storefront) && s.Enabled && p.Base == "" {
		return errors.New("set the HTTPS subscription base for the web store or Mini App")
	}
	for _, m := range s.WebMethods {
		if m != "manual" && m != "card" && !slices.Contains(webMethods, m) {
			return errors.New("invalid web payment method")
		}
	}
	if s.Card != "" && !slices.ContainsFunc(p.Cards, func(c PayCard) bool { return c.Number == s.Card }) {
		return errors.New("select an existing destination card")
	}
	b := s.Bot
	if b.Mode != "manual" && b.Mode != "automatic" || b.Plans == nil || len(b.Plans) > 24 || b.CustomEnabled && b.Custom == nil {
		return errors.New("invalid Telegram sales catalogue")
	}
	active := 0
	check := func(o BotPlan, custom bool) error {
		for _, f := range []struct {
			text string
			max  int
		}{{o.Title, 64}, {o.Group, 128}, {o.Desc, 256}, {o.Remark, 128}} {
			if utf8.RuneCountInString(f.text) > f.max || strings.IndexFunc(f.text, func(r rune) bool { return r < 32 }) >= 0 {
				return errors.New("invalid Telegram plan text")
			}
		}
		if strings.TrimSpace(o.Title) == "" || !slices.Contains([]string{"TOMAN", "USD", "CNY", "RUB"}, o.Currency) || o.Price < 1 || o.Price > 1e15 || o.Days < 1 || o.Days > 3650 || o.ResetDays < 0 || o.ResetDays > 3650 || o.Volume < 0 || o.Volume > 1e18 || o.Delayed && o.ResetDays > 0 || o.Inbounds == nil || len(o.Inbounds) > 200 {
			return errors.New("invalid Telegram plan")
		}
		if custom && (o.Volume%(1<<30) != 0 || o.ResetDays != 0 || o.PriceGB < 0 || o.PriceGB > 1e9 || o.PriceDay < 0 || o.PriceDay > 1e9 || o.PriceGB+o.PriceDay == 0 || o.MaxGB < 1 || o.MaxGB > 1000000 || o.MaxDays < 1 || o.MaxDays > 3650 || o.MaxGB*o.PriceGB+o.MaxDays*o.PriceDay > 1e15) {
			return errors.New("invalid custom package rates or limits")
		}
		for i, id := range o.Inbounds {
			if id == 0 || slices.Contains(o.Inbounds[:i], id) {
				return errors.New("invalid Telegram inbound")
			}
		}
		if custom == b.CustomEnabled && (custom || o.Active) {
			active++
			if s.Enabled && s.Telegram && b.Enabled && b.Mode == "automatic" {
				if len(o.Inbounds) == 0 {
					return errors.New("automatic delivery requires enabled inbounds")
				}
				var count int64
				if tx.Table("inbounds").Where("id IN ? AND enable=?", o.Inbounds, true).Count(&count).Error != nil || count != int64(len(o.Inbounds)) {
					return errors.New("check enabled Telegram inbounds")
				}
			}
		}
		return nil
	}
	for key, o := range b.Plans {
		if !planKey.MatchString(key) {
			return errors.New("invalid Telegram plan identifier")
		}
		if e := check(o, false); e != nil {
			return e
		}
	}
	if b.Custom != nil {
		if e := check(*b.Custom, true); e != nil {
			return e
		}
	}
	if s.Enabled && s.Telegram && b.Enabled && active == 0 {
		return errors.New("add an active Telegram plan or a custom package")
	}
	return nil
}
