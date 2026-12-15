package sub

import (
	"encoding/json"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/service"
	"slices"
)

// Summarize the local export without returning credentials, fetching external
// subscription URLs, or reserving hardware slots for the admin's browser.
func Preview(c *model.Client, app service.App, rows []model.Inbound) map[string]string {
	result := map[string]string{}
	var links []Link
	_ = json.Unmarshal(c.Links, &links)
	for _, r := range rows {
		reason := "included"
		switch {
		case !r.Enable:
			reason = "inactive"
		case !service.Matches(app, r):
			reason = "unsupported"
		case app.Format == "json" || app.Format == "hiddify" || app.Format == "clash":
			var outbound map[string]any
			if json.Unmarshal(r.OutJson, &outbound) != nil || outbound["type"] == nil {
				reason = "missing"
			} else if _, realm := outbound["realm"]; realm && app.Format == "clash" {
				reason = "unsupported"
			}
		default:
			if !slices.ContainsFunc(links, func(l Link) bool {
				return l.Type == "local" && l.Remark == r.Tag && l.Uri != "" && (app.Format != "happ" || len(happLinks([]string{l.Uri})) > 0)
			}) {
				reason = "missing"
			}
		}
		result[r.Tag] = reason
	}
	return result
}

func protocolAllowed(scope []string, proto string) bool {
	switch proto {
	case "ss":
		proto = "shadowsocks"
	case "hy2":
		proto = "hysteria2"
	case "socks5":
		proto = "socks"
	case "https":
		proto = "http"
	}
	return len(scope) == 0 || slices.Contains(scope, proto) || (proto == "http" || proto == "socks") && slices.Contains(scope, "mixed")
}
func filterRows(rows []*model.Inbound, scope []string) []*model.Inbound {
	return slices.DeleteFunc(rows, func(r *model.Inbound) bool { return !protocolAllowed(scope, r.Type) })
}
func filterExternal(rows []map[string]any, tags []string, scope []string) ([]map[string]any, []string) {
	if len(scope) == 0 {
		return rows, tags
	}
	n := 0
	for i, r := range rows {
		proto, _ := r["type"].(string)
		if protocolAllowed(scope, proto) {
			rows[n], tags[n] = r, tags[i]
			n++
		}
	}
	return rows[:n], tags[:n]
}
