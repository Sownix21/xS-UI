package telegram

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
