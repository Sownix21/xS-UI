package sub

import (
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/service"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRestrictedViewAndFormatGate(t *testing.T) {
	antiProbingDB(t)
	antiProbingSeedClients(t)
	db := database.GetDB()
	row := db.Model(&model.Client{}).Where("name=?", "regression-real")
	if err := row.Updates(map[string]any{"portal_key": "private-page", "subscription_token": "replacement-token", "device_limit": 1, "device_strict": true, "disabled_formats": 4}).Error; err != nil {
		t.Fatal(err)
	}
	engine, base := antiProbingSubEngine(t)
	request := func(method, suffix, agent string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, strings.TrimRight(base, "/")+"/regression-real"+suffix, nil)
		r.Header.Set("User-Agent", agent)
		r.Header.Set("Accept", "text/html")
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, r)
		return w
	}
	r := request("GET", "", "Mozilla/5.0")
	if r.Code != 200 || !strings.HasPrefix(r.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("browser %d", r.Code)
	}
	for _, v := range []string{"replacement-token", "private-page", "happ://", "sing-box://", "ghostlane://", `"Name":"Clash Meta"`} {
		if strings.Contains(r.Body.String(), v) {
			t.Fatal("leaked " + v)
		}
	}
	if r = request("GET", "?format=page&qr=2", ""); r.Code == 200 {
		t.Fatal("disabled QR")
	}
	if r = request("GET", "?format=page&qr=happ", ""); r.Code != 200 {
		t.Fatal("missing active QR")
	}
	if r = request("GET", "?format=links", "Mozilla/5.0"); r.Code == 200 {
		t.Fatal("strict access bypassed")
	}
	if err := row.Update("device_strict", false).Error; err != nil {
		t.Fatal(err)
	}
	r = request("GET", "?format=links", "Mozilla/5.0")
	if r.Code != 200 || !strings.HasSuffix(r.Header().Get("Profile-Web-Page-Url"), "/regression-real?format=page") {
		t.Fatalf("unexpected profile %v", r.Header())
	}
	policy := service.DefaultDistribution()
	policy.Browser = false
	policy.Profile = false
	policy.Disabled = 2
	if e := service.SaveDistribution(policy); e != nil {
		t.Fatal(e)
	}
	for _, method := range []string{"GET", "HEAD"} {
		for suffix, ua := range map[string]string{"?format=clash": "Unknown", "": "HiddifyNext/1", "?format=json": "HiddifyNext/1", "?format=json&app=hiddify": "Mozilla/5.0", "?format=unknown": "Unknown"} {
			if r = request(method, suffix, ua); r.Code == 200 {
				t.Fatalf("allowed %s %s", method, suffix)
			}
		}
	}
	if r = request("GET", "", "Mozilla/5.0"); r.Code != 200 || r.Header().Get("Profile-Web-Page-Url") != "" || strings.Contains(r.Header().Get("Content-Type"), "html") {
		t.Fatal("browser or profile setting ignored")
	}
}
