package sub

import "fmt"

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
