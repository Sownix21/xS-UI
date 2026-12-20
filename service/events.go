package service

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

var jobsBusy atomic.Bool

func Operate() {
	if !jobsBusy.CompareAndSwap(false, true) {
		return
	}
	defer jobsBusy.Store(false)
	go GeoSets("tick", "", 0, false)
	checkCommerce()
	database.GetDB().Where("at <= ?", time.Now().Unix()-strikeWindow).Delete(&model.IPPenalty{})
	deliverEvents()
}
func BotCredentials() (string, string) {
	var cfg model.TelegramConfig
	var t struct {
		Enabled        bool
		Token, AdminID string
	}
	if database.GetDB().First(&cfg, 1).Error == nil && json.Unmarshal(cfg.Payload, &t) == nil && t.Enabled {
		return t.Token, t.AdminID
	}
	return "", ""
}

var safeHTTP = &http.Client{Timeout: 6 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func eventRequest(e model.Event, endpoint, key string) (*http.Request, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || len(key) < 32 {
		return nil, fmt.Errorf("invalid webhook configuration")
	}
	data, _ := json.Marshal(map[string]any{"id": e.ID, "type": e.Kind, "detail": e.Detail, "created": e.Created})
	ts := fmt.Sprint(time.Now().Unix())
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(ts + "."))
	mac.Write(data)
	req, err := http.NewRequest("POST", endpoint, bytes.NewReader(data))
	if err == nil {
		req.Header.Set("X-XS-Time", ts)
		req.Header.Set("X-XS-Signature", fmt.Sprintf("%x", mac.Sum(nil)))
	}
	return req, err
}
func sendEvent(e model.Event) bool {
	var req *http.Request
	if strings.HasPrefix(e.Kind, "telegram.") {
		token, admin := BotCredentials()
		if token == "" {
			return false
		}
		recipient, text := admin, e.Detail
		if e.Kind == ipNoticeKind {
			var err error
			recipient, text, err = ipNoticeRecipient(database.GetDB(), e.Detail, time.Now().Unix())
			if err != nil {
				return false
			}
			if recipient == "" {
				return true
			}
		}
		b, _ := json.Marshal(map[string]string{"chat_id": recipient, "text": text})
		req, _ = http.NewRequest("POST", "https://api.telegram.org/bot"+token+"/sendMessage", bytes.NewReader(b))
	} else {
		endpoint := os.Getenv("XS_WEBHOOK_URL")
		if endpoint == "" {
			return true
		}
		req, _ = eventRequest(e, endpoint, os.Getenv("XS_WEBHOOK_SECRET"))
	}
	if req == nil {
		return false
	}
	req.Header.Set("Content-Type", "application/json")
	r, err := safeHTTP.Do(req)
	if err != nil {
		return false
	}
	defer r.Body.Close()
	return r.StatusCode >= 200 && r.StatusCode < 300
}
func deliverEvents() {
	db := database.GetDB()
	var events []model.Event
	db.Where("sent=false AND attempts<10 AND next<=?", time.Now().Unix()).Order("id").Limit(6).Find(&events)
	if len(events) == 0 {
		return
	}
	prefs, err := AlertSettings()
	if err != nil {
		return
	}
	for _, e := range events {
		if e.Kind == "telegram.admin" && !prefs.Allow(strings.SplitN(e.Detail, " · ", 2)[0]) {
			db.Model(&e).Update("sent", true)
			continue
		}
		if e.Attempts == 0 && prefs.Allow(e.Kind) {
			if token, _ := BotCredentials(); token != "" {
				RecordEvent(db, "telegram.admin", e.Kind+" · "+e.Detail)
			}
		}
		e.Sent = sendEvent(e)
		e.Next = time.Now().Unix() + (60 << min(6, e.Attempts))
		e.Attempts++
		db.Save(&e)
	}
}
