package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/internal/botstate"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"sync"
	"time"
)

type BotOptions struct {
	Name, Welcome, Support, Revision string
	Menu                             []string
	Days                             []int
	Reminders                        bool
	Cooldown                         int
	Timezone                         string
	CPU, RAM                         int
	Membership                       json.RawMessage
	LegacyGuides                     json.RawMessage `json:"Guides,omitempty"`
}

var menuItems = []string{"usage", "buy", "renew", "wallet", "history", "devices", "apps", "guides", "support"}

func botOptions() (BotOptions, error) {
	var o BotOptions
	if e := readDistribution("telegram.options", &o); e != nil {
		return o, e
	}
	if o.Timezone != "" {
		return o, nil
	}
	v := legacySettings()
	o.Timezone, _ = v["ADMIN_TIMEZONE"].(string)
	if !slices.Contains(botZones, o.Timezone) {
		o.Timezone = "UTC"
	}
	threshold := func(key string, fallback int) int {
		n, err := strconv.Atoi(fmt.Sprint(v[key]))
		if err != nil || n < 1 || n > 100 {
			return fallback
		}
		return n
	}
	o.CPU = threshold("CPU_ALERT_THRESHOLD", 90)
	o.RAM = threshold("RAM_ALERT_THRESHOLD", 85)
	if o.Revision != "" {
		return o, nil
	}
	o.Name, _ = v["BOT_DISPLAY_NAME"].(string)
	if o.Name == "" {
		o.Name = "xS-UI Bot"
	}
	o.Menu = menuItems
	o.Days = []int{1, 3, 5}
	o.Reminders = true
	o.Cooldown = 23
	raw, e := os.ReadFile(filepath.Join(assignmentDir(), "required_membership.json"))
	if e == nil {
		o.Membership = raw
	} else if !os.IsNotExist(e) {
		return o, e
	}
	if o.Membership == nil {
		o.Membership = []byte(`{"version":1,"enabled":false,"chats":[]}`)
	}
	return o, nil
}

var chatURL = regexp.MustCompile(`^https://t\.me/([a-zA-Z][a-zA-Z0-9_]{3,31}|\+[a-zA-Z0-9_-]+|joinchat/[a-zA-Z0-9_-]+)/?$`)
var botZones = []string{"UTC", "IRAN", "RUSSIA", "CHINA"}

func SaveBotOptions(o BotOptions) error {
	bad := errors.New("check bot menu, support URL, reminder schedule, membership, timezone and alert thresholds")
	if !slices.Contains(botZones, o.Timezone) || o.CPU < 1 || o.CPU > 100 || o.RAM < 1 || o.RAM > 100 {
		return bad
	}
	if len([]rune(o.Name)) < 2 || len([]rune(o.Name)) > 48 || len(o.Welcome) > 2000 || o.Support != "" && !chatURL.MatchString(o.Support) || o.Cooldown < 1 || o.Cooldown > 720 || len(o.Days) > 30 || len(o.Menu) == 0 {
		return bad
	}
	for i, s := range o.Menu {
		if !slices.Contains(menuItems, s) || slices.Contains(o.Menu[:i], s) {
			return bad
		}
	}
	for _, n := range o.Days {
		if n < 0 || n > 3650 {
			return bad
		}
	}
	var m struct {
		Version int
		Enabled bool
		Chats   []struct {
			ID         int64
			Title, URL string
		}
	}
	if json.Unmarshal(o.Membership, &m) != nil || m.Version != 1 || m.Chats == nil || len(m.Chats) > 8 || m.Enabled && len(m.Chats) == 0 {
		return bad
	}
	seen := map[int64]bool{}
	for _, c := range m.Chats {
		if c.ID >= 0 || seen[c.ID] || len(c.Title) == 0 || len(c.Title) > 256 || !chatURL.MatchString(c.URL) {
			return bad
		}
		seen[c.ID] = true
	}
	old := o.Revision
	o.Revision = model.NewAccessToken()
	defer wakeCommerce()
	return database.GetDB().Transaction(func(tx *gorm.DB) error {
		var row model.Distribution
		var previous BotOptions
		r := tx.Where("id=?", "telegram.options").Limit(1).Find(&row)
		if r.Error != nil || r.RowsAffected > 0 && json.Unmarshal(row.Payload, &previous) != nil || previous.Revision != old {
			return errCheckout
		}
		// Accept guide edits only from Telegram. Keep an existing legacy snapshot
		// for upgrades where the worker has not yet written its local file.
		o.LegacyGuides = previous.LegacyGuides
		data, e := json.Marshal(o)
		if e != nil {
			return e
		}
		return tx.Save(&model.Distribution{ID: "telegram.options", Payload: data}).Error
	})
}

// Closing the current generation wakes the loopback subscriber without polling SQLite.
var worker = struct {
	sync.Mutex
	signal   chan struct{}
	revision string
	ack      string
	last     int64
}{signal: make(chan struct{}), revision: model.NewAccessToken()}

func wakeCommerce() {
	worker.Lock()
	defer worker.Unlock()
	close(worker.signal)
	worker.signal = make(chan struct{})
	worker.revision = model.NewAccessToken()
}
func WatchCommerce(ctx context.Context, r string) string {
	worker.Lock()
	ch := worker.signal
	rev := worker.revision
	worker.Unlock()
	if rev == r {
		select {
		case <-ch:
		case <-time.After(7 * time.Second):
		case <-ctx.Done():
		}
	}
	worker.Lock()
	defer worker.Unlock()
	return worker.revision
}
func WorkerOverview() (any, error) {
	db := database.GetDB()
	o, e := botOptions()
	if e != nil {
		return nil, e
	}
	worker.Lock()
	rev, ack, last := worker.revision, worker.ack, worker.last
	worker.Unlock()
	var pending, failed int64
	var jobs []model.WorkerJob
	db.Model(&model.Invoice{}).Where("state='review'").Count(&pending)
	db.Model(&model.Invoice{}).Where("notice_attempts>0 AND notified<>state").Count(&failed)
	var noticeFailures int64
	db.Model(&model.WorkerJob{}).Where("state='failed' AND created>?", time.Now().Unix()-86400).Count(&noticeFailures)
	failed += noticeFailures
	db.Where("actor<>'bot' OR state='failed'").Order("created DESC,rowid DESC").Limit(40).Find(&jobs)
	ledger, _ := readLedger(assignmentDir())
	for _, i := range ledger.Orders {
		if i.Status == "pending" {
			pending++
		}
	}
	o.LegacyGuides = nil
	return map[string]any{"Options": o, "Linked": botstate.LinkedCount(assignmentDir()), "Pending": pending, "Failures": failed, "Jobs": jobs, "Revision": rev, "Ack": ack, "Last": last}, nil
}

func ClientCommerce(c model.Client) (any, error) {
	if c.Id == 0 {
		return nil, errCheckout
	}
	db := database.GetDB()
	ids, e := botstate.LinkedUsers(assignmentDir(), c.Id)
	if e != nil && !os.IsNotExist(e) {
		return nil, e
	}
	users := []model.BotContact{}
	for _, id := range ids {
		u := model.BotContact{UID: id}
		db.Where("uid=?", id).Limit(1).Find(&u)
		if lang, e := botstate.Language(assignmentDir(), id); e == nil {
			u.Language = lang
		}
		users = append(users, u)
	}
	var renewal model.Renewal
	db.Where("client_id=? AND born=?", c.Id, c.CreatedAt).Limit(1).Find(&renewal)
	var rows []model.Invoice
	if e := db.Select("id,title,amount,method,currency,created_at,state,closed,renew,issued_id").Where("(client_id=? AND client_created=?) OR (issued_id=? AND issued_at=?)", c.Id, c.CreatedAt, c.Id, c.CreatedAt).Order("created_at DESC").Limit(100).Find(&rows).Error; e != nil {
		return nil, e
	}
	credit, e := balance(db, &c)
	return map[string]any{"Users": users, "Balance": credit, "Renewal": renewal, "Invoices": rows}, e
}
func QueueWorker(actor, action, target string, c model.Client, uid int64) error {
	if action == "sync" {
		wakeCommerce()
		return nil
	}
	switch action {
	case "link", "unlink":
		if uid < 1 || uid > 1<<52 || c.Id == 0 {
			return errCheckout
		}
	case "approve", "reject", "show":
		ledger, e := readLedger(assignmentDir())
		if e != nil {
			return e
		}
		i, ok := ledger.Orders[target]
		if !ok || action != "show" && i.Status != "pending" {
			return errCheckout
		}
	default:
		return errCheckout
	}
	defer wakeCommerce()
	now := time.Now().Unix()
	return database.GetDB().Transaction(func(tx *gorm.DB) error {
		var n int64
		if action == "approve" || action == "reject" {
			if tx.Model(&model.WorkerJob{}).Where("target=? AND state='pending' AND action IN ('approve','reject')", target).Count(&n).Error != nil || n != 0 {
				return errCheckout
			}
		}
		return tx.Create(&model.WorkerJob{ID: model.NewAccessToken(), Actor: actor, Action: action, Target: target, UID: uid, ClientID: c.Id, Born: c.CreatedAt, State: "pending", Created: now}).Error
	})
}
func workerRequest(r BotPayment) (any, error) {
	db := database.GetDB()
	now := time.Now().Unix()
	switch r.Action {
	case "schedule":
		return true, scheduleNotices(db, now)
	case "options":
		o, e := botOptions()
		if e != nil {
			return nil, e
		}
		p, _, e := paymentConfig(db)
		if e != nil {
			return nil, e
		}
		if p.Manual == nil {
			p.Manual = legacyManual()
		}
		buy := false
		for _, offer := range p.Offers {
			if p.Base != "" && offer.InboundIDs != "" && allows(offer.Channels, "telegram") && (p.Manual.available(offer, "telegram") || len(p.gatewayMethods(offer, true)) > 0) && p.PublicSales != nil && p.PublicSales.Enabled && p.PublicSales.Telegram && !salesPaused() {
				buy = true
			}
		}
		return map[string]any{"ConfigRevision": (&ConfigService{}).Revision(), "Options": o, "Manual": p.Manual, "Buy": buy, "Web": p.hasExternal() || p.CardEnabled, "Wallet": p.WalletEnabled}, nil
	case "preferences":
		u := model.BotContact{}
		err := db.Where("uid=?", r.UID).Limit(1).Find(&u).Error
		return u, err
	case "contact":
		if r.UID <= 0 {
			return nil, errCheckout
		}
		u := model.BotContact{UID: r.UID}
		if e := db.Where("uid=?", r.UID).Limit(1).Find(&u).Error; e != nil {
			return nil, e
		}
		u.Username = r.ID
		u.Language = r.Language
		u.Last = now
		if r.Revision == "payments" {
			u.MutePayments = r.Approve
		}
		if r.Revision == "reminders" {
			u.MuteReminders = r.Approve
		}
		return u, db.Save(&u).Error
	case "synced":
		worker.Lock()
		worker.ack = r.Revision
		worker.last = now
		worker.Unlock()
		var jobs []model.WorkerJob
		if e := db.Where("state='pending' AND next<=?", now).Order("created").Limit(16).Find(&jobs).Error; e != nil {
			return nil, e
		}
		for j, v := range jobs {
			if v.ClientID > 0 {
				var c model.Client
				if db.Where("id=? AND created_at=?", v.ClientID, v.Born).First(&c).Error != nil || !readyNotice(db, v, c, now) {
					jobs[j].Action = "stale"
				} else if v.Action == "archiveWarning" {
					hours, ok := archiveNotice(db, v, c, now)
					if !ok {
						jobs[j].Action = "stale"
					} else {
						jobs[j].Target = c.Name
						jobs[j].Hours = hours
					}
				} else if v.Action == "reminder" || v.Action == "expired" || v.Action == "quota" {
					jobs[j].Target = c.Name
					jobs[j].Days = (c.Expiry - now) / 86400
				}
			}
		}
		return jobs, nil
	case "job":
		var j model.WorkerJob
		if db.Where("id=? AND state='pending'", r.ID).Take(&j).Error != nil {
			return nil, errCheckout
		}
		j.Attempts++
		j.Next = now + min(int64(3600), int64(10)<<min(j.Attempts, 8))
		if r.Revision == "stale" {
			j.State = "cancelled"
		} else if r.Approve {
			j.State = "done"
			if j.Action == "archiveWarning" {
				j.Next = now
			}
		} else if j.Attempts >= 8 || r.Revision == "stale" {
			j.State = "failed"
		}
		return true, db.Save(&j).Error
	}
	return nil, fmt.Errorf("unknown worker action")
}

// Audit only plan labels and prices. Never serialize payment credentials into the job log.
func logPrices(db *gorm.DB, actor string, old, next PaymentConfig) error {
	prices := func(p PaymentConfig) map[string]string {
		out := map[string]string{}
		if p.Manual != nil {
			out["Telegram"] = fmt.Sprintf("%d %s / 30d", p.Manual.Monthly, p.Manual.Currency)
		}
		for n, o := range p.Offers {
			value := fmt.Sprintf("%d TOMAN", o.Amount)
			if p.Manual != nil && o.ManualPrice != 0 {
				value += fmt.Sprintf(" / %d %s", o.ManualPrice, p.Manual.Currency)
			}
			out[fmt.Sprintf("%d · %s", n+1, o.Title)] = value
		}
		if p.PublicSales != nil {
			for key, o := range p.PublicSales.Bot.Plans {
				out[key+" · "+o.Title] = fmt.Sprintf("%d %s", o.Price, o.Currency)
			}
		}
		return out
	}
	a, b := prices(old), prices(next)
	for k := range a {
		if _, ok := b[k]; !ok {
			b[k] = "—"
		}
	}
	var rows []model.WorkerJob
	for k, value := range b {
		if value != a[k] {
			rows = append(rows, model.WorkerJob{ID: model.NewAccessToken(), Created: time.Now().Unix(), Actor: actor, Action: "price", Target: k + " · " + a[k] + " → " + value, State: "done"})
		}
	}
	if len(rows) > 0 {
		return db.CreateInBatches(rows, 50).Error
	}
	return nil
}

// Persist only identities and due dates. Delivery rechecks both recipient and entitlement.
func scheduleNotices(db *gorm.DB, now int64) error {
	o, e := botOptions()
	if e != nil {
		return e
	}
	owners, e := botstate.ByClient(assignmentDir())
	if e != nil || len(owners) == 0 {
		return e
	}
	var clients []model.Client
	if e = db.Select("id,created_at,expiry,enable,depleted,volume,up,down,total_up,total_down").Where("depleted=true OR (enable=true AND expiry>?)", now).Find(&clients).Error; e != nil {
		return e
	}
	var muted []int64
	if e = db.Model(&model.BotContact{}).Where("mute_reminders=true").Pluck("uid", &muted).Error; e != nil {
		return e
	}
	var jobs []model.WorkerJob
	for _, c := range clients {
		kind := ""
		cycle := fmt.Sprint(c.Expiry)
		switch {
		case c.Depleted && c.Expiry > 0 && c.Expiry <= now:
			// Avoid sending historical expiry notices when upgrading an existing panel.
			if c.Expiry < now-86400 {
				continue
			}
			kind = "expired"
		case c.Depleted && c.Volume > 0 && c.Up+c.Down >= c.Volume:
			kind = "quota"
			cycle = fmt.Sprintf("%d-%d-%d", c.Volume, c.TotalUp, c.TotalDown)
		case c.Enable && o.Reminders && c.Expiry > now && slices.Contains(o.Days, int((c.Expiry-now)/86400)):
			kind = "reminder"
			cycle += fmt.Sprintf("-%d", (c.Expiry-now)/86400)
		default:
			continue
		}
		for _, uid := range owners[c.Id] {
			if slices.Contains(muted, uid) {
				continue
			}
			id := digest(fmt.Sprintf("%d/%d/%d/%s/%s", uid, c.Id, c.CreatedAt, kind, cycle))
			jobs = append(jobs, model.WorkerJob{ID: id, ClientID: c.Id, Born: c.CreatedAt, UID: uid, Actor: "bot", Action: kind, Target: cycle, Created: now, State: "pending"})
		}
	}
	if len(jobs) == 0 {
		return nil
	}
	return db.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(jobs, 100).Error
}
func readyNotice(db *gorm.DB, j model.WorkerJob, c model.Client, now int64) bool {
	if j.Action == "archiveWarning" {
		return true
	} // validated separately at dispatch
	if j.Action == "expired" {
		return c.Depleted && c.Expiry >= now-86400 && c.Expiry <= now && fmt.Sprint(c.Expiry) == j.Target
	}
	if j.Action == "quota" {
		return c.Depleted && c.Volume > 0 && c.Up+c.Down >= c.Volume && fmt.Sprintf("%d-%d-%d", c.Volume, c.TotalUp, c.TotalDown) == j.Target
	}
	if j.Action != "reminder" {
		return j.Created+3600 >= now
	}
	opts, e := botOptions()
	if e != nil || !opts.Reminders || !c.Enable || c.Expiry <= now || fmt.Sprintf("%d-%d", c.Expiry, (c.Expiry-now)/86400) != j.Target || !slices.Contains(opts.Days, int((c.Expiry-now)/86400)) {
		return false
	}
	var n int64
	return db.Model(&model.WorkerJob{}).Where("client_id=? AND uid=? AND state='done' AND action='reminder' AND created>?", c.Id, j.UID, now-int64(opts.Cooldown)*3600).Count(&n).Error == nil && n == 0
}
