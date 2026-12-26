//go:build linux

package core

import (
	"github.com/sagernet/sing/common"
	"golang.org/x/sys/unix"
	"net"
	"net/netip"
)

// Read once, before closing, outside the tracker lock. Don't attribute a
// reverse proxy's TCP socket to a client behind it.
func tcpMetrics(conn net.Conn, source netip.Addr) (d Diagnostics) {
	if !source.IsValid() {
		return
	}
	tcp, ok := common.Cast[*net.TCPConn](conn)
	if !ok || tcp == nil {
		return
	}
	remote, ok := tcp.RemoteAddr().(*net.TCPAddr)
	if !ok || remote.AddrPort().Addr().Unmap() != source.Unmap() {
		return
	}
	raw, err := tcp.SyscallConn()
	if err != nil {
		return
	}
	_ = raw.Control(func(fd uintptr) {
		info, err := unix.GetsockoptTCPInfo(int(fd), unix.IPPROTO_TCP, unix.TCP_INFO)
		if err == nil && info.Rtt > 0 {
			d.TCPSamples = 1
			d.RTTMicros = int64(info.Rtt)
			d.Retransmits = int64(info.Total_retrans)
			d.Segments = int64(info.Segs_out)
		}
	})
	return
}
