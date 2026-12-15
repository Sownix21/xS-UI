package service

import (
	"encoding/json"
	"net/netip"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Sownix21/xS-UI/core"
)

func testPulseDB(t *testing.T, dir string) *pulseStore {
	t.Helper()
	s, err := openPulseStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.db.Close() })
	return s
}
func TestPulseRetentionAndPersistence(t *testing.T) {
	dir := t.TempDir()
	s := testPulseDB(t, dir)
	now := time.Now().Unix() / 300 * 300
	paths := map[core.PathKey]core.PathMetrics{}
	for _, ip := range []string{"192.168.10.13", "192.168.10.14"} {
		paths[core.PathKey{Source: netip.MustParseAddr(ip), Inbound: "north", Protocol: "vless", Transport: "tcp"}] = core.PathMetrics{Opened: 2, Closed: 1, Replied: 1, Down: 4}
	}
	for _, ts := range []int64{now - 2*86400, now, now + 30} {
		if err := s.save(Sample{Time: ts, TCP: 1}, true, paths); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.db.Close(); err != nil {
		t.Fatal(err)
	}
	s = testPulseDB(t, dir)
	if r, err := s.recent(now + 30); err != nil || len(r) != 2 {
		t.Fatal(r, err)
	}
	v, err := s.report(24*7, now+30)
	if err != nil || len(v.Paths) != 1 || v.Paths[0].Opened != 12 || v.Paths[0].Down != 24 || v.Monthly {
		t.Fatal(v, err)
	}
	b, err := json.Marshal(v)
	if err != nil || strings.Contains(string(b), "192.168") || !strings.Contains(string(b), `"ISP":"Local / private"`) || !strings.Contains(string(b), `"Closed":6`) {
		t.Fatal(string(b), err)
	}
	if s.configure(0, true) == nil || s.configure(91, true) == nil {
		t.Fatal("invalid retention accepted")
	}
	if err = s.configure(1, true); err != nil {
		t.Fatal(err)
	}
	if err = s.configure(14, false); err != nil {
		t.Fatal(err)
	}
	v, err = s.report(24*7, now+30)
	if err != nil || len(v.Paths) != 1 || v.Paths[0].Opened != 8 {
		t.Fatal(v, err)
	}
}
func TestPulseDetectIssues(t *testing.T) {
	for _, kind := range []string{"Possible outage", "Early exits", "Maintenance", "Quiet", "Different inbound", "No replies", "Spike"} {
		t.Run(kind, func(t *testing.T) {
			s := testPulseDB(t, t.TempDir())
			tx, err := s.db.Begin()
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			exec := func(query string, args ...any) {
				if _, e := tx.Exec(query, args...); e != nil {
					t.Fatal(e)
				}
			}
			const b = 1800
			insert := func(bucket, asn, n, early int, inbound string) {
				exec("INSERT INTO paths VALUES(?,?,'ISP','','IR','',0,0,0,?,'vless','tcp',?,?,?,0,0,0,0)", bucket, asn, inbound, n, n, early)
			}
			for i := 1; i <= 3; i++ {
				insert(b-300*i, 1, 16, 0, "in")
			}
			for i := 0; i < 10; i++ {
				exec("INSERT INTO samples(at,running) VALUES(?,?)", b+i*30, kind != "Maintenance" || i != 0)
			}
			want := kind
			switch kind {
			case "Early exits":
				insert(b, 1, 20, 11, "in")
			case "Spike":
				insert(b, 1, 30, 9, "in")
				want = "Early exits"
			case "No replies":
				insert(b, 1, 20, 20, "in")
			case "Quiet":
				want = ""
			case "Different inbound":
				insert(b, 2, 12, 0, "other")
				want = ""
			case "Maintenance":
				insert(b, 2, 12, 0, "in")
				want = ""
			default:
				insert(b, 2, 12, 0, "in")
			}
			if err := detectIssues(tx, b); err != nil {
				t.Fatal(err)
			}
			var got string
			if err := tx.QueryRow("SELECT COALESCE(group_concat(kind),'') FROM incidents").Scan(&got); err != nil || got != want {
				t.Fatalf("got %q want %q err %v", got, want, err)
			}
			if err := tx.Commit(); err != nil {
				t.Fatal(err)
			}
			latest, complete, err := s.latest(b)
			if err != nil || complete == (kind == "Maintenance") {
				t.Fatal(latest, complete, err)
			}
			if kind == "Possible outage" {
				found := false
				for _, h := range latest {
					if h.Kind == kind && h.ASN == 1 && h.Baseline == 16 && h.OtherClosed == 12 {
						found = true
					}
				}
				if !found {
					t.Fatal(latest)
				}
			}
			if _, partial, e := s.latest(b + 300); partial || e != nil {
				t.Fatal(partial, e)
			}

		})
	}
}
func TestPulseRealMMDB(t *testing.T) {
	dir := os.Getenv("XS_PULSE_TEST_DIR")
	if dir == "" {
		t.Skip("requires local DB-IP Lite fixtures")
	}
	g := geoFiles{dir: dir}
	if err := g.load("asn"); err != nil {
		t.Fatal(err)
	}
	defer g.asn.Close()
	if err := g.load("city"); err != nil {
		t.Fatal(err)
	}
	defer g.city.Close()
	for ip, asn := range map[string]uint32{"37.129.67.1": 197207, "5.113.176.95": 44244, "94.183.49.1": 31549, "2001:4860:4860::8888": 15169} {
		l := g.lookup(netip.MustParseAddr(ip))
		if l.ASN != asn || l.Organization == "" || asn == 197207 && (l.ISP != "MCI" || l.Country != "IR" || l.Region == "" || !l.Located) {
			t.Fatal(ip, l)
		}
	}
}
