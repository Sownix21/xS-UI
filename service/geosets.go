package service

import (
	"bytes"
	"compress/zlib"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	"github.com/Sownix21/xS-UI/config"
	"github.com/Sownix21/xS-UI/database"
	"github.com/sagernet/sing-box/common/srs"
	"gorm.io/gorm"
)

// Only manage simple, public catalog entries. Never replace an administrator's
// chosen transport, custom HTTP client, detour, or local file.
var catalogHost = regexp.MustCompile(`^https://(testingcf|cdn)\.jsdelivr\.net/gh/MetaCubeX/meta-rules-dat@sing/geo/(geoip|geosite)/[a-zA-Z0-9_@!-]+\.srs$`)

const vietnam = "https://github.com/Thaomtam/Geosite-vn/raw/rule-set/Geosite-vn.srs"

func geoSource(m map[string]any) string {
	u, _ := m["url"].(string)
	if m["type"] != "remote" || m["format"] != "binary" || m["http_client"] != nil || m["download_detour"] != nil {
		return ""
	}
	if u == vietnam {
		return "https://raw.githubusercontent.com/Thaomtam/Geosite-vn/rule-set/Geosite-vn.srs"
	}
	if !catalogHost.MatchString(u) {
		return ""
	}
	return u
}

type GeoState struct {
	Auto                    bool
	Hours                   int
	Attempt, Success, Bytes int64
	Error                   string
	Previous                bool
}

var geoMu sync.Mutex

func geoFile(u string) string {
	return filepath.Join(config.GetDBFolderPath(), "geo-cache", digest(u)+".srs")
}
func validateGeo(b []byte) (err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("invalid SRS data")
		}
	}()
	if len(b) < 6 || len(b) > 16<<20 || string(b[:3]) != "SRS" {
		return errors.New("invalid SRS size or signature")
	}
	z, e := zlib.NewReader(bytes.NewReader(b[4:]))
	if e != nil {
		return e
	}
	n, e := io.Copy(io.Discard, io.LimitReader(z, 64<<20))
	z.Close()
	if e != nil || n >= 64<<20 {
		return errors.New("damaged or oversized SRS")
	}
	r, e := srs.Read(bytes.NewReader(b), false)
	if e != nil || len(r.Options.Rules) == 0 {
		return errors.New("unsupported or empty SRS")
	}
	return nil
}
func writeGeo(file string, b []byte) error {
	dir := filepath.Dir(file)
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, ".update-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), file)
}
func installGeo(file string, b []byte) error {
	if e := validateGeo(b); e != nil {
		return e
	}
	old, e := os.ReadFile(file)
	if e == nil {
		if bytes.Equal(old, b) {
			return nil
		}
		if validateGeo(old) == nil {
			if e = writeGeo(file+".prev", old); e != nil {
				return e
			}
		}
	} else if !errors.Is(e, os.ErrNotExist) {
		return e
	}
	return writeGeo(file, b)
}

var geoHTTP = &http.Client{Timeout: 18 * time.Second, CheckRedirect: safeHTTP.CheckRedirect}

func refreshGeo(u string, rollback bool) error {
	file := geoFile(u)
	if rollback {
		b, e := os.ReadFile(file + ".prev")
		if e != nil {
			return errors.New("previous copy unavailable")
		}
		return installGeo(file, b)
	}
	resp, e := geoHTTP.Get(u)
	if e != nil {
		return errors.New("download failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(resp.Body, (16<<20)+1))
	if e != nil {
		return errors.New("incomplete download")
	}
	return installGeo(file, b)
}
func GeoSets(action, tag string, hours int, auto bool) (map[string]GeoState, error) {
	if !geoMu.TryLock() {
		return nil, errors.New("update in progress")
	}
	defer geoMu.Unlock()
	settings := map[string]GeoState{}
	if e := readDistribution("geo", &settings); e != nil {
		return nil, e
	}
	if action == "tick" && len(settings) == 0 {
		return nil, nil
	}
	data, e := (&SettingService{}).GetConfig()
	if e != nil {
		return nil, e
	}
	var cfg struct {
		Route struct {
			Sets []map[string]any `json:"rule_set"`
		}
	}
	if e = json.Unmarshal([]byte(data), &cfg); e != nil {
		return nil, e
	}
	result := map[string]GeoState{}
	dirty := false
	now := time.Now().Unix()
	for _, item := range cfg.Route.Sets {
		name, _ := item["tag"].(string)
		u := geoSource(item)
		if u == "" || name == "" {
			continue
		}
		key := digest(u)
		entry := settings[key]
		if entry.Hours == 0 {
			entry.Hours = 24
		}
		if name == tag && action == "geoSave" {
			if hours < 1 || hours > 720 {
				return nil, errors.New("interval must be 1–720 hours")
			}
			entry.Auto = auto
			entry.Hours = hours
			dirty = true
		}
		if name == tag && (action == "geoRefresh" || action == "geoRollback") || action == "tick" && entry.Auto && now-entry.Attempt >= int64(entry.Hours)*3600 {
			entry.Attempt = now
			dirty = true
			if e := refreshGeo(u, action == "geoRollback"); e != nil {
				if entry.Error != e.Error() {
					RecordEvent(database.GetDB(), "rules.failed", name+" · "+e.Error())
				}
				entry.Error = e.Error()
			} else {
				entry.Success = now
				entry.Error = ""
				if action == "geoRollback" {
					entry.Auto = false
				}
			}
		}
		entry.Bytes = 0
		if stat, e := os.Stat(geoFile(u)); e == nil {
			entry.Bytes = stat.Size()
		}
		_, e := os.Stat(geoFile(u) + ".prev")
		entry.Previous = e == nil
		settings[key] = entry
		result[name] = entry
	}
	if action != "tick" && action != "geoStatus" {
		if _, ok := result[tag]; !ok {
			return nil, errors.New("save a supported rule set first")
		}
	}
	if dirty {
		return result, writeDistribution("geo", settings)
	}
	return result, nil
}

// Substitute only in the core's runtime copy. Backups and exported configs
// remain portable and keep the original remote URL.
func withGeoFiles(raw []byte) []byte {
	return withGeoFilesDB(database.GetDB(), raw)
}

func withGeoFilesDB(db *gorm.DB, raw []byte) []byte {
	var root map[string]json.RawMessage
	var route map[string]json.RawMessage
	var sets []map[string]any
	if json.Unmarshal(raw, &root) != nil || json.Unmarshal(root["route"], &route) != nil || json.Unmarshal(route["rule_set"], &sets) != nil {
		return raw
	}
	var settings map[string]GeoState
	if readDistributionDB(db, "geo", &settings) != nil {
		return raw
	}
	changed := false
	for i, item := range sets {
		u := geoSource(item)
		if u == "" || settings[digest(u)].Success == 0 {
			continue
		}
		file := geoFile(u)
		b, e := os.ReadFile(file)
		if e != nil || validateGeo(b) != nil {
			continue
		}
		sets[i] = map[string]any{"type": "local", "tag": item["tag"], "format": "binary", "path": file}
		changed = true
	}
	if !changed {
		return raw
	}
	route["rule_set"], _ = json.Marshal(sets)
	root["route"], _ = json.Marshal(route)
	result, _ := json.Marshal(root)
	return result
}
