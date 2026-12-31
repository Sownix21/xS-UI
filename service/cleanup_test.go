package service

import (
	"fmt"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestArchiveGrace(t *testing.T) {
	t.Setenv("XSUI_DB_FOLDER", t.TempDir())
	c := operationDB(t)
	db := database.GetDB()
	now := time.Now().Unix()
	c.Expiry = now - 15*cleanupDay
	c.Depleted = true
	c.Enable = false
	if e := db.Save(&c).Error; e != nil {
		t.Fatal(e)
	}
	if e := os.MkdirAll(assignmentDir(), 0700); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(assignmentDir(), "assignments.json"), []byte(fmt.Sprintf(`{"123":[%d]}`, c.Id)), 0600); e != nil {
		t.Fatal(e)
	}
	run := func(at int64) {
		t.Helper()
		if err := runCleanup(db, at); err != nil {
			t.Fatal(err)
		}
	}
	jobs := func(want int) {
		t.Helper()
		var list []model.WorkerJob
		if e := db.Find(&list).Error; e != nil || len(list) != want {
			t.Fatal(len(list), e)
		}
	}
	run(now)
	jobs(0)
	if err := writeDistribution(cleanupKey, CleanupPolicy{Enabled: true, Days: 30}); err != nil {
		t.Fatal(err)
	}
	run(now - 1)
	jobs(0)
	run(now)
	run(now)
	jobs(1)
	out, e := workerRequest(BotPayment{Action: "synced"})
	if e != nil {
		t.Fatal(e)
	}
	j := out.([]model.WorkerJob)[0]
	if j.Action != "archiveWarning" || j.Hours != 360 || j.Target != c.Name || j.UID != 123 {
		t.Fatal(j)
	}
	renewed := c
	renewed.Expiry += 31 * cleanupDay
	if _, ok := archiveNotice(db, j, renewed, now); ok {
		t.Fatal("stale warning")
	}
	run(now + 20*cleanupDay)
	if db.First(&model.Client{}, c.Id).Error != nil {
		t.Fatal("archived before delivery")
	}
	if _, e = workerRequest(BotPayment{Action: "job", ID: j.ID, Approve: true}); e != nil {
		t.Fatal(e)
	}
	due := now + 16*cleanupDay
	run(due)
	if db.First(&model.Client{}, c.Id).Error == nil {
		t.Fatal("still active")
	}
	v, e := ClientCleanup("cleanupStatus", "admin", nil, 0)
	if e != nil || len(v.(cleanupView).Archived) != 1 || v.(cleanupView).Archived[0].ID != c.Id {
		t.Fatal(v, e)
	}
	if _, e = ClientCleanup("cleanupRestore", "admin", nil, c.Id); e != nil {
		t.Fatal(e)
	}
	run(due + cleanupDay)
	var restored model.Client
	if db.First(&restored, c.Id).Error != nil || restored.Enable || restored.PortalKey != c.PortalKey {
		t.Fatal("restore failed")
	}
}
func TestArchiveSafeguards(t *testing.T) {
	t.Setenv("XSUI_DB_FOLDER", t.TempDir())
	c := operationDB(t)
	db := database.GetDB()
	now := time.Now().Unix()
	c.Expiry = now - 40*cleanupDay
	c.Enable = false
	c.Depleted = true
	c.Group = "skip"
	if e := db.Save(&c).Error; e != nil {
		t.Fatal(e)
	}
	check := func(p CleanupPolicy, want int64) {
		t.Helper()
		var n int64
		if e := p.candidates(db, now).Count(&n).Error; e != nil || n != want {
			t.Fatal(n, e)
		}
	}
	p := CleanupPolicy{Enabled: true, Days: 30}
	check(p, 1)
	check(CleanupPolicy{Groups: []string{"skip"}}, 0)
	check(CleanupPolicy{Exclude: []uint{c.Id}}, 0)
	for k, v := range map[string]any{"enable": true, "depleted": false, "volume": 0, "delay_start": true, "expiry": now + 10} {
		db.Model(&model.Client{}).Where("id=?", c.Id).Update(k, v)
		check(p, 0)
		db.Save(&c)
	}
	inv := model.Invoice{ID: "hold", ClientID: c.Id, ClientCreated: c.CreatedAt, State: "review"}
	if e := db.Create(&inv).Error; e != nil {
		t.Fatal(e)
	}
	check(p, 0)
	inv.State = "delivered"
	inv.WalletDelta = 100
	db.Save(&inv)
	check(p, 0)
	inv.WalletDelta = 0
	inv.RefundPending = "review"
	db.Save(&inv)
	check(p, 0)
	inv.RefundPending = ""
	db.Save(&inv)
	check(p, 1)
	db.Create(&model.Renewal{ClientID: c.Id, Born: c.CreatedAt})
	check(p, 0)
}
