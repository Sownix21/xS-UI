package service

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/internal/testutil"
)

func TestSubscriptionWebMethods(t *testing.T) {
	p := PaymentConfig{
		Base: "https://shop.example/sub/", Storefront: true, CardEnabled: true,
		Cards:    []PayCard{{Number: "1234567812345678", Holder: "test"}},
		Gateways: map[string]Gateway{"stars": {Enabled: true, Rate: 100}},
		Offers: []Offer{
			{Title: "renewal", Amount: 2000, Days: 30, Renew: true},
			{Title: "new", Amount: 2000, Days: 30, InboundIDs: "5"},
		},
	}
	client := &model.Client{Id: 1, Enable: true}
	renewals := func() []string { return extraGateways(choices(p, client, 0), true) }
	if p.storefrontURL() != "" || len(renewals()) != 0 {
		t.Fatal("card and Stars alone should not add web shortcuts")
	}
	p.Gateways["kartik"] = Gateway{Enabled: true}
	if p.storefrontURL() != "https://shop.example/sub/store/" || !slices.Equal(renewals(), []string{"kartik"}) {
		t.Fatal("eligible Kartik offers missing")
	}
	p.Offers[0].Amount = 100
	if len(renewals()) != 0 {
		t.Fatal("out-of-range renewal offered")
	}
	p.Offers = p.Offers[:1]
	p.Gateways["zibal"] = Gateway{Enabled: true}
	if p.storefrontURL() != "" || !slices.Equal(renewals(), []string{"zibal"}) {
		t.Fatal("renewal should be available without a public new plan")
	}
	client.Enable = false
	if len(renewals()) != 0 {
		t.Fatal("suspended client offered a renewal")
	}
}

func TestStorefrontUnlimitedPlan(t *testing.T) {
	p := PaymentConfig{
		Minutes: 30, Storefront: true, Base: "https://shop.example/sub/",
		CardEnabled: true, Cards: []PayCard{{Number: "1234567812345678", Holder: "test"}},
		Offers: []Offer{
			{Title: "extension", Amount: 100, Days: 5},
			{Title: "renewal", Amount: 200, Days: 30, Renew: true},
			{Title: "new", Amount: 200, Days: 30, InboundIDs: "5"},
		},
	}
	if err := p.validate(); err != nil {
		t.Fatal(err)
	}
	guest := choices(p, &model.Client{Enable: true}, 0)
	if len(guest) != 1 || guest[0].Index != 2 || guest[0].GiB != 0 {
		t.Fatalf("unexpected public offers: %+v", guest)
	}
	client := &model.Client{Id: 1, Enable: true, Expiry: time.Now().Unix() + 86400}
	if offers := choices(p, client, 0); len(offers) != 3 {
		t.Fatalf("unexpected subscriber offers: %+v", offers)
	}
	p.Offers[2].GiB = -1
	if p.validate() == nil {
		t.Fatal("negative quota accepted")
	}
}

func TestPaymentStars(t *testing.T) {
	t.Run("limited", func(t *testing.T) { testPaymentStarsQuota(t, 10) })
	t.Run("unlimited", func(t *testing.T) { testPaymentStarsQuota(t, 0) })
}

func testPaymentStarsQuota(t *testing.T, quota int64) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(database.InitDB(filepath.Join(t.TempDir(), "stars.db")))
	db := database.GetDB()
	testutil.CloseDB(t, db)
	c := model.Client{Name: "user", Enable: true, Volume: 5 << 30, Expiry: time.Now().Unix() + 1000, Up: 60, Down: 80}
	must(db.Create(&c).Error)
	must(db.Create(&model.Inbound{Id: 5, Type: "hysteria2", Tag: "test", Enable: true, Options: []byte("{}"), OutJson: []byte("{}"), Addrs: []byte("[]")}).Error)
	p := PaymentConfig{Minutes: 20, Base: "https://shop.example/sub/", Gateways: map[string]Gateway{"stars": {Enabled: true, Rate: 100}},
		Offers: []Offer{{Title: "renew", Amount: 201, Days: 10, GiB: quota, Renew: true}, {Title: "new", Amount: 201, Days: 10, GiB: quota, InboundIDs: "5"}}}
	must(SavePaymentConfig(p, "initial"))
	r := BotPayment{Action: "menu", UID: 10, ClientID: c.Id}
	menu, e := BotPayments(r)
	must(e)
	m := menu.(StarMenu)
	if len(m.Offers) != 2 || m.Offers[0].Stars != 3 || !m.Offers[1].New || m.Offers[1].GiB != quota {
		t.Fatal(m)
	}
	r.Action = "invoice"
	r.Revision = m.Revision
	invoice, e := BotPayments(r)
	must(e)
	r.ID = invoice.(model.Invoice).ID
	r.Action = "check"
	r.Currency = "XTR"
	r.Stars = 2
	if _, e = BotPayments(r); e == nil {
		t.Fatal("underpayment")
	}
	r.Stars = 3
	r.UID = 9
	if _, e = BotPayments(r); e == nil {
		t.Fatal("wrong owner")
	}
	r.UID = 10
	_, e = BotPayments(r)
	must(e)
	var updated model.Client
	must(db.First(&updated, c.Id).Error)
	if updated.Up != 60 {
		t.Fatal("precheckout delivered service")
	}
	r.Action = "paid"
	r.Charge = "charge1"
	_, e = BotPayments(r)
	must(e)
	_, e = BotPayments(r)
	must(e)
	must(db.First(&updated, c.Id).Error)
	if updated.Up != 0 || updated.TotalUp != 60 || updated.TotalDown != 80 || updated.Volume != quota<<30 || updated.Expiry != c.Expiry+10*86400 {
		t.Fatal("renewal not delivered once")
	}
	r.ClientID = 0
	r.Action = "invoice"
	r.Index = 1
	invoice, e = BotPayments(r)
	must(e)
	r.ID = invoice.(model.Invoice).ID
	r.Action = "paid"
	if _, e = BotPayments(r); e == nil {
		t.Fatal("reused charge")
	}
	r.Charge = "charge2"
	_, e = BotPayments(r)
	must(e)
	var row model.Invoice
	must(db.Where("id=?", r.ID).First(&row).Error)
	if row.IssuedID == 0 || row.State != "delivered" {
		t.Fatal("missing issued account")
	}
	var issued model.Client
	must(db.First(&issued, row.IssuedID).Error)
	if issued.Volume != quota<<30 || issued.Expiry <= time.Now().Unix() {
		t.Fatalf("unexpected issued plan volume %d, expiry %d", issued.Volume, issued.Expiry)
	}
}

func TestPaymentReview(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(database.InitDB(filepath.Join(t.TempDir(), "card.db")))
	db := database.GetDB()
	testutil.CloseDB(t, db)
	c := model.Client{Name: "test", PortalKey: "buyer", Enable: true, Volume: 100}
	must(db.Create(&c).Error)
	p := PaymentConfig{Minutes: 30, CardEnabled: true, WalletEnabled: true, SMSEnabled: true, MatchDiscount: true, SMSKey: strings.Repeat("X", 36), Cashback: 5, Cards: []PayCard{{Number: "1234567812345678", Holder: "test"}},
		Offers: []Offer{{Title: "add", Amount: 10000, GiB: 1}}}
	must(SavePaymentConfig(p, "initial"))
	a, e := PaymentOverview()
	must(e)
	if a.Config.SMSKey == p.SMSKey {
		t.Fatal("key returned")
	}
	for n := 0; n < 2; n++ {
		must(Checkout(c.PortalKey, CheckoutRequest{Revision: a.Revision, Method: "card"}))
		s, e := SubscriberShop(db, &c)
		must(e)
		id := s.History[0].ID
		if e = MatchDeposit("wrong", "واریز ۱۰۰٬۰۰۰ ریال"); e == nil {
			t.Fatal("untrusted deposit")
		}
		if n == 0 {
			must(MatchDeposit(p.SMSKey, "واریز ۱۰۰٬۰۰۰ ریال"))
		} else {
			if s.History[0].Amount == 10000 || MatchDeposit(p.SMSKey, "واریز ۱۰۰٬۰۰۰ ریال") == nil {
				t.Fatal("old SMS matched a repeated order")
			}
			must(MatchDeposit(p.SMSKey, "deposit "+decimal(s.History[0].Amount)+" IRT"))
		}
		var row model.Invoice
		must(db.Where("id=?", id).Take(&row).Error)
		if !row.SMSMatch || row.State != "open" {
			t.Fatal("SMS is advisory only")
		}
		must(Checkout(c.PortalKey, CheckoutRequest{ID: id, Claim: "443322"}))
		e = ReviewInvoice(id, "443322", "admin", true)
		if n == 0 {
			must(e)
		} else if e == nil {
			t.Fatal("duplicate reference")
		}
	}
	must(db.First(&c, c.Id).Error)
	bal, e := balance(db, &c)
	must(e)
	if bal != 500 || c.Volume != 100+1<<30 {
		t.Fatal("failed approval must roll back")
	}
}
