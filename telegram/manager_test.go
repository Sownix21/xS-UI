package telegram

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sownix21/xS-UI/database"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestSettingsRoundTripAndRedaction(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "telegram")
	m := New(dir, nil)
	cfg := Settings{AdminID: "42", Token: "123:abcdefghijklmnopqrstuvwxyz"}
	if err := m.Save(cfg); err != nil {
		t.Fatal(err)
	}
	if err := m.Save(Settings{AdminID: "43"}); err != nil {
		t.Fatal(err)
	}
	m.Stop()
	if err := m.Start(); err != nil {
		t.Fatal(err)
	}
	status := m.Status()
	body, _ := json.Marshal(status)
	if !status.HasToken || status.AdminID != "43" || strings.Contains(string(body), cfg.Token) {
		t.Fatalf("unexpected public status %s", body)
	}
	if err := m.Save(Settings{Enabled: true, AdminID: "-1"}); err == nil {
		t.Fatal("accepted invalid admin ID")
	}
	if m.Status() != status {
		t.Fatal("failed save changed settings")
	}
	m.Stop()
	if err := m.Save(cfg); err == nil {
		t.Fatal("started worker after shutdown")
	}
}

func TestSourceDistribution(t *testing.T) {
	file, err := writeWorker(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(file)
	z, err := zip.OpenReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	for _, name := range []string{"__main__.py", "xsui_bot/__init__.py", "xsui_bot/bot.py", "xsui_bot/admin_tools.py", "LICENSE"} {
		f, err := z.Open(name)
		if err != nil {
			t.Fatalf("missing %s: %v", name, err)
		}
		f.Close()
	}
}

func TestPanelBackupRestoresBotSettings(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XSUI_DB_FOLDER", root)
	dir := filepath.Join(root, "telegram")
	stateDir := filepath.Join(dir, "data")
	if err := os.MkdirAll(stateDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stateDir, "assignments.json"), []byte(`{"42":[1]}`), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := Settings{Token: "123:abcdefghijklmnopqrstuvwxyz", AdminID: "42"}
	if err := New(dir, nil).Save(cfg); err != nil {
		t.Fatal(err)
	}
	if err := database.InitDB(filepath.Join(dir, "panel.db")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB, _ := database.GetDB().DB(); sqlDB.Close() })
	m := NewPanel(dir, nil, database.GetDB)
	if err := m.Start(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "config.json")); !os.IsNotExist(err) {
		t.Fatal("legacy credential file still present")
	}
	contents, err := database.GetDb("stats,changes")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "backup.db")
	if err := os.WriteFile(path, contents, 0600); err != nil {
		t.Fatal(err)
	}
	restored, err := gorm.Open(sqlite.Open(path))
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := restored.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	m = NewPanel(t.TempDir(), nil, func() *gorm.DB { return restored })
	if err := m.Start(); err != nil {
		t.Fatal(err)
	}
	restoredState, err := os.ReadFile(filepath.Join(m.dir, "data", "assignments.json"))
	if err != nil || string(restoredState) != `{"42":[1]}` {
		t.Fatal("worker assignments missing after restore", err)
	}
	if m.settings != cfg {
		t.Fatal("restored configuration differs")
	}
}
