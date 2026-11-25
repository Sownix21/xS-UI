package testutil

import (
	"testing"

	"gorm.io/gorm"
)

// CloseDB releases SQLite file handles before the test removes its TempDir.
func CloseDB(t testing.TB, db *gorm.DB) {
	t.Helper()
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := pool.Close(); err != nil {
			t.Error(err)
		}
	})
}
