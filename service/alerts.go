package service

import (
	"errors"
	"github.com/Sownix21/xS-UI/database/model"
	"os"
	"strings"
)

type Alerts struct {
	Enabled    bool
	Categories map[string]bool
}

func AlertSettings() (Alerts, error) {
	prefs := Alerts{Enabled: true, Categories: map[string]bool{
		"login": true, "security": true, "pulse": true, "ip": false, "device": os.Getenv("XS_DEVICE_ALERTS") == "1",
		"receipt": true, "payment": true, "failure": true, "gateway": true, "renewal": true, "quota": false, "backup": true, "system": true, "rules": true,
	}}
	err := readDistribution("alerts", &prefs)
	return prefs, err
}
func SaveAlerts(a Alerts) error {
	defaults, e := AlertSettings()
	if e != nil {
		return e
	}
	if len(a.Categories) != len(defaults.Categories) {
		return errors.New("invalid alert categories")
	}
	for k := range defaults.Categories {
		if _, ok := a.Categories[k]; !ok {
			return errors.New("reload alert settings")
		}
	}
	return writeDistribution("alerts", a)
}
func (a Alerts) Allow(kind string) bool {
	category, _, _ := strings.Cut(kind, ".")
	if category == "telegram" {
		return false
	}
	switch kind {
	case "payment.failed":
		category = "failure"
	case "core.failed", "panel.failed":
		category = "system"
	case "device.unsupported":
		return false
	}
	return a.Enabled && a.Categories[category]
}
func TestNotification() error {
	if token, _ := BotCredentials(); token == "" || !sendEvent(model.Event{Kind: "telegram.test", Detail: "xS-UI · ✓"}) {
		return errors.New("check bot credentials and admin chat")
	}
	return nil
}
