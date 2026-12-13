package service

import (
	"path/filepath"
	"testing"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/internal/testutil"
)

func TestPaymentLifecycle(t *testing.T) {
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(database.InitDB(filepath.Join(t.TempDir(), "pay.db")))
	db := database.GetDB()
	testutil.CloseDB(t, db)
	c := model.Client{Name: "subscriber", PortalKey: "test-key", Enable: true, Volume: 1 << 30}
	must(db.Create(&c).Error)
	p := PaymentConfig{Minutes: 15, CardEnabled: true, WalletEnabled: true,
		Cards:  []PayCard{{Number: "1234567812345678", Holder: "test"}},
		Offers: []Offer{{Title: "Deposit", TopUp: true, Amount: 100}, {Title: "One GiB", GiB: 1, Amount: 50}}}
	must(SavePaymentConfig(p, "initial"))
	shop := func() *Shop {
		s, e := SubscriberShop(db, &c)
		must(e)
		if s == nil {
			t.Fatal("missing shop")
		}
		return s
	}
	s := shop()
	if len(s.Offers) != 2 || len(s.Offers[1].Methods) != 1 {
		t.Fatal("unfunded wallet offered")
	}
	deposit := CheckoutRequest{Revision: s.Revision, Method: "card"}
	must(Checkout(c.PortalKey, deposit))
	id := shop().History[0].ID
	claim := CheckoutRequest{ID: id, Claim: "123456"}
	must(Checkout(c.PortalKey, claim))
	if shop().Balance != 0 {
		t.Fatal("unverified credit")
	}
	must(ReviewInvoice(id, "123456", "operator", true))
	if ReviewInvoice(id, "123456", "operator", true) == nil {
		t.Fatal("duplicate approval")
	}
	s = shop()
	debit := CheckoutRequest{Revision: s.Revision, Index: 1, Method: "wallet", Claim: s.WalletQuote}
	must(Checkout(c.PortalKey, debit))
	if Checkout(c.PortalKey, debit) == nil || shop().Balance != 50 {
		t.Fatal("wallet replay")
	}
	must(db.First(&c, c.Id).Error)
	if c.Volume != 2<<30 {
		t.Fatal("incorrect quota")
	}
	p.CardEnabled = false
	must(SavePaymentConfig(p, s.Revision))
	s = shop()
	if len(s.Offers) != 1 || len(s.Offers[0].Methods) != 1 || s.Offers[0].Methods[0] != "wallet" {
		t.Fatal("disabled gateway offered")
	}
	deposit.Revision = s.Revision
	if Checkout(c.PortalKey, deposit) == nil {
		t.Fatal("disabled gateway accepted")
	}
}
