package service

import (
	"encoding/json"
	"errors"
	"github.com/Sownix21/xS-UI/config"
	"github.com/Sownix21/xS-UI/database"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type backupSchedule struct {
	Hours, Days int
	Last        int64
}

var backupMu sync.Mutex

func backupDir() string    { return filepath.Join(config.GetDBFolderPath(), "scheduled") }
func scheduleFile() string { return filepath.Join(backupDir(), "schedule.json") }
func writePrivate(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".partial-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
func readSchedule() (backupSchedule, error) {
	s := backupSchedule{Days: 14}
	b, e := os.ReadFile(scheduleFile())
	if os.IsNotExist(e) {
		return s, nil
	}
	if e != nil {
		return s, e
	}
	e = json.Unmarshal(b, &s)
	if s.Days < 1 || s.Days > 365 || s.Hours < 0 || s.Hours > 168 {
		return s, errors.New("invalid schedule")
	}
	return s, e
}

const stampFormat = "20060102-150405"

func snapshots(now time.Time, days int, prune bool) (int64, error) {
	files, err := os.ReadDir(backupDir())
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	var last int64
	for _, f := range files {
		name := f.Name()
		stamp, e := time.Parse(stampFormat, strings.TrimSuffix(strings.TrimPrefix(name, "xs-auto-"), ".db"))
		if e != nil || name != "xs-auto-"+stamp.Format(stampFormat)+".db" || !f.Type().IsRegular() {
			continue
		}
		if prune && stamp.Before(now.AddDate(0, 0, -days)) {
			if e = os.Remove(filepath.Join(backupDir(), name)); e != nil {
				return last, e
			}
		} else if !stamp.After(now) {
			last = max(last, stamp.Unix())
		}
	}
	return last, nil
}
func BackupSettings(save bool, hours, days int) (backupSchedule, error) {
	backupMu.Lock()
	defer backupMu.Unlock()
	s, err := readSchedule()
	if save {
		if days < 1 || days > 365 || hours < 0 || hours > 168 {
			return s, errors.New("invalid schedule")
		}
		s = backupSchedule{Hours: hours, Days: days}
		if err = os.MkdirAll(backupDir(), 0700); err != nil {
			return s, err
		}
		b, _ := json.Marshal(s)
		if err = writePrivate(scheduleFile(), b); err != nil {
			return s, err
		}
	}
	if err == nil {
		s.Last, err = snapshots(time.Now().UTC(), s.Days, false)
	}
	return s, err
}
func PanelBackup() {
	backupMu.Lock()
	defer backupMu.Unlock()
	if err := runBackup(time.Now().UTC()); err != nil {
		RecordEvent(database.GetDB(), "backup.failed", "Check scheduled backup directory and disk space")
	}
}
func runBackup(now time.Time) error {
	s, err := readSchedule()
	if err != nil || s.Hours == 0 {
		return err
	}
	last, err := snapshots(now, s.Days, false)
	if err != nil || now.Unix()-last < int64(s.Hours)*3600 {
		return err
	}
	raw, err := database.GetDb("")
	if err != nil {
		return err
	}
	if err = writePrivate(filepath.Join(backupDir(), "xs-auto-"+now.Format(stampFormat)+".db"), raw); err != nil {
		return err
	}
	_, err = snapshots(now, s.Days, true)
	return err
}
