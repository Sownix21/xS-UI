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

func TestSubscriberPageAccess(t *testing.T) {
	antiProbingDB(t)
	antiProbingSeedClients(t)
	db := database.GetDB()
	client := db.Model(&model.Client{}).Where("name = ?", "regression-real")
	if err := client.Updates(map[string]any{"portal_key": "private-page", "legacy_portal_key": "previous-page", "subscription_token": "private-sub", "legacy_link_disabled": true}).Error; err != nil {
		t.Fatal(err)
	}
	router, base := antiProbingSubEngine(t)
	request := func(method, path string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(method, strings.TrimRight(base, "/")+"/"+path, nil))
		return response
	}
	for _, file := range []string{"portal.js", "material.js", "optics.js", "day.webp", "night.webp", "LICENSE"} {
		r := request("GET", "_xs-material/"+file)
		if r.Code != 200 || r.Body.Len() == 0 {
			t.Fatalf("material %s: %d", file, r.Code)
		}
	}
	for _, key := range []string{"regression-real", "private-sub", "regression-off"} {
		if r := request("GET", "p/"+key); r.Code != 404 {
			t.Fatalf("wrong page credential: %d", r.Code)
		}
	}
	if r := request("GET", "p/previous-page"); r.Code != 200 {
		t.Fatalf("legacy dashboard link: %d", r.Code)
	}
	r := request("GET", "p/private-page")
	if r.Code != 200 || !strings.Contains(r.Body.String(), "private-sub") || !strings.Contains(r.Header().Get("Cache-Control"), "no-store") || r.Header().Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("invalid active page: %d", r.Code)
	}
	settings := service.SettingService{}
	if err := settings.Save(db, json.RawMessage(`{"subDashboardTheme":"missing"}`)); err == nil {
		t.Fatal("accepted an unknown subscriber dashboard")
	}
	for _, theme := range []string{"glass", "liquid", "cyberpunk", "neon", "stealth", "vintage", "technological", "coastal", "orbit", "metro", "sakura", "dune", "arcade", "blueprint"} {
		data, _ := json.Marshal(map[string]string{"subDashboardTheme": theme})
		err := settings.Save(db, data)
		if err != nil {
			t.Fatal(err)
		}
		resp := request("GET", "p/private-page")
		html := resp.Body.String()
		if resp.Code != 200 || !strings.Contains(html, "data-theme=\""+theme+"\"") || strings.Contains(html, "ghostlane://add/") || strings.Contains(html, "happ://add/") || strings.Contains(html, "sing-box://import-remote-profile") {
			t.Fatalf("invalid %s theme response: %d", theme, resp.Code)
		}
		// The shared renderer expects one target per field in every layout.
		for _, id := range []string{"name", "status", "meter", "stats", "groups", "shop"} {
			if count := strings.Count(html, `id="`+id+`"`); count != 1 {
				t.Errorf("theme %s has %d targets for %s, want 1", theme, count, id)
			}
		}
	}
	for _, key := range []string{"singbox", "happ", "ghostlane"} {
		qr := request("GET", "p/private-page?qr="+key)
		if qr.Code != 200 || qr.Header().Get("Content-Type") != "image/png" {
			t.Fatalf("invalid %s QR", key)
		}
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
