package service

import (
	"database/sql"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Sownix21/xS-UI/config"
	"github.com/Sownix21/xS-UI/core"
	_ "github.com/mattn/go-sqlite3"
)

const pulseStep int64 = 300

type pathGroup struct {
	location
	Inbound, Protocol, Transport string
}
type pathReport struct {
	pathGroup
	core.PathMetrics
}
type pulseIssue struct {
	Recovered                       int64
	Time                            int64
	ASN                             uint32
	ISP, Inbound, Protocol, Kind    string
	Opened, Closed, Early, Baseline int
}
type pulseHealth struct {
	ASN                                                               uint32
	ISP, Inbound, Protocol                                            string
	Opened, Closed, Early, Replied, Baseline, OtherClosed, OtherEarly int
	Kind                                                              string
}
type networkView struct {
	Window   int64
	Complete bool
	Health   []pulseHealth
	Days     int
	Monthly  bool
	Geo      geoStatus
	Paths    []pathReport
	Issues   []pulseIssue
	Since    int64
}
type pulseStore struct {
	db         *sql.DB
	geo        geoFiles
	write      sync.Mutex
	lastBucket int64
	ranking    pulseRanking
}

var localPulse struct {
	sync.Mutex
	store *pulseStore
}

func getPulseStore() (*pulseStore, error) {
	localPulse.Lock()
	defer localPulse.Unlock()
	if localPulse.store != nil {
		return localPulse.store, nil
	}
	st, err := openPulseStore(filepath.Join(config.GetDBFolderPath(), "pulse"))
	if err == nil {
		localPulse.store = st
	}
	return st, err
}

// This connection never attaches to the panel's database. Restoring a panel
// backup doesn't import network history, and pruning can't touch billing data.
func openPulseStore(dir string) (*pulseStore, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite3", filepath.Join(dir, "history.db")+"?_busy_timeout=3000&_journal_mode=WAL&_synchronous=NORMAL")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(2)
	_, err = db.Exec(`
 CREATE TABLE IF NOT EXISTS episodes(bucket INTEGER,asn INTEGER,isp TEXT,inbound TEXT,protocol TEXT,kind TEXT,opened INTEGER,closed INTEGER,early INTEGER,baseline INTEGER,recovered INTEGER DEFAULT 0,PRIMARY KEY(bucket,asn,inbound,protocol)) WITHOUT ROWID;
 CREATE INDEX IF NOT EXISTS active_episode ON episodes(asn,inbound,protocol) WHERE recovered=0;
 CREATE TABLE IF NOT EXISTS options (id INTEGER PRIMARY KEY, days INTEGER, monthly INTEGER);
 INSERT OR IGNORE INTO options VALUES(1,14,0);
 CREATE TABLE IF NOT EXISTS samples (at INTEGER PRIMARY KEY, running INTEGER,tcp INTEGER,udp INTEGER,idle INTEGER,mismatch INTEGER,early INTEGER,opened INTEGER,up INTEGER,down INTEGER);
 CREATE TABLE IF NOT EXISTS paths (
 bucket INTEGER,asn INTEGER,isp TEXT,org TEXT,country TEXT,region TEXT,lat INTEGER,lon INTEGER,located INTEGER,
 inbound TEXT,protocol TEXT,transport TEXT,opened INTEGER,closed INTEGER,early INTEGER,replied INTEGER,up INTEGER,down INTEGER,duration INTEGER,
 PRIMARY KEY(bucket,asn,isp,org,country,region,lat,lon,located,inbound,protocol,transport)) WITHOUT ROWID;
 CREATE INDEX IF NOT EXISTS pulse_asn_bucket ON paths(asn,bucket);
 CREATE TABLE IF NOT EXISTS diagnostics (
 bucket INTEGER,asn INTEGER,isp TEXT,org TEXT,country TEXT,region TEXT,lat INTEGER,lon INTEGER,located INTEGER,
 inbound TEXT,protocol TEXT,transport TEXT,auth INTEGER,failed INTEGER,handshakes INTEGER,tls_us INTEGER,
 sockets INTEGER,rtt_us INTEGER,retrans INTEGER,segments INTEGER,
 PRIMARY KEY(bucket,asn,isp,org,country,region,lat,lon,located,inbound,protocol,transport)) WITHOUT ROWID;
 CREATE TABLE IF NOT EXISTS incidents (bucket INTEGER,asn INTEGER,isp TEXT,inbound TEXT,protocol TEXT,kind TEXT,opened INTEGER,closed INTEGER,early INTEGER,baseline INTEGER,
 PRIMARY KEY(bucket,asn,inbound,protocol,kind)) WITHOUT ROWID;`)
	if err != nil {
		db.Close()
		return nil, err
	}
	s := &pulseStore{db: db}
	s.geo.dir = dir
	for _, kind := range []string{"asn", "city"} {
		if err := s.geo.load(kind); err != nil && !os.IsNotExist(err) {
			s.geo.status.Error = "Check local " + kind + ".mmdb"
		}
	}
	return s, nil
}

func (s *pulseStore) options() (days int, monthly bool, err error) {
	err = s.db.QueryRow("SELECT days,monthly FROM options WHERE id=1").Scan(&days, &monthly)
	return
}
func (s *pulseStore) configure(days int, monthly bool) error {
	if days < 1 || days > 90 {
		return errors.New("retention must be 1 to 90 days")
	}
	s.write.Lock()
	defer s.write.Unlock()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("UPDATE options SET days=?, monthly=? WHERE id=1", days, monthly); err != nil {
		return err
	}
	if err = prunePulse(tx, time.Now().Unix()-int64(days)*86400); err != nil {
		return err
	}
	return tx.Commit()
}
func ConfigurePulse(days int, monthly bool, download bool) error {
	s, err := getPulseStore()
	if err != nil {
		return err
	}
	if download {
		return s.geo.refresh(true, time.Now())
	}
	return s.configure(days, monthly)
}
func prunePulse(tx *sql.Tx, cutoff int64) error {
	for _, statement := range []string{"DELETE FROM samples WHERE at<?", "DELETE FROM paths WHERE bucket<?", "DELETE FROM diagnostics WHERE bucket<?", "DELETE FROM incidents WHERE bucket<?", "DELETE FROM episodes WHERE bucket<?"} {
		if _, err := tx.Exec(statement, cutoff); err != nil {
			return err
		}
	}
	return nil
}

func (s *pulseStore) aggregate(paths map[core.PathKey]core.PathMetrics) map[pathGroup]core.PathMetrics {
	groups := make(map[pathGroup]core.PathMetrics)
	labels := make(map[netip.Addr]location)
	s.geo.RLock()
	defer s.geo.RUnlock()
	for k, v := range paths {
		if v.Opened == 0 && v.Closed == 0 && v.Up == 0 && v.Down == 0 && v.Diagnostics == (core.Diagnostics{}) {
			continue
		}
		l, ok := labels[k.Source]
		if !ok {
			l = s.geo.lookup(k.Source)
			labels[k.Source] = l
		}
		key := pathGroup{l, k.Inbound, k.Protocol, k.Transport}
		m := groups[key]
		m.Opened += v.Opened
		m.Closed += v.Closed
		m.Early += v.Early
		m.Replied += v.Replied
		m.Up += v.Up
		m.Down += v.Down
		m.DurationMS += v.DurationMS
		m.Add(v.Diagnostics)
		groups[key] = m
	}
	return groups
}

func (s *pulseStore) save(p Sample, running bool, paths map[core.PathKey]core.PathMetrics) error {
	s.write.Lock()
	defer s.write.Unlock()
	days, monthly, err := s.options()
	if err != nil {
		return err
	}
	if monthly {
		_ = s.geo.refresh(false, time.Unix(p.Time, 0))
	}
	groups := s.aggregate(paths)
	bucket := p.Time / pulseStep * pulseStep
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("INSERT OR REPLACE INTO samples VALUES(?,?,?,?,?,?,?,?,?,?)", p.Time, running, p.TCP, p.UDP, p.Idle, p.Mismatches, p.Early, p.Opened, p.Up, p.Down); err != nil {
		return err
	}
	if len(groups) > 0 {
		stmt, err := tx.Prepare(`INSERT INTO paths VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
 ON CONFLICT DO UPDATE SET opened=opened+excluded.opened,closed=closed+excluded.closed,early=early+excluded.early,
 replied=replied+excluded.replied,up=up+excluded.up,down=down+excluded.down,duration=duration+excluded.duration`)
		if err != nil {
			return err
		}
		defer stmt.Close()
		diag, err := tx.Prepare(`INSERT INTO diagnostics VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
 ON CONFLICT DO UPDATE SET auth=auth+excluded.auth,failed=failed+excluded.failed,handshakes=handshakes+excluded.handshakes,
 tls_us=tls_us+excluded.tls_us,sockets=sockets+excluded.sockets,rtt_us=rtt_us+excluded.rtt_us,
 retrans=retrans+excluded.retrans,segments=segments+excluded.segments`)
		if err != nil {
			return err
		}
		defer diag.Close()
		for k, m := range groups {
			if m.Diagnostics != (core.Diagnostics{}) {
				if _, err = diag.Exec(bucket, k.ASN, k.ISP, k.Organization, k.Country, k.Region, k.Lat, k.Lon, k.Located, k.Inbound, k.Protocol, k.Transport, m.AuthFailures, m.TLSFailures, m.TLSCount, m.TLSMicros, m.TCPSamples, m.RTTMicros, m.Retransmits, m.Segments); err != nil {
					return err
				}
			}
			if m.Opened == 0 && m.Closed == 0 && m.Up == 0 && m.Down == 0 {
				continue
			}
			if _, err = stmt.Exec(bucket, k.ASN, k.ISP, k.Organization, k.Country, k.Region, k.Lat, k.Lon, k.Located, k.Inbound, k.Protocol, k.Transport, m.Opened, m.Closed, m.Early, m.Replied, m.Up, m.Down, m.DurationMS); err != nil {
				return err
			}
		}
	}
	var alerts []pulseIssue
	if s.lastBucket != bucket {
		if err = prunePulse(tx, p.Time-int64(days)*86400); err != nil {
			return err
		}
		if err = detectIssues(tx, bucket-pulseStep); err != nil {
			return err
		}
		alerts, err = updateEpisodes(tx, bucket-pulseStep)
		if err != nil {
			return err
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	s.lastBucket = bucket
	for _, a := range alerts {
		notifyPulse(a)
	}
	return nil
}

// Compare completed intervals. A silent path only counts if the core was
// observed running and other networks still reached the same inbound.
func detectIssues(tx *sql.Tx, b int64) error {
	_, err := tx.Exec(`WITH intervals AS (
 SELECT bucket,asn,isp,inbound,protocol,SUM(opened) n,SUM(closed) c,SUM(early) e,SUM(up+down) bytes
 FROM paths WHERE bucket BETWEEN ?1-900 AND ?1 AND asn>0 GROUP BY bucket,asn,isp,inbound,protocol
 ), prior AS (
 SELECT asn,isp,inbound,protocol,AVG(n) baseline,SUM(e)*1.0/MAX(1,SUM(c)) rate
 FROM intervals WHERE bucket < ?1 GROUP BY asn,isp,inbound,protocol HAVING COUNT(*)=3 AND MIN(n)>=10
 ), recent AS (SELECT * FROM intervals WHERE bucket=?1)
 INSERT OR REPLACE INTO incidents
 SELECT ?1,r.asn,r.isp,r.inbound,r.protocol,
 CASE WHEN r.e=r.c THEN 'No replies' ELSE 'Early exits' END,r.n,r.c,r.e,CAST(COALESCE(p.baseline,0) AS INTEGER)
 FROM recent r LEFT JOIN prior p USING(asn,isp,inbound,protocol)
 WHERE r.c>=20 AND (r.e*2>=r.c OR (r.e>=8 AND r.e>=r.c*(p.rate+0.25)))
 UNION ALL
 SELECT ?1,p.asn,p.isp,p.inbound,p.protocol,'Possible outage',0,0,0,CAST(p.baseline AS INTEGER)
 FROM prior p WHERE NOT EXISTS(SELECT 1 FROM recent r WHERE p.asn=r.asn AND p.inbound=r.inbound AND p.protocol=r.protocol AND (r.n+r.c+r.bytes)>0)
 AND EXISTS(SELECT 1 FROM recent r WHERE p.asn<>r.asn AND p.inbound=r.inbound AND p.protocol=r.protocol AND r.n>=10)
 AND (SELECT COUNT(*) FROM samples WHERE at>=?1 AND at<?1+300 AND running=1)>=9
 AND NOT EXISTS(SELECT 1 FROM samples WHERE at>=?1 AND at<?1+300 AND running=0)`, b)
	return err
}

func (s *pulseStore) recent(now int64) ([]Sample, error) {
	rows, err := s.db.Query("SELECT at,tcp,udp,idle,mismatch,early,opened,up,down FROM samples WHERE at>=? ORDER BY at", now-86400)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Sample
	for rows.Next() {
		var p Sample
		if err := rows.Scan(&p.Time, &p.TCP, &p.UDP, &p.Idle, &p.Mismatches, &p.Early, &p.Opened, &p.Up, &p.Down); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func PulseNetworks(hours int) (networkView, error) {
	s, err := getPulseStore()
	if err != nil {
		return networkView{}, err
	}
	return s.report(hours, time.Now().Unix())
}

func (s *pulseStore) report(hours int, now int64) (v networkView, err error) {
	v.Days, v.Monthly, err = s.options()
	if err != nil {
		return
	}
	v.Geo = s.geo.info()
	v.Window = now/pulseStep*pulseStep - pulseStep
	v.Health, v.Complete, err = s.latest(v.Window)
	if err != nil {
		return v, err
	}
	v.Since = (now - int64(min(max(hours, 1), v.Days*24))*3600) / pulseStep * pulseStep
	rows, err := s.db.Query(`SELECT asn,isp,org,country,region,lat,lon,located,inbound,protocol,transport,
 SUM(opened),SUM(closed),SUM(early),SUM(replied),SUM(up),SUM(down),SUM(duration),
 SUM(auth),SUM(failed),SUM(handshakes),SUM(tls_us),SUM(sockets),SUM(rtt_us),SUM(retrans),SUM(segments)
 FROM (
 SELECT *,0 auth,0 failed,0 handshakes,0 tls_us,0 sockets,0 rtt_us,0 retrans,0 segments FROM paths WHERE bucket>=?1
 UNION ALL
 SELECT bucket,asn,isp,org,country,region,lat,lon,located,inbound,protocol,transport,0,0,0,0,0,0,0,
 auth,failed,handshakes,tls_us,sockets,rtt_us,retrans,segments FROM diagnostics WHERE bucket>=?1
 ) GROUP BY asn,isp,org,country,region,lat,lon,located,inbound,protocol,transport ORDER BY SUM(opened) DESC`, v.Since)
	if err != nil {
		return v, err
	}
	defer rows.Close()
	for rows.Next() {
		var r pathReport
		if err := rows.Scan(&r.ASN, &r.ISP, &r.Organization, &r.Country, &r.Region, &r.Lat, &r.Lon, &r.Located, &r.Inbound, &r.Protocol, &r.Transport, &r.Opened, &r.Closed, &r.Early, &r.Replied, &r.Up, &r.Down, &r.DurationMS, &r.AuthFailures, &r.TLSFailures, &r.TLSCount, &r.TLSMicros, &r.TCPSamples, &r.RTTMicros, &r.Retransmits, &r.Segments); err != nil {
			return v, err
		}
		v.Paths = append(v.Paths, r)
	}
	if err = rows.Err(); err != nil {
		return
	}
	issues, err := s.db.Query("SELECT * FROM episodes WHERE bucket>=?1 OR recovered=0 OR recovered>=?1 ORDER BY MAX(bucket,recovered) DESC LIMIT 200", v.Since)
	if err != nil {
		return
	}
	defer issues.Close()
	for issues.Next() {
		var i pulseIssue
		if err := issues.Scan(&i.Time, &i.ASN, &i.ISP, &i.Inbound, &i.Protocol, &i.Kind, &i.Opened, &i.Closed, &i.Early, &i.Baseline, &i.Recovered); err != nil {
			return v, err
		}
		v.Issues = append(v.Issues, i)
	}
	return v, issues.Err()
}

// Keep the current health check independent of the selected history range.
// Compare like paths and only present a verdict for a fully sampled interval.
func (s *pulseStore) latest(b int64) ([]pulseHealth, bool, error) {
	var complete bool
	err := s.db.QueryRow("SELECT COUNT(*)>=9 AND MIN(running)=1 FROM samples WHERE at>=? AND at<?", b, b+pulseStep).Scan(&complete)
	if err != nil || !complete {
		return nil, false, err
	}
	rows, err := s.db.Query(`WITH current AS (
 SELECT asn,isp,inbound,protocol,SUM(opened) n,SUM(closed) c,SUM(early) e,SUM(replied) replies
 FROM paths WHERE bucket=?1 AND asn>0 GROUP BY asn,isp,inbound,protocol
 ), totals AS (
 SELECT inbound,protocol,SUM(n) n,SUM(c) c,SUM(e) e FROM current GROUP BY inbound,protocol
 ), history AS (
 SELECT asn,isp,inbound,protocol,MAX(bucket) last,MAX(baseline) baseline FROM incidents
 WHERE bucket BETWEEN ?1-1800 AND ?1 AND kind='Possible outage'
 GROUP BY asn,isp,inbound,protocol
 )
 SELECT r.asn,r.isp,r.inbound,r.protocol,r.n,r.c,r.e,r.replies,0,t.c-r.c,t.e-r.e,COALESCE(i.kind,'')
 FROM current r JOIN totals t USING(inbound,protocol)
 LEFT JOIN incidents i ON i.bucket=?1 AND i.asn=r.asn AND i.inbound=r.inbound AND i.protocol=r.protocol
 UNION ALL
 SELECT h.asn,h.isp,h.inbound,h.protocol,0,0,0,0,h.baseline,t.c,t.e,'Possible outage'
 FROM history h JOIN totals t USING(inbound,protocol)
 WHERE t.n>=10 AND NOT EXISTS (
   SELECT 1 FROM paths p WHERE p.bucket BETWEEN h.last AND ?1 AND p.asn=h.asn AND p.inbound=h.inbound AND p.protocol=h.protocol
 )`, b)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	var out []pulseHealth
	for rows.Next() {
		var h pulseHealth
		if err := rows.Scan(&h.ASN, &h.ISP, &h.Inbound, &h.Protocol, &h.Opened, &h.Closed, &h.Early, &h.Replied, &h.Baseline, &h.OtherClosed, &h.OtherEarly, &h.Kind); err != nil {
			return nil, false, err
		}
		out = append(out, h)
	}
	return out, true, rows.Err()
}
