package core

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/Sownix21/xS-UI/core/manager"
	"golang.org/x/crypto/ssh"
)

func TestSSHForwardInbound(t *testing.T) {
	_, private, _ := ed25519.GenerateKey(rand.Reader)
	host, _ := ssh.NewSignerFromKey(private)
	block, _ := ssh.MarshalPrivateKey(private, "test")
	hostPEM, _ := json.Marshal(string(pem.EncodeToMemory(block)))
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	signer, _ := ssh.NewSignerFromKey(key)
	authorized, _ := json.Marshal(strings.TrimSpace(string(ssh.MarshalAuthorizedKey(signer.PublicKey()))))
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		for {
			c, err := listener.Accept()
			if err != nil {
				return
			}
			go func() { defer c.Close(); io.Copy(c, c) }()
		}
	}()
	port := freePort(t)
	in := fmt.Sprintf(`{"type":"ssh","tag":"forward","listen":"127.0.0.1","listen_port":%d,"host_key":%s,"users":[{"name":"alice","password":"one"},{"name":"bob","public_key":%s}]}`, port, hostPEM, authorized)
	core := NewCore()
	cfg := `{"inbounds":[` + in + `],"outbounds":[{"type":"direct","tag":"direct"}]}`
	if err := core.StartWithLimits([]byte(cfg), map[string]manager.ClientLimit{"alice": {IPs: 1, Connections: 1}}); err != nil {
		t.Fatal(err)
	}
	defer core.Stop()
	login := func(user string, method ssh.AuthMethod) (*ssh.Client, error) {
		conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), time.Second*3)
		if err != nil {
			return nil, err
		}
		conn.SetDeadline(time.Now().Add(10 * time.Second))
		c, ch, req, err := ssh.NewClientConn(conn, conn.RemoteAddr().String(), &ssh.ClientConfig{User: user, Auth: []ssh.AuthMethod{method}, HostKeyCallback: ssh.FixedHostKey(host.PublicKey())})
		if err != nil {
			conn.Close()
			return nil, err
		}
		client := ssh.NewClient(c, ch, req)
		t.Cleanup(func() { client.Close() })
		return client, nil
	}
	if _, err := login("alice", ssh.Password("bad")); err == nil {
		t.Fatal("wrong password accepted")
	}
	alice, err := login("alice", ssh.Password("one"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = alice.NewSession(); err == nil {
		t.Fatal("shell/session channel was accepted")
	}
	if _, err = alice.Listen("tcp", "127.0.0.1:0"); err == nil {
		t.Fatal("remote forwarding accepted")
	}
	bob, err := login("bob", ssh.PublicKeys(signer))
	if err != nil {
		t.Fatal(err)
	}
	echo := func(client *ssh.Client) net.Conn {
		stream, err := client.Dial("tcp", listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		if _, err = stream.Write([]byte("test")); err != nil {
			t.Fatal(err)
		}
		b := make([]byte, 4)
		if _, err = io.ReadFull(stream, b); err != nil || string(b) != "test" {
			t.Fatalf("forward: %s %v", b, err)
		}
		return stream
	}
	a, b := echo(alice), echo(bob)
	defer a.Close()
	defer b.Close()
	if core.GetInstance().ClientIPs("alice").Slots != 1 {
		t.Fatal("no IP accounting")
	}
	second, err := alice.Dial("tcp", listener.Addr().String())
	if err == nil {
		defer second.Close()
		second.Write([]byte("x"))
		if _, err = second.Read(make([]byte, 1)); err == nil {
			t.Fatal("connection limit bypassed")
		}
	}
	next := strings.Replace(in, `"one"`, `"two"`, 1)
	if ok, err := core.UpdateInboundUsers([]byte(next)); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if _, err = a.Read(make([]byte, 1)); err == nil {
		t.Fatal("old session survived")
	}
	if _, err := login("alice", ssh.Password("one")); err == nil {
		t.Fatal("old password accepted")
	}
	if _, err := login("alice", ssh.Password("two")); err != nil {
		t.Fatal(err)
	}
	echo(bob).Close()
	if ok, err := core.UpdateInboundUsers([]byte(strings.Split(next, `"users":`)[0] + `"users":[]}`)); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if _, err = b.Read(make([]byte, 1)); err == nil {
		t.Fatal("removed key survived")
	}
}
