package service

import (
	"context"
	"testing"
)

func TestPulseOrderingWindow(t *testing.T) {
	s := testPulseDB(t, t.TempDir())
	const now = 100000 * 300
	for _, row := range []struct {
		tag      string
		n, reply int
		age      int64
	}{
		{"good", 10, 10, 300}, {"good", 10, 10, 600}, {"bad", 20, 0, 300}, {"bad", 20, 0, 600}, {"few", 3, 1, 300}, {"few", 4, 1, 600}, {"old", 40, 40, 4000}, {"old", 40, 40, 6000}, {"burst", 100, 100, 300}, {"good", 100, 0, 0},
	} {
		_, err := s.db.Exec(`INSERT INTO paths VALUES(?,123,'','','','',0,0,0,?,'vless','tcp',0,?,?,?,0,0,0)`, now-row.age, row.tag, row.n, row.n-row.reply, row.reply)
		if err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	if a := s.scores(ctx, 123, now); len(a) != 2 || a["good"] != 100 || a["bad"] != 0 {
		t.Fatal(a)
	}
	if a := s.scores(ctx, 124, now); len(a) != 0 {
		t.Fatal(a)
	}
	if _, err := s.db.Exec(`INSERT INTO episodes VALUES(?,123,'','good','vless','Possible outage',0,0,0,0,0)`, now-86400); err != nil {
		t.Fatal(err)
	}
	if a := s.scores(ctx, 123, now+300); len(a) != 0 {
		t.Fatal(a)
	}
}
