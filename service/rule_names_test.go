package service

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Sownix21/xS-UI/cmd/migration"
	"github.com/Sownix21/xS-UI/database/model"
)

func TestPanelRuleNames(t *testing.T) {
	db := clientTestDB(t)
	const named = `{"route":{"rules":[{"_xsName":"Inspect","action":"sniff"},{"action":"reject","_xsName":"Block","type":"logical","mode":"and","rules":[{"domain":"example.org"}]}]},"dns":{"rules":[{"_xsName":"Local","server":"local","domain":"example.org"}]}}`
	if err := db.Create(&model.Setting{Key: "config", Value: named}).Error; err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := db.Transaction(migration.MoveRouting); err != nil {
			t.Fatal(err)
		}
	}
	for obj, table := range map[string]ruleTable{"rules": routeRuleTable, "dnsrules": dnsRuleTable} {
		rows, err := table.list(db)
		if err != nil {
			t.Fatal(err)
		}
		if obj == "rules" && (len(rows) != 2 || rows[0].Name != "Inspect" || rows[1].Name != "Block") {
			t.Fatalf("route labels or order lost: %v", rows)
		}
		if obj == "dnsrules" && (len(rows) != 1 || rows[0].Name != "Local") {
			t.Fatalf("DNS label lost: %v", rows)
		}
		request := ruleInput{Id: rows[0].Id, Name: "Renamed", Rule: rows[0].Rule}
		data, _ := json.Marshal(request)
		if !ruleNameOnly(db, obj, "edit", data) {
			t.Fatalf("%s rename would reload", obj)
		}
		request.Rule = json.RawMessage(`{"action":"reject"}`)
		changed, _ := json.Marshal(request)
		if ruleNameOnly(db, obj, "edit", changed) {
			t.Fatalf("%s change treated as rename", obj)
		}
	}
	raw, err := (&ConfigService{}).buildConfig(db, "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(*raw), "_xsName") || strings.Contains(string(*raw), "Inspect") || !strings.Contains(string(*raw), "sniff") || !strings.Contains(string(*raw), "local") || !strings.Contains(string(*raw), "logical") {
		t.Fatalf("unexpected generated config: %s", *raw)
	}
}
