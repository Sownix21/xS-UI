package database

import (
	"errors"
	"github.com/Sownix21/xS-UI/cmd/migration"
	"github.com/Sownix21/xS-UI/database/model"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"io"
	"os"
)

type SnapshotInfo struct {
	Version                              string
	Clients, Inbounds, Outbounds, Admins int64
	Cleared                              []string
}

// Never replace the live pool, send a restart signal or apply worker state.
func PreviewImport(input io.Reader) (info SnapshotInfo, err error) {
	f, err := os.CreateTemp("", "xs-preview-*.db")
	if err != nil {
		return
	}
	path := f.Name()
	defer os.Remove(path)
	defer removeSidecars(path)
	_, err = io.Copy(f, input)
	closeErr := f.Close()
	if err != nil {
		return
	}
	if closeErr != nil {
		return info, closeErr
	}
	if err = validateImport(path); err != nil {
		return
	}
	if info.Cleared, err = clearUnusableTLS(path); err != nil {
		return
	}
	inspect := func(migrate bool) error {
		c, e := gorm.Open(sqlite.Open(path+"?_foreign_keys=off"), &gorm.Config{Logger: logger.Discard})
		if e != nil {
			return e
		}
		pool, e := c.DB()
		if e != nil {
			return e
		}
		defer pool.Close()
		if !migrate {
			return c.Raw("SELECT value FROM settings WHERE key='version' LIMIT 1").Scan(&info.Version).Error
		}
		if e = c.AutoMigrate(schemaModels()...); e != nil {
			return e
		}
		for table, count := range map[string]*int64{"clients": &info.Clients, "inbounds": &info.Inbounds, "outbounds": &info.Outbounds, "users": &info.Admins} {
			if e = c.Table(table).Count(count).Error; e != nil {
				return e
			}
		}
		if info.Admins == 0 {
			return errors.New("no administrators")
		}
		var usable int64
		if e = c.Model(&model.User{}).Where("username<>'' AND password<>''").Count(&usable).Error; e != nil || usable == 0 {
			return errors.New("no admin login")
		}
		return nil
	}
	if err = inspect(false); err != nil {
		return
	}
	if err = migration.MigrateFile(path); err != nil {
		return
	}
	err = inspect(true)
	return
}
