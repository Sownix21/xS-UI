package service

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
)

func TestForwardAssignment(t *testing.T) {
	s := enableTestService(t)
	db := database.GetDB()
	c := model.Client{Name: "old", Enable: true, Config: json.RawMessage(`{}`), Links: json.RawMessage(`[]`), Inbounds: json.RawMessage(`[]`)}
	if err := db.Create(&c).Error; err != nil {
		t.Fatal(err)
	}
	for i, kind := range []string{"ssh", "mtproxy", "mtproxy"} {
		extra := ""
		if kind == "mtproxy" {
			extra = `,"server_name":"example.org"`
		}
		data := fmt.Sprintf(`{"type":"%s","tag":"in%d","listen":"127.0.0.1","listen_port":%d,"addrs":[],"out_json":{}%s}`, kind, i, 12230+i, extra)
		if err := s.Save(db, "new", json.RawMessage(data), fmt.Sprint(c.Id), "host.example"); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.First(&c, c.Id).Error; err != nil {
		t.Fatal(err)
	}
	var server model.Inbound
	if err := db.Where("tag=?", "in0").First(&server).Error; err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(server.Options), "PRIVATE KEY") || strings.Contains(string(server.OutJson), "PRIVATE KEY") || !strings.Contains(string(server.OutJson), "ssh-ed25519") {
		t.Fatal("SSH key storage")
	}
	public, err := s.Get(fmt.Sprint(server.Id))
	if err != nil {
		t.Fatal(err)
	}
	view := (*public)[0]
	if view["host_key"] != nil || !strings.HasPrefix(fmt.Sprint(view["fingerprint"]), "SHA256:") {
		t.Fatal("key disclosure or missing fingerprint")
	}
	raw, _ := json.Marshal(view)
	if err = s.Save(db, "edit", raw, "", "host.example"); err != nil {
		t.Fatal(err)
	}
	var edited model.Inbound
	if err = db.First(&edited, server.Id).Error; err != nil || string(edited.OutJson) != string(server.OutJson) {
		t.Fatal("changed SSH host key", err)
	}
	rows, err := Assigned(&c)
	if err != nil {
		t.Fatal(err)
	}
	policy := DefaultDistribution()
	getLinks := func() []string { policy.SetTelegramLinks(&c, rows, "host.example"); return c.TelegramProxies }
	links := getLinks()
	if len(links) != 2 || links[0] == links[1] {
		t.Fatal("expected separate links", len(links))
	}
	all, err := s.GetAllConfig(db, 0)
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, in := range all {
		var r struct {
			Type  string
			Users []struct{ Name, Password, Secret string }
		}
		if err = json.Unmarshal(in, &r); err != nil {
			t.Fatal(err)
		}
		if r.Type == "ssh" && len(r.Users) == 1 && r.Users[0].Name == "old" && r.Users[0].Password != "" {
			found++
		}
		if r.Type != "mtproxy" || len(r.Users) != 1 {
			continue
		}
		for _, link := range links {
			u, err := url.Parse(link)
			if err != nil {
				t.Fatal(err)
			}
			if u.Query().Get("secret") == "ee"+r.Users[0].Secret+"6578616d706c652e6f7267" && u.Query().Get("server") == "host.example" {
				found++
			}
		}
	}
	if found != 3 {
		t.Fatal("subscription and core differ", found)
	}
	if err := s.ClientService.updateLinksWithFixedInbounds(db, []*model.Client{&c}, "host.example"); err != nil {
		t.Fatal(err)
	}
	if got := getLinks(); len(got) != 2 || !(got[0] == links[0] || got[0] == links[1]) {
		t.Fatal("renewal changed link")
	}
	// A legacy integration saving another protocol must preserve existing
	// credentials. A deliberate rotation must invalidate both proxy links.
	before := c.Config
	c.Config = json.RawMessage(`{"vless":{"name":"old","uuid":"kept"}}`)
	save := func() {
		raw, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = s.ClientService.Save(db, "edit", raw, "host.example"); err != nil {
			t.Fatal(err)
		}
		if err = db.First(&c, c.Id).Error; err != nil {
			t.Fatal(err)
		}
	}
	save()
	var orig, saved map[string]map[string]string
	if json.Unmarshal(before, &orig) != nil || json.Unmarshal(c.Config, &saved) != nil ||
		saved["ssh"]["password"] != orig["ssh"]["password"] || saved["mtproxy"]["secret"] != orig["mtproxy"]["secret"] || saved["vless"]["uuid"] != "kept" {
		t.Fatal("legacy edit overwrote credentials")
	}
	saved["mtproxy"]["secret"] = "abcdef1234567890abcdef1234567890"
	c.Config, _ = json.Marshal(saved)
	save()
	if got := getLinks(); len(got) != 2 || got[0] == links[0] || got[1] == links[1] {
		t.Fatal("rotation did not replace both links")
	}
	policy.Apps[0].Copy = false
	if len(getLinks()) != 0 || len(c.TelegramQR) != 2 {
		t.Fatal("scan-only policy")
	}
	policy.Apps[0].Copy = true
	c.DeviceLimit = 1
	c.DeviceStrict = true
	if len(getLinks()) > 0 {
		t.Fatal("strict device bypass")
	}
	c.DeviceStrict = false
	c.DisabledFormats = 1
	if len(getLinks()) > 0 {
		t.Fatal("format bypass")
	}
}
