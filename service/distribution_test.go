package service

import (
	"bytes"
	"encoding/json"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/sagernet/sing-box/common/srs"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/option"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testGeoBinary(t *testing.T, name string) []byte {
	t.Helper()
	var rule option.PlainRuleSet
	if e := json.Unmarshal([]byte(`{"rules":[{"domain":["`+name+`"]}]}`), &rule); e != nil {
		t.Fatal(e)
	}
	var out bytes.Buffer
	if e := srs.Write(&out, rule, C.RuleSetVersionCurrent); e != nil {
		t.Fatal(e)
	}
	return out.Bytes()
}
func TestCatalogValidationAndRotation(t *testing.T) {
	a, b := testGeoBinary(t, "a.example"), testGeoBinary(t, "b.example")
	file := filepath.Join(t.TempDir(), "rules.srs")
	for _, v := range [][]byte{a, b, b} {
		if e := installGeo(file, v); e != nil {
			t.Fatal(e)
		}
	}
	for _, v := range [][]byte{a[:len(a)-2], []byte("html")} {
		if installGeo(file, v) == nil {
			t.Fatal("bad data accepted")
		}
	}
	current, _ := os.ReadFile(file)
	previous, _ := os.ReadFile(file + ".prev")
	if !bytes.Equal(current, b) || !bytes.Equal(previous, a) {
		t.Fatal("failed to preserve history")
	}
	entry := map[string]any{"type": "remote", "format": "binary", "url": "https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@sing/geo/geoip/cn.srs"}
	if geoSource(entry) == "" {
		t.Fatal("catalog rejected")
	}
	entry["http_client"] = "special"
	if geoSource(entry) != "" {
		t.Fatal("transport override")
	}
	delete(entry, "http_client")
	entry["url"] = "http://localhost/geo.srs"
	if geoSource(entry) != "" {
		t.Fatal("non-catalog URL")
	}
}
func TestAutomaticAndScopedLinkImports(t *testing.T) {
	d := DefaultDistribution()
	d.Apps[1].Name = "sing-box JSON"
	if validateDistribution(d) != nil || d.Apps[1].Name != "JSON" {
		t.Fatal("old JSON label rejected")
	}
	const base = "https://example.com/t/test"
	c := &model.Client{}
	for _, item := range d.Imports(c, base, nil) {
		if item.Format == "links" && item.URL != base {
			t.Fatal(item.URL)
		}
	}
	d.Apps[0].Protocols = []string{"vless"}
	if got := d.Imports(c, base, []model.Inbound{{Type: "vless", Enable: true}})[0].URL; got != base+"?format=links&app=links" {
		t.Fatal(got)
	}
}

func TestImportActionsAndAlertSelection(t *testing.T) {
	policy := DefaultDistribution()
	c := &model.Client{Name: "a #b"}
	for i := range policy.Apps {
		if i >= 2 {
			policy.Apps[i].Open = true
		}
	}
	for _, item := range policy.Imports(c, "https://example.com/t/test", nil) {
		if item.Index >= 2 && (!strings.HasPrefix(item.Launch, item.ID+"://") && item.ID != "singbox" || strings.Contains(item.Launch, " ")) {
			t.Fatal(item.ID)
		}
		if item.Index >= 3 && item.Index <= 5 && item.URL != "" {
			t.Fatal("scan-only copy")
		}
	}
	a := Alerts{Enabled: true, Categories: map[string]bool{"failure": true, "pulse": true}}
	if !a.Allow("payment.failed") || !a.Allow("pulse.recovered") || a.Allow("payment") || a.Allow("telegram.admin") {
		t.Fatal("category mismatch")
	}
	a.Enabled = false
	if a.Allow("pulse.recovered") {
		t.Fatal("master ignored")
	}
}

func TestGeoScheduleAndPortableExport(t *testing.T) {
	t.Setenv("XSUI_DB_FOLDER", t.TempDir())
	svc := maintenanceService(t, true)
	const source = "https://testingcf.jsdelivr.net/gh/MetaCubeX/meta-rules-dat@sing/geo/geoip/cn.srs"
	const raw = `{"route":{"rule_set":[{"type":"remote","format":"binary","tag":"example","url":"` + source + `"}]}}`
	if e := svc.SettingService.SetConfig(raw); e != nil {
		t.Fatal(e)
	}
	if _, e := GeoSets("geoSave", "example", 0, true); e == nil {
		t.Fatal("invalid schedule accepted")
	}
	if _, e := GeoSets("geoSave", "example", 12, true); e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(withGeoFiles([]byte(raw)), []byte(raw)) {
		t.Fatal("missing file should keep remote source")
	}
	file := geoFile(source)
	if e := installGeo(file, testGeoBinary(t, "old.example")); e != nil {
		t.Fatal(e)
	}
	if e := installGeo(file, testGeoBinary(t, "new.example")); e != nil {
		t.Fatal(e)
	}
	states, e := GeoSets("geoRollback", "example", 0, false)
	if e != nil || states["example"].Auto || states["example"].Success == 0 {
		t.Fatalf("rollback %v %v", states, e)
	}
	live := string(withGeoFiles([]byte(raw)))
	if !strings.Contains(live, `"type":"local"`) || strings.Contains(live, source) {
		t.Fatalf("runtime %s", live)
	}
	saved, _ := svc.SettingService.GetConfig()
	if !strings.Contains(saved, source) {
		t.Fatal("saved config mutated")
	}
}
func TestDistributionValidation(t *testing.T) {
	policy := DefaultDistribution()
	if e := validateDistribution(policy); e != nil {
		t.Fatal(e)
	}
	policy.Apps[4].Downloads["Android"] = "javascript:alert(1)"
	if validateDistribution(policy) == nil {
		t.Fatal("accepted non-HTTPS download")
	}
}

func TestSharedFormatAndAppScope(t *testing.T) {
	d := DefaultDistribution()
	d.Apps[6].Format = "hiddify" // saved by earlier panels
	d.Apps[6].Guide = "Install"
	d.Apps[6].Open = true
	if err := validateDistribution(d); err != nil {
		t.Fatal(err)
	}
	const base = "https://example.test/t/test"
	c := &model.Client{}
	items := d.Imports(c, base, nil)
	if items[6].Format != "json" || items[6].Group != "json" || items[6].Guide != "Install" || items[6].URL != items[1].URL || items[6].URL != base+"?format=json" || !strings.HasPrefix(items[6].Launch, "hiddify://import/"+items[1].URL) {
		t.Fatal("Hiddify should use JSON")
	}
	if items[3].URL != "" || items[3].Code == "" || items[3].Group != "json" {
		t.Fatal("sing-box must remain scan-only")
	}
	for _, i := range []int{0, 7, 8} {
		if items[i].Group != "links" || items[i].URL != base {
			t.Fatal("expected plain links", i)
		}
	}
	d.Apps[6].Protocols = []string{"vless"}
	current := d.Imports(c, base, []model.Inbound{{Type: "vless", Enable: true}})
	if current[6].Group == current[1].Group || current[6].URL != base+"?format=json&app=hiddify" {
		t.Fatal("lost filter")
	}
	c.DisabledFormats = 2
	for _, item := range d.Imports(c, base, nil) {
		if item.Format == "json" {
			t.Fatal("JSON block bypassed")
		}
	}
	if d.Allows(c, "hiddify") || !d.Allows(c, "happ") || !d.Allows(c, "ghostlane") {
		t.Fatal("unexpected mask")
	}
}

func TestXHTTPImportCompatibility(t *testing.T) {
	for _, transport := range []string{"xhttp", "splithttp"} {
		row := model.Inbound{Enable: true, Type: "vless", OutJson: json.RawMessage(`{"transport":{"type":"` + transport + `"}}`)}
		if Matches(App{Format: "json"}, row) || !Matches(App{Format: "clash"}, row) || !Matches(App{Format: "links"}, row) {
			t.Fatal("incorrect VLESS import options", transport)
		}
		for _, proto := range []string{"vmess", "trojan"} {
			row.Type = proto
			if Matches(App{Format: "clash"}, row) || Matches(App{Format: "json"}, row) || !Matches(App{Format: "links"}, row) {
				t.Fatal("incorrect import options", proto, transport)
			}
		}
	}
}
