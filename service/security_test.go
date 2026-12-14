package service

import (
	"github.com/Sownix21/xS-UI/database/model"
	"testing"
)

func TestAuthenticatorVector(t *testing.T) {
	if factorCode("GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", 1) != "287082" {
		t.Fatal("RFC 6238 vector")
	}
}
func TestHook(t *testing.T) {
	if _, err := eventRequest(model.Event{}, "http://example.org", Secret()); err == nil {
		t.Fatal("insecure hook")
	}
	req, e := eventRequest(model.Event{}, "https://example.org", Secret())
	if e != nil || len(req.Header.Get("X-XS-Signature")) != 64 {
		t.Fatal(e)
	}
}
