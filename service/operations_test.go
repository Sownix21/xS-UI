package service

import (
	"bytes"
	"fmt"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/internal/testutil"
	"image"
	"image/jpeg"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func operationDB(t *testing.T) model.Client {
	t.Helper()
	if e := database.InitDB(filepath.Join(t.TempDir(), "test.db")); e != nil {
		t.Fatal(e)
	}
	db := database.GetDB()
	testutil.CloseDB(t, db)
	c := model.Client{Name: "buyer", Enable: true, DeviceLimit: 2, DeviceStrict: true, PortalKey: model.NewAccessToken(), Volume: 100, Expiry: time.Now().Unix() + 3600}
	if e := db.Create(&c).Error; e != nil {
		t.Fatal(e)
	}
	return c
}
func TestDevicesConcurrent(t *testing.T) {
	c := operationDB(t)
	db := database.GetDB()
	check := func(id string) error { return AdmitDevice(db, &c, id, "phone", "test", "test", "127.0.0.1") }
	if check("") == nil {
		t.Fatal("missing id")
	}
	if check("same") != nil || check("same") != nil {
		t.Fatal("repeat")
	}
	var ok atomic.Int32
	var group sync.WaitGroup
	for i := range 10 {
		group.Go(func() {
			if check(fmt.Sprint(i)) == nil {
				ok.Add(1)
			}
		})
	}
	group.Wait()
	if ok.Load() != 1 {
		t.Fatal(ok.Load())
	}
	devices, e := Devices(&c, false)
	if e != nil || len(devices) != 2 || devices[0].IP != "" {
		t.Fatal(devices, e)
	}
	if ForgetDevice(&c, devices[0].ID, false) != nil || check("new") != nil {
		t.Fatal("free slot")
	}
	c.DeviceStrict = false
	if check("") != nil {
		t.Fatal("compatible fetch refused")
	}
}
func TestFactorReplay(t *testing.T) {
	operationDB(t)
	key := Secret()
	code := factorCode(key, time.Now().Unix()/30)
	codes, e := EnableFactor("admin", key, code)
	if e != nil || len(codes) != 10 || VerifyFactor("admin", code) || VerifyFactor("admin", "") {
		t.Fatal(e)
	}
	if !VerifyFactor("admin", codes[0]) || VerifyFactor("admin", codes[0]) {
		t.Fatal("recovery code not one-use")
	}
}
func TestStoreIsolationAndRefund(t *testing.T) {
	operationDB(t)
	db := database.GetDB()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(db.Create(&model.Inbound{Id: 5, Type: "hysteria2", Tag: "test", Enable: true, Options: []byte("{}"), OutJson: []byte("{}"), Addrs: []byte("[]")}).Error)
	p := PaymentConfig{Minutes: 30, CardEnabled: true, Storefront: true, Base: "https://shop.example/sub/", Cards: []PayCard{{Number: "1234567812345678", Holder: "test"}}, Offers: []Offer{{Title: "plan", Days: 10, GiB: 30, Amount: 10000, InboundIDs: "5", Policy: &Policy{UploadMbps: 5, DeviceLimit: 2, FirstUse: true}}}}
	must(SavePaymentConfig(p, "initial"))
	key := model.NewAccessToken()
	get := func(k string) *Shop {
		s, e := SubscriberShop(db, &model.Client{Enable: true, PortalKey: k})
		must(e)
		return s
	}
	must(StoreCheckout(key, CheckoutRequest{Method: "card", Revision: get(key).Revision}))
	id := get(key).History[0].ID
	other := model.NewAccessToken()
	if len(get(other).History) > 0 || StoreCheckout(other, CheckoutRequest{ID: id, Claim: "10001"}) == nil {
		t.Fatal("guest session leak")
	}
	must(StoreCheckout(key, CheckoutRequest{ID: id, Claim: "10001"}))
	must(ReviewInvoice(id, "10001", "admin", true))
	s := get(key)
	if s.Issued[id] == "" {
		t.Fatal("no portal")
	}
	var client model.Client
	must(db.Where("portal_key=?", s.Issued[id]).Take(&client).Error)
	if client.DeviceLimit != 2 || client.UploadMbps != 5 || client.Expiry != 0 || !client.DelayStart {
		t.Fatal("policy missing")
	}
	refund := func(n int64) error {
		return RefundInvoice(id, strings.Repeat("x", 20), "external", "confirmed", "test-ref", "admin", n)
	}
	must(db.Model(&model.Invoice{}).Where("id=?", id).Update("sync", false).Error)
	must(refund(3000))
	if refund(3000) == nil || refund(8000) == nil {
		t.Fatal("duplicate/overpayment")
	}
}
func TestRenewalConsent(t *testing.T) {
	c := operationDB(t)
	db := database.GetDB()
	o := Offer{Title: "renew", Renew: true, Days: 10, GiB: 5, Amount: 200}
	p := PaymentConfig{Minutes: 30, WalletEnabled: true, AutoRenew: true, Offers: []Offer{o}}
	if e := SavePaymentConfig(p, "initial"); e != nil {
		t.Fatal(e)
	}
	if e := setRenewal(db, &c, p, 0); e != nil {
		t.Fatal(e)
	}
	db.Create(&model.Invoice{ID: "fund", ClientID: c.Id, ClientCreated: c.CreatedAt, State: "delivered", WalletDelta: 500})
	for range 2 {
		if e := processRenewal(c.Id, c.Expiry+1); e != nil {
			t.Fatal(e)
		}
	}
	if n, e := balance(db, &c); e != nil || n != 300 {
		t.Fatal(n, e)
	}
	if e := setRenewal(db, &c, p, -1); e != nil {
		t.Fatal(e)
	}
}
func TestReceiptComparison(t *testing.T) {
	operationDB(t)
	db := database.GetDB()
	var b bytes.Buffer
	jpeg.Encode(&b, image.NewGray(image.Rect(0, 0, 20, 20)), nil)
	first, e := receiptFingerprint(db, b.Bytes())
	if e != nil {
		t.Fatal(e)
	}
	first.ID = "test"
	first.HasReceipt = true
	if e = db.Create(&first).Error; e != nil {
		t.Fatal(e)
	}
	second, e := receiptFingerprint(db, b.Bytes())
	if e != nil || second.Similar != "test" {
		t.Fatal(e)
	}
	second.ID = "another"
	if db.Create(&second).Error == nil {
		t.Fatal("receipt replay")
	}
}

func TestReminderDelivery(t *testing.T) {
	c := operationDB(t)
	db := database.GetDB()
	if e := db.Create(&model.Renewal{ClientID: c.Id, Born: c.CreatedAt, Status: "Due"}).Error; e != nil {
		t.Fatal(e)
	}
	check := func(expected int) {
		data, e := BotPayments(BotPayment{Action: "reminders"})
		if e != nil || reflect.ValueOf(data).Len() != expected {
			t.Fatal(e, data)
		}
	}
	check(1)
	for _, status := range []string{"old", "Due"} {
		_, e := BotPayments(BotPayment{Action: "reminded", ClientID: c.Id, Born: c.CreatedAt, Revision: status})
		if e != nil {
			t.Fatal(e)
		}
		if status == "old" {
			check(1)
		}
	}
	check(0)
}

func TestGatewayRecoveryAndQuote(t *testing.T) {
	operationDB(t)
	const name = "test-rate"
	defer func() { gateways.Lock(); delete(gateways.data, name); gateways.Unlock() }()
	for i := 1; i <= 3; i++ {
		reportGateway(name, false)
		if available(name) != (i < 3) {
			t.Fatal(i)
		}
	}
	reportGateway(name, true)
	if !available(name) {
		t.Fatal("gateway still hidden")
	}
	g := Gateway{Rate: 90, RateSource: "feed", Margin: 20}
	for _, seconds := range []int64{0, 1801} {
		gateways.Lock()
		gateways.data[name] = health{Rate: 120, Quoted: time.Now().Unix() - seconds}
		gateways.Unlock()
		actual := quoteRate(name, g)
		if seconds == 0 && actual != 100 || seconds > 0 && actual != 90 {
			t.Fatal(actual)
		}
	}
}
