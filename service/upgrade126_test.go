package service

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
)

func TestDeviceChangeHistory(t *testing.T) {
	c := operationDB(t)
	for i, system := range []string{"Android 11", "Android 13", "iOS 18", ""} {
		if err := AdmitDevice(database.GetDB(), &c, "same", "phone", system, "app", "::1"); err != nil {
			t.Fatal(err)
		}
		rows, err := Devices(&c, true)
		if err != nil || len(rows) != 1 || int64(rows[0].Fetches) != int64(i+1) || (rows[0].ChangedAt > 0) != (i > 1) {
			t.Fatalf("fetch %d: %+v %v", i, rows, err)
		}
	}
}

func TestEpisodeAndRecovery(t *testing.T) {
	s := testPulseDB(t, t.TempDir())
	tx, err := s.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for i := 1800; i < 2400; i += 30 {
		if _, err = tx.Exec("INSERT INTO samples(at,running) VALUES(?,1)", i); err != nil {
			t.Fatal(err)
		}
	}
	for _, stmt := range []string{
		"INSERT INTO incidents VALUES(1800,1,'X','in','vless','Possible outage',0,0,0,15)",
		"INSERT INTO paths VALUES(2100,1,'X','','','',0,0,0,'in','vless','tcp',21,20,1,18,0,0,0)",
	} {
		if _, err = tx.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	for _, b := range []int64{1800, 2100} {
		rows, e := updateEpisodes(tx, b)
		if e != nil || len(rows) != 1 || rows[0].Time != 1800 || (rows[0].Recovered > 0) != (b == 2100) {
			t.Fatal(rows, e)
		}
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	v, err := s.trend(1, 1, "in", "vless", 2400)
	if err != nil || len(v) != 1 || v[0].Replied != 18 {
		t.Fatal(v, err)
	}
}

func TestSnapshotUpgradeAndRetention(t *testing.T) {
	t.Setenv("XSUI_DB_FOLDER", t.TempDir())
	c := operationDB(t)
	db := database.GetDB()
	if e := db.Exec("INSERT OR REPLACE INTO settings(key,value) VALUES('version','1.2.5')").Error; e != nil {
		t.Fatal(e)
	}
	if _, e := BackupSettings(true, 24, 1); e != nil {
		t.Fatal(e)
	}
	now := time.Now().UTC().Truncate(time.Second)
	manual := filepath.Join(backupDir(), "manual.db")
	if e := os.WriteFile(manual, []byte("test"), 0600); e != nil {
		t.Fatal(e)
	}
	for _, d := range []time.Duration{-48 * time.Hour, 0, time.Minute} {
		if e := runBackup(now.Add(d)); e != nil {
			t.Fatal(e)
		}
	}
	files, err := filepath.Glob(filepath.Join(backupDir(), "xs-auto-*.db"))
	if err != nil || len(files) != 1 {
		t.Fatal(files, err)
	}
	if _, e := os.Stat(manual); e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile(files[0])
	if e != nil || !bytes.HasPrefix(raw, []byte("SQLite format 3\x00")) {
		t.Fatal("not SQLite", e)
	}
	info, e := database.PreviewImport(bytes.NewReader(raw))
	if e != nil || info.Clients != 1 || info.Admins == 0 || info.Version != "1.2.5" {
		t.Fatal(info, e)
	}
	var version string
	if db != database.GetDB() || db.Raw("select value from settings where key='version'").Scan(&version).Error != nil || version != "1.2.5" || db.First(&c, c.Id).Error != nil {
		t.Fatal("preview affected live data")
	}
	if _, e = database.PreviewImport(bytes.NewReader([]byte("broken"))); e == nil {
		t.Fatal("invalid db accepted")
	}
}

func TestPaidQueueSurvivesFifthFailure(t *testing.T) {
	operationDB(t)
	db := database.GetDB()
	inv := model.Invoice{ID: "retry", State: "paid", ClientID: 999, Failures: 5, CreatedAt: time.Now().Unix()}
	if e := db.Create(&inv).Error; e != nil {
		t.Fatal(e)
	}
	ReconcilePayments()
	ReconcilePayments()
	if e := db.First(&inv).Error; e != nil || inv.Failures != 6 || inv.NextRetry <= time.Now().Unix() || inv.FailureCode != "buyer" || inv.State != "paid" {
		t.Fatal(inv, e)
	}
}
