package sub

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"github.com/Sownix21/xS-UI/service"
	"net/url"
	"strings"
	"testing"
)

func TestMiniLaunch(t *testing.T) {
	const token = "12345:example"
	values := url.Values{"auth_date": {"10000"}, "user": {"{\"id\":73}"}}
	secret := hmac.New(sha256.New, []byte("WebAppData"))
	secret.Write([]byte(token))
	mac := hmac.New(sha256.New, secret.Sum(nil))
	mac.Write([]byte("auth_date=10000\nuser={\"id\":73}"))
	values.Set("hash", hex.EncodeToString(mac.Sum(nil)))
	raw := values.Encode()
	if miniUser(raw, token, 10001) != 73 {
		t.Fatal("valid launch rejected")
	}
	if miniUser(raw, token, 10601) != 0 || miniUser(raw, token, 9969) != 0 || miniUser(raw, "different", 10001) != 0 || miniUser(strings.Replace(raw, "73", "74", 1), token, 10001) != 0 || miniUser(raw+"&user=another", token, 10001) != 0 || miniUser(raw+"&hash=bad", token, 10001) != 0 {
		t.Fatal("untrusted launch accepted")
	}
}
func TestStoreRender(t *testing.T) {
	for _, mini := range []bool{false, true} {
		var out bytes.Buffer
		shop := &service.Shop{Offers: []service.Choice{{Offer: service.Offer{Title: "</script><script>unsafe"}}}}
		if err := storeView.Execute(&out, map[string]any{"Nonce": "test", "Mini": mini, "Shop": shop}); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(out.String(), "<script>unsafe") || strings.Contains(out.String(), "telegram.org/js/") != mini || !strings.Contains(out.String(), "nonce=\"test\"") {
			t.Fatal("unsafe or unexpected page")
		}
	}
}
