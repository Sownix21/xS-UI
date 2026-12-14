package service

import (
	"errors"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/internal/sealed"
	"os"
	"path/filepath"
	"time"
)

// Scheduled archives are opt-in. The backup directory must already exist.
// Retention is managed by the operator's backup system.
func ScheduledBackup() {
	dir := os.Getenv("XS_BACKUP_DIR")
	if dir == "" {
		return
	}
	if err := writeBackup(dir, os.Getenv("XS_BACKUP_KEY")); err != nil {
		RecordEvent(database.GetDB(), "backup.failed", "Check backup directory, disk space and key")
	}
}
func writeBackup(dir, key string) error {
	if !filepath.IsAbs(dir) || len(key) < 20 {
		return errors.New("invalid backup settings")
	}
	raw, err := database.GetDb("")
	if err != nil {
		return err
	}
	enc, err := sealed.Seal(raw, key)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, time.Now().UTC().Format("xs-20060102-150405.db.enc")), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(enc)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}
