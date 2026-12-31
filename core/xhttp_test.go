package core

import (
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"github.com/Sownix21/xS-UI/core/manager"
	"strings"

	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestXHTTPInterop(t *testing.T) {
	const id = "6efeb36c-6e91-44c4-bd3f-4bf8dc6c0389"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err == nil {
			w.Write(data)
		}
	}))
	defer srv.Close()
	ts := httptest.NewTLSServer(nil)
	cert := ts.TLS.Certificates[0]
	ts.Close()
	key, err := x509.MarshalPKCS8PrivateKey(cert.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	pemString := func(typ string, b []byte) string {
		raw, _ := json.Marshal(string(pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: b})))
		return string(raw)
	}
	for _, peer := range []string{"panel", "vmess", "trojan", "h2", "h3", "ws", "xray-client", "xray-server"} {
		modes := []string{"packet-up", "stream-up", "stream-one"}
		if peer == "ws" {
			modes = []string{"standard"}
		} else if !strings.HasPrefix(peer, "xray") {
			modes = append(modes, "auto")
		}
		for _, mode := range modes {
			t.Run(peer+"/"+mode, func(t *testing.T) {
				exe := os.Getenv("XS_XRAY_TEST")
				if strings.HasPrefix(peer, "xray") && exe == "" {
					t.Skip("set XS_XRAY_TEST to a local Xray executable")
				}
				server, proxy := freePort(t), freePort(t)
				tr := fmt.Sprintf(`{"type":"xhttp","path":"/panel","mode":"%s","host":"test.example"}`, mode)
				if peer == "ws" {
					tr = `{"type":"ws","path":"/panel"}`
				}
				in := fmt.Sprintf(`{"type":"vless","tag":"server","listen":"127.0.0.1","listen_port":%d,"users":[{"name":"demo","uuid":"%s"}],"transport":%s}`, server, id, tr)
				out := fmt.Sprintf(`{"type":"vless","tag":"client","server":"127.0.0.1","server_port":%d,"uuid":"%s","transport":%s}`, server, id, tr)
				if peer == "trojan" || peer == "vmess" {
					in = strings.Replace(in, "vless", peer, 1)
					out = strings.Replace(out, "vless", peer, 1)
					if peer == "trojan" {
						in = strings.Replace(in, "uuid", "password", 1)
						out = strings.Replace(out, "uuid", "password", 1)
					}
				}
				if peer == "h2" || peer == "h3" || peer == "trojan" {
					alpn := "h2"
					if peer == "h3" {
						alpn = peer
					}
					in = in[:len(in)-1] + fmt.Sprintf(`,"tls":{"enabled":true,"alpn":["%s"],"certificate":[%s],"key":[%s]}}`, alpn, pemString("CERTIFICATE", cert.Certificate[0]), pemString("PRIVATE KEY", key))
					out = out[:len(out)-1] + fmt.Sprintf(`,"tls":{"enabled":true,"server_name":"example.com","alpn":["%s"],"certificate":[%s]}}`, alpn, pemString("CERTIFICATE", cert.Certificate[0]))
				}
				mixed := fmt.Sprintf(`{"type":"mixed","tag":"proxy","listen":"127.0.0.1","listen_port":%d}`, proxy)
				direct := `{"type":"direct","tag":"direct"}`
				route := `{"rules":[{"inbound":["proxy"],"outbound":"client"}],"final":"direct"}`
				cfg := fmt.Sprintf(`{"inbounds":[%s,%s],"outbounds":[%s,%s],"route":%s}`, mixed, in, out, direct, route)
				if strings.HasPrefix(peer, "xray") {
					stream := fmt.Sprintf(`{"network":"xhttp","xhttpSettings":{"host":"test.example","path":"/panel","mode":"%s"}}`, mode)
					var xc string
					if peer == "xray-client" {
						cfg = fmt.Sprintf(`{"inbounds":[%s],"outbounds":[%s]}`, in, direct)
						xc = fmt.Sprintf(`{"inbounds":[{"listen":"127.0.0.1","port":%d,"protocol":"socks","settings":{"auth":"noauth"}}],"outbounds":[{"protocol":"vless","settings":{"address":"127.0.0.1","port":%d,"id":"%s","encryption":"none"},"streamSettings":%s}]}`, proxy, server, id, stream)
					} else {
						relay := freePort(t)
						cfg = fmt.Sprintf(`{"inbounds":[%s,{"type":"mixed","tag":"relay","listen":"127.0.0.1","listen_port":%d}],"outbounds":[%s,%s],"route":%s}`, mixed, relay, out, direct, route)
						xc = fmt.Sprintf(`{"inbounds":[{"listen":"127.0.0.1","port":%d,"protocol":"vless","settings":{"decryption":"none","clients":[{"id":"%s"}]},"streamSettings":%s}],"outbounds":[{"protocol":"socks","settings":{"address":"127.0.0.1","port":%d}}]}`, server, id, stream, relay)
					}
					p := filepath.Join(t.TempDir(), "test.json")
					if err := os.WriteFile(p, []byte(xc), 0600); err != nil {
						t.Fatal(err)
					}
					cmd := exec.Command(exe, "run", "-c", p)
					var logs bytes.Buffer
					cmd.Stdout = &logs
					cmd.Stderr = &logs
					if err := cmd.Start(); err != nil {
						t.Fatal(err)
					}
					defer func() {
						cmd.Process.Kill()
						cmd.Wait()
						if t.Failed() {
							t.Log(logs.String())
						}
					}()
					port := server
					if peer == "xray-client" {
						port = proxy
					}
					for until := time.Now().Add(4 * time.Second); !portBound(port) && time.Now().Before(until); {
						time.Sleep(25 * time.Millisecond)
					}
				}
				core := NewCore()
				if err := core.StartWithLimits([]byte(cfg), map[string]manager.ClientLimit{"demo": {IPs: 1, Connections: 1}}); err != nil {
					t.Fatal(err)
				}
				defer core.Stop()
				u, _ := url.Parse(fmt.Sprintf("socks5://127.0.0.1:%d", proxy))
				cl := http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(u)}, Timeout: 6 * time.Second}
				defer cl.CloseIdleConnections()
				data := bytes.Repeat([]byte("XHTTP-loopback"), 8192)
				resp, err := cl.Post(srv.URL, "application/octet-stream", bytes.NewReader(data))
				if err != nil {
					t.Fatal(err)
				}
				defer resp.Body.Close()
				got, err := io.ReadAll(resp.Body)
				if err != nil || !bytes.Equal(got, data) {
					t.Fatalf("received %d of %d bytes: %v", len(got), len(data), err)
				}
				if peer != "xray-server" {
					box := core.GetInstance()
					if got := box.ClientIPs("demo"); got.Slots != 1 || len(got.Active) != 1 || !got.Active[0].IsLoopback() {
						t.Fatalf("IP tracking: %+v", got)
					}
					cl.CloseIdleConnections()
					for until := time.Now().Add(2 * time.Second); box.ActiveConnections()["demo"] != 0 && time.Now().Before(until); {
						time.Sleep(10 * time.Millisecond)
					}
					if got := box.ClientIPs("demo"); got.Slots != 0 {
						t.Errorf("IP still reserved after disconnect: %+v", got)
					}
				}
			})
		}
	}
}
