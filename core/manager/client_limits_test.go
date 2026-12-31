package manager

import (
	"context"
	"errors"
	"io"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sagernet/sing-box/adapter"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

func (l *ClientLimits) admit(user string, ip netip.Addr, _ N.CloseHandlerFunc) (N.CloseHandlerFunc, bool) {
	release, _, ok := l.reserve(context.Background(), user, ip, nil)
	return release, ok
}

func TestLimitAdmission(t *testing.T) {
	l := &ClientLimits{}
	ip := netip.MustParseAddr("192.0.2.1")
	other := netip.MustParseAddr("2001:db8::1")
	first, _ := l.admit("alice", ip, nil)
	l.Replace(map[string]ClientLimit{"alice": {IPs: 1, Connections: 2}})
	second, ok := l.admit("alice", netip.MustParseAddr("::ffff:192.0.2.1"), nil)
	if !ok {
		t.Fatal("mapped IPv4 address took a second IP slot")
	}
	if _, ok = l.admit("alice", ip, nil); ok {
		t.Fatal("exceeded connection limit")
	}
	if len(l.RecentIPRejections()) != 0 {
		t.Fatal("connection ceiling signalled an IP rejection")
	}
	first(nil)
	first(nil)
	if _, ok = l.admit("alice", other, nil); ok {
		t.Fatal("released a shared IP too early")
	}
	if l.RecentIPRejections()["alice"] == 0 {
		t.Fatal("missing IP rejection")
	}
	bob, ok := l.admit("bob", other, nil)
	if !ok {
		t.Fatal("client limits must be independent")
	}
	bob(nil)
	second(nil)
	if _, ok = l.admit("alice", netip.Addr{}, nil); ok {
		t.Fatal("unknown source admitted under an IP limit")
	}
	newIP, ok := l.admit("alice", other, nil)
	if !ok {
		t.Fatal("last close did not release IP slot")
	}
	newIP(nil)
	l.Replace(nil)
	if len(l.RecentIPRejections()) != 0 {
		t.Fatal("removed limits retained a warning")
	}
	if len(l.active) != 0 {
		t.Fatal("inactive users retained")
	}
}

func TestLimitConcurrentAdmission(t *testing.T) {
	l := &ClientLimits{}
	l.Replace(map[string]ClientLimit{"alice": {Connections: 3}})
	var accepted atomic.Int32
	var workers, attempts sync.WaitGroup
	attempts.Add(64)
	for range 64 {
		workers.Go(func() {
			done, ok := l.admit("alice", netip.IPv6Loopback(), nil)
			if ok {
				accepted.Add(1)
			}
			attempts.Done()
			attempts.Wait()
			if ok {
				done(nil)
			}
		})
	}
	workers.Wait()
	if accepted.Load() != 3 {
		t.Fatalf("admitted %d streams, want 3", accepted.Load())
	}
}

type testRoutes struct {
	adapter.Router
	tcp, udp N.CloseHandlerFunc
	conn     net.Conn
	packet   N.PacketConn
}

func (r *testRoutes) RouteConnectionEx(_ context.Context, conn net.Conn, _ adapter.InboundContext, done N.CloseHandlerFunc) {
	r.conn = conn
	r.tcp = done
}

func (r *testRoutes) RoutePacketConnectionEx(_ context.Context, conn N.PacketConn, _ adapter.InboundContext, done N.CloseHandlerFunc) {
	r.packet = conn
	r.udp = done
}

type testPacket struct {
	N.PacketConn
	closed bool
}

func (p *testPacket) Close() error { p.closed = true; return nil }

func TestLimitsSharedByTCPAndUDP(t *testing.T) {
	next := &testRoutes{}
	router := &limitedRouter{Router: next, limits: &ClientLimits{}}
	router.limits.Replace(map[string]ClientLimit{"alice": {Connections: 1}})
	m := adapter.InboundContext{User: "alice", Source: M.Socksaddr{Addr: netip.IPv6Loopback()}}
	conn, peer := net.Pipe()
	defer conn.Close()
	defer peer.Close()
	router.RouteConnectionEx(t.Context(), conn, m, nil)
	packet := &testPacket{}
	var rejected error
	router.RoutePacketConnectionEx(t.Context(), packet, m, func(err error) { rejected = err })
	if next.udp != nil || !packet.closed || !errors.Is(rejected, errClientLimit) {
		t.Fatal("over-limit UDP association was not rejected before routing")
	}
	if err := next.conn.Close(); err != nil {
		t.Fatal(err)
	}
	router.RoutePacketConnectionEx(t.Context(), &testPacket{}, m, nil)
	if next.udp == nil {
		t.Fatal("UDP association refused after TCP close")
	}
	next.tcp(nil) // delayed completion must not release the replacement
	if router.limits.ActiveIPs()["alice"] != 1 {
		t.Fatal("lost active UDP association")
	}
	next.packet.Close()
	if len(router.limits.ActiveIPs()) != 0 {
		t.Fatal("closed UDP still occupies an IP")
	}
	next.udp(nil)
}

func TestPrivacyAddressesAndStaleTransport(t *testing.T) {
	l := new(ClientLimits)
	l.Replace(map[string]ClientLimit{"alice": {IPs: 1, Connections: 2}})
	a := netip.MustParseAddr("2001:db8:1:2::1")
	b := netip.MustParseAddr("2001:db8:1:2:ffff::2%wifi")
	other := netip.MustParseAddr("2001:db8:1:3::1")
	conn, peer := net.Pipe()
	defer peer.Close()
	defer conn.Close()
	first, pace, ok := l.reserve(t.Context(), "alice", a, conn)
	if !ok {
		t.Fatal("first")
	}
	second, ok := l.admit("alice", b, nil)
	if !ok || l.ActiveIPs()["alice"] != 1 || l.ActiveConnections()["alice"] != 2 {
		t.Fatal("privacy address consumed another slot")
	}
	idle := ledgerSeconds() - 600
	pace.group.last.Store(idle)
	stream := &limitConn{conn, first, pace}
	go peer.Write([]byte{1})
	if _, err := stream.Read(make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	if _, ok = l.admit("alice", other, nil); ok {
		t.Fatal("active group reclaimed")
	}
	pace.group.last.Store(idle)
	next, ok := l.admit("alice", other, nil)
	if !ok || l.ActiveConnections()["alice"] != 1 {
		t.Fatal("stale group retained")
	}
	peer.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := peer.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatalf("stale connection open: %v", err)
	}
	if _, err := stream.Write([]byte{2}); !errors.Is(err, errClientLimit) {
		t.Fatal("retired flow resumed")
	}
	next(nil)
	fresh, ok := l.admit("alice", a, nil)
	first(nil)
	second(nil)
	if !ok || l.ActiveConnections()["alice"] != 1 {
		t.Fatal("late callback released replacement")
	}
	l.Replace(map[string]ClientLimit{"alice": {IPs: 2}})
	if len(l.RecentIPRejections()) != 0 {
		t.Fatal("stale refusal after limit edit")
	}
	fresh(nil)
}

type strikeTestPolicy struct{ count int }

func (p *strikeTestPolicy) Blocked(_ netip.Addr) bool { return p.count > 0 }
func (p *strikeTestPolicy) Admitted(_ netip.Addr)     {}
func (p *strikeTestPolicy) Refused(_ netip.Addr) bool { p.count++; return true }

func TestSuspensionRetiresActiveFlows(t *testing.T) {
	p := new(strikeTestPolicy)
	l := new(ClientLimits)
	l.Replace(map[string]ClientLimit{"alice": {IPs: 1, Connections: 1, Policy: p}})
	a := netip.MustParseAddr("192.0.2.1")
	b := netip.MustParseAddr("192.0.2.2")
	conn, peer := net.Pipe()
	defer conn.Close()
	defer peer.Close()
	done, _, ok := l.reserve(t.Context(), "alice", a, conn)
	if !ok {
		t.Fatal("first admission")
	}
	if _, ok = l.admit("alice", a, nil); ok || p.count != 0 {
		t.Fatal("connection denial counted as IP refusal")
	}
	if _, ok = l.admit("alice", b, nil); ok || p.count != 1 {
		t.Fatal("missing strike")
	}
	peer.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := peer.Read(make([]byte, 1)); err != io.EOF {
		t.Fatal(err)
	}
	if l.ActiveConnections()["alice"] != 0 || l.ActiveIPs()["alice"] != 0 {
		t.Fatal("suspended client retained reservations")
	}
	if _, ok = l.admit("alice", a, nil); ok || p.count != 1 {
		t.Fatal("suspended client re-entered or accrued strikes")
	}
	bob, ok := l.admit("bob", b, nil)
	if !ok {
		t.Fatal("unrelated client blocked")
	}
	bob(nil)
	p.count = 0
	next, ok := l.admit("alice", a, nil)
	if !ok {
		t.Fatal("restore failed")
	}
	done(nil)
	if l.ActiveConnections()["alice"] != 1 {
		t.Fatal("late close released replacement")
	}
	next(nil)
}

func TestClientIPDetails(t *testing.T) {
	var l ClientLimits
	l.Replace(map[string]ClientLimit{"a": {IPs: 1, Connections: 3}})
	var releases []N.CloseHandlerFunc
	for _, host := range []string{"2001:db8::1", "2001:db8::2", "2001:db8::1"} {
		close, ok := l.admit("a", netip.MustParseAddr(host), nil)
		if !ok {
			t.Fatal(host)
		}
		releases = append(releases, close)
	}
	if _, ok := l.admit("a", netip.MustParseAddr("2001:db8::3"), nil); ok || len(l.IPDetails("a").Refused) > 0 {
		t.Fatal("connection refusal counted as an IP refusal")
	}
	for _, host := range []string{"::ffff:192.0.2.1", "2001:db8:0:1::9", "192.0.2.1"} {
		if _, ok := l.admit("a", netip.MustParseAddr(host), nil); ok {
			t.Fatal(host)
		}
	}
	d := l.IPDetails("a")
	if d.Slots != 1 || len(d.Active) != 2 || d.Active[1].String() != "2001:db8::2" || len(d.Refused) != 2 || d.Refused[0].IP.String() != "192.0.2.1" || d.Refused[1].IP.String() != "2001:db8:0:1::9" || d.Refused[0].At != l.RecentIPRejections()["a"] {
		t.Fatal(d)
	}
	if other := l.IPDetails("b"); len(other.Active)+len(other.Refused) != 0 {
		t.Fatal(other)
	}
	for _, release := range releases {
		release(nil)
	}
	if len(l.IPDetails("a").Active) != 0 {
		t.Fatal("stale live IP")
	}
	for i := range 32 {
		l.refuseLocked("a", netip.AddrFrom4([4]byte{192, 0, 2, byte(i)}), time.Now())
	}
	if len(l.IPDetails("a").Refused) != maxRefusedIPs || d.Refused[0].IP.String() != "192.0.2.1" {
		t.Fatal("unbounded list or mutable snapshot")
	}
	for i := range l.rejected["a"] {
		l.rejected["a"][i].At = time.Now().Add(-6 * time.Minute).Unix()
	}
	if len(l.IPDetails("a").Refused) != 0 || len(l.RecentIPRejections()) != 0 {
		t.Fatal("expired addresses")
	}
	l.refuseLocked("a", netip.MustParseAddr("192.0.2.3"), time.Now())
	l.Replace(map[string]ClientLimit{"a": {IPs: 2}})
	if len(l.IPDetails("a").Refused) != 0 {
		t.Fatal("old policy")
	}
}

func TestLimitHalfClose(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	peer, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	conn, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	deadline := time.Now().Add(3 * time.Second)
	peer.SetDeadline(deadline)
	conn.SetDeadline(deadline)
	next := &testRoutes{}
	r := &limitedRouter{Router: next, limits: &ClientLimits{}}
	m := adapter.InboundContext{User: "alice", Source: M.Socksaddr{Addr: netip.MustParseAddr("127.0.0.1")}}
	r.RouteConnectionEx(t.Context(), conn, m, nil)
	half, ok := next.conn.(N.WriteCloser)
	if !ok {
		t.Fatal("lost half-close support")
	}
	if err := half.CloseWrite(); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 1)
	if _, err = peer.Read(buf); err != io.EOF {
		t.Fatalf("expected FIN: %v", err)
	}
	if r.limits.IPDetails("alice").Slots != 1 {
		t.Fatal("half-close released IP early")
	}
	if _, err = peer.Write([]byte("X")); err != nil {
		t.Fatal(err)
	}
	if _, err = next.conn.Read(buf); err != nil || buf[0] != 'X' {
		t.Fatal("reverse flow was cut")
	}
	next.conn.Close()
	next.tcp(nil)
	if r.limits.IPDetails("alice").Slots != 0 {
		t.Fatal("final close retained IP")
	}
}

type retiredRoute struct{ testRoutes }

func (*retiredRoute) AdmitUser(string, string) bool { return false }
func TestRetiredStreamCannotTriggerStrike(t *testing.T) {
	limits := &ClientLimits{}
	limits.Replace(map[string]ClientLimit{"alice": {IPs: 1}})
	release, _ := limits.admit("alice", netip.MustParseAddr("192.0.2.1"), nil)
	defer release(nil)
	next := &retiredRoute{}
	r := &limitedRouter{Router: next, limits: limits}
	m := adapter.InboundContext{User: "alice", Source: M.Socksaddr{Addr: netip.MustParseAddr("192.0.2.2")}}
	conn, peer := net.Pipe()
	defer peer.Close()
	r.RouteConnectionEx(t.Context(), conn, m, nil)
	pkt := &testPacket{}
	r.RoutePacketConnectionEx(t.Context(), pkt, m, nil)
	if !pkt.closed || next.tcp != nil || next.udp != nil || len(limits.RecentIPRejections()) > 0 || limits.ActiveConnections()["alice"] != 1 {
		t.Fatal("retired flow affected admission")
	}
}
