package service

import (
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"net/url"
	"os"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

type health struct {
	Failures                 int
	LastSuccess, LastFailure int64
	Down                     bool
	Last, Rate, Quoted       int64
}

var gateways = struct {
	sync.Mutex
	data map[string]health
}{data: map[string]health{}}
var pauseUntil atomic.Int64

func pauseSales()       { pauseUntil.Store(time.Now().Unix() + 3600) }
func salesPaused() bool { return time.Now().Unix() < pauseUntil.Load() }
func healthView() map[string]health {
	gateways.Lock()
	defer gateways.Unlock()
	out := map[string]health{}
	for k, h := range gateways.data {
		out[k] = h
	}
	return out
}
func available(key string) bool {
	gateways.Lock()
	defer gateways.Unlock()
	return !gateways.data[key].Down
}
func reportGateway(key string, ok bool) {
	gateways.Lock()
	h := gateways.data[key]
	before := h.Down
	h.Last = time.Now().Unix()
	if ok {
		h.LastSuccess = h.Last
		h.Failures = 0
	} else {
		h.LastFailure = h.Last
		h.Failures++
	}
	h.Down = h.Failures >= 3
	gateways.data[key] = h
	gateways.Unlock()
	if before != h.Down && database.GetDB() != nil {
		kind := "gateway.down"
		if !h.Down {
			kind = "gateway.recovered"
		}
		RecordEvent(database.GetDB(), kind, key)
	}
}
func quoteRate(name string, g Gateway) int64 {
	h := healthView()[name]
	if g.RateSource == "feed" && h.Rate > 0 && time.Now().Unix()-h.Quoted < 1800 {
		return max(1, h.Rate*100/(100+int64(g.Margin)))
	}
	return g.Rate
}
func refreshRates(p PaymentConfig, now int64) {
	endpoint := os.Getenv("XS_RATE_URL")
	u, e := url.Parse(endpoint)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return
	}
	data := provider(endpoint, nil, nil)
	stamp, e := strconv.ParseInt(data.str("timestamp"), 10, 64)
	if e != nil || stamp < now-1800 || stamp > now+60 {
		return
	}
	gateways.Lock()
	defer gateways.Unlock()
	for key, g := range p.Gateways {
		if !g.Enabled || g.RateSource != "feed" {
			continue
		}
		value, e := strconv.ParseInt(data.str(key), 10, 64)
		if e != nil || value < 1 || value > 1e11 || value > g.Rate*2 || value*2 < g.Rate {
			continue
		}
		h := gateways.data[key]
		if stamp >= h.Quoted {
			h.Rate = value
			h.Quoted = stamp
			gateways.data[key] = h
		}
	}
}
func checkCommerce() {
	db := database.GetDB()
	p, _, err := paymentConfig(db)
	if err != nil {
		return
	}
	now := time.Now().Unix()
	var renewals []uint
	db.Model(&model.Renewal{}).Where("next<=?", now).Order("next").Limit(100).Pluck("client_id", &renewals)
	for _, id := range renewals {
		if processRenewal(id, now) != nil {
			db.Model(&model.Renewal{}).Where("client_id=?", id).Updates(map[string]any{"next": now + 3600, "status": "Needs review"})
		}
	}
	if len(renewals) > 0 {
		syncPayments()
	}
	refreshRates(p, now)
	// Establish service reachability without creating a payment or sending credentials.
	endpoints := map[string]string{"zarinpal": zarin, "zibal": zibal, "nextpay": nextpay, "aqaye": aqaye, "vandar": vandar, "paystar": paystar, "bitpay": bitpay, "nowpayments": nowpay, "plisio": plisio, "kartik": kartikPayments, "trx": "https://api.trongrid.io/", "ton": "https://toncenter.com/"}
	for name, endpoint := range endpoints {
		if !p.Gateways[name].Enabled {
			continue
		}
		resp, e := safeHTTP.Head(endpoint)
		ok := e == nil
		if resp != nil {
			resp.Body.Close()
			ok = ok && (resp.StatusCode >= 200 && resp.StatusCode < 300 || resp.StatusCode == 405 || resp.StatusCode == 400 || resp.StatusCode == 401 || resp.StatusCode == 403 || resp.StatusCode == 404)
		}
		// A HEAD response cannot certify a merchant key or reverse a
		// recent checkout failure. Reopen for a trial after a cooldown.
		if !ok {
			reportGateway(name, false)
			continue
		}
		gateways.Lock()
		h := gateways.data[name]
		h.Last = time.Now().Unix()
		gateways.data[name] = h
		gateways.Unlock()
		if h.Failures > 0 && now-h.LastFailure >= 600 {
			allowTrial(name)
		}

	}
}

func allowTrial(name string) {
	gateways.Lock()
	defer gateways.Unlock()
	h := gateways.data[name]
	if h.LastFailure > time.Now().Unix()-600 {
		return
	}
	h.Down = false
	h.Failures = 0
	gateways.data[name] = h
}
