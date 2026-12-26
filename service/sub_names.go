package service

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

type NameRule struct {
	Scope    string `json:"scope"`
	Key      string `json:"key"`
	Template string `json:"template"`
}
type NodeNames struct {
	Template  string     `json:"template"`
	Overrides []NameRule `json:"overrides"`
}

var NameVariable = regexp.MustCompile(`\{(USERNAME|GROUP|REMARK|INBOUND|PROTOCOL|INDEX|REMAINING|EXPIRY)\}`)

func ParseNodeNames(raw string) (NodeNames, error) {
	var n NodeNames
	if raw == "" {
		return n, nil
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.DisallowUnknownFields()
	if len(raw) > 65536 || !json.Valid([]byte(raw)) || decoder.Decode(&n) != nil || len(n.Overrides) > 128 {
		return NodeNames{}, fmt.Errorf("invalid subscription name settings")
	}
	valid := func(s string) bool {
		return len([]rune(s)) <= 160 && strings.IndexFunc(s, unicode.IsControl) < 0 && NameVariable.MatchString(s) && !strings.ContainsAny(NameVariable.ReplaceAllString(s, ""), "{}")
	}
	if n.Template != "" && !valid(n.Template) {
		return NodeNames{}, fmt.Errorf("invalid subscription name template")
	}
	seen := map[[2]string]bool{}
	for _, r := range n.Overrides {
		key := [2]string{r.Scope, r.Key}
		if (r.Scope != "inbound" && r.Scope != "group") || seen[key] || strings.TrimSpace(r.Key) == "" || !valid(r.Template) {
			return NodeNames{}, fmt.Errorf("invalid or duplicate subscription name override")
		}
		seen[key] = true
	}
	return n, nil
}

func (s *SettingService) NodeNames() NodeNames {
	raw, _ := s.getString("subNames")
	n, _ := ParseNodeNames(raw)
	return n
}
func (n NodeNames) Match(group, tag string) string {
	pattern := n.Template
	for _, r := range n.Overrides {
		if r.Scope == "inbound" && r.Key == tag {
			return r.Template
		}
		if r.Scope == "group" && r.Key == group {
			pattern = r.Template
		}
	}
	return pattern
}
