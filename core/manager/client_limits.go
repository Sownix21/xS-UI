package manager

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"sync"

	"github.com/sagernet/sing-box/adapter"
	N "github.com/sagernet/sing/common/network"
)

type ClientLimit struct {
	IPs         uint32
	Connections uint32
}

type clientUsage struct {
	total uint32
	ips   map[netip.Addr]uint32
}

// One ledger per box, shared by every inbound, including hot-added ones.
// Count active streams even before a limit is set so live edits see them.
type ClientLimits struct {
	mu     sync.Mutex
	limits map[string]ClientLimit
	active map[string]*clientUsage
}

func (l *ClientLimits) Replace(limits map[string]ClientLimit) {
	l.mu.Lock()
	l.limits = limits
	l.mu.Unlock()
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
		l.active[user] = u
	}
	if limit.Connections > 0 && u.total >= limit.Connections ||
		limit.IPs > 0 && u.ips[ip] == 0 && uint32(len(u.ips)) >= limit.IPs {
		return nil, false
	}
	u.total++
	u.ips[ip]++
	return N.OnceClose(func(err error) {
		l.mu.Lock()
		u.total--
		u.ips[ip]--
		if u.ips[ip] == 0 {
			delete(u.ips, ip)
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

type limitedRouter struct {
	adapter.Router
	limits *ClientLimits
}

func (r *limitedRouter) RouteConnectionEx(ctx context.Context, conn net.Conn, m adapter.InboundContext, onClose N.CloseHandlerFunc) {
	done, ok := r.limits.admit(m.User, m.Source.Addr, onClose)
	if !ok {
		N.CloseOnHandshakeFailure(conn, onClose, errClientLimit)
		return
	}
	r.Router.RouteConnectionEx(ctx, conn, m, done)
}

func (r *limitedRouter) RoutePacketConnectionEx(ctx context.Context, conn N.PacketConn, m adapter.InboundContext, onClose N.CloseHandlerFunc) {
	done, ok := r.limits.admit(m.User, m.Source.Addr, onClose)
	if !ok {
		N.CloseOnHandshakeFailure(conn, onClose, errClientLimit)
		return
	}
	r.Router.RoutePacketConnectionEx(ctx, conn, m, done)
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
	return r.Router.RoutePacketConnection(ctx, conn, m)
}
