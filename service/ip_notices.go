package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/Sownix21/xS-UI/config"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/internal/botstate"
	"gorm.io/gorm"
)

const ipNoticeKind = "telegram.ipPenalty"

type ipNotice struct {
	Penalty uint
	User    int64
}

func assignmentDir() string { return filepath.Join(config.GetDBFolderPath(), "telegram", "data") }

func queueIPNotices(db *gorm.DB, r model.IPPenalty) error {
	ids, err := botstate.LinkedUsers(assignmentDir(), r.ClientID)
	if err != nil {
		return err
	}
	// Reserve a short first delivery window. A crash or network failure
	// leaves a durable event for the normal retry worker.
	retryAt := time.Now().Unix() + 60
	var events []model.Event
	for _, uid := range ids {
		b, _ := json.Marshal(ipNotice{r.ID, uid})
		events = append(events, model.Event{Created: r.At, Kind: ipNoticeKind, Detail: string(b), Next: retryAt})
	}
	if len(events) == 0 {
		return nil
	}
	if err := db.CreateInBatches(events, 100).Error; err != nil {
		return err
	}
	for _, event := range events {
		if time.Now().Unix() >= retryAt-7 {
			break
		}
		if sendEvent(event) {
			if err := db.Model(&event).Update("sent", true).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// Recheck association and account lifetime on every retry. A restored or
// expired penalty is no longer actionable and must not notify a new owner.
func ipNoticeRecipient(db *gorm.DB, detail string, now int64) (string, string, error) {
	var n ipNotice
	if json.Unmarshal([]byte(detail), &n) != nil || n.User <= 0 || n.Penalty == 0 {
		return "", "", nil
	}
	var r model.IPPenalty
	err := db.Where("id=? AND until>?", n.Penalty, now).First(&r).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	var c model.Client
	err = db.Select("name").Where("id=? AND created_at=? AND ip_limit=?", r.ClientID, r.Born, r.Cap).First(&c).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	dir := assignmentDir()
	ids, err := botstate.Assigned(dir, n.User)
	if err != nil || !slices.Contains(ids, r.ClientID) {
		return "", "", err
	}
	lang, err := botstate.Language(dir, n.User)
	if err != nil {
		return "", "", err
	}
	return strconv.FormatInt(n.User, 10), ipNoticeText(lang, c.Name, r), nil
}

func ipNoticeText(lang, name string, r model.IPPenalty) string {
	ban, suspend := "⚠️ IP limit · strike %d/3\n%s\nRepeated attempts above your limit of %d networks. Only the extra network is blocked until %s. Disconnect an unused network before retrying. A third strike in 24 hours suspends VPN access for 2 hours.", "⛔ IP limit · strike %d/3\n%s\nVPN access on all networks is suspended until %s (2 hours). Use at most %d networks at once. Contact your administrator for early restoration."
	switch lang {
	case "fa":
		ban = "⚠️ محدودیت IP · اخطار %d از ۳\n%s\nبه دلیل تلاش‌های مکرر بیش از سقف %d شبکه، فقط شبکهٔ اضافه تا %s مسدود است. قبل از تلاش دوباره یک شبکه را قطع کنید. اخطار سوم در ۲۴ ساعت باعث تعلیق دو ساعته می‌شود."
		suspend = "⛔ محدودیت IP · اخطار %d از ۳\n%s\nدسترسی VPN در تمام شبکه‌ها به مدت ۲ ساعت تا %s تعلیق شد. حداکثر از %d شبکه هم‌زمان استفاده کنید. برای رفع زودتر با مدیر تماس بگیرید."
	case "ru":
		ban = "⚠️ Лимит IP · предупреждение %d из 3\n%s\nПовторные попытки превысить лимит сетей (%d). Только лишняя сеть заблокирована до %s. Отключите одну из сетей перед повтором. Третье предупреждение за 24 часа отключит VPN на 2 часа."
		suspend = "⛔ Лимит IP · предупреждение %d из 3\n%s\nVPN отключён во всех сетях на 2 часа до %s. Лимит одновременных сетей — %d. Для досрочной разблокировки обратитесь к администратору."
	case "zh":
		ban = "⚠️ IP 限制 · 第 %d 次警告（共 3 次）\n%s\n多次尝试超过 %d 个同时在线网络的上限。仅额外的网络被封至 %s。重试前请断开一个闲置网络。24 小时内第 3 次警告将暂停 VPN 两小时。"
		suspend = "⛔ IP 限制 · 第 %d 次警告（共 3 次）\n%s\n所有网络的 VPN 已暂停两小时，至 %s 自动恢复。最多可同时使用 %d 个网络。如需提前恢复，请联系管理员。"
	}
	until := time.Unix(r.Until, 0).UTC().Format("2006-01-02 15:04:05 UTC")
	if r.Strike == strikeLimit {
		return fmt.Sprintf(suspend, r.Strike, name, until, r.Cap)
	}
	return fmt.Sprintf(ban, r.Strike, name, r.Cap, until)
}
