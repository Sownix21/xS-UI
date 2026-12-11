package sub

import (
	"encoding/base64"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/internal/testutil"
)

// A disabled inbound is not listening, so its links must not be served. #1327
func TestSubsSkipDisabledInbounds(t *testing.T) {
	if err := database.InitDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatal(err)
	}
	testutil.CloseDB(t, database.GetDB())
	db := database.GetDB()
	inbounds := []model.Inbound{{Type: "mixed", Tag: "on", Enable: true}, {Type: "mixed", Tag: "off", Enable: true}}
	if err := db.Create(&inbounds).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(model.Inbound{}).Where("tag = ?", "off").Update("enable", false).Error; err != nil {
		t.Fatal(err)
	}
	client := model.Client{
		Name:     "alice",
		Enable:   true,
		Inbounds: json.RawMessage(`[1,2]`),
		Links: json.RawMessage(`[
			{"type":"local","remark":"on","uri":"socks://on"},
			{"type":"local","remark":"off","uri":"socks://off"},
			{"type":"external","remark":"off","uri":"socks://ext"}
		]`),
	}
	if err := db.Create(&client).Error; err != nil {
		t.Fatal(err)
	}

	result, _, err := (&SubService{}).GetSubs("alice")
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := base64.StdEncoding.DecodeString(*result)
	if err != nil {
		t.Fatal(err)
	}
	if string(decoded) != "socks://on\nsocks://ext" {
		t.Fatalf("links = %q, want the enabled local link and the external one", decoded)
	}

	_, ins, err := (&JsonService{}).getData("alice")
	if err != nil {
		t.Fatal(err)
	}
	if len(ins) != 1 || ins[0].Tag != "on" {
		t.Fatalf("json/clash subs got inbounds %v, want only the enabled one", ins)
	}
}

func TestCachedLocalSubscriptionUsesChangedDomain(t *testing.T) {
	if err := database.InitDB(filepath.Join(t.TempDir(), "sub.db")); err != nil {
		t.Fatal(err)
	}
	testutil.CloseDB(t, database.GetDB())
	db := database.GetDB()
	in := model.Inbound{Type: "hysteria2", Tag: "local", Options: json.RawMessage(`{"listen_port":443}`), Addrs: json.RawMessage(`[]`)}
	if err := db.Create(&in).Error; err != nil {
		t.Fatal(err)
	}
	service := &SubService{}
	if err := service.SetWebDomain("current.example"); err != nil {
		t.Fatal(err)
	}
	client := model.Client{Config: json.RawMessage(`{"hysteria2":{"password":"test"}}`), Links: json.RawMessage(`[{"type":"local","remark":"local","uri":"hy2://test@old.example:443"},{"type":"external","remark":"local","uri":"socks://external.example"}]`)}
	raw, err := service.subscriptionLinks(&client)
	if err != nil {
		t.Fatal(err)
	}
	var links []Link
	if err := json.Unmarshal(raw, &links); err != nil {
		t.Fatal(err)
	}
	if len(links) != 2 || !strings.Contains(links[0].Uri, "current.example:443") || links[1].Uri != "socks://external.example" {
		t.Fatalf("unexpected refresh: %s", raw)
	}
}
