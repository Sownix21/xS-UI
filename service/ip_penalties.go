package service

import (
	"fmt"
	"net/netip"
	"sync"
	"time"

	"github.com/Sownix21/xS-UI/core/manager"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/logger"
	"gorm.io/gorm"
)

const (
	attemptSpacing    = 30
	attemptWindow     = 5 * 60
	ipBanSeconds      = 15 * 60
	strikeWindow      = 24 * 60 * 60
	suspensionSeconds = 2 * 60 * 60
	strikeLimit       = 3
)

type ipAttempts struct {
	first, last int64
	count       int
}
type ipPolicy struct {
	mu         sync.Mutex
	id         uint
	born       int64
	cap        uint32
	attempts   map[netip.Addr]ipAttempts
	penalties  []model.IPPenalty
	generation uint64
}

type IPStatus struct {
	Strikes        int   `json:"strikes"`
	BannedUntil    int64 `json:"bannedUntil,omitempty"`
	SuspendedUntil int64 `json:"suspendedUntil,omitempty"`
}

// Serialize only persistence and administrative changes. Admissions never wait
// for SQLite or Telegram. Keep counters across live edits and core restarts.
var ipPolicies struct {
	sync.Mutex
	db   *gorm.DB
	byID map[uint]*ipPolicy
}

func loadIPPolicies(db *gorm.DB, clients []model.Client) (map[uint]manager.IPPolicy, error) {
	ipPolicies.Lock()
	defer ipPolicies.Unlock()
	var rows []model.IPPenalty
	if err := db.Where("at > ?", time.Now().Unix()-strikeWindow).Order("at, id").Find(&rows).Error; err != nil {
		return nil, err
	}
	next := make(map[uint]*ipPolicy)
	out := make(map[uint]manager.IPPolicy)
	for _, c := range clients {
		if c.IPLimit == 0 {
			continue
		}
		p := ipPolicies.byID[c.Id]
		if ipPolicies.db != db || p == nil || p.born != c.CreatedAt || p.cap != c.IPLimit {
			p = &ipPolicy{id: c.Id, born: c.CreatedAt, cap: c.IPLimit}
		}
		next[c.Id] = p
		out[c.Id] = p
	}
	for _, r := range rows {
		p := next[r.ClientID]
		if p == nil || p.born != r.Born || p.cap != r.Cap {
			if err := db.Delete(&r).Error; err != nil {
				return nil, err
			}
			continue
		}
		if ipPolicies.db != db || p != ipPolicies.byID[r.ClientID] {
			p.penalties = append(p.penalties, r)
		}
	}
	ipPolicies.db = db
	ipPolicies.byID = next
	return out, nil
}

func (p *ipPolicy) prune(now int64) {
	for len(p.penalties) > 0 && now-p.penalties[0].At >= strikeWindow {
		p.penalties = p.penalties[1:]
	}
	// A served suspension starts a fresh cycle, including on process restart.
	for i := len(p.penalties) - 1; i >= 0; i-- {
		r := p.penalties[i]
		if r.Strike == strikeLimit {
			if r.Until <= now {
				p.penalties = p.penalties[i+1:]
			}
			break
		}
	}
}

func (p *ipPolicy) key(ip netip.Addr) string {
	return digest(fmt.Sprintf("%d/%d/%s", p.id, p.born, ip))
}

func (p *ipPolicy) Blocked(ip netip.Addr) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.blocked(ip, time.Now().Unix())
}

func (p *ipPolicy) blocked(ip netip.Addr, now int64) bool {
	p.prune(now)
	for _, r := range p.penalties {
		if now < r.Until && (r.Strike == strikeLimit || r.Source == p.key(ip)) {
			return true
		}
	}
	return false
}

func (p *ipPolicy) Admitted(ip netip.Addr) {
	p.mu.Lock()
	delete(p.attempts, ip)
	p.mu.Unlock()
}

// Count bursts, not sockets. One browser page can generate dozens of streams.
func (p *ipPolicy) refuse(ip netip.Addr, now int64) *model.IPPenalty {
	if p.blocked(ip, now) {
		return nil
	}
	if p.attempts == nil {
		p.attempts = make(map[netip.Addr]ipAttempts)
	}
	a, ok := p.attempts[ip]
	if !ok || now-a.first > attemptWindow {
		if !ok && len(p.attempts) >= 64 {
			for addr, entry := range p.attempts {
				if now-entry.first > attemptWindow {
					delete(p.attempts, addr)
				}
			}
			if len(p.attempts) >= 64 {
				return nil
			}
		}
		a = ipAttempts{first: now}
	} else if now-a.last < attemptSpacing {
		return nil
	}
	a.count++
	a.last = now
	if a.count < 3 {
		p.attempts[ip] = a
		return nil
	}
	delete(p.attempts, ip)
	r := model.IPPenalty{ClientID: p.id, Born: p.born, Cap: p.cap, At: now, Until: now + ipBanSeconds, Source: p.key(ip), Strike: len(p.penalties) + 1}
	if r.Strike == strikeLimit {
		r.Until = now + suspensionSeconds
		p.attempts = nil
	}
	p.penalties = append(p.penalties, r)
	return &r
}

func (p *ipPolicy) Refused(ip netip.Addr) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	r := p.refuse(ip, time.Now().Unix())
	if r == nil {
		return false
	}
	go p.persist(*r, p.generation)
	return r.Strike == strikeLimit
}

func (p *ipPolicy) persist(r model.IPPenalty, generation uint64) {
	db, name := p.save(&r, generation)
	if db == nil {
		return
	}
	// The router already fenced off all traffic. Close the parent transports
	// (e.g. multiplexed QUIC) outside both locks as well.
	if r.Strike == strikeLimit && corePtr != nil {
		corePtr.KickUserSessions(name)
	}
	if err := queueIPNotices(db, r); err != nil {
		logger.Error("queueing IP notice: ", err)
	}
}

func (p *ipPolicy) save(r *model.IPPenalty, generation uint64) (*gorm.DB, string) {
	ipPolicies.Lock()
	defer ipPolicies.Unlock()
	if ipPolicies.byID[p.id] != p || p.generation != generation {
		return nil, ""
	}
	db := ipPolicies.db
	var client model.Client
	if err := db.Select("name").Where("id=? AND created_at=? AND ip_limit=?", p.id, p.born, p.cap).First(&client).Error; err != nil {
		return nil, ""
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(r).Error; err != nil {
			return err
		}
		kind := "ip.banned"
		if r.Strike == strikeLimit {
			kind = "ip.suspended"
		}
		if err := tx.Create(&model.Event{Created: r.At, Kind: kind, Detail: fmt.Sprintf("%s · %d/%d", client.Name, r.Strike, strikeLimit)}).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		logger.Error("saving IP penalty: ", err)
		return nil, ""
	}
	return db, client.Name
}

func currentIPStatus() map[uint]IPStatus {
	ipPolicies.Lock()
	defer ipPolicies.Unlock()
	now := time.Now().Unix()
	var result map[uint]IPStatus
	for id, p := range ipPolicies.byID {
		p.mu.Lock()
		p.prune(now)
		for ip, a := range p.attempts {
			if now-a.first > attemptWindow {
				delete(p.attempts, ip)
			}
		}
		status := IPStatus{Strikes: len(p.penalties)}
		for _, r := range p.penalties {
			if r.Until <= now {
				continue
			}
			if r.Strike == strikeLimit {
				status.SuspendedUntil = r.Until
			} else {
				status.BannedUntil = max(r.Until, status.BannedUntil)
			}
		}
		p.mu.Unlock()
		if status.Strikes > 0 {
			if result == nil {
				result = make(map[uint]IPStatus)
			}
			result[id] = status
		}
	}
	return result
}

// Never touch Enable, expiry, or quota. Restoring a penalty must not grant
// access to an independently disabled or exhausted subscription.
func RestoreIPAccess(c *model.Client, admin string) error {
	ipPolicies.Lock()
	defer ipPolicies.Unlock()
	db := database.GetDB()
	if err := db.Where("client_id=? AND born=?", c.Id, c.CreatedAt).Delete(&model.IPPenalty{}).Error; err != nil {
		return err
	}
	if p := ipPolicies.byID[c.Id]; p != nil && p.born == c.CreatedAt {
		p.mu.Lock()
		p.generation++
		p.penalties = nil
		p.attempts = nil
		p.mu.Unlock()
	}
	RecordEvent(db, "ip.restored", admin+" · "+c.Name)
	return nil
}
