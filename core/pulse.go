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
type Diagnostics struct {
	AuthFailures, TLSFailures, TLSCount, TLSMicros int64
	TCPSamples, RTTMicros, Retransmits, Segments   int64
}

func (d *Diagnostics) Add(v Diagnostics) {
	d.AuthFailures += v.AuthFailures
	d.TLSFailures += v.TLSFailures
	d.TLSCount += v.TLSCount
	d.TLSMicros += v.TLSMicros
	d.TCPSamples += v.TCPSamples
	d.RTTMicros += v.RTTMicros
	d.Retransmits += v.Retransmits
	d.Segments += v.Segments
}

type PathMetrics struct {
	Diagnostics
	Opened, Closed, Early, Replied int
	Up, Down, DurationMS           int64
}

// Caller holds t.access. Sample deltas separately from billing counters so a
// connection closing between ticks contributes exactly its remaining bytes.
func (t *SessionTracker) observe(s *Session, opened bool, closed *Diagnostics, early bool) {
	k, v := t.path(PathKey{s.Source.Addr.Unmap().WithZone(""), s.Inbound, s.protocol, s.Network})
	t.record(k, v, s, opened, closed, early)
}

func (r *sessionRouter) ObserveHandshake(ip netip.Addr, tag, protocol string, auth bool, d time.Duration, failed bool) {
	t := r.tracker
	t.access.Lock()
	defer t.access.Unlock()
	k, v := t.path(PathKey{ip.Unmap().WithZone(""), tag, protocol, "tcp"})
	switch {
	case auth:
		v.AuthFailures++
	case failed:
		v.TLSFailures++
	default:
		v.TLSCount++
		v.TLSMicros += d.Microseconds()
	}
	t.paths[k] = v
}
func (t *SessionTracker) path(k PathKey) (PathKey, PathMetrics) {
	if t.paths == nil {
		t.paths = make(map[PathKey]PathMetrics)
	}

	v, ok := t.paths[k]
	if !ok && len(t.paths) >= 16384 {
		k.Source = netip.Addr{}
		v = t.paths[k]
	}
	return k, v
}
func (t *SessionTracker) record(k PathKey, v PathMetrics, s *Session, opened bool, closed *Diagnostics, early bool) {
	if opened {
		v.Opened++
	} else {
		up, down := s.Upload.Load(), s.Download.Load()
		v.Up += up - s.sampledUp
		v.Down += down - s.sampledDown
		s.sampledUp, s.sampledDown = up, down
		if closed != nil {
			v.Closed++
			v.Add(*closed)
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
		t.observe(s, false, nil, false)
	}
	paths := t.paths
	t.paths = nil
	return paths
}
