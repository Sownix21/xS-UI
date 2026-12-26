package sub

import (
	"encoding/base64"
	"encoding/json"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/internal/testutil"
	"github.com/Sownix21/xS-UI/service"
	"gopkg.in/yaml.v3"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func TestNameRules(t *testing.T) {
	for _, bad := range []string{`{"template":"{SECRET}"}`, `{"template":"no variables"}`, `{"overrides":[{"scope":"other","key":"A","template":"{INDEX}"}]}`} {
		if _, err := service.ParseNodeNames(bad); err == nil {
			t.Fatal(bad)
		}
	}
	config, err := service.ParseNodeNames(`{"template":"{USERNAME} {REMAINING} {EXPIRY}","overrides":[{"scope":"inbound","key":"DE","template":"{INBOUND} {PROTOCOL} {INDEX}"},{"scope":"group","key":"pro","template":"{REMARK}"}]}`)
	if err != nil {
		t.Fatal(err)
	}
	c := &model.Client{Name: "user", Volume: 2 << 30, Down: 1 << 30}
	n := naming{patterns: config, client: c}
	if label := n.label("DE", "vless", 2); label != "DE vless 2" {
		t.Fatal(label)
	}
	if label := n.label("US", "vless", 2); label != "user 1.00 GiB ∞" {
		t.Fatal(label)
	}
	c.Group = "pro"
	c.Remark = "abc {INBOUND}"
	if n.label("US", "", 1) != c.Remark || n.label("DE", "vmess", 1) != "DE vmess 1" {
		t.Fatal("override priority")
	}
	if got := renameLink("vmess://"+base64.StdEncoding.EncodeToString([]byte(`{"ps":"old","id":"123"}`)), "new"); got != "vmess://"+base64.StdEncoding.EncodeToString([]byte(`{"id":"123","ps":"new"}`)) {
		t.Fatal(got)
	}
}

func TestProfilesWithNamesAndRanking(t *testing.T) {
	if err := database.InitDB(filepath.Join(t.TempDir(), "test.db")); err != nil {
		t.Fatal(err)
	}
	db := database.GetDB()
	testutil.CloseDB(t, db)
	save := func(row any) {
		if err := db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}
	save(&model.Setting{Key: "subNames", Value: `{"template":"{USERNAME} # {INBOUND}"}`})
	for _, tag := range []string{"a", "b"} {
		save(&model.Inbound{Type: "trojan", Tag: tag, Enable: true, Addrs: json.RawMessage("[]"), Options: json.RawMessage(`{"listen_port":443}`), OutJson: json.RawMessage(`{"type":"trojan","tag":"` + tag + `","server":"host","server_port":443}`)})
	}
	save(&model.Client{Name: "alice", Enable: true, Inbounds: json.RawMessage("[1,2]"), Config: json.RawMessage(`{"trojan":{"password":"a"}}`), Links: json.RawMessage(`[{"type":"local","remark":"a","uri":"trojan://a@host:443#a"},{"type":"external","uri":"https://external/#abc"},{"type":"local","remark":"b","uri":"trojan://a@host:443#b"}]`)})
	scores := map[string]int{"a": 20, "b": 89}
	links, _, err := (&SubService{scores: scores}).GetSubs("alice")
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := base64.StdEncoding.DecodeString(*links)
	lines := strings.Split(string(decoded), "\n")
	if err != nil || len(lines) != 3 || lines[1] != "https://external/#abc" {
		t.Fatal(string(decoded), err)
	}
	first, _ := url.Parse(lines[0])
	if first.Fragment != "alice # b" {
		t.Fatal(lines)
	}
	j := JsonService{scores: scores}
	raw, _, err := j.GetJson("alice")
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Outbounds []struct {
			Tag, Password string
			Outbounds     []string
		}
	}
	if err = json.Unmarshal([]byte(*raw), &result); err != nil {
		t.Fatal(err)
	}
	out := result.Outbounds
	if len(out) < 5 || out[3].Tag != "alice # b" || out[3].Password != "a" || out[0].Outbounds[2] != out[3].Tag || out[1].Outbounds[0] != out[3].Tag {
		t.Fatal(*raw)
	}
	clash, _, err := (ClashService{JsonService: j}).GetClash("alice")
	if err != nil {
		t.Fatal(err)
	}
	var conf struct {
		Proxies []struct{ Name string }
		Groups  []struct{ Proxies []string } `yaml:"proxy-groups"`
	}
	if err = yaml.Unmarshal([]byte(*clash), &conf); err != nil || len(conf.Proxies) < 2 || conf.Proxies[0].Name != "alice # b" || len(conf.Groups) < 2 || conf.Groups[1].Proxies[0] != "alice # b" {
		t.Fatal(*clash, err)
	}
}

func TestNamePreservesOtherLabels(t *testing.T) {
	n := naming{client: &model.Client{Name: "East"}, patterns: service.NodeNames{Overrides: []service.NameRule{{Scope: "inbound", Key: "A", Template: "{USERNAME}"}}}}
	links := []Link{{Type: "local", Remark: "A", Uri: "vless://host#A"}, {Type: "local", Remark: "B", Uri: "vless://host#East"}}
	n.links(links, nil)
	if linkLabel(links[0].Uri) == "East" || links[1].Uri != "vless://host#East" {
		t.Fatal(links)
	}
}
