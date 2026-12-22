package database

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/Sownix21/xS-UI/config"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/internal/testutil"
	"github.com/Sownix21/xS-UI/logger"
	"github.com/op/go-logging"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestRestoreUpstreamAndPanelBackups(t *testing.T) {
	logger.InitLogger(logging.ERROR)
	t.Setenv("XSUI_DB_FOLDER", t.TempDir())
	if err := InitDB(config.GetDBPath()); err != nil {
		t.Fatal(err)
	}
	seedEveryTable(t)
	const configJSON = `{"route":{"rules":[{"domain":"example.org","action":"reject"}]},"dns":{"servers":[{"type":"local","tag":"local"}]}}`
	if err := db.Create(&model.Setting{Key: "config", Value: configJSON}).Error; err != nil {
		t.Fatal(err)
	}
	backup, err := GetDb("stats,changes")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "upstream.db")
	if err = os.WriteFile(path, backup, 0600); err != nil {
		t.Fatal(err)
	}
	// Recreate the v1.6.8 clients table, which predates the fork's new columns.
	old, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		"DROP INDEX idx_client_legacy_portal", "ALTER TABLE clients DROP COLUMN legacy_portal_key",
		"DROP INDEX idx_client_sub_token", "DROP INDEX idx_client_portal_key",
		"ALTER TABLE clients DROP COLUMN subscription_token", "ALTER TABLE clients DROP COLUMN portal_key",
		"ALTER TABLE clients DROP COLUMN legacy_link_disabled", "ALTER TABLE clients DROP COLUMN reset_month_day",
		"ALTER TABLE clients DROP COLUMN ip_limit", "ALTER TABLE clients DROP COLUMN connection_limit",
	} {
		if err = old.Exec(sql).Error; err != nil {
			t.Fatal(err)
		}
	}
	pool, _ := old.DB()
	pool.Close()
	apply := func(p string) {
		f, err := os.Open(p)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if _, err := ImportDB(f); err != nil {
			t.Fatal(err)
		}
	}
	apply(path)
	check := func() model.Client {
		t.Helper()
		var rule model.RouteRule
		if err := db.Where("position = ?", 0).First(&rule).Error; err != nil || string(rule.Rule) != `{"domain":"example.org","action":"reject"}` {
			t.Fatalf("restored rule: %s (%v)", rule.Rule, err)
		}
		var server model.DnsServer
		if err := db.Where("tag = ?", "local").First(&server).Error; err != nil || server.Type != "local" {
			t.Fatalf("restored DNS: %+v (%v)", server, err)
		}
		var out model.Outbound
		if err := db.Where("tag=?", "out-1").First(&out).Error; err != nil {
			t.Fatal(err)
		}
		var client model.Client
		if err := db.Where("name=?", "someone").First(&client).Error; err != nil {
			t.Fatal(err)
		}
		if client.PortalKey == "" || client.LegacyLinkDisabled {
			t.Fatal("legacy link or private dashboard lost")
		}
		return client
	}
	client := check()
	if err := db.Model(&client).Updates(map[string]any{"subscription_token": "stored-token", "portal_key": "ABCDEFGHIJKLMNOPQRSTUVWXYZ"}).Error; err != nil {
		t.Fatal(err)
	}
	backup, err = GetDb("stats,changes")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, backup, 0600); err != nil {
		t.Fatal(err)
	}
	apply(path)
	after := check()
	for _, pattern := range []string{"^[A-Za-z0-9]{32}$", "[a-z]", "[A-Z]", "[0-9]"} {
		if !regexp.MustCompile(pattern).MatchString(after.PortalKey) {
			t.Fatalf("invalid canonical dashboard key for %s", pattern)
		}
	}
	if after.LegacyPortalKey != "ABCDEFGHIJKLMNOPQRSTUVWXYZ" || after.SubscriptionToken != "stored-token" {
		t.Fatal("restore changed issued URLs")
	}
	testutil.CloseDB(t, db)
}
