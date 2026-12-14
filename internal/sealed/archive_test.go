package sealed

import "testing"

func TestArchive(t *testing.T) {
	key := "test-only-secret-for-backup"
	raw, err := Seal([]byte("SQLite archive"), key)
	if err != nil {
		t.Fatal(err)
	}
	if data, err := Open(raw, key); err != nil || string(data) != "SQLite archive" {
		t.Fatal(err)
	}
	if _, err := Open(raw, key+"x"); err == nil {
		t.Fatal("wrong key accepted")
	}
	raw[40] ^= 1
	if _, err := Open(raw, key); err == nil {
		t.Fatal("tampered archive accepted")
	}
	if _, err := Seal(nil, ""); err == nil {
		t.Fatal("empty key accepted")
	}
}
