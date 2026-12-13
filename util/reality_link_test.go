package util

import (
	"net/url"
	"testing"
)

func TestVLESSRealityTCPExport(t *testing.T) {
	tls := map[string]any{"enabled": true, "server_name": "example.org", "reality": map[string]any{"enabled": true, "public_key": "key", "short_id": "abcd"}, "utls": map[string]any{"enabled": true, "fingerprint": "chrome"}}
	links := vlessLink(map[string]any{"uuid": "test", "flow": "xtls-rprx-vision"}, nil, []map[string]any{{"server": "192.0.2.1", "server_port": 443.0, "tls": tls}})
	if len(links) != 1 {
		t.Fatalf("expected one link, got %d", len(links))
	}
	u, err := url.Parse(links[0])
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range map[string]string{"type": "tcp", "security": "reality", "flow": "xtls-rprx-vision", "sni": "example.org", "pbk": "key", "sid": "abcd", "fp": "chrome"} {
		if u.Query().Get(k) != v {
			t.Errorf("%s: expected %q, got %q", k, v, u.Query().Get(k))
		}
	}
}
