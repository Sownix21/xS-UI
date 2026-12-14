package service

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"gorm.io/gorm"
	"strings"
	"time"
)

func IsBlocked(ip string) bool {
	db := database.GetDB()
	if db == nil {
		return false
	}
	var n int64
	return db.Model(&model.Ban{}).Where("address=? AND until>?", ip, time.Now().Unix()).Count(&n).Error == nil && n > 0
}
func PersistBan(ip string) {
	db := database.GetDB()
	if db != nil {
		db.Save(&model.Ban{Address: ip, Until: time.Now().Add(loginLockout).Unix()})
	}
}
func Secret() string {
	var key [20]byte
	rand.Read(key[:])
	return base32.StdEncoding.EncodeToString(key[:])
}
func factorCode(secret string, step int64) string {
	key, err := base32.StdEncoding.DecodeString(secret)
	if err != nil || len(key) != 20 {
		return ""
	}
	m := hmac.New(sha1.New, key)
	m.Write(binary.BigEndian.AppendUint64(nil, uint64(step)))
	sum := m.Sum(nil)
	v := binary.BigEndian.Uint32(sum[sum[len(sum)-1]&15:]) & 0x7fffffff
	return fmt.Sprintf("%06d", v%1000000)
}
func factorStep(secret, code string) int64 {
	if len(code) != 6 {
		return 0
	}
	now := time.Now().Unix() / 30
	for _, s := range []int64{now, now - 1, now + 1} {
		if subtle.ConstantTimeCompare([]byte(code), []byte(factorCode(secret, s))) == 1 {
			return s
		}
	}
	return 0
}
func EnableFactor(name, secret, code string) ([]string, error) {
	step := factorStep(secret, code)
	if step == 0 {
		return nil, fmt.Errorf("invalid authenticator code")
	}
	f := model.Factor{User: name, Secret: secret, Last: step}
	var codes []string
	for range 10 {
		v := rand.Text()[:16]
		codes = append(codes, v)
		f.Recovery += digest(v) + " "
	}
	if err := database.GetDB().Create(&f).Error; err != nil {
		return nil, err
	}
	return codes, nil
}
func VerifyFactor(name, code string) bool {
	db := database.GetDB()
	var f model.Factor
	if err := db.Where("user=?", name).Take(&f).Error; err != nil {
		return err == gorm.ErrRecordNotFound
	}
	if len(code) == 16 {
		h := digest(code) + " "
		if !strings.Contains(f.Recovery, h) {
			return false
		}
		return db.Model(&f).Where("recovery=?", f.Recovery).Update("recovery", strings.Replace(f.Recovery, h, "", 1)).RowsAffected == 1
	}
	step := factorStep(f.Secret, code)
	return step > 0 && db.Model(&f).Where("last<? AND secret=?", step, f.Secret).Update("last", step).RowsAffected == 1
}
