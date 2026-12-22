package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"golang.org/x/net/proxy"
)

func TestPanelRoutingAndDNS(t *testing.T) {
	panel := lifecycleService(t)
	if _, err := panel.SettingService.GetAllSetting(); err != nil {
		t.Fatal(err)
	}
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer origin.Close()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	inAddr := listener.Addr().(*net.TCPAddr)
	listener.Close()
	in := model.Inbound{Tag: "local-socks", Type: "socks", Enable: true,
		Options: json.RawMessage(fmt.Sprintf(`{"listen":"127.0.0.1","listen_port":%d}`, inAddr.Port))}
	db := database.GetDB()
	if err := db.Create(&in).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Outbound{Tag: "local-egress", Type: "direct", Options: json.RawMessage(`{}`)}).Error; err != nil {
		t.Fatal(err)
	}
	const config = `{
	  "dns": {
	    "servers": [
	      {"type":"hosts","tag":"selected","predefined":{"special.test":"127.0.0.2","allow.test":"127.0.0.1","deny.test":"127.0.0.1"}},
	      {"type":"hosts","tag":"fallback","predefined":{"special.test":"127.0.0.3","default.test":"127.0.0.3"}}
	    ],
	    "rules":[{"domain":"special.test","action":"route","server":"selected"}],
	    "final":"fallback"
	  },
	  "route": {
	    "default_domain_resolver":"selected",
	    "rules":[{"port":53,"action":"hijack-dns"},{"domain":"deny.test","action":"reject"}],
	    "final":"local-egress"
	  }
	}`
	setFullConfig(t, config)
	if err := panel.StartCore(); err != nil {
		t.Fatal(err)
	}
	defer panel.StopCore()

	socks, err := proxy.SOCKS5("tcp", inAddr.String(), nil, &net.Dialer{Timeout: 2 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	dial := socks.(proxy.ContextDialer).DialContext
	resolver := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return dial(ctx, "tcp", "127.0.0.1:53")
	}}
	for host, want := range map[string]string{"special.test.": "127.0.0.2", "default.test.": "127.0.0.3"} {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		ips, err := resolver.LookupIP(ctx, "ip4", host)
		cancel()
		if err != nil || len(ips) != 1 || ips[0].String() != want {
			t.Fatalf("intercepted DNS lookup for %s: got %v, %v; want %s", host, ips, err, want)
		}
	}
	client := &http.Client{Transport: &http.Transport{DialContext: dial, DisableKeepAlives: true}, Timeout: 3 * time.Second}
	defer client.CloseIdleConnections()
	request := func(host string) error {
		resp, err := client.Get(fmt.Sprintf("http://%s:%d/", host, origin.Listener.Addr().(*net.TCPAddr).Port))
		if err != nil {
			return err
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNoContent {
			return fmt.Errorf("unexpected origin status %d", resp.StatusCode)
		}
		return nil
	}
	if err := request("allow.test"); err != nil {
		t.Fatalf("allowed route: %v", err)
	}
	if err := request("deny.test"); err == nil {
		t.Fatal("rejected domain reached the HTTP origin")
	}
	rows, err := panel.RouteRuleService.GetAll()
	if err != nil || len(rows) != 2 {
		t.Fatalf("routes: %v, %v", rows, err)
	}
	before := corePtr.GetInstance()
	update := ruleInput{Id: rows[1].Id, Name: "Block", Rule: json.RawMessage(`{"domain":"blocked.test","action":"reject"}`)}
	if _, err := panel.Save("rules", "edit", mustJSON(t, update), "", "admin", "localhost"); err != nil {
		t.Fatal(err)
	}
	if before == nil || before != corePtr.GetInstance() {
		t.Fatal("route edit restarted the core")
	}
	if err := request("deny.test"); err != nil {
		t.Fatalf("saved route did not reach the live core: %v", err)
	}
}
