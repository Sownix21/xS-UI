package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/internal/botstate"
	"github.com/Sownix21/xS-UI/logger"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const cleanupKey = "clients.cleanup"
const cleanupDay int64 = 86400

type CleanupPolicy struct {
	Enabled bool
	Days    int64
	Exclude []uint
	Groups  []string
}
type archiveItem struct {
	ID               uint
	Name, Group      string
	Expiry, Deadline int64
}
type cleanupView struct {
	Policy            CleanupPolicy
	Preview, Archived []archiveItem
}

func cleanupPolicy(db *gorm.DB) (CleanupPolicy, error) {
	p := CleanupPolicy{Days: 30, Exclude: []uint{}, Groups: []string{}}
	err := readDistributionDB(db, cleanupKey, &p)
	if err == nil {
		err = p.validate()
	}
	return p, err
}
func (p CleanupPolicy) validate() error {
	if p.Days < 1 || p.Days > 3650 {
		return errors.New("invalid archive grace period")
	}
	return nil
}

// Only automatic expiry qualifies. Keep active financial obligations and
// nonzero wallet balances attached to a reachable account.
func (p CleanupPolicy) candidates(db *gorm.DB, now int64) *gorm.DB {
	q := db.Model(&model.Client{}).Where("enable = false AND depleted = true AND delay_start = false AND expiry > 0 AND expiry <= ? AND expiry <> archive_hold AND volume > 0", now)
	if len(p.Exclude) > 0 {
		q = q.Where("id NOT IN ?", p.Exclude)
	}
	if len(p.Groups) > 0 {
		q = q.Where("COALESCE(`group`,'') NOT IN ?", p.Groups)
	}
	return q.Where("NOT EXISTS (SELECT 1 FROM renewals r WHERE r.client_id=clients.id AND r.born=clients.created_at)").
		Where(`NOT EXISTS (SELECT 1 FROM invoices i WHERE
 ((i.client_id=clients.id AND i.client_created=clients.created_at) OR (i.issued_id=clients.id AND i.issued_at=clients.created_at))
 AND (i.refund_pending<>'' OR i.state NOT IN ('delivered','expired','rejected','cancelled','refunded','canceled')))`).
		Where(`COALESCE((SELECT SUM(w.wallet_delta) FROM invoices w WHERE w.client_id=clients.id AND w.client_created=clients.created_at AND w.state='delivered'),0)=0`)
}
func pendingBotOrders() (map[uint]bool, error) {
	l, e := readLedger(assignmentDir())
	skip := map[uint]bool{}
	for _, o := range l.Orders {
		switch o.Status {
		case "pending", "approved", "creating", "receipt", "paid", "review":
			skip[o.ClientID] = true
		}
	}
	return skip, e
}
func (p CleanupPolicy) cycle(c model.Client) string { return fmt.Sprintf("%d/%d", c.Expiry, p.Days) }
func (p CleanupPolicy) notice(c model.Client, uid, now int64) model.WorkerJob {
	cycle := p.cycle(c)
	return model.WorkerJob{ID: digest(fmt.Sprintf("archive/%d/%d/%d/%s", uid, c.Id, c.CreatedAt, cycle)), UID: uid, ClientID: c.Id, Born: c.CreatedAt, Action: "archiveWarning", Target: cycle, Actor: "bot", State: "pending", Created: now}
}
func (p CleanupPolicy) half() int64 { return p.Days * cleanupDay / 2 }

func ClientCleanup(action, actor string, raw json.RawMessage, id uint) (any, error) {
	db := database.GetDB()
	p, err := cleanupPolicy(db)
	if err != nil {
		return nil, err
	}
	switch action {
	case "cleanupSave", "cleanupPreview":
		if err = json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		if err = p.validate(); err != nil {
			return nil, err
		}
		if action == "cleanupSave" {
			if err = writeDistribution(cleanupKey, p); err != nil {
				return nil, err
			}
			RecordEvent(db, "cleanup.settings", actor)
		}
	case "cleanupRestore":
		err = db.Transaction(func(tx *gorm.DB) error {
			result := tx.Unscoped().Model(&model.Client{}).Where("id=? AND archived_at IS NOT NULL", id).Updates(map[string]any{"archived_at": nil, "archive_hold": gorm.Expr("expiry"), "enable": false})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected != 1 {
				return gorm.ErrRecordNotFound
			}
			RecordEvent(tx, "cleanup.restore", fmt.Sprintf("%s #%d", actor, id))
			return nil
		})
		if err != nil {
			return nil, err
		}
		MarkUpdated()
	}
	v := cleanupView{Policy: p, Preview: []archiveItem{}, Archived: []archiveItem{}}
	skip, e := pendingBotOrders()
	if e != nil {
		return nil, e
	}
	var rows []model.Client
	if e = p.candidates(db, time.Now().Unix()).Select("id", "name", "group", "expiry").Order("expiry").Find(&rows).Error; e != nil {
		return nil, e
	}
	for _, c := range rows {
		if !skip[c.Id] {
			v.Preview = append(v.Preview, archiveItem{c.Id, c.Name, c.Group, c.Expiry, c.Expiry + p.Days*cleanupDay})
		}
	}
	e = db.Unscoped().Model(&model.Client{}).Select("id", "name", "group", "expiry").Where("archived_at IS NOT NULL").Order("archived_at DESC").Scan(&v.Archived).Error
	return v, e
}

func RunClientCleanup() {
	if err := runCleanup(database.GetDB(), time.Now().Unix()); err != nil {
		logger.Warning("expired client archive: ", err)
	}
}
func runCleanup(db *gorm.DB, now int64) error {
	p, e := cleanupPolicy(db)
	if e != nil || !p.Enabled {
		return e
	}
	var ids []uint
	if e = p.candidates(db, now-p.half()).Pluck("id", &ids).Error; e != nil || len(ids) == 0 {
		return e
	}
	owners, e := botstate.ByClient(assignmentDir())
	if e != nil {
		return e
	}
	skip, e := pendingBotOrders()
	if e != nil {
		return e
	}
	changed := false
	defer func() {
		if changed {
			MarkUpdated()
		}
	}()
	for _, id := range ids {
		if skip[id] {
			continue
		}
		e = db.Transaction(func(tx *gorm.DB) error {
			current, err := cleanupPolicy(tx)
			if err != nil || !current.Enabled {
				return err
			}
			var c model.Client
			result := current.candidates(tx, now-current.half()).Where("id=?", id).Select("id", "created_at", "expiry").Limit(1).Find(&c)
			if result.Error != nil || result.RowsAffected == 0 {
				return result.Error
			}
			due := c.Expiry + current.Days*cleanupDay
			ready := now >= due
			for _, uid := range owners[id] {
				job := current.notice(c, uid, now)
				var old model.WorkerJob
				got := tx.Where("id=?", job.ID).Limit(1).Find(&old)
				if got.Error != nil {
					return got.Error
				}
				// An already expired account gets at least half a grace period
				// after a successful warning, even if cleanup was enabled late.
				if old.State == "done" {
					ready = ready && now >= old.Next+current.half()
					continue
				}
				ready = false
				if got.RowsAffected == 0 {
					if err = tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&job).Error; err != nil {
						return err
					}
				} else if old.State == "cancelled" || old.State == "failed" && old.Next+cleanupDay <= now {
					if err = tx.Save(&job).Error; err != nil {
						return err
					}
				}
			}
			if !ready {
				return nil
			}
			result = tx.Model(&model.Client{}).Where("id=? AND created_at=? AND expiry=? AND enable=false AND depleted=true", id, c.CreatedAt, c.Expiry).Update("archived_at", time.Unix(now, 0))
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 1 {
				changed = true
				RecordEvent(tx, "cleanup.archive", fmt.Sprintf("#%d", id))
			}
			return nil
		})
		if e != nil {
			return e
		}
	}
	return nil
}
func archiveNotice(db *gorm.DB, j model.WorkerJob, c model.Client, now int64) (int64, bool) {
	p, e := cleanupPolicy(db)
	if e != nil || !p.Enabled || j.Target != p.cycle(c) || c.Expiry+p.half() > now {
		return 0, false
	}
	var count int64
	if p.candidates(db, now).Where("id=?", c.Id).Count(&count).Error != nil || count != 1 {
		return 0, false
	}
	skip, e := pendingBotOrders()
	if e != nil || skip[c.Id] {
		return 0, false
	}
	owners, e := botstate.LinkedUsers(assignmentDir(), c.Id)
	if e != nil || !slices.Contains(owners, j.UID) {
		return 0, false
	}
	return p.half() / 3600, true
}
