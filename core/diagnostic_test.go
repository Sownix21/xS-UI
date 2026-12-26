package core

import (
	"errors"
	"github.com/Sownix21/xS-UI/core/usersession"
	"net/netip"
	"testing"
	"time"
)

func TestHandshakeClassification(t *testing.T) {
	r := &sessionRouter{tracker: NewSessionTracker()}
	p := usersession.NewProbe(r, "main", "vless")
	ip := netip.MustParseAddr("192.0.2.4")
	if p.Rejected(ip, errors.New("bad packet")) || !p.Rejected(ip, errors.New("unknown UUID: example")) {
		t.Fatal("classification")
	}
	p.TLS(ip, time.Now().Add(-time.Millisecond), nil)
	p.TLS(ip, time.Now(), errors.New("failure"))
	d := r.tracker.DrainPaths()[PathKey{ip, "main", "vless", "tcp"}]
	if d.AuthFailures != 1 || d.TLSFailures != 1 || d.TLSCount != 1 || d.TLSMicros < 1000 || d.Opened != 0 {
		t.Fatal(d)
	}
}
