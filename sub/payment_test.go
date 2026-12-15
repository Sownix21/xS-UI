package sub

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/service"
)

func TestPaymentPortal(t *testing.T) {
	antiProbingDB(t)
	antiProbingSeedClients(t)
	db := database.GetDB()
	if e := db.Model(&model.Client{}).Where("name=?", "regression-real").Updates(map[string]any{"portal_key": "buyer", "volume": 1000}).Error; e != nil {
		t.Fatal(e)
	}
	g, base := antiProbingSubEngine(t)
	call := func(method, path, origin, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, strings.TrimSuffix(base, "/")+"/"+path, strings.NewReader(body))
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/json")
		g.ServeHTTP(w, r)
		return w
	}
	p := service.PaymentConfig{Minutes: 20, CardEnabled: true, WalletEnabled: true,
		Cards:    []service.PayCard{{Number: "1234567812345678", Holder: "test"}},
		Offers:   []service.Offer{{Title: "One GiB", Amount: 10, GiB: 1}},
		Gateways: map[string]service.Gateway{"zibal": {Key: "hidden-credential"}}}
	if e := service.SavePaymentConfig(p, "initial"); e != nil {
		t.Fatal(e)
	}
	a, e := service.PaymentOverview()
	if e != nil {
		t.Fatal(e)
	}
	page := call("GET", "p/buyer", "", "").Body.String()
	if strings.Contains(page, "hidden-credential") || strings.Contains(page, "1234567812345678") || !strings.Contains(page, `"Methods":["card"]`) {
		t.Fatal("portal leaked settings or offered unavailable method")
	}
	req, _ := json.Marshal(service.CheckoutRequest{Revision: a.Revision, Method: "card"})
	if call("POST", "p/buyer/checkout", "https://bad.example", string(req)).Code != 403 {
		t.Fatal("cross origin checkout")
	}
	if call("POST", "p/other/checkout", "https://example.com", string(req)).Code != 409 {
		t.Fatal("wrong buyer")
	}
	if call("POST", "p/buyer/checkout", "https://example.com", string(req)).Code != 204 {
		t.Fatal("checkout failed")
	}
	page = call("GET", "p/buyer", "", "").Body.String()
	if !strings.Contains(page, "1234567812345678") {
		t.Fatal("card missing")
	}
	a, e = service.PaymentOverview()
	if e != nil {
		t.Fatal(e)
	}
	invoice := call("GET", "pay/invoice/"+a.Invoices[0].ID, "", "")
	if invoice.Code != 200 || !strings.Contains(invoice.Body.String(), "One GiB") || strings.Contains(invoice.Body.String(), "p/buyer") {
		t.Fatal("invalid standalone invoice")
	}
	p.CardEnabled = false
	if err := service.SavePaymentConfig(p, a.Revision); err != nil {
		t.Fatal(err)
	}
	closed := call("GET", "pay/invoice/"+a.Invoices[0].ID, "", "").Body.String()
	if strings.Contains(closed, "1234567812345678") || !strings.Contains(closed, "expired") {
		t.Fatal("disabled card still advertised by existing invoice")
	}
	for _, lang := range []string{"en", "fa", "ru", "vi", "zh", "zh-Hant"} {
		words := shopTranslations[lang]
		for k := range shopTranslations["en"] {
			if words[k] == "" {
				t.Errorf("%s missing %s", lang, k)
			}
		}
		view := call("GET", "pay/invoice/"+a.Invoices[0].ID+"?lang="+lang, "", "").Body.String()
		if !strings.Contains(view, `data-state="expired"`) || !strings.Contains(view, words["expired"]) || strings.Contains(view, "1234567812345678") {
			t.Fatalf("invalid expired invoice for %s", lang)
		}
	}
}
