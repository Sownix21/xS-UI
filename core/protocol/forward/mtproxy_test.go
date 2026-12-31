package forward

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	gotls "crypto/tls"
	"encoding/binary"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/Sownix21/xS-UI/core/protocol/forward/internal/mtg/essentials"
	"github.com/Sownix21/xS-UI/core/protocol/forward/internal/mtg/obfuscation"
	"github.com/Sownix21/xS-UI/core/protocol/forward/internal/mtg/tls"
	"github.com/Sownix21/xS-UI/core/protocol/forward/internal/mtg/tls/fake"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/log"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
)

// No live Telegram traffic. Terminate the routed data-center stream locally.
type localDC struct {
	adapter.Router
	routed chan adapter.InboundContext
}

func (r localDC) RouteConnectionEx(ctx context.Context, c net.Conn, m adapter.InboundContext, done N.CloseHandlerFunc) {
	defer c.Close()
	defer done(nil)
	dc, wire, err := (obfuscation.Obfuscator{}).ReadHandshake(essentials.WrapNetConn(c))
	if err != nil || dc != 2 {
		return
	}
	r.routed <- m
	io.Copy(wire, wire)
}

func clientHello(t *testing.T, host string, key []byte) []byte {
	t.Helper()
	l, r := net.Pipe()
	defer l.Close()
	defer r.Close()
	r.SetDeadline(time.Now().Add(3 * time.Second))
	go gotls.Client(l, &gotls.Config{ServerName: host, MinVersion: gotls.VersionTLS13}).Handshake()
	header := make([]byte, 5)
	if _, err := io.ReadFull(r, header); err != nil {
		t.Fatal(err)
	}
	b := append(header, make([]byte, int(binary.BigEndian.Uint16(header[3:])))...)
	if _, err := io.ReadFull(r, b[5:]); err != nil {
		t.Fatal(err)
	}
	random := b[fake.RandomOffset : fake.RandomOffset+32]
	clear(random)
	mac := hmac.New(sha256.New, key)
	mac.Write(b)
	copy(random, mac.Sum(nil))
	binary.LittleEndian.PutUint32(random[28:], binary.LittleEndian.Uint32(random[28:])^uint32(time.Now().Unix()))
	return b
}
func TestTelegramRoundTrip(t *testing.T) {
	r := localDC{routed: make(chan adapter.InboundContext, 1)}
	const host = "example.org"
	const secret = "0123456789abcdef0123456789abcdef"
	key := mtKey(secret)
	users := []User{{Name: "bob", Secret: strings.Repeat("12", 16)}, {Name: "alice", Secret: secret}}
	inbound, err := newMT(context.Background(), r, log.NewNOPFactory().Logger(), "tg", MTOptions{ServerName: host, Users: append(users, User{Name: "bad", Secret: "abc"})})
	if err != nil {
		t.Fatal(err)
	}
	h := inbound.(*Inbound)
	src := M.ParseSocksaddr("192.0.2.1:1234")
	connect := func(packet []byte) net.Conn {
		server, peer := net.Pipe()
		t.Cleanup(func() { peer.Close(); server.Close() })
		peer.SetDeadline(time.Now().Add(5 * time.Second))
		go h.NewConnection(context.Background(), server, adapter.InboundContext{Source: src}, nil)
		if _, err := peer.Write(packet); err != nil {
			t.Fatal(err)
		}
		return peer
	}
	hello := clientHello(t, host, key)
	c := connect(hello)
	for _, want := range []byte{22, 20, 23} {
		kind, _, err := tls.ReadRecord(c, io.Discard)
		if err != nil || kind != want {
			t.Fatal("server response", kind, err)
		}
	}
	client, err := (obfuscation.Obfuscator{Secret: key}).SendHandshake(tls.New(essentials.WrapNetConn(c), true, true), 2)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case m := <-r.routed:
		if m.User != "alice" || m.Inbound != "tg" || m.Source != src || m.Destination.String() != "149.154.167.51:443" {
			t.Fatal(m)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no routed connection")
	}
	payload := bytes.Repeat([]byte("telegram"), 20480)
	result := make(chan error, 1)
	go func() { _, err := client.Write(payload); result <- err }()
	got := make([]byte, len(payload))
	if _, err := io.ReadFull(client, got); err != nil || !bytes.Equal(got, payload) {
		t.Fatal("echo failed", err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	for _, invalid := range [][]byte{hello, clientHello(t, host, mtKey(strings.Repeat("44", 16))), clientHello(t, "other.org", key)} {
		conn := connect(invalid)
		if _, err := conn.Read(make([]byte, 1)); err != io.EOF {
			t.Fatal("accepted replay, bad key or wrong hostname", err)
		}
	}
	if changed, _ := h.UpdateUsers(users); len(changed) != 0 {
		t.Fatal(changed)
	}
	users[1].Secret = strings.Repeat("cd", 16)
	if changed, _ := h.UpdateUsers(users); len(changed) != 1 || changed[0] != "alice" {
		t.Fatal(changed)
	}
	if _, err := client.Read(make([]byte, 1)); err == nil {
		t.Fatal("retained revoked connection")
	}
}
func TestCDNFilter(t *testing.T) {
	if got := cdnAddress(strings.NewReader("proxy_for 203 127.0.0.1:443;\nproxy_for 2 203.0.113.1:443;\nproxy_for 203 91.105.192.100:443;")); got != "91.105.192.100:443" {
		t.Fatal(got)
	}
}
