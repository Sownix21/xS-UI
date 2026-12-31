package util

import (
	"encoding/base64"
	"testing"
)

func TestImplicitPortKeepsServer(t *testing.T) {
	for _, scheme := range []string{"vless", "trojan", "hysteria", "hy2", "anytls", "tuic", "ss", "naive+https", "naive+quic", "http2"} {
		for _, host := range []string{"node.example", "[2001:db8::1]"} {
			addr := "alice:secret@" + host
			if scheme == "http2" {
				addr = base64.StdEncoding.EncodeToString([]byte(addr))
			}
			out, _, err := GetOutbound(scheme+"://"+addr+"/?security=tls#node", 0)
			want := host
			if host[0] == '[' {
				want = host[1 : len(host)-1]
			}
			if err != nil || (*out)["server"] != want || (*out)["server_port"] != 443 {
				t.Errorf("%s %s: %v %v", scheme, host, out, err)
			}
		}
	}
}
func TestHysteria2Credentials(t *testing.T) {
	for _, scheme := range []string{"hy2", "hysteria2"} {
		for auth, want := range map[string]string{"name:secret": "name:secret", "pass": "pass", "user:": "user:", "u%40x:p%3A%2F%40": "u@x:p:/@", "a:b:c": "a:b:c"} {
			out, _, err := GetOutbound(scheme+"://"+auth+"@node.example:4443", 0)
			if err != nil || (*out)["password"] != want || (*out)["server_port"] != 4443 {
				t.Errorf("%s %s: %v %v", scheme, auth, out, err)
			}
		}
	}
}
