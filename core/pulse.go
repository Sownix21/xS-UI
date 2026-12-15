package core

import (
	"net/netip"
	"time"
)

// Source addresses exist only until the next sample. No disk I/O or database
// lookups run on the routing path. Cap transient keys even during connection churn.
type PathKey struct {
	Source                       netip.Addr
	Inbound, Protocol, Transport string
}
type PathMetrics struct {
	Opened, Closed, Early, Replied int
	Up, Down, DurationMS           int64
}

// Caller holds t.access. Sample deltas separately from billing counters so a
// connection closing between ticks contributes exactly its remaining bytes.
func (t *SessionTracker) observe(s *Session, opened, closed, early bool) {
	if t.paths == nil {
		t.paths = make(map[PathKey]PathMetrics)
	}
	k := PathKey{s.Source.Addr.Unmap().WithZone(""), s.Inbound, s.protocol, s.Network}
	v, ok := t.paths[k]
	if !ok && len(t.paths) >= 16384 {
		k.Source = netip.Addr{}
		v = t.paths[k]
	}
	if opened {
		v.Opened++
	} else {
		up, down := s.Upload.Load(), s.Download.Load()
		v.Up += up - s.sampledUp
		v.Down += down - s.sampledDown
		s.sampledUp, s.sampledDown = up, down
		if closed {
			v.Closed++
			if early {
				v.Early++
			}
			if down > 0 {
				v.Replied++
			}
			v.DurationMS += time.Since(s.CreatedAt).Milliseconds()
		}
	}
	t.paths[k] = v
}
func (t *SessionTracker) DrainPaths() map[PathKey]PathMetrics {
	t.access.Lock()
	defer t.access.Unlock()
	for _, s := range t.sessions {
		t.observe(s, false, false, false)
	}
	paths := t.paths
	t.paths = nil
	return paths
}
