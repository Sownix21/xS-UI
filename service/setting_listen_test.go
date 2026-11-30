package service

import (
	"encoding/json"
	"net"
	"strings"
	"testing"

	"gorm.io/gorm"
)

func TestSaveSeparatesListenerAddressAndDomain(t *testing.T) {
	db := settingTestDB(t)
	var settings SettingService
	save := func(values map[string]string) error {
		payload, err := json.Marshal(values)
		if err != nil {
			t.Fatal(err)
		}
		return db.Transaction(func(tx *gorm.DB) error { return settings.Save(tx, payload) })
	}
	for _, prefix := range []string{"web", "sub"} {
		listen, domain := prefix+"Listen", prefix+"Domain"
		for _, address := range []string{"127.0.0.1", ""} {
			if err := save(map[string]string{listen: address, domain: "panel.example"}); err != nil {
				t.Fatalf("saving %s with %q: %v", domain, address, err)
			}
		}
		host := "192.0.2.1"
		if probe, err := net.Listen("tcp", net.JoinHostPort(host, "0")); err == nil {
			probe.Close()
			host = "invalid:port"
		}
		err := save(map[string]string{listen: host, domain: "changed.example"})
		if err == nil || !strings.Contains(err.Error(), listen) {
			t.Fatalf("expected a %s validation error, got %v", listen, err)
		}
		for key, want := range map[string]string{listen: "", domain: "panel.example"} {
			if got, err := settings.getString(key); err != nil || got != want {
				t.Fatalf("after rejected save %s = %q, %v", key, got, err)
			}
		}
	}
}
