package core

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	"github.com/Sownix21/xS-UI/core/manager"
	"golang.org/x/net/proxy"
)

// Exercise a real authenticated SOCKS listener and a local echo service. The
// assertion is on forwarded bytes, independent of protocol handshake timing.
func TestSOCKSClientLimits(t *testing.T) {
	echo, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer echo.Close()
	go func() {
		for {
			conn, err := echo.Accept()
			if err != nil {
				return
			}
			go func() { defer conn.Close(); _, _ = io.Copy(conn, conn) }()
		}
	}()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().(*net.TCPAddr)
	listener.Close()
	config := fmt.Sprintf(`{"log":{"level":"error"},"inbounds":[{"type":"socks","tag":"in","listen":"127.0.0.1","listen_port":%d,"users":[{"username":"alice","password":"a"},{"username":"bob","password":"b"}]}],"outbounds":[{"type":"direct","tag":"direct"}]}`, addr.Port)
	box := NewCore()
	if err := box.StartWithLimits([]byte(config), map[string]manager.ClientLimit{"alice": {IPs: 1, Connections: 2}}); err != nil {
		t.Fatal(err)
	}
	defer box.Stop()
	open := func(user, source string) (net.Conn, error) {
		dialer := &net.Dialer{LocalAddr: &net.TCPAddr{IP: net.ParseIP(source)}, Timeout: 2 * time.Second}
		socks, err := proxy.SOCKS5("tcp", addr.String(), &proxy.Auth{User: user, Password: user[:1]}, dialer)
		if err != nil {
			return nil, err
		}
		conn, err := socks.Dial("tcp", echo.Addr().String())
		if err != nil {
			return nil, err
		}
		conn.SetDeadline(time.Now().Add(2 * time.Second))
		payload := []byte("hello")
		if _, err = conn.Write(payload); err == nil {
			got := make([]byte, len(payload))
			_, err = io.ReadFull(conn, got)
			if err == nil && !bytes.Equal(got, payload) {
				err = fmt.Errorf("echo mismatch")
			}
		}
		if err != nil {
			conn.Close()
			return nil, err
		}
		return conn, nil
	}
	mustOpen := func(user, ip string) net.Conn {
		t.Helper()
		conn, err := open(user, ip)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { conn.Close() })
		return conn
	}
	mustReject := func(ip string) {
		t.Helper()
		if conn, err := open("alice", ip); err == nil {
			conn.Close()
			t.Fatal("over-limit traffic reached echo server")
		}
	}
	first := mustOpen("alice", "127.0.0.1")
	mustOpen("bob", "127.0.0.2")
	mustReject("127.0.0.2")
	second := mustOpen("alice", "127.0.0.1")
	mustReject("127.0.0.1")
	first.Close()
	second.Close()
	deadline := time.Now().Add(4 * time.Second)
	for {
		conn, err := open("alice", "127.0.0.2")
		if err == nil {
			conn.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("slots never released: %v", err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
