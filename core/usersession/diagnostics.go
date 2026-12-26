package usersession

import (
	"errors"
	"net/netip"
	"strings"
	"time"
)

// Report only classifications. Protocol errors may contain credentials.
type Reporter interface {
	ObserveHandshake(netip.Addr, string, string, bool, time.Duration, bool)
}
type Probe struct {
	reporter      Reporter
	tag, protocol string
}

func NewProbe(router any, tag, protocol string) Probe {
	r, _ := router.(Reporter)
	return Probe{r, tag, protocol}
}
func (p Probe) TLS(ip netip.Addr, started time.Time, err error) {
	if p.reporter != nil {
		p.reporter.ObserveHandshake(ip, p.tag, p.protocol, false, time.Since(started), err != nil)
	}
}

// Count only explicit rejections from the pinned protocol implementations.
// A malformed header, missing HTTP credentials (challenge), unknown VMess
// header, accepted fallback, timeout or transport close is not evidence.
func (p Probe) Rejected(ip netip.Addr, err error) bool {
	if err == nil {
		return false
	}
	for errors.Unwrap(err) != nil {
		err = errors.Unwrap(err)
	}
	message := err.Error()
	var rejected bool
	switch p.protocol {
	case "vless":
		rejected = strings.HasPrefix(message, "unknown UUID: ")
	case "anytls":
		rejected = message == "unknown user password"
	case "trojan":
		rejected = message == "bad request"
	case "http":
		rejected = strings.HasPrefix(message, "http: authentication failed, username=") || strings.HasPrefix(message, "http: authentication failed, Proxy-Authorization=")
	}
	if rejected && p.reporter != nil {
		p.reporter.ObserveHandshake(ip, p.tag, p.protocol, true, 0, true)
	}
	return rejected
}
