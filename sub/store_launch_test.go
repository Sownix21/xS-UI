package sub

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Sownix21/xS-UI/service"
)

func TestMiniLaunchPaths(t *testing.T) {
	antiProbingDB(t)
	h, base := antiProbingSubEngine(t)
	req := func(method, path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "https://shop.example"+path, strings.NewReader(`{"Init":"forged"}`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", "https://shop.example")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := req("GET", "/m/"); w.Code != 404 {
		t.Fatalf("disabled storefront returned %d", w.Code)
	}
	if err := service.SavePaymentConfig(service.PaymentConfig{Minutes: 30, Storefront: true, Base: "https://shop.example" + base}, "initial"); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/m/", base + "store/mini"} {
		w := req(http.MethodGet, path)
		if w.Code != 200 || !strings.Contains(w.Body.String(), "telegram-web-app.js") || len(w.Result().Cookies()) != 0 || !strings.Contains(w.Header().Get("Cache-Control"), "no-store") {
			t.Fatalf("invalid Mini App response from %s (%d)", path, w.Code)
		}
	}
	for _, path := range []string{"/m/stars", base + "store/stars"} {
		if w := req(http.MethodPost, path); w.Code != 403 {
			t.Fatalf("unsigned Telegram user at %s: %d", path, w.Code)
		}
	}
}
