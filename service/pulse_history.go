package service

import (
	"database/sql"
	"fmt"
	"github.com/Sownix21/xS-UI/database"
	"time"
)

// Only whole monitored intervals count. Silence alone never resolves an incident.
func updateEpisodes(tx *sql.Tx, b int64) ([]pulseIssue, error) {
	var complete bool
	if err := tx.QueryRow("SELECT count(*)>=9 AND min(running)=1 FROM samples WHERE at>=? AND at<?", b, b+300).Scan(&complete); err != nil || !complete {
		return nil, err
	}
	_, err := tx.Exec(`UPDATE episodes AS e SET recovered=?1 WHERE recovered=0 AND bucket<?1
 AND EXISTS(SELECT 1 FROM paths p WHERE p.bucket=?1 AND p.asn=e.asn AND p.inbound=e.inbound AND p.protocol=e.protocol
 GROUP BY p.asn HAVING SUM(p.closed)>=10 AND SUM(p.replied)*2>=SUM(p.closed) AND SUM(p.early)*5<SUM(p.closed))`, b)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(`INSERT OR IGNORE INTO episodes SELECT i.*,0 FROM incidents i WHERE bucket=? AND NOT EXISTS
 (SELECT 1 FROM episodes e WHERE e.asn=i.asn AND e.inbound=i.inbound AND e.protocol=i.protocol AND e.recovered=0)`, b)
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query("SELECT * FROM episodes WHERE bucket=? OR recovered=?", b, b)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var alerts []pulseIssue
	for rows.Next() {
		var i pulseIssue
		if err := rows.Scan(&i.Time, &i.ASN, &i.ISP, &i.Inbound, &i.Protocol, &i.Kind, &i.Opened, &i.Closed, &i.Early, &i.Baseline, &i.Recovered); err != nil {
			return nil, err
		}
		alerts = append(alerts, i)
	}
	return alerts, rows.Err()
}
func notifyPulse(a pulseIssue) {
	db := database.GetDB()
	if db == nil {
		return
	}
	kind := "pulse.outage"
	status := a.Kind
	if a.Recovered > 0 {
		kind = "pulse.recovered"
		status = fmt.Sprintf("Recovered after %d min", (a.Recovered-a.Time)/60)
	}
	text := fmt.Sprintf("%s · %s AS%d · %s / %s · %s UTC", status, a.ISP, a.ASN, a.Inbound, a.Protocol, time.Unix(a.Time, 0).UTC().Format("2006-01-02 15:04"))
	var n int64
	if db.Table("events").Where("kind=? AND detail=?", kind, text).Count(&n).Error == nil && n == 0 {
		RecordEvent(db, kind, text)
	}
}

type trendPoint struct {
	Time                           int64
	Opened, Closed, Early, Replied int
}

func PulseTrend(asn uint32, hours int, inbound, protocol string) ([]trendPoint, error) {
	s, err := getPulseStore()
	if err != nil {
		return nil, err
	}
	return s.trend(asn, hours, inbound, protocol, time.Now().Unix())
}
func (s *pulseStore) trend(asn uint32, hours int, inbound, protocol string, now int64) ([]trendPoint, error) {
	days, _, err := s.options()
	if err != nil {
		return nil, err
	}
	hours = min(max(hours, 1), days*24)
	step := max(1, (hours+23)/24) * 300
	end := now / 300 * 300
	rows, err := s.db.Query(`SELECT bucket/?1*?1,SUM(opened),SUM(closed),SUM(early),SUM(replied) FROM paths
 WHERE bucket>=?2 AND bucket<?3 AND asn=?4 AND (?5='' OR inbound=?5) AND (?6='' OR protocol=?6)
 GROUP BY 1 ORDER BY 1`, step, end-int64(hours)*3600, end, asn, inbound, protocol)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	points := []trendPoint{}
	for rows.Next() {
		var p trendPoint
		if err = rows.Scan(&p.Time, &p.Opened, &p.Closed, &p.Early, &p.Replied); err != nil {
			return nil, err
		}
		points = append(points, p)
	}
	return points, rows.Err()
}
