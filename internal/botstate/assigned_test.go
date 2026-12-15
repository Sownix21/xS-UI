package botstate

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestAssignedOnlyCurrentUser(t *testing.T) {
	t.Setenv("ASSIGNMENTS_FILE", "")
	dir := t.TempDir()
	for _, s := range []string{`{"42":[1,"7",0,-1],"43":[9]}`, `{"telegram_clients":{"42":["1",7],"43":9}}`} {
		if err := os.WriteFile(filepath.Join(dir, "assignments.json"), []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
		ids, err := Assigned(dir, 42)
		if err != nil || !slices.Equal(ids, []uint{1, 7}) {
			t.Fatal(ids, err)
		}
		if other, e := Assigned(dir, 44); e != nil || len(other) != 0 {
			t.Fatal(other, e)
		}
	}
	t.Setenv("ASSIGNMENTS_FILE", "../assignments.json")
	if _, e := Assigned(dir, 42); e == nil {
		t.Fatal("unconfined assignment path")
	}
}
