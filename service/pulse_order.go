package service

import (
	"context"
	"net/netip"
	"sync"
	"time"
)

// Keys are inbound tags. No IP, subscriber or device identifier is cached.
type pulseRanking struct {
	sync.Mutex
	until int64
	byASN map[uint32]map[string]int
}

func (s *SettingService) SubscriptionScores(ctx context.Context, address string) map[string]int {
	enabled, _ := s.getBool("subPulseOrder")
	if !enabled {
		return nil
	}
	ip, err := netip.ParseAddr(address)
	if err != nil {
		return nil
	}
	store, err := getPulseStore()
	if err != nil {
		return nil
	}
	store.geo.RLock()
	asn := store.geo.lookup(ip).ASN
	store.geo.RUnlock()
	if asn == 0 {
		return nil
	}
	return store.scores(ctx, asn, time.Now().Unix())
}

// Only completed five-minute intervals. Never delay a subscription if Pulse is busy.
func (s *pulseStore) scores(ctx context.Context, asn uint32, now int64) map[string]int {
	b := now / pulseStep * pulseStep
	r := &s.ranking
	r.Lock()
	if r.until != b+pulseStep {
		r.until = b + pulseStep
		r.byASN = make(map[uint32]map[string]int)
	}
	cached, ok := r.byASN[asn]
	r.Unlock()
	if ok {
		return cached
	}
	ctx, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
	defer cancel()
	rows, err := s.db.QueryContext(ctx, `SELECT inbound,SUM(closed),SUM(early),SUM(replied)
 FROM paths WHERE asn=?1 AND bucket>=?2-21600 AND bucket<?2
 AND NOT EXISTS (SELECT 1 FROM episodes WHERE asn=?1 AND recovered=0 AND kind='Possible outage')
 GROUP BY inbound HAVING SUM(closed)>=20 AND COUNT(DISTINCT CASE WHEN closed>0 THEN bucket END)>=2
 AND MAX(CASE WHEN closed>0 THEN bucket END)>=?2-3600`, asn, b)
	if err != nil {
		return nil
	}
	defer rows.Close()
	result := make(map[string]int)
	for rows.Next() {
		var tag string
		var closed, early, replied int
		if rows.Scan(&tag, &closed, &early, &replied) != nil {
			return nil
		}
		result[tag] = PathQuality(closed, early, replied)
	}
	if rows.Err() != nil {
		return nil
	}
	r.Lock()
	if r.until == b+pulseStep && len(r.byASN) < 1024 {
		r.byASN[asn] = result
	}
	r.Unlock()
	return result
}

// Blend reply rate and survival past the early-exit window. This score
// describes routed sessions, not the success rate of all login attempts.
func PathQuality(closed, early, replied int) int {
	if closed <= 0 {
		return 0
	}
	return max(0, min(100, (60*replied+40*(closed-early)+closed/2)/closed))
}
