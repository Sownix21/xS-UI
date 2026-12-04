package service

import (
	"encoding/json"
	"regexp"
	"testing"
	"time"

	"github.com/Sownix21/xS-UI/database/model"
	"gorm.io/gorm"
)

func TestSubscriptionLifecycle(t *testing.T) {
	db := clientTestDB(t)
	svc := ClientService{}
	save := func(action, data string) {
		t.Helper()
		if err := db.Transaction(func(tx *gorm.DB) error {
			_, err := svc.Save(tx, action, json.RawMessage(data), "localhost")
			return err
		}); err != nil {
			t.Fatal(action, err)
		}
	}
	legacy := createClient(t, db, &model.Client{Name: "legacy", Enable: true, PortalKey: "prior-page", LegacyPortalKey: "old-page"})
	id, _ := json.Marshal(legacy.Id)
	save("migrateLink", string(id))
	migrated := reload(t, db, legacy.Id)
	if migrated.SubscriptionToken == "" || migrated.LegacyLinkDisabled {
		t.Fatal("migration broke handover")
	}
	for _, pattern := range []string{"^[A-Za-z0-9]{32}$", "[a-z]", "[A-Z]", "[0-9]"} {
		if !regexp.MustCompile(pattern).MatchString(migrated.SubscriptionToken) {
			t.Fatalf("migrated token does not match %s", pattern)
		}
	}
	save("disableLegacy", string(id))
	save("rotateLink", string(id))
	rotated := reload(t, db, legacy.Id)
	if rotated.LegacyPortalKey != "" || !rotated.LegacyLinkDisabled || rotated.SubscriptionToken == migrated.SubscriptionToken || rotated.PortalKey == migrated.PortalKey {
		t.Fatal("rotation did not revoke links")
	}
	save("new", `{"enable":true,"name":"new-client","inbounds":[],"config":{},"links":[]}`)
	var fresh model.Client
	if err := db.Where("name=?", "new-client").First(&fresh).Error; err != nil {
		t.Fatal(err)
	}
	if fresh.SubscriptionToken == "" || !fresh.LegacyLinkDisabled || fresh.PortalKey == "" {
		t.Fatal("missing credentials")
	}
	fresh.Name = "renamed"
	data, _ := json.Marshal(&fresh)
	save("edit", string(data))
	renamed := reload(t, db, fresh.Id)
	if renamed.SubscriptionToken != fresh.SubscriptionToken || !renamed.LegacyLinkDisabled {
		t.Fatal("regular edit changed issued URL")
	}
}

func TestBillingAnchor(t *testing.T) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	d := time.Date(2024, 1, 31, 0, 0, 0, 0, loc)
	for _, expected := range []string{"2024-02-29 00:00", "2024-03-31 00:00", "2024-04-30 00:00"} {
		d = nextBillingDate(d, 31)
		if d.Format("2006-01-02 15:04") != expected {
			t.Fatal(d, expected)
		}
	}
}

func TestListenerTrialConfirmAndRecovery(t *testing.T) {
	db := clientTestDB(t)
	s := SettingService{}
	defaults, err := s.GetAllSetting()
	if err != nil {
		t.Fatal(err)
	}
	save := func(port string) {
		t.Helper()
		if err := db.Transaction(func(tx *gorm.DB) error { return s.Save(tx, json.RawMessage(`{"webPort":"`+port+`"}`)) }); err != nil {
			t.Fatal(err)
		}
	}
	save("8711")
	if current, _ := CurrentListenerTrial(); current.ID != "" {
		t.Fatal("old listener may confirm before restart")
	}
	if _, err := ArmListenerTrial(); err != nil {
		t.Fatal(err)
	}
	current, _ := CurrentListenerTrial()
	if err := ConfirmListenerTrial("wrong"); err == nil {
		t.Fatal("accepted stale confirmation")
	}
	if _, err := RestoreListenerTrial(true); err != nil {
		t.Fatal(err)
	}
	after, _ := s.GetAllSetting()
	if (*after)["webPort"] != (*defaults)["webPort"] {
		t.Fatal("old port lost")
	}
	save("8712")
	ArmListenerTrial()
	active, _ := CurrentListenerTrial()
	if active.ID == current.ID || ConfirmListenerTrial(active.ID) != nil {
		t.Fatal("could not confirm new listener")
	}
	if restored, _ := RestoreListenerTrial(true); restored {
		t.Fatal("confirmed address rolled back")
	}
}
