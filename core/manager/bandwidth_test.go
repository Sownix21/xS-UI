package manager

import (
	"context"
	"net/netip"
	"testing"
	"time"
)

func TestLivePacing(t *testing.T) {
	l := new(ClientLimits)
	deferRelease, _ := l.admit("user", netip.MustParseAddr("192.0.2.1"), nil)
	defer deferRelease(nil)
	a := newPacer(context.Background(), &l.active["user"].speed)
	defer a.stop()
	b := newPacer(context.Background(), &l.active["user"].speed)
	defer b.stop()
	if a.bandwidth != b.bandwidth {
		t.Fatal("independent budgets")
	}
	l.Replace(map[string]ClientLimit{"user": {Upload: 1}})
	start := time.Now()
	if e := a.up.wait(a.ctx, 6250); e != nil || time.Since(start) < 45*time.Millisecond {
		t.Fatal(e)
	}
	if a.down.rate.Load() != 0 {
		t.Fatal("directions coupled")
	}
	l.Replace(nil)
	if b.up.rate.Load() != 0 {
		t.Fatal("live removal")
	}
}
