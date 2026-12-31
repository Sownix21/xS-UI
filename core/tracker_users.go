package core

import (
	"crypto/sha256"
	"encoding/json"
	"github.com/Sownix21/xS-UI/core/protocol/forward"
	"github.com/Sownix21/xS-UI/core/usersession"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing/common/auth"
)

func baseInboundOptions(o any) any {
	if w, ok := o.(interface{ BaseInboundOptions() any }); ok {
		return w.BaseInboundOptions()
	}
	return o
}

// inboundUserNames returns the names of the users an inbound's options let in.
// It returns false for an inbound whose sessions may carry a name its options
// do not list: shadowsocks, whose users an SSM API service may add or replace
// whether or not the inbound is managed, and whose relay names its sessions
// after the destination.
func inboundUserNames(kind string, hashes map[string]loginHash) (map[string]struct{}, bool) {
	names := make(map[string]struct{})
	for name := range hashes {
		names[name] = struct{}{}
	}
	return names, kind != "shadowsocks" && hashes != nil
}

type loginHash [32]byte

func loginHashes(options any) map[string]loginHash {
	names := make(map[string]loginHash)
	add := func(name string, user any) {
		if name != "" {
			// Include every credential for a shared name, without keeping plaintext.
			b, _ := json.Marshal(user)
			prev := names[name]
			names[name] = sha256.Sum256(append(prev[:], b...))
		}
	}
	addAuth := func(users []auth.User) {
		for _, user := range users {
			add(user.Username, user)
		}
	}
	switch options := baseInboundOptions(options).(type) {
	case *forward.SSHOptions:
		for _, u := range options.Users {
			add(u.Name, u)
		}
	case *forward.MTOptions:
		for _, u := range options.Users {
			add(u.Name, u)
		}
	case *option.VLESSInboundOptions:
		for _, user := range options.Users {
			add(user.Name, user)
		}
	case *option.VMessInboundOptions:
		for _, user := range options.Users {
			add(user.Name, user)
		}
	case *option.TrojanInboundOptions:
		for _, user := range options.Users {
			add(user.Name, user)
		}
	case *option.TUICInboundOptions:
		for _, user := range options.Users {
			add(user.Name, user)
		}
	case *option.HysteriaInboundOptions:
		for _, user := range options.Users {
			add(user.Name, user)
		}
	case *option.Hysteria2InboundOptions:
		for _, user := range options.Users {
			add(user.Name, user)
		}
	case *option.AnyTLSInboundOptions:
		for _, user := range options.Users {
			add(user.Name, user)
		}
	case *option.ShadowTLSInboundOptions:
		for _, user := range options.Users {
			add(user.Name, user)
		}
	case *option.SnellInboundOptions:
		for _, user := range options.Users {
			add(user.Name, user)
		}
	case *option.NaiveInboundOptions:
		addAuth(options.Users)
	case *option.HTTPMixedInboundOptions:
		addAuth(options.Users)
	case *option.SocksInboundOptions:
		addAuth(options.Users)
	case *option.ShadowsocksInboundOptions:
		if options.Managed || len(options.Users) == 0 {
			return nil
		}
		for _, user := range options.Users {
			add(user.Name, user)
		}
	default:
		return nil
	}
	return names
}

// setInboundUsers records the users an inbound lets in, or with listed false
// that its sessions are not checked. It returns what was recorded before, for
// a caller that has to put it back.
func (t *SessionTracker) setInboundUsers(tag string, users map[string]struct{}, listed bool) (map[string]struct{}, bool) {
	t.access.Lock()
	defer t.access.Unlock()
	previous, hadPrevious := t.inboundUsers[tag]
	if listed {
		t.inboundUsers[tag] = users
	} else {
		delete(t.inboundUsers, tag)
	}
	return previous, hadPrevious
}

// letInLocked reports whether a session may be entered: its user, if it has
// one, must be among those its inbound lets in now. A connection authenticated
// before its user was removed reaches the tracker later in many ways: held by
// sniffing, waiting in the UDP-over-TCP router, as a login still being sent,
// or as a new stream of a QUIC, AnyTLS or multiplexed session that the sweep
// over the sessions could not see. The sweep happens once; this asks each.
func (t *SessionTracker) letInLocked(session *Session) bool {
	if session.User == "" {
		return true
	}
	if session.generation != 0 && !t.validGenerationLocked(session.Inbound, session.User, session.generation) {
		return false
	}
	users, listed := t.inboundUsers[session.Inbound]
	if !listed {
		return true
	}
	_, letIn := users[session.User]
	return letIn
}

// A retired multiplex carrier can open another stream without authenticating.
// Keep the earliest still-valid listener generation per login. Returning to a
// previously used password or re-adding a name never revives older carriers.
type admission struct {
	hash  loginHash
	since uint64
}
type listenerState struct {
	generation uint64
	kind       string
	users      map[string]admission
}

func (t *SessionTracker) validGenerationLocked(tag, user string, g uint64) bool {
	current, ok := t.listeners[tag]
	if !ok || g >= current.generation {
		return true
	}
	entry, ok := current.users[user]
	return ok && g >= entry.since
}

func (t *SessionTracker) listenerRouter(router *sessionRouter) *sessionRouter {
	t.access.Lock()
	defer t.access.Unlock()
	t.listenerID++
	return &sessionRouter{Router: router.Router, tracker: t, generation: t.listenerID}
}

func (t *SessionTracker) applyLogins(tag, kind string, hashes map[string]loginHash, g uint64) {
	var names map[string]struct{}
	var listed bool
	if g != 0 {
		names, listed = inboundUserNames(kind, hashes)
	}
	t.access.Lock()
	old := t.listeners[tag]
	if g == 0 {
		g = old.generation
	} else if listed {
		t.inboundUsers[tag] = names
	} else {
		delete(t.inboundUsers, tag)
	}
	next := listenerState{generation: g, kind: kind, users: make(map[string]admission, len(hashes))}
	keep := make(map[string]struct{})
	for name, h := range hashes {
		entry := admission{h, g}
		if prev, ok := old.users[name]; ok && prev.hash == h && old.kind == kind {
			entry = prev
			keep[name] = struct{}{}
		}
		next.users[name] = entry
	}
	t.listeners[tag] = next
	t.access.Unlock()
	if old.generation == 0 {
		return
	}
	if old.kind != kind || len(keep) < len(old.users) {
		for _, c := range t.retiredClosers(tag) {
			c.CloseUserSessions(keep)
		}
		t.takeSessions(func(s *Session) bool {
			if s.Inbound != tag || s.User == "" {
				return false
			}
			if s.generation != 0 && s.generation != g {
				return !t.validGenerationLocked(tag, s.User, s.generation)
			}
			_, was := old.users[s.User]
			_, same := keep[s.User]
			_, retained := next.users[s.User]
			return was && !same && (s.generation == 0 || !retained)
		})
	}
}

func (t *SessionTracker) retiredClosers(tag string) []usersession.Closer {
	t.access.Lock()
	defer t.access.Unlock()
	var result []usersession.Closer
	for name, lists := range t.retired {
		if tag != "" && name != tag {
			continue
		}
		for _, a := range lists {
			if owner := a.RetiredOwner(); owner != nil {
				result = append(result, owner)
			}
		}
	}
	return result
}
