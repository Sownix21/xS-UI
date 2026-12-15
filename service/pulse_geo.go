package service

import (
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	mmdb "github.com/oschwald/maxminddb-golang/v2"
)

type location struct {
	ASN                                uint32
	ISP, Organization, Country, Region string
	Lat, Lon                           int
	Located                            bool
}

type geoStatus struct {
	ASNDate, CityDate int64
	Updating          bool
	Error             string
}

type geoFiles struct {
	sync.RWMutex
	dir                string
	asn, city          *mmdb.Reader
	status             geoStatus
	retry, manualRetry time.Time
}

func (g *geoFiles) info() geoStatus { g.RLock(); defer g.RUnlock(); return g.status }

func ispName(asn uint32, org string) string {
	switch asn {
	case 197207:
		return "MCI"
	case 44244:
		return "Irancell"
	case 57218:
		return "Rightel"
	case 31549:
		return "Shatel"
	}
	if org != "" {
		return org
	}
	if asn != 0 {
		return fmt.Sprintf("AS%d", asn)
	}
	return "Unknown"
}

// Called under the reader lock, once per distinct source per sample.
func (g *geoFiles) lookup(ip netip.Addr) location {
	ip = ip.Unmap()
	l := location{ISP: "Unknown"}
	if !ip.IsValid() {
		return l
	}
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || sharedSpace.Contains(ip) {
		l.ISP = "Local / private"
		return l
	}
	if g.asn != nil {
		var a struct {
			ASN uint32 `maxminddb:"autonomous_system_number"`
			Org string `maxminddb:"autonomous_system_organization"`
		}
		if g.asn.Lookup(ip).Decode(&a) == nil {
			l.ASN = a.ASN
			l.Organization = a.Org
			l.ISP = ispName(a.ASN, a.Org)
		}
	}
	if g.city != nil {
		var c struct {
			Country struct {
				ISO string `maxminddb:"iso_code"`
			} `maxminddb:"country"`
			Regions []struct {
				Names struct {
					English string `maxminddb:"en"`
				} `maxminddb:"names"`
			} `maxminddb:"subdivisions"`
			Point struct {
				Lat float64 `maxminddb:"latitude"`
				Lon float64 `maxminddb:"longitude"`
			} `maxminddb:"location"`
		}
		if g.city.Lookup(ip).Decode(&c) == nil {
			l.Country = c.Country.ISO
			if len(c.Regions) > 0 {
				l.Region = c.Regions[0].Names.English
			}
			if (c.Point.Lat != 0 || c.Point.Lon != 0) && math.Abs(c.Point.Lat) <= 90 && math.Abs(c.Point.Lon) <= 180 {
				// Only retain whole-degree cells. Never persist coordinates from an individual lookup.
				l.Lat = int(math.Round(c.Point.Lat))
				l.Lon = int(math.Round(c.Point.Lon))
				l.Located = true
			}
		}
	}
	return l
}

var sharedSpace = netip.MustParsePrefix("100.64.0.0/10")

func openGeo(file, kind string) (*mmdb.Reader, error) {
	r, err := mmdb.Open(file)
	if err != nil {
		return nil, err
	}
	if !strings.Contains(strings.ToLower(r.Metadata.DatabaseType), kind) {
		r.Close()
		return nil, errors.New("unexpected database type")
	}
	return r, nil
}

func (g *geoFiles) load(kind string) error {
	r, err := openGeo(filepath.Join(g.dir, kind+".mmdb"), kind)
	if err != nil {
		return err
	}
	if kind == "asn" {
		g.asn = r
		g.status.ASNDate = r.Metadata.BuildTime().Unix()
	} else {
		g.city = r
		g.status.CityDate = r.Metadata.BuildTime().Unix()
	}
	return nil
}

// The only requests go to fixed public database URLs. No addresses, queries
// or panel settings are included. Keep the last working files on failure.
func (g *geoFiles) refresh(manual bool, now time.Time) error {
	g.Lock()
	defer g.Unlock()
	if g.status.Updating || (now.Before(g.retry) && (!manual || now.Before(g.manualRetry))) {
		if manual {
			return errors.New("a download is running or cooling down")
		}
		return nil
	}
	now = now.UTC()
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	if !manual && min(g.status.ASNDate, g.status.CityDate) >= month.Unix() {
		return nil
	}
	g.status.Updating = true
	g.status.Error = ""
	g.retry = now.Add(time.Hour)
	go func() {
		var failures []string
		for _, kind := range []string{"asn", "city"} {
			status := g.info()
			stamp := status.ASNDate
			if kind == "city" {
				stamp = status.CityDate
			}
			if !manual && stamp >= month.Unix() {
				continue
			}
			err := g.download(kind, month)
			if errors.Is(err, errMonthMissing) && stamp == 0 {
				err = g.download(kind, month.AddDate(0, -1, 0))
			}
			if err != nil {
				failures = append(failures, kind+": "+err.Error())
			}
		}
		g.Lock()
		defer g.Unlock()
		g.status.Updating = false
		g.status.Error = strings.Join(failures, " · ")
		g.retry = time.Now().Add(time.Minute)
		g.manualRetry = g.retry
		if len(failures) > 0 || min(g.status.ASNDate, g.status.CityDate) < month.Unix() {
			g.retry = time.Now().Add(12 * time.Hour)
		}
	}()
	return nil
}

var errMonthMissing = errors.New("monthly database not yet available")

func (g *geoFiles) download(kind string, month time.Time) error {
	client := http.Client{Timeout: 4 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	url := "https://download.db-ip.com/free/dbip-" + kind + "-lite-" + month.Format("2006-01") + ".mmdb.gz"
	resp, err := client.Get(url)
	if err != nil {
		return errors.New("cannot reach DB-IP")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return errMonthMissing
	}
	if resp.StatusCode != 200 {
		return fmt.Errorf("download returned HTTP %d", resp.StatusCode)
	}
	gz, err := gzip.NewReader(io.LimitReader(resp.Body, 128<<20))
	if err != nil {
		return err
	}
	defer gz.Close()
	f, err := os.CreateTemp(g.dir, ".download-*")
	if err != nil {
		return err
	}
	file := f.Name()
	defer os.Remove(file)
	const limit = 384 << 20
	n, err := io.Copy(f, io.LimitReader(gz, limit+1))
	closeErr := f.Close()
	if err != nil || closeErr != nil || n > limit {
		return errors.New("incomplete or oversized file")
	}
	r, err := openGeo(file, kind)
	if err != nil {
		return errors.New("invalid database")
	}
	stamp := r.Metadata.BuildTime().Unix()
	r.Close()
	g.Lock()
	defer g.Unlock()
	old, date := g.asn, g.status.ASNDate
	if kind == "city" {
		old, date = g.city, g.status.CityDate
	}
	if stamp < date || stamp < month.Unix() {
		return errors.New("outdated database")
	}
	if old != nil {
		old.Close()
	}
	if kind == "city" {
		g.city = nil
		g.status.CityDate = 0
	} else {
		g.asn = nil
		g.status.ASNDate = 0
	}
	err = os.Rename(file, filepath.Join(g.dir, kind+".mmdb"))
	loadErr := g.load(kind)
	if err != nil {
		return err
	}
	return loadErr
}
