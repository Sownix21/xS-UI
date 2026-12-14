package manager

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"sync"
	"time"

	"github.com/sagernet/sing-box/adapter"
	N "github.com/sagernet/sing/common/network"
)

type ClientLimit struct {
	IPs              uint32
	Connections      uint32
	Upload, Download uint32
}

type clientUsage struct {
	speed bandwidth
	total uint32
	ips   map[netip.Addr]uint32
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
	l.limits = limits
	for name, u := range l.active {
		u.speed.set(limits[name])
	}
	cutoff := time.Now().Add(-rejectionWindow)
	for name := range l.rejected {
		if limits[name].IPs == 0 || l.rejected[name].Before(cutoff) {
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

func (l *ClientLimits) admit(user string, ip netip.Addr, onClose N.CloseHandlerFunc) (N.CloseHandlerFunc, bool) {
	if user == "" {
		return onClose, true
	}
	ip = ip.Unmap().WithZone("")
	l.mu.Lock()
	defer l.mu.Unlock()
	limit := l.limits[user]
	u := l.active[user]
	if limit.IPs > 0 && !ip.IsValid() {
		return nil, false
	}
	if u == nil {
		if l.active == nil {
			l.active = make(map[string]*clientUsage)
		}
		u = &clientUsage{ips: make(map[netip.Addr]uint32)}
		u.speed.set(limit)
		l.active[user] = u
	}
	if limit.IPs > 0 && u.ips[ip] == 0 && uint32(len(u.ips)) >= limit.IPs {
		if l.rejected == nil {
			l.rejected = make(map[string]time.Time)
		}
		l.rejected[user] = time.Now()
		return nil, false
	}
	if limit.Connections > 0 && u.total >= limit.Connections {
		return nil, false
	}
	u.total++
	if ip.IsValid() {
		u.ips[ip]++
	}
	return N.OnceClose(func(err error) {
		l.mu.Lock()
		u.total--
		if ip.IsValid() {
			u.ips[ip]--
			if u.ips[ip] == 0 {
				delete(u.ips, ip)
			}
		}
		if u.total == 0 {
			delete(l.active, user)
		}
		l.mu.Unlock()
		if onClose != nil {
			onClose(err)
		}
	}), true
}

// Some protocol handlers close the routed connection before delivering their
// completion callback. Release the reservation on either signal, just once.
type limitConn struct {
	net.Conn
	release N.CloseHandlerFunc
	pace    *flowPacer
}

func (c *limitConn) Close() error {
	err := c.Conn.Close()
	c.pace.stop()
	c.release(err)
	return err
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
	err := c.PacketConn.Close()
	c.pace.stop()
	c.release(err)
	return err
}
func (c *limitPacketConn) Upstream() any           { return c.PacketConn }
func (c *limitPacketConn) ReaderReplaceable() bool { return false }
func (c *limitPacketConn) WriterReplaceable() bool { return false }

type limitedRouter struct {
	adapter.Router
	limits *ClientLimits
}

func (r *limitedRouter) RouteConnectionEx(ctx context.Context, conn net.Conn, m adapter.InboundContext, onClose N.CloseHandlerFunc) {
	done, ok := r.limits.admit(m.User, m.Source.Addr, nil)
	if !ok {
		N.CloseOnHandshakeFailure(conn, onClose, errClientLimit)
		return
	}
	if done != nil {
		pace := r.limits.pacer(ctx, m.User)
		conn = &limitConn{conn, done, pace}
		onClose = N.AppendClose(onClose, func(error) { pace.stop() })
		onClose = N.AppendClose(onClose, done)
	}
	r.Router.RouteConnectionEx(ctx, conn, m, onClose)
}

func (r *limitedRouter) RoutePacketConnectionEx(ctx context.Context, conn N.PacketConn, m adapter.InboundContext, onClose N.CloseHandlerFunc) {
	done, ok := r.limits.admit(m.User, m.Source.Addr, nil)
	if !ok {
		N.CloseOnHandshakeFailure(conn, onClose, errClientLimit)
		return
	}
	if done != nil {
		pace := r.limits.pacer(ctx, m.User)
		conn = &limitPacketConn{conn, done, pace}
		onClose = N.AppendClose(onClose, func(error) { pace.stop() })
		onClose = N.AppendClose(onClose, done)
	}
	r.Router.RoutePacketConnectionEx(ctx, conn, m, onClose)
}

// The legacy routing methods block for the lifetime of the stream.
func (r *limitedRouter) RouteConnection(ctx context.Context, conn net.Conn, m adapter.InboundContext) error {
	release, ok := r.limits.admit(m.User, m.Source.Addr, nil)
	if !ok {
		_ = conn.Close()
		return errClientLimit
	}
	if release != nil {
		defer release(nil)
	}
	if release != nil {
		pace := r.limits.pacer(ctx, m.User)
		defer pace.stop()
		conn = &limitConn{conn, release, pace}
	}
	return r.Router.RouteConnection(ctx, conn, m)
}

func (r *limitedRouter) RoutePacketConnection(ctx context.Context, conn N.PacketConn, m adapter.InboundContext) error {
	release, ok := r.limits.admit(m.User, m.Source.Addr, nil)
	if !ok {
		_ = conn.Close()
		return errClientLimit
	}
	if release != nil {
		defer release(nil)
	}
	if release != nil {
		pace := r.limits.pacer(ctx, m.User)
		defer pace.stop()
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
