package service

import (
	"path/filepath"
	"testing"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/internal/testutil"
)

// ResetSettings used to delete every row, schema version included. A database
// with no version reads as pre-1.2, so the next `xS-UI migrate` replayed the
// whole legacy chain against a current database and failed -- every run, with
// no way out but editing the database by hand.
func TestResetSettingsKeepsBookkeepingRows(t *testing.T) {
	if err := database.InitDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatal(err)
	}
	testutil.CloseDB(t, database.GetDB())
	s := &SettingService{}

	// The defaults, version among them, are written on first read.
	if _, err := s.GetAllSetting(); err != nil {
		t.Fatal(err)
	}
	db := database.GetDB()
	// An operator-facing setting that reset is supposed to clear.
	if err := s.setString("webListen", "127.0.0.1"); err != nil {
		t.Fatal(err)
	}

	if err := s.ResetSettings(); err != nil {
		t.Fatalf("ResetSettings: %v", err)
	}

	var count int64
	if err := db.Model(model.Setting{}).Where("key = ?", "version").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Error("reset deleted the version row")
	}

	count = 0
	if err := db.Model(model.Setting{}).Where("key = ?", "webListen").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Error("reset kept an operator-facing setting it should have cleared")
	}
}

func TestResetSettingsPreservesCoreAndInternalState(t *testing.T) {
	db := routingTestDB(t)
	settings := SettingService{}
	setFullConfig(t, `{
   "log":{"level":"warn"},
   "dns":{"final":"mine","servers":[{"type":"udp","tag":"mine","server":"9.9.9.9"}],
          "rules":[{"domain":"example.org","server":"mine"}]},
   "route":{"default_domain_resolver":"mine","rules":[{"protocol":"dns","action":"hijack-dns"}]}
 }`)
	before, err := loadRouting(db)
	if err != nil {
		t.Fatal(err)
	}
	keep := map[string]string{"maintenance": "true", "secret": "test-only", "globalResetLast": "123", "migratedExample": "yes", "version": "sample"}
	for k, v := range keep {
		if err := settings.setString(k, v); err != nil {
			t.Fatal(err)
		}
	}
	for k, v := range map[string]string{"webPort": "3200", "subPath": "/custom/", trialKey: "pending"} {
		if err := settings.setString(k, v); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := settings.ResetSettings(); err != nil {
			t.Fatal(err)
		}
		if _, err := settings.getSetting(trialKey); !database.IsNotFound(err) {
			t.Fatalf("listener rollback survived: %v", err)
		}
		// Reading settings on startup used to recreate the routing tables.
		form, err := settings.GetAllSetting()
		if err != nil {
			t.Fatal(err)
		}
		for _, k := range []string{"webPort", "subPath"} {
			if (*form)[k] != defaultValueMap[k] {
				t.Fatalf("%s did not reset", k)
			}
		}
		for k, want := range keep {
			if row, err := settings.getSetting(k); err != nil || row.Value != want {
				t.Fatalf("lost internal setting %s", k)
			}
		}
		after, err := loadRouting(db)
		if err != nil || !before.equal(after) {
			t.Fatalf("core config changed across reset: %v", err)
		}
	}
}
