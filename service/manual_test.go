package service

import (
	"encoding/json"
	"fmt"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/internal/testutil"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestManualReview(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(database.InitDB(filepath.Join(t.TempDir(), "review.db")))
	db := database.GetDB()
	testutil.CloseDB(t, db)
	now := time.Now().Unix()
	c := model.Client{PortalKey: "abc", Name: "expired", Depleted: true, Expiry: now - 86400, Volume: 7777777, Up: 500, Down: 400, IPLimit: 2}
	must(db.Create(&c).Error)
	m := &ManualSettings{Enabled: true, Preferred: true, Currency: "USD", Hours: 12, Proof: "reference", IBAN: "example", Instructions: map[string]string{"fa": "test"}, Channels: []string{"dashboard"}, Kinds: []string{"renew", "wallet"}}
	p := PaymentConfig{Minutes: 20, Manual: m, WalletEnabled: true, Offers: []Offer{{Title: "renew", Amount: 100, Days: 2, ManualPrice: 4, Renew: true, Allowed: []string{"manual"}}, {Title: "top", Amount: 1, ManualPrice: 1, TopUp: true}}}
	must(SavePaymentConfig(p, "initial"))
	shop, e := SubscriberShop(db, &c)
	must(e)
	if len(shop.Offers) != 1 || shop.Offers[0].Methods[0] != "manual" {
		t.Fatal(shop)
	}
	must(Checkout(c.PortalKey, CheckoutRequest{Method: "manual", Language: "fa", Revision: shop.Revision}))
	var i model.Invoice
	must(db.First(&i).Error)
	if i.Amount != 4 || i.Currency != "USD" || i.Instructions != "test" || i.Origin != "dashboard" {
		t.Fatal(i)
	}
	if Checkout(c.PortalKey, CheckoutRequest{Method: "manual", ID: i.ID}) == nil {
		t.Fatal("missing proof accepted")
	}
	proof := CheckoutRequest{Method: "manual", ID: i.ID, Claim: "AB1234"}
	must(Checkout(c.PortalKey, proof))
	if Checkout(c.PortalKey, proof) == nil {
		t.Fatal("proof replay")
	}
	must(db.Model(&c).Update("depleted", false).Error)
	if ReviewInvoice(i.ID, "", "admin", true) == nil {
		t.Fatal("manual lock lifted")
	}
	must(db.Model(&c).Update("depleted", true).Error)
	must(db.Create(&model.IPPenalty{ClientID: c.Id, Born: c.CreatedAt, Strike: strikeLimit, Cap: 2, Until: now + 3600, At: now}).Error)
	must(db.Model(&i).Update("keep_quota", true).Error)
	must(ReviewInvoice(i.ID, "", "admin", true))
	if ReviewInvoice(i.ID, "", "admin", true) == nil {
		t.Fatal("approved twice")
	}
	var got model.Client
	must(db.First(&got, c.Id).Error)
	if got.Expiry < now+172800 || got.Expiry > time.Now().Unix()+172800 || !got.Enable || got.Depleted || got.Volume != 7777777 || got.TotalUp != 500 || got.TotalDown != 400 || got.Up+got.Down != 0 {
		t.Fatal("bad renewal", got)
	}
	var penalty model.IPPenalty
	must(db.First(&penalty).Error)
	if penalty.Until != now+3600 {
		t.Fatal("lost penalty")
	}
	if _, e := BotPayments(BotPayment{Action: "review", UID: 987, ID: i.ID}); e == nil {
		t.Fatal("unauthorized approval")
	}
}
func TestManualEligibility(t *testing.T) {
	m := ManualSettings{Enabled: true, Channels: []string{"store"}, Kinds: []string{"new"}, Currency: "TOMAN", Preferred: true}
	p := PaymentConfig{Storefront: true, Manual: &m, CardEnabled: true, Cards: []PayCard{{}}, Offers: []Offer{{Amount: 300, InboundIDs: "1", Channels: []string{"store"}}}}
	rows := choices(p, &model.Client{Enable: true}, 0)
	if len(rows) != 1 || len(rows[0].Methods) != 2 || rows[0].Methods[0] != "manual" {
		t.Fatal(rows)
	}
	if len(choices(p, &model.Client{Id: 1, Enable: true}, 0)) != 0 {
		t.Fatal("channel restriction bypassed")
	}
	m.Currency = "EUR"
	if len(choices(p, &model.Client{Enable: true}, 0)[0].Methods) != 1 {
		t.Fatal("implicit conversion")
	}
}

func TestTelegramManualRenewalRecovery(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	t.Setenv("XSUI_DB_FOLDER", dir)
	must(database.InitDB(filepath.Join(dir, "payments.db")))
	db := database.GetDB()
	testutil.CloseDB(t, db)
	must(os.MkdirAll(assignmentDir(), 0700))
	c := model.Client{Name: "expired", Depleted: true, Expiry: time.Now().Unix() - 1000, Volume: 143325, IPLimit: 2}
	must(db.Create(&c).Error)
	must(db.Create(&model.TelegramConfig{ID: 1, Payload: []byte(`{"enabled":true,"adminId":"73"}`)}).Error)
	must(os.WriteFile(filepath.Join(assignmentDir(), "assignments.json"), []byte(fmt.Sprintf(`{"42":[%d]}`, c.Id)), 0600))
	must(os.WriteFile(filepath.Join(assignmentDir(), "runtime_settings.json"), []byte(`{"PAYMENT_CARD_NUMBER":"1111-2222-3333-4444","RENEWAL_MONTHLY_PRICE":1234567,"RENEWAL_MONTH_OPTIONS":"2,3"}`), 0600))
	a, e := PaymentOverview()
	must(e)
	m := a.Config.Manual
	if !m.Enabled || m.Monthly != 1234567 || len(m.Months) != 2 {
		t.Fatal("did not preserve bot settings")
	}
	m.Proof = "reference"
	m.InstructionLanguage = "fa"
	m.Instructions = map[string]string{"fa": "رسید را همین‌جا بفرستید", "en": "Send receipt here"}
	must(SavePaymentConfig(a.Config, a.Revision, "test"))
	saved, e := PaymentOverview()
	must(e)
	restored := saved.Config.Manual
	if restored.InstructionLanguage != "fa" || restored.Instructions["fa"] != m.Instructions["fa"] || restored.instructionsFor("en") != "Send receipt here" {
		t.Fatal("lost instruction language or translations on reload")
	}
	call := func(r BotPayment) any { t.Helper(); v, e := BotPayments(r); must(e); return v }
	r := BotPayment{Action: "manualMenu", UID: 42, ClientID: c.Id}
	menu := call(r).(manualMenu)
	if len(menu.Offers) != 2 || menu.Offers[0].Amount != 2469134 || menu.Offers[0].Days != 60 {
		t.Fatal(menu)
	}
	r.Action = "manualCreate"
	if _, e := BotPayments(r); e == nil {
		t.Fatal("stale quote")
	}
	r.Revision = menu.Revision
	must(db.Model(&model.Client{}).Where("id=?", c.Id).Update("volume", c.Volume+1).Error)
	if _, e := BotPayments(r); e == nil {
		t.Fatal("accepted a quote after the client's quota changed")
	}
	must(db.Model(&model.Client{}).Where("id=?", c.Id).Update("volume", c.Volume).Error)
	invoice := call(r).(manualMenu).Pending
	if invoice == nil || !invoice.KeepQuota || invoice.Instructions != m.Instructions["fa"] {
		t.Fatal("missing manual invoice")
	}
	if _, e := BotPayments(r); e == nil {
		t.Fatal("duplicate invoice")
	}
	check := call(BotPayment{Action: "manualPending", UID: 42}).(manualMenu)
	if check.Pending == nil || check.Pending.ID != invoice.ID {
		t.Fatal("lost after reload")
	}
	submit := BotPayment{Action: "manualSubmit", UID: 99, ID: invoice.ID, Claim: "AB345"}
	if _, e := BotPayments(submit); e == nil {
		t.Fatal("cross-account receipt")
	}
	submit.UID = 42
	must(db.Model(&model.Invoice{}).Where("id=?", invoice.ID).Update("client_created", c.CreatedAt-1).Error)
	if _, e := BotPayments(submit); e == nil {
		t.Fatal("accepted proof for a replaced client")
	}
	must(db.Model(&model.Invoice{}).Where("id=?", invoice.ID).Update("client_created", c.CreatedAt).Error)
	call(submit)
	checkNotices := func(n int) {
		data, e := json.Marshal(call(BotPayment{Action: "events"}))
		must(e)
		var rows []map[string]any
		must(json.Unmarshal(data, &rows))
		if len(rows) != n {
			t.Fatal(string(data))
		}
	}
	checkNotices(1)
	review := BotPayment{Action: "review", UID: 99, ID: invoice.ID, Approve: true}
	if _, e := BotPayments(review); e == nil {
		t.Fatal("non-admin approved")
	}
	review.UID = 73
	call(review)
	if ReviewInvoice(invoice.ID, "", "web", true) == nil {
		t.Fatal("duplicate approval")
	}
	var got model.Client
	must(db.First(&got, c.Id).Error)
	if !got.Enable || got.Depleted || got.Volume != c.Volume || got.Expiry < time.Now().Unix()+60*86400-10 {
		t.Fatal("wrong delivery")
	}
	call(BotPayment{Action: "ack", ID: invoice.ID, Revision: "review"})
	checkNotices(1)
	call(BotPayment{Action: "sentBuyer", ID: invoice.ID, Revision: "delivered"})
	call(BotPayment{Action: "retry", ID: invoice.ID, Revision: "delivered"})
	checkNotices(0)
	call(BotPayment{Action: "contact", UID: 42, Revision: "reminders", Approve: true})
	if !call(BotPayment{Action: "preferences", UID: 42}).(model.BotContact).MuteReminders {
		t.Fatal("mute lost")
	}
	opts, e := botOptions()
	must(e)
	if opts.CPU != 90 || opts.RAM != 85 || opts.Timezone != "UTC" {
		t.Fatal("missing initial alert settings")
	}
	opts.Timezone = "IRAN"
	opts.CPU = 101
	if SaveBotOptions(opts) == nil {
		t.Fatal("invalid alert threshold accepted")
	}
	opts.CPU = 80
	opts.LegacyGuides = json.RawMessage(`{"guides":[]}`)
	must(SaveBotOptions(opts))
	savedOpts, e := botOptions()
	must(e)
	if savedOpts.Timezone != "IRAN" || savedOpts.CPU != 80 || len(savedOpts.LegacyGuides) != 0 {
		t.Fatal("lost bot settings or accepted guide edits from panel")
	}
	if SaveBotOptions(opts) == nil {
		t.Fatal("stale bot preferences accepted")
	}
	must(QueueWorker("admin", "unlink", "", c, 42))
	jobs := call(BotPayment{Action: "synced"}).([]model.WorkerJob)
	if len(jobs) != 1 || jobs[0].Action != "unlink" {
		t.Fatal(jobs)
	}
	call(BotPayment{Action: "job", ID: jobs[0].ID, Approve: true})
	if len(call(BotPayment{Action: "synced"}).([]model.WorkerJob)) != 0 {
		t.Fatal("replayed job")
	}
}

func TestReminderDeliveryQueue(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	t.Setenv("XSUI_DB_FOLDER", dir)
	must(database.InitDB(filepath.Join(dir, "queue.db")))
	db := database.GetDB()
	testutil.CloseDB(t, db)
	must(os.MkdirAll(assignmentDir(), 0700))
	c := model.Client{Name: "account", Enable: true, Expiry: time.Now().Unix() + 91500}
	must(db.Create(&c).Error)
	must(os.WriteFile(filepath.Join(assignmentDir(), "assignments.json"), []byte(fmt.Sprintf(`{"42":[%d]}`, c.Id)), 0600))
	call := func(r BotPayment) any { t.Helper(); v, e := BotPayments(r); must(e); return v }
	jobs := func() []model.WorkerJob { return call(BotPayment{Action: "synced"}).([]model.WorkerJob) }
	call(BotPayment{Action: "schedule"})
	call(BotPayment{Action: "schedule"})
	list := jobs()
	if len(list) != 1 || list[0].Action != "reminder" || list[0].Days != 1 {
		t.Fatal(list)
	}
	must(db.Model(&c).Update("expiry", c.Expiry+90*86400).Error)
	if jobs()[0].Action != "stale" {
		t.Fatal("renewed customer would receive stale message")
	}
	call(BotPayment{Action: "job", ID: list[0].ID, Revision: "stale"})
	must(db.Model(&c).Updates(map[string]any{"enable": false, "depleted": true, "volume": 100, "down": 500}).Error)
	call(BotPayment{Action: "schedule"})
	if len(jobs()) != 1 || jobs()[0].Action != "quota" {
		t.Fatal("quota notice missing")
	}
}
func TestHeldDelivery(t *testing.T) {
	if e := database.InitDB(filepath.Join(t.TempDir(), "hold.db")); e != nil {
		t.Fatal(e)
	}
	db := database.GetDB()
	testutil.CloseDB(t, db)
	i := model.Invoice{ID: "test", HoldDelivery: true, Method: "manual", State: "review", InboundIDs: "999", Days: 30}
	if e := db.Create(&i).Error; e != nil {
		t.Fatal(e)
	}
	if e := ReviewInvoice(i.ID, "", "tester", true); e != nil {
		t.Fatal(e)
	}
	if e := grantPaid(i.ID); e != nil {
		t.Fatal(e)
	}
	if db.First(&i).Error != nil || i.State != "paid" || i.Failures != 0 || !i.HoldDelivery {
		t.Fatal("released prematurely")
	}
	if ReleaseInvoice(i.ID, "tester") == nil {
		t.Fatal("missing inbound")
	}
	var got model.Invoice
	if db.First(&got).Error != nil || got.ReleasedBy != "tester" || got.HoldDelivery || got.Failures != 1 || got.State != "paid" {
		t.Fatal("lost release or payment")
	}
}

func TestManualInstructions(t *testing.T) {
	m := ManualSettings{Instructions: map[string]string{"fa": "واریز"}}
	if m.instructionsFor("ru") != "واریز" {
		t.Fatal("existing Persian instructions hidden by empty English default")
	}
	m.InstructionLanguage = "fa"
	m.Instructions["en"] = "English"
	if m.instructionsFor("zh") != "واریز" || m.instructionsFor("en") != "English" {
		t.Fatal("instruction priority")
	}
	m.Instructions["fa"] = "  "
	if m.instructionsFor("fa") != "English" {
		t.Fatal("empty instruction blocked fallback")
	}
}

func TestTelegramGatewayOffer(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	t.Setenv("XSUI_DB_FOLDER", dir)
	must(database.InitDB(filepath.Join(dir, "gateway.db")))
	db := database.GetDB()
	testutil.CloseDB(t, db)
	c := model.Client{Name: "buyer", Enable: true, Expiry: time.Now().Unix() + 3600}
	must(db.Create(&c).Error)
	must(os.MkdirAll(assignmentDir(), 0700))
	must(os.WriteFile(filepath.Join(assignmentDir(), "assignments.json"), []byte(fmt.Sprintf(`{"42":[%d]}`, c.Id)), 0600))
	m := &ManualSettings{Enabled: true, Preferred: true, Card: "test", Hours: 12, Currency: "TOMAN", Proof: "image", Channels: []string{"telegram"}, Kinds: []string{"renew"}}
	o := Offer{Title: "renew", Amount: 450000, Days: 30, Renew: true, Channels: []string{"telegram", "dashboard"}}
	p := PaymentConfig{Base: "https://shop.example/sub/", Minutes: 30, Manual: m, Offers: []Offer{o}, Gateways: map[string]Gateway{"kartik": {Enabled: true, Key: "kartik_live_fixture"}}}
	must(SavePaymentConfig(p, "initial"))
	req := BotPayment{Action: "manualMenu", UID: 42, ClientID: c.Id}
	menu := func() manualMenu { v, e := BotPayments(req); must(e); return v.(manualMenu) }
	q := menu()
	if len(q.Offers) != 2 || q.Offers[0].Method != "manual" || q.Offers[1].Method != "kartik" || q.Offers[1].Card != "" {
		t.Fatal("missing or mixed methods")
	}
	pay := req
	pay.Revision = q.Revision
	pay.Index = 1
	pay.Action = "manualCreate"
	if _, err := BotPayments(pay); err == nil {
		t.Fatal("manual callback accepted gateway index")
	}
	pay.Method = "kartik"
	pay.Action = "gatewayCreate"
	pay.UID = 43
	if _, err := BotPayments(pay); err == nil {
		t.Fatal("unauthorized buyer")
	}
	pay.UID = 42
	old := providerHTTP
	defer func() { providerHTTP = old }()
	calls := 0
	providerHTTP = &http.Client{Transport: testPaymentTransport(func(r *http.Request) string {
		calls++
		var data struct{ OrderID string }
		if json.NewDecoder(r.Body).Decode(&data) != nil || data.OrderID == "" {
			return "{}"
		}
		return fmt.Sprintf(`{"payment":{"id":"42","status":"pending","orderId":"%s","test":false,"priceToman":450000,"amountToman":450123,"expiresAt":"2099-01-01T00:00:00Z","payUrl":"https://panel.kartik.club/p/example"}}`, data.OrderID)
	})}
	v, e := BotPayments(pay)
	must(e)
	i := v.(manualMenu).Pending
	if i == nil || i.PaymentURL != "https://panel.kartik.club/p/example" || i.Units != 450123 || i.Card != "" || i.TelegramID != 42 || i.Method != "kartik" {
		t.Fatal("incorrect gateway invoice")
	}
	if _, err := BotPayments(pay); err == nil || calls != 1 {
		t.Fatal("duplicate gateway request")
	}
	if pending := menu().Pending; pending == nil || pending.ID != i.ID {
		t.Fatal("could not resume gateway")
	}
	v, e = BotPayments(BotPayment{Action: "manualPending", UID: 42})
	must(e)
	if v.(manualMenu).Pending != nil {
		t.Fatal("gateway treated as manual")
	}
	must(db.Model(i).Update("state", "expired").Error)
	a, e := PaymentOverview()
	must(e)
	p.Manual.Enabled = false
	must(SavePaymentConfig(p, a.Revision))
	if q := menu(); len(q.Offers) != 1 || q.Offers[0].Method != "kartik" {
		t.Fatal("disabled manual hides gateway")
	}
	a, e = PaymentOverview()
	must(e)
	p.Offers[0].Channels = []string{"dashboard"}
	must(SavePaymentConfig(p, a.Revision))
	if len(menu().Offers) != 0 {
		t.Fatal("dashboard-only offer in Telegram")
	}
}

func TestClearDashboardHistoryOnlyHidesClosedInvoices(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	must(database.InitDB(filepath.Join(t.TempDir(), "history.db")))
	db := database.GetDB()
	testutil.CloseDB(t, db)
	c := model.Client{Name: "buyer", Enable: true}
	must(db.Create(&c).Error)
	must(SavePaymentConfig(PaymentConfig{Minutes: 20, WalletEnabled: true}, "initial"))
	now := time.Now().Unix()
	inv := model.Invoice{ID: "closed", ClientID: c.Id, ClientCreated: c.CreatedAt, State: "delivered", CreatedAt: now, WalletDelta: 90}
	must(db.Create(&inv).Error)
	for _, state := range []string{"paid", "review", "open", "creating"} {
		must(db.Create(&model.Invoice{ID: state, ClientID: c.Id, ClientCreated: c.CreatedAt, State: state, CreatedAt: now, Expires: now + 60}).Error)
	}
	if _, err := ClearDashboardHistory(&model.Client{}, "admin"); err == nil {
		t.Fatal("guest cleared")
	}
	other := c
	other.CreatedAt--
	n, err := ClearDashboardHistory(&other, "admin")
	must(err)
	if n != 0 {
		t.Fatal("cleared another subscription")
	}
	n, err = ClearDashboardHistory(&c, "admin")
	must(err)
	if n != 1 {
		t.Fatal(n)
	}
	shop, err := SubscriberShop(db, &c)
	must(err)
	if shop == nil || len(shop.History) != 4 || shop.Balance != 90 {
		t.Fatal("active invoices or balance lost")
	}
	for _, row := range shop.History {
		if row.ID == "closed" {
			t.Fatal("still visible")
		}
	}
	var count int64
	must(buyer(db, &c).Count(&count).Error)
	if count != 5 {
		t.Fatal("ledger modified")
	}
	must(db.Model(&inv).Update("state", "refunded").Error)
	must(db.Create(&model.Invoice{ID: "later", ClientID: c.Id, ClientCreated: c.CreatedAt, State: "delivered", CreatedAt: now}).Error)
	shop, err = SubscriberShop(db, &c)
	must(err)
	if len(shop.History) != 6 {
		t.Fatal("later activity hidden")
	}
}
