package service

import (
	"bytes"
	"encoding/json"
	"reflect"

	"github.com/Sownix21/xS-UI/database/model"
	"gorm.io/gorm"
)

// Names travel with their rule through reordering, edits and backups. Only
// strip our reserved field on rule objects. Never strip unknown core options.
func stripRuleNames(block map[string]any) bool {
	rules, _ := block["rules"].([]any)
	changed := false
	for _, v := range rules {
		rule, _ := v.(map[string]any)
		if _, ok := rule["_xsName"]; ok {
			delete(rule, "_xsName")
			changed = true
		}
	}
	return changed
}

// Keep numeric values exact even when a rule contains a large integer.
func decodeBlock(raw []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var fields map[string]any
	err := dec.Decode(&fields)
	return fields, err
}

func removeRuleNames(section *json.RawMessage) error {
	if len(*section) == 0 {
		return nil
	}
	fields, err := decodeBlock(*section)
	if err != nil {
		return err
	}
	if stripRuleNames(fields) {
		*section, err = json.Marshal(fields)
	}
	return err
}

// A cosmetic edit must not interrupt active connections. Compare the entire
// base config, preserving rule order and exact numeric values.
func ruleNamesOnly(tx *gorm.DB, next json.RawMessage) bool {
	var previous model.Setting
	if tx.Where("key = ?", "config").Limit(1).Find(&previous).Error != nil {
		return false
	}
	if previous.Id == 0 {
		previous.Value = defaultValueMap["config"]
	}
	old, err := decodeBlock([]byte(previous.Value))
	if err != nil {
		return false
	}
	current, err := decodeBlock(next)
	if err != nil {
		return false
	}
	named := false
	for _, cfg := range []map[string]any{old, current} {
		for _, section := range []string{"route", "dns"} {
			block, _ := cfg[section].(map[string]any)
			if stripRuleNames(block) {
				named = true
			}
		}
	}
	return named && reflect.DeepEqual(old, current)
}
