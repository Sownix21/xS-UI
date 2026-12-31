package util

import (
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"github.com/Sownix21/xS-UI/database/model"
	M "github.com/sagernet/sing/common/metadata"
	"golang.org/x/crypto/ssh"
)

// The private key belongs only to the stored server configuration.
func SSHHost(i *model.Inbound, old *model.Inbound) error {
	var o map[string]any
	if err := json.Unmarshal(i.Options, &o); err != nil {
		return err
	}
	delete(o, "fingerprint")
	key, _ := o["host_key"].(string)
	if strings.TrimSpace(key) == "" && old.Type == "ssh" {
		var prev struct {
			Key string `json:"host_key"`
		}
		if err := json.Unmarshal(old.Options, &prev); err != nil {
			return err
		}
		key = prev.Key
	}
	if key == "" {
		_, k, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return err
		}
		b, err := ssh.MarshalPrivateKey(k, "xS-UI")
		if err != nil {
			return err
		}
		key = string(pem.EncodeToMemory(b))
	}
	if _, err := ssh.ParsePrivateKey([]byte(key)); err != nil {
		return errors.New("invalid or encrypted SSH host key")
	}
	o["host_key"] = key
	var err error
	i.Options, err = json.Marshal(o)
	return err
}
func SSHIdentity(key string) (string, string, error) {
	signer, err := ssh.ParsePrivateKey([]byte(key))
	if err != nil {
		return "", "", errors.New("invalid SSH host key")
	}
	pub := signer.PublicKey()
	return strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub))), ssh.FingerprintSHA256(pub), nil
}

// A customer's random rotation seed stays in the panel. Disclosing a Telegram
// link exposes only the key scoped to that particular inbound.
func TelegramKey(seed string, id uint) string {
	b, err := hex.DecodeString(seed)
	if err != nil || len(b) != 16 || [16]byte(b) == [16]byte{} || id == 0 {
		return ""
	}
	mac := hmac.New(sha256.New, b)
	mac.Write([]byte("xS-UI/mtproxy/" + strconv.FormatUint(uint64(id), 10)))
	return hex.EncodeToString(mac.Sum(nil)[:16])
}
func telegramLinks(id uint, cfg, in map[string]any, addrs []map[string]any) []string {
	seed, _ := cfg["secret"].(string)
	key := TelegramKey(seed, id)
	host, _ := in["server_name"].(string)
	if key == "" || !M.IsDomainName(host) {
		return nil
	}
	secret := "ee" + key + hex.EncodeToString([]byte(host))
	var links []string
	for _, a := range addrs {
		server, _ := a["server"].(string)
		port, _ := a["server_port"].(float64)
		if port == 0 {
			port, _ = in["listen_port"].(float64)
		}
		if server == "" || port < 1 || port > 65535 {
			continue
		}
		q := url.Values{"server": {server}, "port": {strconv.Itoa(int(port))}, "secret": {secret}}
		links = append(links, "tg://proxy?"+q.Encode())
	}
	return links
}
