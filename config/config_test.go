package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDatabaseNameDuringUpgrade(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XSUI_DB_FOLDER", dir)
	current := filepath.Join(dir, "xS-SUI.db")
	previous := filepath.Join(dir, "s-ui.db")
	for _, step := range []struct{ create, want string }{
		{"", current}, {previous, previous}, {current, current},
	} {
		if step.create != "" {
			if err := os.WriteFile(step.create, nil, 0600); err != nil {
				t.Fatal(err)
			}
		}
		if got := GetDBPath(); got != step.want {
			t.Fatalf("database path = %q, want %q", got, step.want)
		}
	}
}

func TestEnvironmentPrecedence(t *testing.T) {
	t.Setenv("SUI_TEST_CONFIG", "old")
	if got := Env("TEST_CONFIG"); got != "old" {
		t.Fatalf("legacy setting = %q", got)
	}
	t.Setenv("XSUI_TEST_CONFIG", "current")
	if got := Env("TEST_CONFIG"); got != "current" {
		t.Fatalf("current setting = %q", got)
	}
}
