package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func TestWireguardPublicKey(t *testing.T) {
	key, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []string{key.String(), "malformed-key", ""} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		form := url.Values{"private_key": {input}}
		c.Request = httptest.NewRequest(http.MethodPost, "/api/wireguardPublicKey", strings.NewReader(form.Encode()))
		c.Request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		new(ApiService).WireguardPublicKey(c)
		var msg Msg
		if err := json.Unmarshal(w.Body.Bytes(), &msg); err != nil {
			t.Fatal(err)
		}
		if w.Header().Get("Cache-Control") != "no-store" || (input != "" && strings.Contains(w.Body.String(), input)) {
			t.Fatal("response exposes or caches key material")
		}
		if input == key.String() {
			if !msg.Success || msg.Obj != key.PublicKey().String() {
				t.Fatal("incorrect public key")
			}
		} else if msg.Success || msg.Msg == "" {
			t.Fatal("invalid key was accepted")
		}
	}
}
