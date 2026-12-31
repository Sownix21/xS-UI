package service

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/util"
	"golang.org/x/crypto/ssh"
	"time"
)

// Used on individual, bulk, API and paid assignments, including clients
// from backups created before these protocols existed.
func ensureForward(c *model.Client, kind string) error {
	if kind != "ssh" && kind != "mtproxy" {
		return nil
	}
	var cfg map[string]json.RawMessage
	if len(c.Config) > 0 {
		if err := json.Unmarshal(c.Config, &cfg); err != nil {
			return err
		}
	}
	if cfg == nil {
		cfg = make(map[string]json.RawMessage)
	}
	u := map[string]string{}
	if len(cfg[kind]) > 0 {
		if err := json.Unmarshal(cfg[kind], &u); err != nil || u == nil {
			return errors.New("invalid client credentials")
		}
	}
	u["name"] = c.Name
	if kind == "ssh" {
		if u["public_key"] != "" {
			key, _, opts, rest, err := ssh.ParseAuthorizedKey([]byte(u["public_key"]))
			_, cert := key.(*ssh.Certificate)
			if err != nil || len(opts) > 0 || len(bytes.TrimSpace(rest)) != 0 || cert {
				return errors.New("expected a single plain SSH public key")
			}
		} else if u["password"] == "" {
			if len(cfg[kind]) > 0 {
				return errors.New("SSH needs a password or public key")
			}
			u["password"] = rand.Text()
		}
	} else {
		if u["secret"] == "" {
			var seed [16]byte
			rand.Read(seed[:])
			u["secret"] = hex.EncodeToString(seed[:])
		}
		if util.TelegramKey(u["secret"], 1) == "" {
			return errors.New("MTProxy needs 32 hexadecimal characters")
		}
	}
	cfg[kind], _ = json.Marshal(u)
	var err error
	c.Config, err = json.Marshal(cfg)
	return err
}

// Use current endpoint settings, including explicit per-inbound addresses.
// Keep scan-only links separate from the bot's one-tap imports.
func (d Distribution) SetTelegramLinks(c *model.Client, rows []model.Inbound, hostname string) {
	c.TelegramProxies, c.TelegramQR = nil, nil
	if !c.Enable || c.Expiry > 0 && c.Expiry <= time.Now().Unix() || c.Volume > 0 && c.Up+c.Down >= c.Volume || c.DeviceStrict && c.DeviceLimit > 0 || !d.Allows(c, "links") || len(d.Apps) == 0 || !d.Apps[0].Enabled {
		return
	}
	app := d.Apps[0]
	for i := range rows {
		row := &rows[i]
		if !row.Enable || row.Type != "mtproxy" {
			continue
		}
		links := util.LinkGenerator(c.Config, row, hostname, "")
		if app.Copy {
			c.TelegramProxies = append(c.TelegramProxies, links...)
		}
		if app.QR {
			c.TelegramQR = append(c.TelegramQR, links...)
		}
	}
}
