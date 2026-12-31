package forward

import (
	"bufio"
	"context"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/Sownix21/xS-UI/core/protocol/forward/internal/mtg/essentials"
	"github.com/Sownix21/xS-UI/core/protocol/forward/internal/mtg/obfuscation"
	"github.com/Sownix21/xS-UI/core/protocol/forward/internal/mtg/tls"
	"github.com/Sownix21/xS-UI/core/protocol/forward/internal/mtg/tls/fake"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/log"
	M "github.com/sagernet/sing/common/metadata"
)

type telegram struct {
	host  string
	auto  bool
	idle  time.Duration
	mu    sync.Mutex
	seen  map[[32]byte]time.Time
	sweep time.Time
	cdn   string
}

func mtKey(s string) []byte {
	k, err := hex.DecodeString(s)
	if err != nil || len(k) != 16 || [16]byte(k) == [16]byte{} {
		return nil
	}
	return k
}
func newMT(ctx context.Context, r adapter.Router, l log.ContextLogger, tag string, o MTOptions) (adapter.Inbound, error) {
	if !M.IsDomainName(o.ServerName) || !strings.Contains(o.ServerName, ".") {
		return nil, errors.New("MTProxy needs a DNS hostname")
	}
	if o.IdleSeconds == 0 {
		o.IdleSeconds = 300
	}
	if o.IdleSeconds < 30 || o.IdleSeconds > 86400 {
		return nil, errors.New("MTProxy idle timeout must be 30–86400 seconds")
	}
	h := create(ctx, r, l, tag, "mtproxy", o.ListenOptions)
	h.mt = telegram{host: o.ServerName, auto: o.AutoUpdate, idle: time.Duration(o.IdleSeconds) * time.Second, seen: make(map[[32]byte]time.Time)}
	h.UpdateUsers(o.Users)
	return h, nil
}

const skew = 2 * time.Minute

func (m *telegram) fresh(id [32]byte) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	if now.After(m.sweep) {
		for k, t := range m.seen {
			if t.Before(now) {
				delete(m.seen, k)
			}
		}
		m.sweep = now.Add(10 * time.Second)
	}
	if _, ok := m.seen[id]; ok || len(m.seen) >= 65536 {
		return false
	}
	m.seen[id] = now.Add(2 * skew)
	return true
}

// Only accept the CDN entry used by mtg-multi. The standard DC list
// remains local. No inbound can provide its own URL or dial target.
func (m *telegram) refresh(ctx context.Context) {
	cl := http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		req, _ := http.NewRequestWithContext(ctx, "GET", "https://core.telegram.org/getProxyConfig", nil)
		if res, err := cl.Do(req); err == nil {
			if res.StatusCode == 200 {
				if addr := cdnAddress(res.Body); addr != "" {
					m.mu.Lock()
					m.cdn = addr
					m.mu.Unlock()
				}
			}
			res.Body.Close()
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
func cdnAddress(r io.Reader) string {
	sc := bufio.NewScanner(io.LimitReader(r, 128<<10))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) != 3 || f[0] != "proxy_for" || f[1] != "203" {
			continue
		}
		addr, err := netip.ParseAddrPort(strings.TrimSuffix(f[2], ";"))
		if err == nil && addr.Port() == 443 && addr.Addr().Is4() && addr.Addr().IsGlobalUnicast() && !addr.Addr().IsPrivate() {
			return addr.String()
		}
	}
	return ""
}
func (m *telegram) destination(dc int) string {
	if dc == 203 {
		m.mu.Lock()
		addr := m.cdn
		m.mu.Unlock()
		if addr != "" {
			return addr
		}
	}
	if addrs := essentials.TelegramCoreAddresses[dc]; len(addrs) > 0 {
		return addrs[0]
	}
	return ""
}

func (h *Inbound) serveMT(ctx context.Context, c net.Conn, meta adapter.InboundContext, a *accounts, accept func(string) bool) {
	hello, err := fake.ReadClientHelloMulti(c, a.keys, []string{h.mt.host}, skew)
	if err != nil || !h.mt.fresh(hello.Hello.Random) {
		return
	}
	key := a.keys[hello.MatchedIndex]
	if fake.SendServerHello(c, key, hello.Hello, fake.NoiseParams{}) != nil {
		return
	}
	clientTLS := tls.New(essentials.WrapNetConn(c), true, true)
	dc, client, err := (obfuscation.Obfuscator{Secret: key}).ReadHandshake(clientTLS)
	if err != nil {
		return
	}
	target := h.mt.destination(dc)
	meta.User = a.names[hello.MatchedIndex]
	if target == "" || !accept(meta.User) {
		return
	}
	meta.Destination = M.ParseSocksaddr(target)
	// Route one stream through the panel. No direct outbound dial or
	// unauthenticated fallback. The router owns the opposite end of the pipe.
	local, up := net.Pipe()
	defer local.Close()
	defer up.Close()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go h.router.RouteConnectionEx(ctx, up, meta, func(error) { up.Close() })
	local.SetDeadline(time.Now().Add(12 * time.Second))
	server, err := (obfuscation.Obfuscator{}).SendHandshake(essentials.WrapNetConn(local), dc)
	if err != nil {
		return
	}
	relay(client, server, h.mt.idle)
}

type activeStream struct {
	net.Conn
	peer net.Conn
	idle time.Duration
}

func (s activeStream) Read(b []byte) (int, error) {
	n, err := s.Conn.Read(b)
	if n > 0 {
		until := time.Now().Add(s.idle)
		s.Conn.SetDeadline(until)
		s.peer.SetDeadline(until)
	}
	return n, err
}
func relay(a, b net.Conn, idle time.Duration) {
	until := time.Now().Add(idle)
	a.SetDeadline(until)
	b.SetDeadline(until)
	finished := make(chan struct{}, 2)
	pump := func(dst, src net.Conn) {
		io.Copy(dst, activeStream{src, dst, idle})
		finished <- struct{}{}
	}
	go pump(b, a)
	go pump(a, b)
	<-finished
	// Allow a final queued reply without waiting a whole idle interval.
	select {
	case <-finished:
		return
	case <-time.After(750 * time.Millisecond):
	}
	a.Close()
	b.Close()
	<-finished
}
