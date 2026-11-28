package sub

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
)

func TestSubscriberPageAccess(t *testing.T) {
	antiProbingDB(t)
	antiProbingSeedClients(t)
	db := database.GetDB()
	client := db.Model(&model.Client{}).Where("name = ?", "regression-real")
	if err := client.Updates(map[string]any{"portal_key": "private-page", "subscription_token": "private-sub", "legacy_link_disabled": true}).Error; err != nil {
		t.Fatal(err)
	}
	router, base := antiProbingSubEngine(t)
	request := func(method, path string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(method, strings.TrimRight(base, "/")+"/"+path, nil))
		return response
	}
	for _, key := range []string{"regression-real", "private-sub", "regression-off"} {
		if r := request("GET", "p/"+key); r.Code != 404 {
			t.Fatalf("wrong page credential: %d", r.Code)
		}
	}
	r := request("GET", "p/private-page")
	if r.Code != 200 || !strings.Contains(r.Body.String(), "private-sub") || !strings.Contains(r.Header().Get("Cache-Control"), "no-store") || r.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("invalid active page: %d", r.Code)
	}
	if r = request("GET", "p/private-page?qr=0"); r.Code != 200 || !strings.HasPrefix(r.Body.String(), "\x89PNG") {
		t.Fatal("missing QR")
	}
	for _, method := range []string{"HEAD", "GET"} {
		if r = request(method, "regression-real"); r.Code == 200 {
			t.Fatal("retired subscription accepted")
		}
		if r = request(method, "t/private-sub"); r.Code != 200 {
			t.Fatalf("token %s: %d", method, r.Code)
		}
	}
	if err := client.Update("enable", false).Error; err != nil {
		t.Fatal(err)
	}
	if r = request("GET", "p/private-page"); r.Code != 200 || strings.Contains(r.Body.String(), "private-sub") {
		t.Fatal("inactive page exposed subscription")
	}
	if r = request("GET", "p/private-page?qr=0"); r.Code != 404 {
		t.Fatal("inactive QR exposed subscription")
	}
}
