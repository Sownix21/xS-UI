package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTelegramBridgeCredentials(t *testing.T) {
	public, publicToken := apiv2TestServer(t)
	private := httptest.NewServer(TelegramAPI("worker-test-token", "panel.example"))
	defer private.Close()
	for _, test := range []struct {
		server  *httptest.Server
		token   string
		allowed bool
	}{
		{private, "worker-test-token", true},
		{private, publicToken, false},
		{public, "worker-test-token", false},
	} {
		req, err := http.NewRequest("GET", test.server.URL+"/apiv2/users", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Token", test.token)
		resp, err := test.server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var body Msg
		err = json.NewDecoder(resp.Body).Decode(&body)
		resp.Body.Close()
		if err != nil || body.Success != test.allowed {
			t.Fatalf("allowed=%v, response success=%v, error=%v", test.allowed, body.Success, err)
		}
	}
}
