package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Sownix21/xS-UI/database/model"
)

func TestIPStrikeWindows(t *testing.T) {
	p := &ipPolicy{id: 7, cap: 2}
	a := netip.MustParseAddr("192.0.2.1")
	b := netip.MustParseAddr("192.0.2.2")
	now := int64(10000)
	for i := range 500 {
		if p.refuse(a, now+int64(i%30)) != nil {
			t.Fatal("retry burst counted")
		}
	}
	p.Admitted(a)
	p.refuse(a, now+35)
	if p.refuse(a, now+65) != nil {
		t.Fatal("admission did not reset attempts")
	}
	now += 400
	for strike := 1; strike <= 3; strike++ {
		if p.refuse(a, now) != nil || p.refuse(a, now+30) != nil {
			t.Fatal("premature strike")
		}
		r := p.refuse(a, now+60)
		if r == nil || r.Strike != strike || !p.blocked(a, now+61) || p.blocked(b, now+61) != (strike == 3) {
			t.Fatalf("bad strike %d: %+v", strike, r)
		}
		if p.refuse(a, now+120) != nil || len(p.penalties) != strike {
			t.Fatal("ban recursively escalated")
		}
		if r.Until != now+60+map[bool]int64{true: 7200, false: 900}[strike == 3] {
			t.Fatal("wrong duration")
		}
		now = r.Until
		if p.blocked(a, now) {
			t.Fatal("ban did not expire")
		}
	}
	if len(p.penalties) != 0 {
		t.Fatal("suspension cycle not reset")
	}
	p.refuse(a, now)
	p.refuse(a, now+30)
	p.refuse(a, now+60)
	p.prune(now + 60 + 86400)
	if len(p.penalties) != 0 {
		t.Fatal("expired strike retained")
	}
}

func TestIPPenaltyRestoreAndNotification(t *testing.T) {
	db := clientTestDB(t)
	t.Setenv("XSUI_DB_FOLDER", t.TempDir())
	t.Setenv("ASSIGNMENTS_FILE", "")
	dir := assignmentDir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	write := func(file, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, file), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	c := createClient(t, db, &model.Client{Name: "subscriber", IPLimit: 2, Enable: false, Volume: 500, Down: 501, Expiry: 100})
	linked := fmt.Sprintf(`{"telegram_clients":{"37":["%d"],"42":[5678]}}`, c.Id)
	write("assignments.json", linked)
	write("user_languages.json", `{"37":"fa"}`)
	load := func() *ipPolicy {
		t.Helper()
		m, err := readClientLimits(db)
		if err != nil {
			t.Fatal(err)
		}
		return m[c.Name].Policy.(*ipPolicy)
	}
	p := load()
	now := time.Now().Unix()
	a := netip.MustParseAddr("192.0.2.3")
	p.refuse(a, now-60)
	p.refuse(a, now-30)
	r := p.refuse(a, now)
	if err := db.Create(&model.TelegramConfig{ID: 1, Payload: []byte(`{"enabled":true,"token":"test","adminId":"98"}`)}).Error; err != nil {
		t.Fatal(err)
	}
	old := safeHTTP
	defer func() { safeHTTP = old }()
	deliveries := 0
	safeHTTP = &http.Client{Transport: testPaymentTransport(func(req *http.Request) string {
		var payload map[string]string
		if req.URL.Path != "/bottest/sendMessage" || json.NewDecoder(req.Body).Decode(&payload) != nil || payload["chat_id"] != "37" || !strings.Contains(payload["text"], "اخطار") {
			t.Fatal("wrong Telegram delivery", payload)
		}
		deliveries++
		return `{"ok":true}`
	})}
	p.persist(*r, p.generation)
	if deliveries != 1 {
		t.Fatal("wrong delivery count", deliveries)
	}
	var events []model.Event
	if err := db.Where("kind=?", ipNoticeKind).Find(&events).Error; err != nil || len(events) != 1 || !events[0].Sent {
		t.Fatal(err, len(events))
	}
	check := func(expected, part string) {
		t.Helper()
		uid, text, err := ipNoticeRecipient(db, events[0].Detail, now)
		if err != nil || uid != expected || !strings.Contains(text, part) {
			t.Fatal(uid, text, err)
		}
	}
	check("37", "اخطار")
	write("user_languages.json", `{"37":"ru"}`)
	check("37", "предупреждение")
	write("assignments.json", "{}")
	check("", "")
	write("assignments.json", linked)
	ipPolicies.Lock()
	ipPolicies.byID = nil
	ipPolicies.Unlock()
	p = load()
	if !p.Blocked(a) || currentIPStatus()[c.Id].Strikes != 1 {
		t.Fatal("penalty lost after reload")
	}
	if err := RestoreIPAccess(c, "admin"); err != nil {
		t.Fatal(err)
	}
	check("", "")
	if p.Blocked(a) || currentIPStatus()[c.Id].Strikes != 0 {
		t.Fatal("admin restore failed")
	}
	if got := reload(t, db, c.Id); got.Enable || got.Down != 501 || got.Expiry != 100 {
		t.Fatal("restore changed client entitlement")
	}
	p.persist(*r, 0)
	var count int64
	if db.Model(&model.IPPenalty{}).Count(&count); count != 0 {
		t.Fatal("late persistence revived penalty")
	}
}

func TestIPNoticeLanguages(t *testing.T) {
	for lang, needle := range map[string]string{"fa": "تعلیق", "ru": "отключён", "zh": "暂停", "en": "suspended", "": "suspended"} {
		text := ipNoticeText(lang, "alice", model.IPPenalty{Strike: 3, Cap: 2, Until: 200})
		if !strings.Contains(text, needle) || !strings.Contains(text, "alice") || !strings.Contains(text, "UTC") || strings.Contains(text, "%!") {
			t.Fatal(text)
		}
	}
}
