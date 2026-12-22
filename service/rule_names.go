package service

import (
	"bytes"
	"encoding/json"
	"reflect"

	"gorm.io/gorm"
)

// A label change alone must not replace the live DNS cache or routing tables.
// Compare within the write transaction, retaining exact numbers and array order.
func ruleNameOnly(tx *gorm.DB, obj, act string, data json.RawMessage) bool {
	if act != "edit" || (obj != "rules" && obj != "dnsrules") {
		return false
	}
	var in ruleInput
	if json.Unmarshal(data, &in) != nil || in.Id == 0 {
		return false
	}
	table := routeRuleTable
	if obj == "dnsrules" {
		table = dnsRuleTable
	}
	var row ruleRow
	if tx.Table(table.table).Select("rule").Where("id = ?", in.Id).Take(&row).Error != nil {
		return false
	}
	decode := func(raw json.RawMessage) (any, error) {
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		var value any
		err := dec.Decode(&value)
		return value, err
	}
	a, errA := decode(row.Rule)
	b, errB := decode(in.Rule)
	return errA == nil && errB == nil && reflect.DeepEqual(a, b)
}
