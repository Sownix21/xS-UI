package core

import (
	"net"
	"net/netip"
	"testing"
)

func TestPulseLocalTCP(t *testing.T) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	c, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	peer, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	if d := tcpMetrics(peer, netip.MustParseAddr("127.0.0.1")); d.TCPSamples != 1 || d.RTTMicros == 0 {
		t.Fatal(d)
	}
	if d := tcpMetrics(peer, netip.MustParseAddr("192.0.2.1")); d.TCPSamples != 0 {
		t.Fatal("proxy counted")
	}
}
