package service

import (
	"github.com/Sownix21/xS-UI/core"
	"net/netip"
	"testing"
)

func TestPulseDiagnosticReport(t *testing.T) {
	s := testPulseDB(t, t.TempDir())
	k := core.PathKey{Source: netip.MustParseAddr("10.0.0.2"), Inbound: "test", Protocol: "vless", Transport: "tcp"}
	m := core.PathMetrics{Diagnostics: core.Diagnostics{AuthFailures: 2, TLSFailures: 1, TLSMicros: 800, TLSCount: 1}}
	const now = 300 * 10000
	for i := range 2 {
		if err := s.save(Sample{Time: now + int64(i)}, true, map[core.PathKey]core.PathMetrics{k: m}); err != nil {
			t.Fatal(err)
		}
		m.Opened = 1
		m.Closed = 1
		m.RTTMicros = 3000
		m.TCPSamples = 1
		m.Segments = 15
		m.Retransmits = 2
	}
	r, err := s.report(1, now+60)
	if err != nil || len(r.Paths) != 1 {
		t.Fatal(err, r.Paths)
	}
	v := r.Paths[0]
	if v.AuthFailures != 4 || v.TLSFailures != 2 || v.RTTMicros != 3000 || v.TLSMicros != 1600 || v.Segments != 15 || v.Opened != 1 || v.Retransmits != 2 {
		t.Fatal(v)
	}
}
