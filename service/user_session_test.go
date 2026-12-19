package service

import (
	"testing"
	"time"
)

// The session is meant to last as long as its cookie: sessionMaxAge minutes,
// but no longer than the cookie's signature is accepted. A setting so large
// that the arithmetic overflows must not yield a session that is expired from
// the start, because then nobody gets past the login form.
func TestNewSessionLifetime(t *testing.T) {
	for _, tc := range []struct {
		maxAge int
		want   time.Duration
	}{
		{0, maxSessionLifetime},
		{5, 5 * time.Minute},
		{60 * 24 * 365, maxSessionLifetime},
		{int(^uint(0) >> 1), maxSessionLifetime},
	} {
		if got := SessionLifetime(tc.maxAge); got != tc.want {
			t.Errorf("sessionMaxAge %d: got %v, want %v", tc.maxAge, got, tc.want)
		}
	}
}
