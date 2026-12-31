// Adapted for xS-UI from sing-box-extended. See NOTICE.md for attribution.
package xhttp

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sagernet/quic-go"
	"github.com/sagernet/quic-go/http3"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/common/tls"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/log"
	qtls "github.com/sagernet/sing-quic"
	"github.com/sagernet/sing/common"
	"github.com/sagernet/sing/common/logger"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	aTLS "github.com/sagernet/sing/common/tls"
)

var _ adapter.V2RayServerTransport = (*Server)(nil)

type Server struct {
	mu          sync.Mutex
	sessions    map[string]*session
	buffered    int
	closed      bool
	logger      logger.ContextLogger
	tlsConfig   tls.ServerConfig
	quicConfig  *quic.Config
	handler     adapter.V2RayServerTransportHandler
	httpServer  *http.Server
	http3Server *http3.Server
	options     *V2RayXHTTPOptions
	host        string
	path        string
}

func NewServer(ctx context.Context, logger logger.ContextLogger, options V2RayXHTTPOptions, tlsConfig tls.ServerConfig, handler adapter.V2RayServerTransportHandler) (*Server, error) {
	server := &Server{sessions: make(map[string]*session),
		logger:    logger,
		tlsConfig: tlsConfig,
		handler:   handler,
		options:   &options,
		host:      options.Host,
		path:      options.GetNormalizedPath(),
	}
	if server.network() == N.NetworkTCP {
		protocols := new(http.Protocols)
		protocols.SetHTTP1(true)
		protocols.SetHTTP2(true)
		if tlsConfig != nil && len(tlsConfig.NextProtos()) == 0 {
			tlsConfig.SetNextProtos([]string{"h2", "http/1.1"})
		}
		protocols.SetUnencryptedHTTP2(true)
		server.httpServer = &http.Server{
			Handler:           server,
			ReadHeaderTimeout: time.Second * 4,
			MaxHeaderBytes:    options.GetNormalizedServerMaxHeaderBytes(),
			Protocols:         protocols,
			BaseContext: func(net.Listener) context.Context {
				return ctx
			},
			ConnContext: func(ctx context.Context, c net.Conn) context.Context {
				return log.ContextWithNewID(ctx)
			},
		}
	} else {
		server.quicConfig = &quic.Config{
			DisablePathMTUDiscovery: !C.IsLinux && !C.IsWindows,
		}
		server.http3Server = &http3.Server{
			Handler: server, MaxHeaderBytes: options.GetNormalizedServerMaxHeaderBytes(),
			ConnContext: func(ctx context.Context, conn *quic.Conn) context.Context {
				return log.ContextWithNewID(ctx)
			},
		}
	}
	return server, nil
}

func (s *Server) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if len(s.host) > 0 && !isValidHTTPHost(request.Host, s.host) {
		writer.WriteHeader(http.StatusNotFound)
		return
	}
	if !strings.HasPrefix(request.URL.Path, s.path) {
		writer.WriteHeader(http.StatusNotFound)
		return
	}
	WriteResponseHeader(writer, request.Method, request.Header, s.options)
	length := s.options.GetNormalizedXPaddingBytes().Rand()
	config := XPaddingConfig{Length: length}
	if s.options.XPaddingObfsMode {
		config.Placement = XPaddingPlacement{
			Placement: s.options.XPaddingPlacement,
			Key:       s.options.XPaddingKey,
			Header:    s.options.XPaddingHeader,
		}
		config.Method = PaddingMethod(s.options.XPaddingMethod)
	} else {
		config.Placement = XPaddingPlacement{
			Placement: PlacementHeader,
			Header:    "X-Padding",
		}
	}
	ApplyXPaddingToResponse(writer, config)
	if request.Method == "OPTIONS" {
		writer.WriteHeader(http.StatusOK)
		return
	}
	validRange := s.options.GetNormalizedXPaddingBytes()
	paddingValue, _ := ExtractXPaddingFromRequest(&s.options.V2RayXHTTPBaseOptions, request, s.options.XPaddingObfsMode)
	if !IsPaddingValid(&s.options.V2RayXHTTPBaseOptions, paddingValue, validRange.From, validRange.To, PaddingMethod(s.options.XPaddingMethod)) {
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	id, seq := ExtractMetaFromRequest(s.options, request, s.path)
	src := s.source(request)
	mode := s.options.Mode
	upload := request.Method == s.options.UplinkHTTPMethod
	packet := seq != ""
	down := request.Method == "GET" && !packet
	single := id == ""
	wrongMode := mode != "auto" && (single != (mode == "stream-one") || !single && !down && packet != (mode == "packet-up"))
	if !src.Addr.IsValid() || len(id) > 256 || !down && !upload || single && (packet || down) || wrongMode {
		writer.WriteHeader(400)
		return
	}
	if single {
		id = GenerateSessionID(&V2RayXHTTPBaseOptions{})
	}
	if packet {
		num, err := strconv.ParseUint(seq, 10, 64)
		if err != nil {
			writer.WriteHeader(400)
			return
		}
		limit := int64(s.options.GetNormalizedScMaxEachPostBytes().To)
		if request.ContentLength > limit {
			writer.WriteHeader(413)
			return
		}
		ctl := http.NewResponseController(writer)
		_ = ctl.SetReadDeadline(time.Now().Add(30 * time.Second))
		data, err := s.packetData(request, limit)
		_ = ctl.SetReadDeadline(time.Time{})
		if err != nil || len(data) == 0 || int64(len(data)) > limit {
			writer.WriteHeader(400)
			return
		}
		if !s.enqueue(id, num, data) {
			writer.WriteHeader(409)
			return
		}
		writer.WriteHeader(200)
		return
	}
	q := s.claim(id, down || single, single || !down)
	if q == nil {
		writer.WriteHeader(409)
		return
	}
	defer s.drop(q)
	ctl := http.NewResponseController(writer)
	_ = ctl.EnableFullDuplex()
	writer.Header().Set("Cache-Control", "no-store")
	writer.Header().Set("X-Accel-Buffering", "no")
	if !s.options.NoSSEHeader {
		writer.Header().Set("Content-Type", "text/event-stream")
	}
	writer.WriteHeader(http.StatusOK)
	if ctl.Flush() != nil {
		return
	}
	stop := context.AfterFunc(request.Context(), func() { s.drop(q) })
	defer stop()
	if !down {
		finished := make(chan struct{})
		go func() {
			defer close(finished)
			dst := q.wire
			if single {
				dst = q.upload
			}
			_, err := io.Copy(dst, request.Body)
			if err != nil || !single {
				s.drop(q)
				return
			}
			// A finite stream-one request may finish uploading before its reply.
			// Let the inbound see EOF while keeping the return path alive.
			q.upload.Close()
		}()
		defer func() {
			s.drop(q)
			_ = ctl.SetReadDeadline(time.Now())
			request.Body.Close()
			<-finished
		}()
		if !single {
			for {
				select {
				case <-q.done:
					return
				case <-time.After(time.Duration(max(1, s.options.GetNormalizedScStreamUpServerSecs().Rand())) * time.Second):
					if _, err := writer.Write(bytes.Repeat([]byte{'X'}, s.options.XPaddingBytes.Rand())); err != nil || ctl.Flush() != nil {
						return
					}
				}
			}
		}
	}
	go s.handler.NewConnectionEx(request.Context(), q.app, src, M.Socksaddr{}, func(error) { q.app.Close() })
	buf := make([]byte, 32<<10)
	for {
		n, err := q.wire.Read(buf)
		if n > 0 {
			if _, e := writer.Write(buf[:n]); e != nil || ctl.Flush() != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

func (s *Server) packetData(r *http.Request, limit int64) ([]byte, error) {
	p, k := s.options.UplinkDataPlacement, s.options.UplinkDataKey
	var data []byte
	for _, kind := range []string{PlacementHeader, PlacementCookie} {
		if p != PlacementAuto && p != kind {
			continue
		}
		var b strings.Builder
		for i := 0; ; i++ {
			var chunk string
			if kind == PlacementHeader {
				chunk = r.Header.Get(fmt.Sprintf("%s-%d", k, i))
			} else if c, e := r.Cookie(fmt.Sprintf("%s_%d", k, i)); e == nil {
				chunk = c.Value
			}
			if chunk == "" {
				break
			}
			b.WriteString(chunk)
		}
		if b.Len() != 0 {
			d, e := base64.RawURLEncoding.DecodeString(b.String())
			if e != nil {
				return nil, e
			}
			data = append(data, d...)
		}
	}
	if p == PlacementAuto || p == PlacementBody {
		b, e := io.ReadAll(io.LimitReader(r.Body, limit+1))
		if e != nil {
			return nil, e
		}
		if data == nil {
			return b, nil
		}
		data = append(data, b...)
	}
	return data, nil
}

func isValidHTTPHost(host, want string) bool {
	if strings.EqualFold(host, want) {
		return true
	}
	h, _, err := net.SplitHostPort(host)
	return err == nil && strings.EqualFold(h, want)
}
func (s *Server) trusted(a netip.Addr) bool {
	for _, p := range s.options.TrustedProxies {
		if p.Contains(a.Unmap()) {
			return true
		}
	}
	return false
}
func (s *Server) source(r *http.Request) M.Socksaddr {
	src := M.ParseSocksaddr(r.RemoteAddr).Unwrap()
	if !s.trusted(src.Addr) {
		return src
	}
	header := s.options.ClientIPHeader
	if header == "" {
		header = "X-Forwarded-For"
	}
	ips := strings.Split(strings.Join(r.Header.Values(header), ","), ",")
	for i := len(ips) - 1; i >= 0 && s.trusted(src.Addr); i-- {
		ip, e := netip.ParseAddr(strings.TrimSpace(ips[i]))
		if e != nil {
			break
		}
		src.Addr = ip.Unmap()
	}
	return src
}
func (s *Server) Network() []string {
	return []string{s.network()}
}

func (s *Server) Serve(listener net.Listener) error {
	if s.network() == N.NetworkTCP {
		if s.tlsConfig != nil {
			listener = aTLS.NewListener(listener, s.tlsConfig)
		}
		return s.httpServer.Serve(listener)
	}
	return os.ErrInvalid
}

func (s *Server) ServePacket(listener net.PacketConn) error {
	if s.network() == N.NetworkUDP {
		quicListener, err := qtls.ListenEarly(listener, s.tlsConfig, s.quicConfig)
		if err != nil {
			return err
		}
		return s.http3Server.ServeListener(quicListener)
	}
	return os.ErrInvalid
}

func (s *Server) Close() error {
	s.mu.Lock()
	s.closed = true
	for _, q := range s.sessions {
		s.dropLocked(q)
	}
	s.mu.Unlock()
	if s.network() == N.NetworkTCP {
		return common.Close(s.httpServer)
	}
	return common.Close(s.http3Server)
}

func (s *Server) network() string {
	if s.tlsConfig != nil && len(s.tlsConfig.NextProtos()) == 1 && s.tlsConfig.NextProtos()[0] == "h3" {
		return N.NetworkUDP
	}
	return N.NetworkTCP
}
