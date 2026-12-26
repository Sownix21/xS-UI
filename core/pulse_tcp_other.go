//go:build !linux

package core

import (
	"net"
	"net/netip"
)

func tcpMetrics(net.Conn, netip.Addr) Diagnostics { return Diagnostics{} }
