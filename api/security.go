package api

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/service"
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"time"
)

func sid(id string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(id))) }
func newLogin(c *gin.Context, user string, age int) (string, error) {
	db := database.GetDB()
	id := rand.Text()
	now := time.Now()
	if err := db.Where("expires <= ?", now.Unix()).Delete(&model.LoginRecord{}).Error; err != nil {
		return "", err
	}
	r := model.LoginRecord{ID: sid(id), User: user, IP: getRemoteIp(c), Agent: c.Request.UserAgent(), Start: now.Unix(), Seen: now.Unix(), Expires: now.Add(service.SessionLifetime(age)).Unix()}
	var known int64
	db.Model(&model.LoginRecord{}).Where("user=? AND ip=?", user, r.IP).Count(&known)
	err := db.Create(&r).Error
	if err == nil && known == 0 {
		service.RecordEvent(db, "login.new", user+" · "+r.IP)
	}
	return id, err
}
func currentID(c *gin.Context) string {
	id, _ := sessions.Default(c).Get("sid").(string)
	return sid(id)
}
func endLogin(c *gin.Context) error {
	return database.GetDB().Where("id=?", currentID(c)).Delete(&model.LoginRecord{}).Error
}
func validLogin(c *gin.Context, id, user string) (bool, error) {
	if id == "" {
		return false, nil
	}
	if _, ok := c.Get("checked"); ok {
		return true, nil
	}
	var r model.LoginRecord
	db := database.GetDB()
	now := time.Now().Unix()
	if err := db.Where("id=? AND user=? AND expires>? AND EXISTS (SELECT 1 FROM users WHERE username=?)", sid(id), user, now, user).Take(&r).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return false, err
		}
		return false, nil
	}
	if now-r.Seen > 60 {
		db.Model(&r).Update("seen", now)
	}
	c.Set("checked", true)
	c.Set("proof", r.Start)
	return true, nil
}
func stepUp(c *gin.Context, user string) bool {
	if c.GetInt64("proof") > time.Now().Unix()-600 {
		return true
	}
	var count int64
	db := database.GetDB()
	err := db.Model(&model.Factor{}).Where("user=?", user).Count(&count).Error
	if err == nil && count == 0 {
		return true
	}
	ip := getRemoteIp(c)
	code := c.GetHeader("X-Authenticator")
	if err == nil && code != "" && !service.IsBlocked(ip) {
		if service.VerifyFactor(user, code) {
			db.Model(&model.LoginRecord{}).Where("id=?", currentID(c)).Update("start", time.Now().Unix())
			return true
		}
		if service.NoteLoginFailure(ip) {
			service.PersistBan(ip)
		}
	}
	c.AbortWithStatusJSON(428, gin.H{"msg": "Enter a fresh authenticator code"})
	return false
}
