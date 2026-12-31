package xhttp

import (
	"context"
	"encoding/json"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestPacketWindow(t *testing.T) {
	s := &Server{sessions: make(map[string]*session), options: &V2RayXHTTPOptions{}}
	s.options.ScMaxBufferedPosts = 3
	if s.enqueue("unknown", 3, []byte("x")) || len(s.sessions) != 0 {
		t.Fatal("invalid sequence allocated a session")
	}
	if !s.enqueue("abc", 1, []byte("b")) || s.enqueue("abc", 1, []byte("x")) || !s.enqueue("abc", 0, []byte("a")) {
		t.Fatal("sequence admission")
	}
	q := s.claim("abc", true, false)
	if q == nil {
		t.Fatal("GET could not join early POSTs")
	}
	defer s.drop(q)
	if s.claim("abc", true, false) != nil || s.claim("abc", false, true) != nil {
		t.Fatal("allowed duplicate download or mixed upload modes")
	}
	if s.enqueue("abc", 0, []byte("c")) {
		t.Fatal("accepted duplicate in-flight POST")
	}
	q.app.SetReadDeadline(time.Now().Add(time.Second))
	buf := make([]byte, 2)
	if _, err := io.ReadFull(q.app, buf); err != nil || string(buf) != "ab" {
		t.Fatalf("out of order %s %v", buf, err)
	}
	s.drop(q)
	if len(s.sessions) != 0 || s.buffered != 0 {
		t.Fatal("closed queue leaked memory")
	}
}
func TestTrustBoundary(t *testing.T) {
	r := httptest.NewRequest("GET", "http://test/", nil)
	r.RemoteAddr = "192.0.2.1:2000"
	r.Header.Add("X-Forwarded-For", "203.0.113.1, 198.51.100.1")
	r.Header.Add("X-Forwarded-For", "192.0.2.2")
	s := &Server{options: &V2RayXHTTPOptions{}}
	if s.source(r).Addr.String() != "192.0.2.1" {
		t.Fatal("untrusted header replaced socket IP")
	}
	s.options.TrustedProxies = []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")}
	if s.source(r).Addr.String() != "198.51.100.1" {
		t.Fatal("trusted a forged IP beyond the proxy chain")
	}
	r.Header.Set("X-Forwarded-For", "203.0.113.2, invalid")
	if s.source(r).Addr.String() != "192.0.2.1" {
		t.Fatal("skipped invalid proxy hop")
	}
}
func TestBadSettings(t *testing.T) {
	for _, v := range []string{`"mode":"invalid"`, `"x_padding_bytes":"200-100"`, `"x_padding_bytes":999999`, `"sc_max_buffered_posts":-1`, `"headers":{"Host":"wrong"}`, `"trusted_proxies":["0.0.0.0/0"]`, `"client_ip_header":"X-Test"`, `"unsupported":true`} {
		var tr Transport
		if err := json.Unmarshal([]byte(`{"type":"xhttp",`+v+"}"), &tr); err == nil {
			t.Errorf("accepted %s", v)
		}
	}
}

type halfEcho struct{}

func (halfEcho) NewConnectionEx(_ context.Context, c net.Conn, _, _ M.Socksaddr, done N.CloseHandlerFunc) {
	defer done(nil)
	b, err := io.ReadAll(c)
	if err == nil {
		c.Write(b)
	}
}
func TestStreamOneHalfClose(t *testing.T) {
	var o V2RayXHTTPOptions
	if err := json.Unmarshal([]byte(`{"mode":"stream-one"}`), &o); err != nil {
		t.Fatal(err)
	}
	s, err := NewServer(t.Context(), nil, o, nil, halfEcho{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	srv := httptest.NewServer(s)
	defer srv.Close()
	req, err := http.NewRequestWithContext(t.Context(), "POST", srv.URL+"/", strings.NewReader("request ended"))
	if err != nil {
		t.Fatal(err)
	}
	FillStreamRequest(req, "", "", &o.V2RayXHTTPBaseOptions)
	cl := srv.Client()
	cl.Timeout = 3 * time.Second
	resp, err := cl.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil || string(b) != "request ended" {
		t.Fatalf("response after upload EOF: %v %q", err, b)
	}
}

func TestPacketBodyOwnership(t *testing.T) {
	req := httptest.NewRequest("POST", "http://example.test/", nil)
	data := []byte("first")
	if err := FillPacketRequest(req, "session", "0", data, &V2RayXHTTPBaseOptions{}); err != nil {
		t.Fatal(err)
	}
	copy(data, "other")
	if b, err := io.ReadAll(req.Body); err != nil || string(b) != "first" {
		t.Fatal("packet body changed when upload buffer was reused", err)
	}
}
