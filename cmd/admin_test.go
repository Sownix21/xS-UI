package cmd

import (
	"testing"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/internal/testutil"
	"github.com/Sownix21/xS-UI/service"
)

// The CLI never initialises the logger, so a password check that logged from
// inside the service panicked on a nil logger: `xS-SUI admin -reset -yes` sets
// "admin", which is weak, and took the process down.
func TestAdminCommandsWithWeakPasswordsDoNotPanic(t *testing.T) {
	t.Setenv("XSUI_DB_FOLDER", t.TempDir())
	resetAdmin(true)
	testutil.CloseDB(t, database.GetDB())
	if err := updateAdmin("someone", "weak"); err != nil {
		t.Fatal(err)
	}
	testutil.CloseDB(t, database.GetDB())
	user, err := (&service.UserService{}).GetFirstUser()
	if err != nil {
		t.Fatal(err)
	}
	if user.Username != "someone" {
		t.Fatalf("username = %q, want %q", user.Username, "someone")
	}
}

// Without a terminal there is nowhere to read a password without echoing it,
// so the interactive reset must refuse instead of reading a visible line.
func TestReadNewPasswordRefusesWithoutATerminal(t *testing.T) {
	if _, err := readNewPassword(); err == nil {
		t.Fatal("read a password without a terminal")
	}
}
