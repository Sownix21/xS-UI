package sub

import (
	"encoding/json"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/service"
	"github.com/Sownix21/xS-UI/util"
	"strings"
	"testing"
)

func TestSSHExports(t *testing.T) {
	openClashTestSettings(t)
	in := model.Inbound{Type: "ssh", Enable: true, Tag: "fwd", Options: json.RawMessage(`{"listen_port":10022}`), Addrs: json.RawMessage(`[]`), OutJson: json.RawMessage(`{}`)}
	if err := util.SSHHost(&in, &model.Inbound{}); err != nil {
		t.Fatal(err)
	}
	if err := util.FillOutJson(&in, "ssh.example.org"); err != nil {
		t.Fatal(err)
	}
	cfg := json.RawMessage(`{"ssh":{"name":"alice","password":"one","public_key":"unused"},"mtproxy":{"secret":"private"}}`)
	jsonService := &JsonService{}
	nodes, _, err := jsonService.getOutbounds(cfg, []*model.Inbound{&in, {Type: "mtproxy", OutJson: json.RawMessage(`{"type":"mtproxy"}`)}}, "", "")
	if err != nil || len(*nodes) != 1 {
		t.Fatal(err)
	}
	node := (*nodes)[0]
	if node["type"] != "ssh" || node["user"] != "alice" || node["password"] != "one" || node["host_key"] == nil || node["public_key"] != nil {
		t.Fatal("wrong SSH export")
	}
	clash, err := (&ClashService{}).ConvertToClashMeta(nodes, "mode: rule\nrules:\n  - MATCH,Proxy\n")
	if err != nil || !strings.Contains(clash, "host-key:") || !strings.Contains(clash, "username: alice") || strings.Contains(clash, "PRIVATE KEY") {
		t.Fatal("invalid Mihomo output", err)
	}
	if service.Supports("links", "ssh") || service.Supports("json", "mtproxy") {
		t.Fatal("incompatible imports")
	}
}
