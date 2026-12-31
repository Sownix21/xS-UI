package forward

import (
	"bytes"
	"context"
	"crypto/subtle"
	"errors"
	"net"
	"os"
	"strings"
	"time"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/log"
	M "github.com/sagernet/sing/common/metadata"
	"golang.org/x/crypto/ssh"
)

func newSSH(ctx context.Context, r adapter.Router, l log.ContextLogger, tag string, o SSHOptions) (adapter.Inbound, error) {
	key, err := ssh.ParsePrivateKey([]byte(o.HostKey))
	if err != nil {
		return nil, errors.New("SSH requires a valid unencrypted host private key")
	}
	if o.MaxAttempts == 0 {
		o.MaxAttempts = 3
	}
	if o.MaxAttempts < 1 || o.MaxAttempts > 10 {
		return nil, errors.New("SSH authentication attempts must be 1–10")
	}
	h := create(ctx, r, l, tag, "ssh", o.ListenOptions)
	h.signer, h.attempts = key, o.MaxAttempts
	h.UpdateUsers(o.Users)
	return h, nil
}
func parsePublic(s string) ssh.PublicKey {
	key, _, opts, rest, err := ssh.ParseAuthorizedKey([]byte(s))
	if err != nil || len(opts) > 0 || len(bytes.TrimSpace(rest)) != 0 {
		return nil
	}
	if _, cert := key.(*ssh.Certificate); cert {
		return nil
	}
	return key
}
func validSSH(u User) bool {
	return u.PublicKey == "" && u.Password != "" || parsePublic(u.PublicKey) != nil
}

var denied = errors.New("authentication denied")

func (h *Inbound) serveSSH(ctx context.Context, c net.Conn, meta adapter.InboundContext, a *accounts, accept func(string) bool) {
	cfg := &ssh.ServerConfig{MaxAuthTries: h.attempts,
		PasswordCallback: func(m ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
			u := a.byName[m.User()]
			if len(p) == 0 || subtle.ConstantTimeCompare([]byte(u.Password), p) != 1 {
				return nil, denied
			}
			return nil, nil
		},
		PublicKeyCallback: func(m ssh.ConnMetadata, k ssh.PublicKey) (*ssh.Permissions, error) {
			pub := parsePublic(a.byName[m.User()].PublicKey)
			if pub == nil || !bytes.Equal(pub.Marshal(), k.Marshal()) {
				return nil, denied
			}
			return nil, nil
		}}
	cfg.AddHostKey(h.signer)
	sc, channels, reqs, err := ssh.NewServerConn(c, cfg)
	if err != nil {
		return
	}
	defer sc.Close()
	meta.User = sc.User()
	if !accept(meta.User) {
		return
	}
	go ssh.DiscardRequests(reqs)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	for req := range channels {
		if req.ChannelType() != "direct-tcpip" {
			req.Reject(ssh.Prohibited, "TCP forwarding only")
			continue
		}
		var target struct {
			Host       string
			Port       uint32
			Origin     string
			OriginPort uint32
		}
		if ssh.Unmarshal(req.ExtraData(), &target) != nil || target.Port == 0 || target.Port > 65535 || target.Host == "" || strings.ContainsAny(target.Host, "\x00\r\n") {
			req.Reject(ssh.Prohibited, "invalid destination")
			continue
		}
		dst := M.ParseSocksaddrHostPort(target.Host, uint16(target.Port)).Unwrap()
		if !dst.IsValid() {
			req.Reject(ssh.Prohibited, "invalid host")
			continue
		}
		ch, requests, err := req.Accept()
		if err != nil {
			continue
		}
		go ssh.DiscardRequests(requests)
		// Never trust the client-supplied Origin for IP limits.
		meta.Destination = dst
		stream := &channel{ch, c.LocalAddr(), c.RemoteAddr()}
		go h.router.RouteConnectionEx(ctx, stream, meta, nil)
	}
}

type channel struct {
	ssh.Channel
	local, remote net.Addr
}

func (c *channel) LocalAddr() net.Addr            { return c.local }
func (c *channel) RemoteAddr() net.Addr           { return c.remote }
func (*channel) SetDeadline(time.Time) error      { return os.ErrInvalid }
func (*channel) SetReadDeadline(time.Time) error  { return os.ErrInvalid }
func (*channel) SetWriteDeadline(time.Time) error { return os.ErrInvalid }
