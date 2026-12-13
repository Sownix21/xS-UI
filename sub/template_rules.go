package sub

import (
	"fmt"
	"maps"
	"strings"
)

// Older templates may combine domain and IP sets. Split only panel-style
// selectors, without crossing a custom rule or rewriting stored JSON.
func orderSubscriptionSelectors(rules []any) []any {
	out := make([]any, 0, len(rules))
	var ip []any
	for _, raw := range rules {
		r, _ := raw.(map[string]any)
		tags, _ := r["rule_set"].([]any)
		simple := len(r) == 2 && r["action"] == "reject" || len(r) == 3 && r["action"] == "route" && (r["outbound"] == "proxy" || r["outbound"] == "direct")
		var sites, addresses []any
		for _, tag := range tags {
			name, ok := tag.(string)
			if !ok {
				simple = false
				break
			}
			if strings.HasPrefix(name, "geoip-") {
				addresses = append(addresses, name)
			} else {
				sites = append(sites, name)
			}
		}
		if !simple || len(tags) == 0 {
			out = append(out, ip...)
			ip = nil
			out = append(out, raw)
			continue
		}
		if len(sites) > 0 {
			domain := maps.Clone(r)
			domain["rule_set"] = sites
			out = append(out, domain)
		}
		if len(addresses) > 0 {
			address := maps.Clone(r)
			address["rule_set"] = addresses
			ip = append(ip, address)
		}
	}
	return append(out, ip...)
}

func validateTemplateRuleSets(route map[string]any, dns any) error {
	known := make(map[string]bool)
	sets, _ := route["rule_set"].([]any)
	for _, raw := range sets {
		set, _ := raw.(map[string]any)
		tag, _ := set["tag"].(string)
		if tag != "" {
			known[tag] = true
		}
	}
	var check func(any) error
	check = func(list any) error {
		rules, _ := list.([]any)
		for _, raw := range rules {
			rule, _ := raw.(map[string]any)
			if value, ok := rule["rule_set"]; ok {
				refs, ok := value.([]any)
				if !ok {
					refs = []any{value}
				}
				for _, ref := range refs {
					tag, ok := ref.(string)
					if !ok || !known[tag] {
						return fmt.Errorf("subscription template refers to undefined rule set %q", ref)
					}
				}
			}
			if err := check(rule["rules"]); err != nil {
				return err
			}
		}
		return nil
	}
	if err := check(route["rules"]); err != nil {
		return err
	}
	d, _ := dns.(map[string]any)
	return check(d["rules"])
}
