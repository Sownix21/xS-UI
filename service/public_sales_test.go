package service

import (
	"encoding/json"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/internal/testutil"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImportTelegramPublicSales(t *testing.T) {
	dir := t.TempDir()
	const raw = `{"version":1,"enabled":true,"mode":"automatic","plans":{"0123456789abcdef":{"title":"First","active":true,"price":30000,"currency":"TOMAN","days":30,"volume":0,"inbounds":[5]}},"orders":{"old":{"plan":{"title":"Old"},"card":"private","receipt":{"file_id":"secret"},"status":"pending"}}}`
	path := filepath.Join(dir, "sales.json")
	if e := os.WriteFile(path, []byte(raw), 0600); e != nil {
		t.Fatal(e)
	}
	ledger, e := readLedger(dir)
	if e != nil {
		t.Fatal(e)
	}
	p := PaymentConfig{Minutes: 30}
	p.PublicSales = p.fromLegacy(ledger.BotCatalog)
	cfg := p.workerCatalog()
	if !cfg.Catalog.Enabled || len(cfg.Catalog.Plans) != 1 || ledger.Orders["old"].Status != "pending" {
		t.Fatal("missing migrated plan or pending order")
	}
	data, _ := json.Marshal(ledger.Orders)
	if strings.Contains(string(data), "secret") || strings.Contains(string(data), "private") {
		t.Fatal("receipt or card disclosed")
	}
	p.PublicSales.Enabled = false
	if p.workerCatalog().Catalog.Enabled {
		t.Fatal("sales open")
	}
	got, _ := os.ReadFile(path)
	if string(got) != raw {
		t.Fatal("ledger modified")
	}
}
func TestPublicChannelIsolation(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(database.InitDB(filepath.Join(t.TempDir(), "channel.db")))
	db := database.GetDB()
	testutil.CloseDB(t, db)
	must(db.Create(&model.Inbound{Id: 5, Type: "hysteria2", Tag: "test", Enable: true, Options: []byte("{}"), OutJson: []byte("{}"), Addrs: []byte("[]")}).Error)
	p := PaymentConfig{Minutes: 30, Base: "https://shop.example/sub/", Storefront: true, Gateways: map[string]Gateway{"stars": {Enabled: true, Rate: 100}}, CardEnabled: true, Cards: []PayCard{{Number: "1234567812345678", Holder: "test"}}, Offers: []Offer{{Title: "renew", Amount: 1000, Days: 10, Renew: true}, {Title: "new", Amount: 1000, Days: 10, InboundIDs: "5"}}}
	p.PublicSales = p.fromLegacy(BotCatalog{Mode: "automatic", Plans: map[string]BotPlan{}})
	s := p.PublicSales
	s.Telegram = false
	s.WebMethods = []string{}
	must(SavePaymentConfig(p, "initial"))
	menu := func(mini bool) StarMenu {
		x, e := BotPayments(BotPayment{Action: "menu", UID: 10, Mini: mini})
		must(e)
		return x.(StarMenu)
	}
	if len(menu(false).Offers) != 0 || len(menu(true).Offers) != 1 {
		t.Fatal("cross-channel Stars leakage")
	}
	guest := &model.Client{Enable: true}
	if len(choices(p, guest, 0)) != 0 {
		t.Fatal("empty allowlist must not mean all")
	}
	s.WebMethods = []string{"card"}
	s.MiniApp = false
	s.Telegram = true
	if len(choices(p, guest, 0)) != 1 {
		t.Fatal("missing card")
	}
	_, v, e := paymentConfig(db)
	must(e)
	must(SavePaymentConfig(p, v))
	if StoreEnabled(true) || !StoreEnabled(false) || len(menu(false).Offers) != 1 {
		t.Fatal("incorrect storefront or bot state")
	}
	if _, e := BotPayments(BotPayment{Action: "menu", UID: 10, Mini: true}); e == nil {
		t.Fatal("closed mini app")
	}
	s.Enabled = false
	if len(choices(p, guest, 0)) != 0 || len(choices(p, &model.Client{Id: 1, Enable: true}, 0)) != 1 {
		t.Fatal("master switch must keep renewals")
	}
	s.Enabled = true
	s.Bot.Enabled = true
	if p.validateSales(db) == nil {
		t.Fatal("empty plan catalogue")
	}
	s.Bot.Plans["1234567890abcdef"] = BotPlan{Title: "New", Price: 100, Currency: "USD", Days: 10, Inbounds: []uint{5}, Active: true}
	must(p.validateSales(db))
	s.Card = p.Cards[0].Number
	if p.workerCatalog().Card.Holder != "test" {
		t.Fatal("wrong card")
	}
	p.CardEnabled = false
	if p.workerCatalog().Catalog.Enabled {
		t.Fatal("unexpected fallback to bot card")
	}
}
