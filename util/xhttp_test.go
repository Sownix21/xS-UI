package util

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestXHTTPShareLinks(t *testing.T) {
	in := map[string]any{"transport": map[string]any{
		"type": "xhttp", "mode": "packet-up", "path": "/a?b=test", "host": "test.example", "x_padding_bytes": "120-300",
		"trusted_proxies": []string{"192.0.2.0/24"}, "client_ip_header": "Custom-Secret", "server_max_header_bytes": 131072,
		"xmux": map[string]any{"max_connections": float64(3)},
	}}
	u := map[string]any{"uuid": "6efeb36c-6e91-44c4-bd3f-4bf8dc6c0389", "password": "demo", "flow": "xtls-rprx-vision"}
	addresses := []map[string]any{{"server": "192.0.2.1", "server_port": float64(443), "remark": "test", "tls": map[string]any{"enabled": true, "server_name": "test.example"}}}
	for _, links := range [][]string{vlessLink(u, in, addresses), vmessLink(u, in, addresses), trojanLink(u, in, addresses)} {
		if len(links) != 1 {
			t.Fatal(links)
		}
		ob, _, err := GetOutbound(links[0], 0)
		if err != nil || ob == nil {
			t.Fatal(err)
		}
		tr, ok := (*ob)["transport"].(map[string]any)
		if !ok || tr["type"] != "xhttp" || tr["host"] != "test.example" || tr["mode"] != "packet-up" || tr["path"] != "/a?b=test" || tr["x_padding_bytes"] != "120-300" || tr["xmux"] == nil || (*ob)["flow"] == "xtls-rprx-vision" {
			t.Errorf("round trip: %v", ob)
		}
		if strings.Contains(links[0], "Custom-Secret") || strings.Contains(links[0], "trusted_proxies") {
			t.Fatal("shared server settings")
		}
	}
	b, _ := json.Marshal(peerTransport(in["transport"]))
	if strings.Contains(string(b), "Custom-Secret") || strings.Contains(string(b), "trusted_proxies") || strings.Contains(string(b), "server_max_header_bytes") {
		t.Fatal("server settings in outbound")
	}
}
