package service

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Sownix21/xS-UI/database/model"
)

func TestPanelRuleNames(t *testing.T) {
	db := clientTestDB(t)
	const base = `{"route":{"rules":[{"action":"sniff"},{"action":"reject","type":"logical","mode":"and","rules":[{"domain":"example.org"}]}]},"dns":{"rules":[{"server":"local","domain":"example.org"}]}}`
	const named = `{"route":{"rules":[{"_xsName":"Inspect","action":"sniff"},{"action":"reject","_xsName":"Block","type":"logical","mode":"and","rules":[{"domain":"example.org"}]}]},"dns":{"rules":[{"_xsName":"Local","server":"local","domain":"example.org"}]}}`
	var svc ConfigService
	if err := svc.SettingService.SaveConfig(db, json.RawMessage(named)); err != nil {
		t.Fatal(err)
	}
	var stored model.Setting
	if err := db.First(&stored, "key = ?", "config").Error; err != nil || !strings.Contains(stored.Value, "Inspect") {
		t.Fatal("rule name not stored", err)
	}
	for _, next := range []string{base, strings.Replace(named, "Inspect", "Inspect traffic", 1)} {
		if !ruleNamesOnly(db, json.RawMessage(next)) {
			t.Fatal("cosmetic change would interrupt connections")
		}
	}
	if ruleNamesOnly(db, json.RawMessage(strings.Replace(named, "sniff", "hijack-dns", 1))) {
		t.Fatal("real edit treated as cosmetic")
	}
	raw, err := svc.buildConfig(db, stored.Value)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(*raw), "_xsName") {
		t.Fatal("name leaked into core config")
	}
	var cfg SingBoxConfig
	if err = json.Unmarshal(*raw, &cfg); err != nil {
		t.Fatal(err)
	}
	var sections map[string]json.RawMessage
	if err = json.Unmarshal([]byte(base), &sections); err != nil {
		t.Fatal(err)
	}
	for name, section := range map[string]json.RawMessage{"route": cfg.Route, "dns": cfg.Dns} {
		var got, want any
		if json.Unmarshal(section, &got) != nil || json.Unmarshal(sections[name], &want) != nil {
			t.Fatal("invalid section", name)
		}
		a, _ := json.Marshal(got)
		b, _ := json.Marshal(want)
		if string(a) != string(b) {
			t.Fatalf("%s changed: %s vs %s", name, a, b)
		}
	}
}
