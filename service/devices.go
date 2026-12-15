package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"gorm.io/gorm"
	"os"
	"strings"
	"time"
)

func RecordEvent(tx *gorm.DB, kind, detail string) {
	tx.Create(&model.Event{Created: time.Now().Unix(), Kind: kind, Detail: detail})
}
func digest(raw string) string { h := sha256.Sum256([]byte(raw)); return hex.EncodeToString(h[:]) }
func deviceText(s string) string {
	return string([]rune(strings.TrimSpace(s))[:min(len([]rune(strings.TrimSpace(s))), 96)])
}

var errDevice = errors.New("device not authorized")

// Store only a per-subscription digest. The conditional INSERT checks the cap
// and reserves the slot in a single SQLite write even for concurrent fetches.
func AdmitDevice(db *gorm.DB, c *model.Client, id, label, os, ua, ip string) error {
	if c.DeviceLimit == 0 {
		return nil
	}
	id = strings.TrimSpace(id)
	if id == "" {
		deviceWarning(db, "device.unsupported", c.Name)
		if !c.DeviceStrict {
			return nil
		}
	}
	if id != "" && len(id) <= 512 {
		now := time.Now().Unix()
		hash := digest(fmt.Sprintf("%d:%d", c.Id, c.CreatedAt) + "\x00" + id)
		result := db.Exec("INSERT INTO devices (client_id,born,digest,label,system,app,ip,first,last,fetches) SELECT ?,?,?,?,?,?,?,?,?,1 WHERE EXISTS (SELECT 1 FROM devices WHERE client_id=? AND born=? AND digest=?) OR (SELECT COUNT(*) FROM devices WHERE client_id=? AND born=?) < ? ON CONFLICT(client_id,born,digest) DO UPDATE SET fetches=devices.fetches+1,changed_at=CASE WHEN (devices.label<>'' AND excluded.label<>'' AND devices.label<>excluded.label) OR (devices.system<>'' AND excluded.system<>'' AND lower(substr(devices.system,1,instr(devices.system||' ',' ')-1))<>lower(substr(excluded.system,1,instr(excluded.system||' ',' ')-1))) THEN excluded.last ELSE devices.changed_at END,last=excluded.last,label=coalesce(nullif(excluded.label,''),devices.label),system=coalesce(nullif(excluded.system,''),devices.system),app=excluded.app,ip=excluded.ip", c.Id, c.CreatedAt, hash, deviceText(label), deviceText(os), deviceText(ua), ip, now, now, c.Id, c.CreatedAt, hash, c.Id, c.CreatedAt, c.DeviceLimit)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 1 {
			return nil
		}
	}
	deviceWarning(db, "device.refused", c.Name)
	return errDevice
}
func deviceWarning(db *gorm.DB, kind, name string) {
	now := time.Now().Unix()
	db.Exec("INSERT INTO events (kind,detail,created,sent,attempts,next) SELECT ?,?,?,false,0,0 WHERE NOT EXISTS (SELECT 1 FROM events WHERE kind=? AND detail=? AND created>?)", kind, name, now, kind, name, now-300)
}
func Devices(c *model.Client, admin bool) ([]model.Device, error) {
	var devices []model.Device
	q := database.GetDB().Where("client_id=? AND born=?", c.Id, c.CreatedAt)
	if !admin {
		q = q.Omit("ip", "client_id", "born")
	}
	err := q.Order("last desc").Find(&devices).Error
	return devices, err
}
func SelfManage() bool { return os.Getenv("XS_SELF_DEVICES") == "1" }
func ForgetDevice(c *model.Client, id uint, all bool) error {
	q := database.GetDB().Where("client_id=? AND born=?", c.Id, c.CreatedAt)
	if !all {
		q = q.Where("id=?", id)
	}
	return q.Delete(&model.Device{}).Error
}
