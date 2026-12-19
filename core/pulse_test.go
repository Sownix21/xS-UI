package core

import (
	"github.com/sagernet/sing-box/adapter"
	M "github.com/sagernet/sing/common/metadata"
	"io"
	"net/netip"
	"testing"
)

func TestPulsePathAccounting(t *testing.T) {
	tr := NewSessionTracker()
	ip := netip.MustParseAddr("192.0.2.1")
	ctx := adapter.InboundContext{Inbound: "in", InboundType: "vless", Source: M.Socksaddr{Addr: ip}}
	key := PathKey{ip, "in", "vless", "tcp"}
	open := func() *Session {
		s, _, _ := tr.newSession(ctx, nil, nil, "tcp")
		tr.enter(s, io.NopCloser(nil))
		return s
	}
	s := open()
	s.Upload.Add(11)
	if m := tr.DrainPaths()[key]; m.Opened != 1 || m.Up != 11 || m.Closed != 0 {
		t.Fatal(m)
	}
	s.Upload.Add(4)
	s.Download.Add(7)
	tr.leave(s)
	tr.leave(s)
	tr.leave(open())
	if m := tr.DrainPaths()[key]; m.Opened != 1 || m.Up != 4 || m.Down != 7 || m.Replied != 1 || m.Early != 1 || m.Closed != 2 {
		t.Fatal(m)
	}
	s = open()
	s.Upload.Add(9)
	tr.CloseByInbound("in")
	tr.leave(s)
	if m := tr.DrainPaths()[key]; m.Up != 9 || m.Closed != 0 || m.Early != 0 {
		t.Fatal(m)
	}
	if len(tr.DrainPaths()) != 0 {
		t.Fatal("duplicate observation")
	}
}
