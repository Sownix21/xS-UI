package core

import (
	"fmt"
	"net"
	"testing"
	"time"
)

func TestStopWithOpenSOCKSClient(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().(*net.TCPAddr)
	listener.Close()
	cfg := []byte(fmt.Sprintf(`{"inbounds":[{"type":"socks","tag":"test","listen":"127.0.0.1","listen_port":%d}]}`, addr.Port))
	core := NewCore()
	for range 2 {
		if err := core.Start(cfg); err != nil {
			t.Fatal(err)
		}
		conn, err := net.DialTimeout("tcp4", addr.String(), time.Second)
		if err != nil {
			t.Fatal(err)
		}
		// A connected client can leave its greeting unfinished during maintenance.
		if _, err := conn.Write([]byte{5}); err != nil {
			conn.Close()
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() { done <- core.Stop() }()
		select {
		case err := <-done:
			conn.Close()
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(8 * time.Second):
			conn.Close()
			t.Fatal("core shutdown waited for the client's SOCKS greeting")
		}
	}
}
