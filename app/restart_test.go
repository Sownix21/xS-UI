package app

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/internal/testutil"
)

func TestDomainRestartAndListenerRecovery(t *testing.T) {
	if _, err := os.Stat("../web/html/index.html"); os.IsNotExist(err) {
		t.Skip("build or stage the panel frontend before running this HTTP integration test")
	}
	t.Setenv("XSUI_DB_FOLDER", t.TempDir())
	a := NewApp()
	if err := a.Init(); err != nil {
		t.Fatal(err)
	}
	db := database.GetDB()
	testutil.CloseDB(t, db)
	listen := func() net.Listener {
		l, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	set := func(key, value string) {
		if err := db.Model(&model.Setting{}).Where("key = ?", key).Update("value", value).Error; err != nil {
			t.Fatal(err)
		}
	}
	web, sub := listen(), listen()
	addr := web.Addr().String()
	set("webPort", fmt.Sprint(web.Addr().(*net.TCPAddr).Port))
	set("subPort", fmt.Sprint(sub.Addr().(*net.TCPAddr).Port))
	set("webListen", "127.0.0.1")
	set("subListen", "127.0.0.1")
	web.Close()
	sub.Close()
	if err := a.Start(); err != nil {
		t.Fatal(err)
	}
	defer a.Stop()
	if !a.core.IsRunning() {
		t.Fatal("core failed to start")
	}
	if err := a.configService.SetMaintenance(true); err != nil {
		t.Fatal(err)
	}
	check := func(host string, want int) {
		req, err := http.NewRequest("GET", "http://"+addr+"/app/api/settings", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Host = host
		req.Header.Set("X-Requested-With", "XMLHttpRequest")
		resp, err := (&http.Client{Timeout: 3 * time.Second}).Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("%s: got %d, want %d", host, resp.StatusCode, want)
		}
	}
	set("webDomain", "panel.example")
	if err := a.RestartApp(); err != nil {
		t.Fatal(err)
	}
	check("old.example", http.StatusForbidden)
	check("panel.example", http.StatusUnauthorized)
	if a.core.IsRunning() {
		t.Fatal("restart cleared maintenance")
	}
	busy := listen()
	defer busy.Close()
	set("webPort", fmt.Sprint(busy.Addr().(*net.TCPAddr).Port))
	if err := a.RestartApp(); err == nil {
		t.Fatal("occupied port accepted")
	}
	check("panel.example", http.StatusUnauthorized)
	if err := a.configService.SetMaintenance(false); err != nil {
		t.Fatal(err)
	}
	if !a.core.IsRunning() {
		t.Fatal("core failed to resume")
	}
}
