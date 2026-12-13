package sub

import (
	"reflect"
	"testing"
)

func TestSubscriptionRuleOrder(t *testing.T) {
	route := func(tags ...any) any {
		return map[string]any{"action": "route", "outbound": "direct", "rule_set": tags}
	}
	reject := func(tags ...any) any { return map[string]any{"action": "reject", "rule_set": tags} }
	custom := map[string]any{"action": "reject", "rule_set": []any{"geoip-private"}, "port": 443}
	mixed := route("geoip-ir", "geosite-ir")
	actual := orderSubscriptionSelectors([]any{mixed, reject("geosite-ads", "geoip-cn"), custom, route("geosite-other")})
	want := []any{route("geosite-ir"), reject("geosite-ads"), route("geoip-ir"), reject("geoip-cn"), custom, route("geosite-other")}
	if !reflect.DeepEqual(actual, want) || !reflect.DeepEqual(mixed, route("geoip-ir", "geosite-ir")) {
		t.Fatalf("incorrect order or template mutation: %v", actual)
	}
}
