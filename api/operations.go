package api

import (
	"errors"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/service"
	"github.com/gin-gonic/gin"
	"time"
)

func operations(c *gin.Context, user string) {
	c.Header("Cache-Control", "no-store")
	var r struct {
		Action, ID, Code, Password, Secret, Reason, Reference, Mode, Request string
		Amount                                                               int64
		Days, Hours                                                          int
		Monthly                                                              bool
		Client, Device                                                       uint
	}
	if user == "" || c.ShouldBindJSON(&r) != nil {
		c.Status(400)
		return
	}
	db := database.GetDB()
	var client model.Client
	if r.Client > 0 && db.First(&client, r.Client).Error != nil {
		c.Status(404)
		return
	}
	var out any
	var err error
	switch r.Action {
	case "backupSchedule", "saveBackupSchedule":
		out, err = service.BackupSettings(r.Action == "saveBackupSchedule", r.Hours, r.Days)
	case "pulseSettings", "pulseDownload":
		err = service.ConfigurePulse(r.Days, r.Monthly, r.Action == "pulseDownload")
		out = true
	case "deposit":
		err = service.LinkDeposit(r.Device, r.ID)
	case "resolveStars":
		err = service.ResolveStarRefund(r.ID, r.Request, user, r.Reference, r.Mode == "confirmed")
	case "refund":
		err = service.RefundInvoice(r.ID, r.Request, r.Mode, r.Reason, r.Reference, user, r.Amount)
	case "retry":
		err = service.RetryInvoice(r.ID)
	case "verify":
		out = true
	case "status":
		var events []model.Event
		var logins []model.LoginRecord
		var count int64
		db.Where("user=?", user).Model(&model.Factor{}).Count(&count)
		db.Where("user=? AND expires>?", user, time.Now().Unix()).Order("seen desc").Find(&logins)
		db.Where("kind NOT LIKE 'telegram.%'").Order("id desc").Limit(60).Find(&events)
		out = gin.H{"events": events, "logins": logins, "factor": count > 0, "current": currentID(c)}
	case "revoke":
		err = db.Where("user=? AND id=?", user, r.ID).Delete(&model.LoginRecord{}).Error
	case "secret":
		out = service.Secret()
	case "enable", "disable":
		ip := getRemoteIp(c)
		if service.IsBlocked(ip) || (&service.UserService{}).CheckUser(user, r.Password, ip) == nil {
			if service.NoteLoginFailure(ip) {
				service.PersistBan(ip)
			}
			err = errors.New("authentication failed")
			break
		}
		if r.Action == "enable" {
			out, err = service.EnableFactor(user, r.Secret, r.Code)
		} else if r.Code != "" && service.VerifyFactor(user, r.Code) {
			err = db.Where("user=?", user).Delete(&model.Factor{}).Error
		} else {
			err = errors.New("invalid code")
		}
		if err == nil {
			db.Where("user=? AND id<>?", user, currentID(c)).Delete(&model.LoginRecord{})
			service.RecordEvent(db, "security."+r.Action, user)
		}
	case "deviceInfo", "devices", "forget", "reset":
		if r.Client == 0 {
			err = errors.New("select a client")
			break
		}
		if r.Action == "deviceInfo" {
			items, e := service.Devices(&client, true)
			err = e
			var missing int64
			if err == nil {
				err = db.Model(&model.Event{}).Where("kind='device.unsupported' AND detail=? AND created>=?", client.Name, client.CreatedAt).Select("COALESCE(MAX(created),0)").Scan(&missing).Error
			}
			out = gin.H{"items": items, "missing": missing, "strict": client.DeviceStrict}
			break
		}
		if r.Action != "devices" {
			err = service.ForgetDevice(&client, r.Device, r.Action == "reset")
		}
		if err == nil {
			out, err = service.Devices(&client, true)
		}
	default:
		err = errors.New("unknown action")
	}
	jsonObj(c, out, err)
}
