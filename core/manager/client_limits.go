package manager

import (
	"context"
	"errors"
	"io"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sagernet/sing-box/adapter"
	N "github.com/sagernet/sing/common/network"
)

// IPPolicy runs under the admission lock. Implementations must not block on I/O.
type IPPolicy interface {
	Blocked(netip.Addr) bool
	Admitted(netip.Addr)
	Refused(netip.Addr) bool // true suspends all flows of this client
}

type ClientLimit struct {
	Policy           IPPolicy
	IPs              uint32
	Connections      uint32
	Upload, Download uint32
}

type clientUsage struct {
	speed bandwidth
	total uint32
	ips   map[netip.Addr]*ipGroup
}

// One ledger per box, shared by every inbound, including hot-added ones.
// Count active streams even before a limit is set so live edits see them.
type ClientLimits struct {
	mu       sync.Mutex
	limits   map[string]ClientLimit
	active   map[string]*clientUsage
	rejected map[string]time.Time
}

const rejectionWindow = 5 * time.Minute

func (l *ClientLimits) Replace(limits map[string]ClientLimit) {
	l.mu.Lock()
	previous := l.limits
	l.limits = limits
	for name, u := range l.active {
		u.speed.set(limits[name])
	}
	cutoff := time.Now().Add(-rejectionWindow)
	for name := range l.rejected {
		if previous[name].IPs != limits[name].IPs || limits[name].IPs == 0 || l.rejected[name].Before(cutoff) {
			delete(l.rejected, name)
		}
	}
	l.mu.Unlock()
}

// RecentIPRejections returns only authenticated users refused a new source IP.
func (l *ClientLimits) RecentIPRejections() map[string]int64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	var recent map[string]int64
	cutoff := time.Now().Add(-rejectionWindow)
	for user, at := range l.rejected {
		if at.Before(cutoff) {
			delete(l.rejected, user)
			continue
		}
		if recent == nil {
			recent = make(map[string]int64)
		}
		recent[user] = at.Unix()
	}
	return recent
}

// ActiveIPs reports aggregate counts without exposing source addresses.
func (l *ClientLimits) ActiveIPs() map[string]int {
	l.mu.Lock()
	defer l.mu.Unlock()
	counts := make(map[string]int, len(l.active))
	for name, usage := range l.active {
		counts[name] = len(usage.ips)
	}
	return counts
}

var errClientLimit = errors.New("client concurrency limit reached")

// Count public IPv4 addresses and IPv6 networks, not each temporary host
// address a phone rotates through on the same network.
func sourceGroup(ip netip.Addr) netip.Addr {
	ip = ip.Unmap().WithZone("")
	if ip.Is6() {
		return netip.PrefixFrom(ip, 64).Masked().Addr()
	}
	return ip
}

const idleWindow = 10 * time.Minute
const retiredGroup int64 = -1 << 63

var ledgerEpoch = time.Now()

func ledgerSeconds() int64 { return int64(time.Since(ledgerEpoch) / time.Second) }

type ipGroup struct {
	last  atomic.Int64             // monotonic seconds, retiredGroup after eviction
	flows map[*flowPacer]io.Closer // protected by ClientLimits.mu
}

// The data path never takes the admission lock. Only the first packet in
// a second needs to update the group's activity timestamp.
func (g *ipGroup) touch() bool {
	if g == nil {
		return true
	}
	now := ledgerSeconds()
	for {
		prev := g.last.Load()
		if prev == retiredGroup {
			return false
		}
		if prev >= now || g.last.CompareAndSwap(prev, now) {
			return true
		}
	}
}

// Reclaim only under pressure. Fence off the old flows before admitting
// a replacement, then close transports outside the lock (Close can reenter).
func (u *clientUsage) reclaim(all bool) {
	cutoff := ledgerSeconds() - int64(idleWindow/time.Second)
	for addr, g := range u.ips {
		last := g.last.Load()
		if all {
			g.last.Store(retiredGroup)
		} else if last > cutoff || !g.last.CompareAndSwap(last, retiredGroup) {
			continue
		}
		delete(u.ips, addr)
		u.total -= uint32(len(g.flows))
		flows := g.flows
		g.flows = nil
		go func() {
			for pace, c := range flows {
				pace.stop()
				if c != nil {
					_ = c.Close()
				}
			}
		}()
	}
}

func (l *ClientLimits) reserve(ctx context.Context, user string, ip netip.Addr, conn io.Closer) (N.CloseHandlerFunc, *flowPacer, bool) {
	if user == "" {
		return nil, nil, true
	}
	ip = sourceGroup(ip)
	l.mu.Lock()
	defer l.mu.Unlock()
	limit := l.limits[user]
	u := l.active[user]
	if limit.IPs > 0 && (!ip.IsValid() || (limit.Policy != nil && limit.Policy.Blocked(ip))) {
		return nil, nil, false
	}
	if u == nil {
		if l.active == nil {
			l.active = make(map[string]*clientUsage)
		}
		u = &clientUsage{ips: make(map[netip.Addr]*ipGroup)}
		u.speed.set(limit)
		l.active[user] = u
	}
	if limit.IPs > 0 && u.ips[ip] == nil && uint32(len(u.ips)) >= limit.IPs {
		u.reclaim(false)
		if uint32(len(u.ips)) >= limit.IPs {
			if l.rejected == nil {
				l.rejected = make(map[string]time.Time)
			}
			l.rejected[user] = time.Now()
			if limit.Policy != nil && limit.Policy.Refused(ip) {
				u.reclaim(true)
				if u.total == 0 {
					delete(l.active, user)
				}
			}
			return nil, nil, false
		}
	}
	if limit.Connections > 0 && u.total >= limit.Connections {
		return nil, nil, false
	}
	if limit.Policy != nil && u.ips[ip] == nil {
		limit.Policy.Admitted(ip)
	}
	u.total++
	pace := newPacer(ctx, &u.speed)
	g := u.ips[ip]
	if ip.IsValid() {
		if g == nil {
			g = &ipGroup{flows: make(map[*flowPacer]io.Closer)}
			u.ips[ip] = g
		}
		g.touch()
		pace.group = g
		g.flows[pace] = conn
	}
	var once sync.Once
	return func(error) {
		once.Do(func() {
			pace.stop()
			l.mu.Lock()
			defer l.mu.Unlock()
			if g != nil {
				if u.ips[ip] != g {
					return
				} // late callback for a reclaimed network
				delete(g.flows, pace)
				if len(g.flows) == 0 {
					delete(u.ips, ip)
				}
			}
			u.total--
			if u.total == 0 {
				delete(l.active, user)
			}
		})
	}, pace, true
}

// Some protocol handlers close the routed connection before delivering their
// completion callback. Release the reservation on either signal, just once.
type limitConn struct {
	net.Conn
	release N.CloseHandlerFunc
	pace    *flowPacer
}

func (c *limitConn) Close() error {
	c.release(nil)
	return c.Conn.Close()
}
func (c *limitConn) Upstream() any           { return c.Conn }
func (c *limitConn) ReaderReplaceable() bool { return false }
func (c *limitConn) WriterReplaceable() bool { return false }

type limitPacketConn struct {
	N.PacketConn
	release N.CloseHandlerFunc
	pace    *flowPacer
}

func (c *limitPacketConn) Close() error {
	c.release(nil)
	return c.PacketConn.Close()
}
func (c *limitPacketConn) Upstream() any           { return c.PacketConn }
func (c *limitPacketConn) ReaderReplaceable() bool { return false }
func (c *limitPacketConn) WriterReplaceable() bool { return false }

type limitedRouter struct {
	adapter.Router
	limits *ClientLimits
}

func (r *limitedRouter) RouteConnectionEx(ctx context.Context, conn net.Conn, m adapter.InboundContext, onClose N.CloseHandlerFunc) {
	done, pace, ok := r.limits.reserve(ctx, m.User, m.Source.Addr, conn)
	if !ok {
		N.CloseOnHandshakeFailure(conn, onClose, errClientLimit)
		return
	}
	if done != nil {
		conn = &limitConn{conn, done, pace}
		onClose = N.AppendClose(onClose, done)
	}
	r.Router.RouteConnectionEx(ctx, conn, m, onClose)
}

func (r *limitedRouter) RoutePacketConnectionEx(ctx context.Context, conn N.PacketConn, m adapter.InboundContext, onClose N.CloseHandlerFunc) {
	done, pace, ok := r.limits.reserve(ctx, m.User, m.Source.Addr, conn)
	if !ok {
		N.CloseOnHandshakeFailure(conn, onClose, errClientLimit)
		return
	}
	if done != nil {
		conn = &limitPacketConn{conn, done, pace}
		onClose = N.AppendClose(onClose, done)
	}
	r.Router.RoutePacketConnectionEx(ctx, conn, m, onClose)
}

// The legacy routing methods block for the lifetime of the stream.
func (r *limitedRouter) RouteConnection(ctx context.Context, conn net.Conn, m adapter.InboundContext) error {
	release, pace, ok := r.limits.reserve(ctx, m.User, m.Source.Addr, conn)
	if !ok {
		_ = conn.Close()
		return errClientLimit
	}
	if release != nil {
		defer release(nil)
		conn = &limitConn{conn, release, pace}
	}
	return r.Router.RouteConnection(ctx, conn, m)
}

func (r *limitedRouter) RoutePacketConnection(ctx context.Context, conn N.PacketConn, m adapter.InboundContext) error {
	release, pace, ok := r.limits.reserve(ctx, m.User, m.Source.Addr, conn)
	if !ok {
		_ = conn.Close()
		return errClientLimit
	}
	if release != nil {
		defer release(nil)
		conn = &limitPacketConn{conn, release, pace}
	}
	return r.Router.RoutePacketConnection(ctx, conn, m)
}

func (l *ClientLimits) ActiveConnections() map[string]uint32 {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make(map[string]uint32, len(l.active))
	for name, u := range l.active {
		out[name] = u.total
	}
	return out
}
