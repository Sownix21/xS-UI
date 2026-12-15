package service

import (
	"sync"
	"time"

	"github.com/Sownix21/xS-UI/core"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/logger"
)

type Sample struct {
	Time                                      int64
	TCP, UDP, Idle, Mismatches, Early, Opened int
	Up, Down                                  int64
}
type snapshot struct {
	sum, seen     int64
	inbound, user string
	created       int64
	up, down      int64
}
type channelStats struct {
	Inbound                               string
	TCP, UDP, Idle, Early, Opened, Closed int
	Up, Down                              int64
}
type diagnostic struct {
	User         string
	Reserved     uint32
	Routed, Idle int
	OldestIdle   int64
}
type pulseView struct {
	Running  bool
	History  []Sample
	Inbounds []channelStats
	Clients  []diagnostic
}

// Serialize sampling without blocking API readers during disk I/O.
var sampling sync.Mutex
var pulse struct {
	sync.Mutex
	previous map[string]snapshot
	view     pulseView
	alert    int64
}

func Pulse() pulseView { pulse.Lock(); defer pulse.Unlock(); return pulse.view }
func SamplePulse() {
	sampling.Lock()
	defer sampling.Unlock()
	var paths map[core.PathKey]core.PathMetrics
	now := time.Now().Unix()
	store, storeErr := getPulseStore()
	h := Pulse().History
	if storeErr == nil && h == nil {
		h, storeErr = store.recent(now)
	}
	point := Sample{Time: now}
	view := pulseView{}
	current := map[string]snapshot{}
	if corePtr != nil && corePtr.IsRunning() {
		if box := corePtr.GetInstance(); box != nil {
			view.Running = true
			clients := map[string]*diagnostic{}
			byInbound := map[string]*channelStats{}
			group := func(tag string) *channelStats {
				if byInbound[tag] == nil {
					byInbound[tag] = &channelStats{Inbound: tag}
				}
				return byInbound[tag]
			}
			for user, at := range box.RecentIPRejections() {
				if at >= now-60 {
					deviceWarning(database.GetDB(), "ip.refused", user)
				}
			}
			for user, n := range box.ActiveConnections() {
				clients[user] = &diagnostic{User: user, Reserved: n}
			}
			for _, s := range box.SessionTracker().Sessions() {
				row := group(s.Inbound)
				if s.Network == "udp" {
					row.UDP++
					point.UDP++
				} else {
					row.TCP++
					point.TCP++
				}
				last, ok := pulse.previous[s.ID]
				up, down := s.Upload, s.Download
				seen := now
				if ok && last.created == s.CreatedAt && last.user == s.User {
					if last.sum == up+down {
						seen = last.seen
					}
					up = max(0, up-last.up)
					down = max(0, down-last.down)
				} else {
					if s.CreatedAt < now-30 {
						up = 0
						down = 0
					}
				}
				current[s.ID] = snapshot{s.Upload + s.Download, seen, s.Inbound, s.User, s.CreatedAt, s.Upload, s.Download}
				point.Up += up
				point.Down += down
				row.Up += up
				row.Down += down
				if s.User == "" {
					continue
				}
				d := clients[s.User]
				if d == nil {
					d = &diagnostic{User: s.User}
					clients[s.User] = d
				}
				d.Routed++
				if now-seen >= 300 {
					point.Idle++
					row.Idle++
					d.Idle++
					d.OldestIdle = max(d.OldestIdle, now-seen)
				}
			}
			paths = box.SessionTracker().DrainPaths()
			for tag, h := range box.SessionTracker().DrainHealth() {
				row := group(tag)
				row.Opened = h.Opened
				row.Closed = h.Closed
				row.Early = h.Early
				point.Opened += h.Opened
				point.Early += h.Early
				if h.Closed >= 20 && h.Early*2 >= h.Closed && now-pulse.alert > 1800 {
					RecordEvent(database.GetDB(), "pulse.degraded", tag+" · high rate of early sessions without a response")
					pulse.alert = now
				}
			}
			for _, r := range byInbound {
				view.Inbounds = append(view.Inbounds, *r)
			}
			for _, d := range clients {
				if int(d.Reserved) != d.Routed {
					point.Mismatches++
				}
				view.Clients = append(view.Clients, *d)
			}
		}
	}
	for len(h) > 0 && h[0].Time <= now-86400 {
		h = h[1:]
	}
	if len(h) >= 3 && point.Mismatches > 0 && h[len(h)-1].Mismatches > 0 && h[len(h)-2].Mismatches > 0 && now-pulse.alert > 1800 {
		RecordEvent(database.GetDB(), "pulse.drift", "Check connection reservations in Pulse")
		pulse.alert = now
	}
	if len(h) >= 2880 {
		h = h[1:]
	}
	view.History = append(h, point)
	pulse.previous = current
	pulse.Lock()
	pulse.view = view
	pulse.Unlock()
	if storeErr == nil {
		storeErr = store.save(point, view.Running, paths)
	}
	if storeErr != nil {
		logger.Warning("Pulse history: ", storeErr)
	}
}
