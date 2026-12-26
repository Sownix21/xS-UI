package sub

import (
	"slices"
	"testing"
)

func TestNativeAgentVersion(t *testing.T) {
	for ua, want := range map[string]int{"SFA/1.14.11 (Android)": 14, "sing-box/1.15.0-beta.6": 15, "SFM 1.13": 13, "SFI/v1.12.0": 12, "SFT/1.14.1": 14, "HiddifyNext/2.5 (sing-box/1.15.0)": 0, "unknown": 0, "SFA/1.15broken": 0} {
		if got := singVersion(ua); got != want {
			t.Errorf("%s: %d", ua, got)
		}
	}
}
func TestNativeTLSVersion(t *testing.T) {
	for _, v := range []int{0, 13, 14, 15} {
		tls := map[string]any{"fragment": true, "certificate_public_key_sha256": "pin"}
		record := map[string]any{"record_fragment": true}
		nodes := []map[string]any{{"tls": tls}, {"tls": record}}
		tags := []string{"one", "two"}
		if err := versionedNodes(v, &nodes, &tags); err != nil {
			t.Fatal(err)
		}
		if tls["certificate_public_key_sha256"] != "pin" {
			t.Fatal(tls)
		}
		if v == 15 {
			if tls["fragment"] != "segment" || record["fragment"] != "record" || record["record_fragment"] != nil {
				t.Fatal(tls, record)
			}
		} else if tls["fragment"] != true || record["record_fragment"] != true {
			t.Fatal(tls, record)
		}
	}
}
func TestLegacyNodes(t *testing.T) {
	nodes := []map[string]any{{"type": "hysteria2", "realm": map[string]any{}}, {"type": "hysteria2", "obfs": map[string]any{"type": "gecko"}}, {"type": "vless", "tag": "ok"}}
	tags := []string{"one", "two", "ok"}
	if err := versionedNodes(13, &nodes, &tags); err != nil || len(nodes) != 1 || nodes[0]["tag"] != "ok" || !slices.Equal(tags, []string{"ok"}) {
		t.Fatal(err, nodes, tags)
	}
	nodes[0] = map[string]any{"type": "hysteria2", "realm": map[string]any{}}
	if versionedNodes(13, &nodes, &tags) == nil {
		t.Fatal("empty selector")
	}
}
func TestLegacyDownloads(t *testing.T) {
	for _, header := range []bool{false, true} {
		client := map[string]any{"tag": "remote", "detour": "proxy"}
		if header {
			client["headers"] = map[string]any{"X-Test": "test"}
		}
		rule := map[string]any{"type": "remote", "http_client": "remote"}
		route := map[string]any{"rule_set": []any{rule}, "default_http_client": "remote"}
		profile := map[string]any{"route": route, "http_clients": []any{client}}
		err := legacyDownloads(profile)
		if (err != nil) != header {
			t.Fatal(err)
		}
		if !header && (rule["download_detour"] != "proxy" || rule["http_client"] != nil || profile["http_clients"] != nil || route["default_http_client"] != nil) {
			t.Fatal(profile)
		}
	}
}
