package forward

import (
	"context"
	"net"
	"sync"
	"time"

	"github.com/Sownix21/xS-UI/core/usersession"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/inbound"
	"github.com/sagernet/sing-box/common/listener"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	N "github.com/sagernet/sing/common/network"
	"golang.org/x/crypto/ssh"
)

type SSHOptions struct {
	option.ListenOptions
	HostKey     string `json:"host_key"`
	MaxAttempts int    `json:"max_auth_tries,omitempty"`
	Users       []User `json:"users,omitempty"`
}
type MTOptions struct {
	option.ListenOptions
	ServerName  string `json:"server_name"`
	AutoUpdate  bool   `json:"auto_update,omitempty"`
	IdleSeconds int    `json:"idle_timeout_seconds,omitempty"`
	Users       []User `json:"users,omitempty"`
}
type User struct {
	Name      string `json:"name"`
	Password  string `json:"password,omitempty"`
	PublicKey string `json:"public_key,omitempty"`
	Secret    string `json:"secret,omitempty"`
}

func RegisterInbound(r *inbound.Registry) {
	inbound.Register[SSHOptions](r, "ssh", newSSH)
	inbound.Register[MTOptions](r, "mtproxy", newMT)
}

type accounts struct {
	byName map[string]User
	names  []string
	keys   [][]byte
}
type Inbound struct {
	inbound.Adapter
	router   adapter.ConnectionRouterEx
	logger   log.ContextLogger
	listener *listener.Listener
	accepted usersession.Accepted
	pending  chan struct{}
	mu       sync.Mutex
	accounts *accounts
	active   map[net.Conn]User
	signer   ssh.Signer
	attempts int
	mt       telegram
}

func create(ctx context.Context, r adapter.Router, l log.ContextLogger, tag, kind string, listen option.ListenOptions) *Inbound {
	h := &Inbound{Adapter: inbound.NewAdapter(kind, tag), router: r, logger: l, active: make(map[net.Conn]User), pending: make(chan struct{}, 128)}
	h.listener = listener.New(listener.Options{Context: ctx, Logger: l, Network: []string{N.NetworkTCP}, Listen: listen, ConnectionHandler: h})
	return h
}
func (h *Inbound) Start(stage adapter.StartStage, scope *adapter.Scope) error {
	if stage != adapter.StartStateStart {
		return nil
	}
	scope.Add(h.accepted.Close)
	if err := h.listener.Start(); err != nil {
		return err
	}
	scope.Add(h.listener.Close)
	if h.mt.auto {
		ctx, cancel := context.WithCancel(scope.Context())
		scope.Add(func() error { cancel(); return nil })
		go h.mt.refresh(ctx)
	}
	return nil
}
func (h *Inbound) AcceptedConns() *usersession.Accepted { return &h.accepted }

// Publish a single immutable credential snapshot. A handshake never holds
// the lock while waiting for the peer. Recheck that exact login on admission.
func (h *Inbound) UpdateUsers(users []User) ([]string, error) {
	a := &accounts{byName: make(map[string]User)}
	seen := map[string]bool{}
	for _, u := range users {
		if u.Name == "" || seen[u.Name] {
			continue
		}
		if h.Type() == "ssh" {
			if !validSSH(u) {
				continue
			}
		} else {
			key := mtKey(u.Secret)
			if key == nil || seen["\x00"+string(key)] {
				continue
			}
			seen["\x00"+string(key)] = true
			a.keys = append(a.keys, key)
			a.names = append(a.names, u.Name)
		}
		seen[u.Name] = true
		a.byName[u.Name] = u
	}
	h.mu.Lock()
	var changed []string
	if h.accounts != nil {
		for name, old := range h.accounts.byName {
			if a.byName[name] != old {
				changed = append(changed, name)
			}
		}
	}
	h.accounts = a
	closing := h.detach(func(u User) bool { return a.byName[u.Name] != u })
	h.mu.Unlock()
	closeAll(closing)
	if len(a.byName) != len(users) {
		h.logger.Warn("ignored invalid or duplicate credentials: ", len(users)-len(a.byName))
	}
	return changed, nil
}
func (h *Inbound) detach(drop func(User) bool) []net.Conn {
	var closed []net.Conn
	for c, u := range h.active {
		if drop(u) {
			closed = append(closed, c)
			delete(h.active, c)
		}
	}
	return closed
}
func closeAll(cs []net.Conn) int {
	for _, c := range cs {
		c.Close()
	}
	return len(cs)
}
func (h *Inbound) closeMatching(drop func(User) bool) int {
	h.mu.Lock()
	cs := h.detach(drop)
	h.mu.Unlock()
	return closeAll(cs)
}
func (h *Inbound) CloseUserSessions(keep map[string]struct{}) int {
	return h.closeMatching(func(u User) bool { _, ok := keep[u.Name]; return !ok })
}
func (h *Inbound) KickUserSessions(name string) int {
	return h.closeMatching(func(u User) bool { return u.Name == name })
}

func (h *Inbound) NewConnection(ctx context.Context, c net.Conn, meta adapter.InboundContext, done N.CloseHandlerFunc) {
	c, done, ok := h.accepted.Track(c, done)
	if !ok {
		return
	}
	defer done(nil)
	defer c.Close()
	select {
	case h.pending <- struct{}{}:
	default:
		return
	}
	pending := true
	defer func() {
		if pending {
			<-h.pending
		}
		h.mu.Lock()
		delete(h.active, c)
		h.mu.Unlock()
	}()
	h.mu.Lock()
	a := h.accounts
	h.mu.Unlock()
	if len(a.byName) == 0 {
		return
	}
	if c.SetDeadline(time.Now().Add(12*time.Second)) != nil {
		return
	}
	meta.Inbound = h.Tag()
	meta.InboundType = h.Type()
	accept := func(name string) bool {
		h.mu.Lock()
		defer h.mu.Unlock()
		u, found := a.byName[name]
		if !found || h.accounts.byName[name] != u {
			return false
		}
		if gate, ok := h.router.(interface{ AdmitUser(string, string) bool }); ok && !gate.AdmitUser(h.Tag(), name) {
			return false
		}
		h.active[c] = u
		<-h.pending
		pending = false
		return c.SetDeadline(time.Time{}) == nil
	}
	if h.signer != nil {
		h.serveSSH(ctx, c, meta, a, accept)
	} else {
		h.serveMT(ctx, c, meta, a, accept)
	}
}
