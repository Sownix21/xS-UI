// Adapted for xS-UI from sing-box-extended. See NOTICE.md for attribution.
package xhttp

import (
	"context"
	gotls "crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/sagernet/quic-go"
	"github.com/sagernet/quic-go/http3"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/common/tls"
	"github.com/sagernet/sing-box/log"
	qtls "github.com/sagernet/sing-quic"
	"github.com/sagernet/sing/common"
	E "github.com/sagernet/sing/common/exceptions"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	sHTTP "github.com/sagernet/sing/protocol/http"
	"github.com/sagernet/sing/service"
	"golang.org/x/net/http2"
)

type Client struct {
	cancel          context.CancelFunc
	ctx             context.Context
	options         *V2RayXHTTPOptions
	baseRequestURL  url.URL
	baseRequestURL2 url.URL
	getHTTPClient   func() (*httpClient, *XmuxClient)
	getHTTPClient2  func() (*httpClient, *XmuxClient)
	xmuxManager     *XmuxManager
	xmuxManager2    *XmuxManager
}

func NewClient(ctx context.Context, logger log.ContextLogger, dialer N.Dialer, serverAddr M.Socksaddr, options V2RayXHTTPOptions, tlsConfig tls.Config) (adapter.V2RayClientTransport, error) {
	if tlsConfig != nil && len(tlsConfig.NextProtos()) == 0 {
		tlsConfig.SetNextProtos([]string{"h2"})
	}
	dest := serverAddr
	baseRequestURL, err := getBaseRequestURL(&options.V2RayXHTTPBaseOptions, dest, tlsConfig)
	if err != nil {
		return nil, err
	}
	var xmuxOptions V2RayXHTTPXmuxOptions
	if options.Xmux != nil {
		xmuxOptions = *options.Xmux
	}
	xmuxManager := NewXmuxManager(xmuxOptions, func() XmuxConn {
		return createHTTPClient(ctx, dest, dialer, &options.V2RayXHTTPBaseOptions, tlsConfig)
	})
	getHTTPClient := func() (*httpClient, *XmuxClient) {
		xmuxClient := xmuxManager.GetXmuxClient(ctx)
		return xmuxClient.XmuxConn.(*httpClient), xmuxClient
	}
	baseRequestURL2 := baseRequestURL
	getHTTPClient2 := getHTTPClient
	var xmuxManager2 *XmuxManager
	if options.Download != nil {
		options2 := options.Download
		dialer2 := dialer
		if options2.Detour != "" {
			var ok bool
			manager := service.FromContext[adapter.OutboundManager](ctx)
			if manager == nil {
				return nil, E.New("missing XHTTP download outbound manager")
			}
			dialer2, ok = manager.Outbound(options2.Detour)
			if !ok {
				return nil, E.New("outbound detour not found: ", options2.Detour)
			}
		}
		dest2 := options2.ServerOptions.Build()
		if !dest2.IsValid() || dest2.Port == 0 {
			return nil, E.New("invalid XHTTP download address")
		}
		var tlsConfig2 tls.Config
		if options2.TLS != nil {
			tlsConfig2, err = tls.NewClientWithOptions(tls.ClientOptions{Context: ctx, Logger: logger, ServerAddress: options2.Server, Options: common.PtrValueOrDefault(options2.TLS)})
			if err != nil {
				return nil, err
			}
		}
		if tlsConfig2 != nil && len(tlsConfig2.NextProtos()) == 0 {
			tlsConfig2.SetNextProtos([]string{"h2"})
		}
		baseRequestURL2, err = getBaseRequestURL(&options2.V2RayXHTTPBaseOptions, dest2, tlsConfig2)
		if err != nil {
			return nil, err
		}
		var xmuxOptions2 V2RayXHTTPXmuxOptions
		if options2.Xmux != nil {
			xmuxOptions2 = *options2.Xmux
		}
		xmuxManager2 = NewXmuxManager(xmuxOptions2, func() XmuxConn {
			return createHTTPClient(ctx, dest2, dialer2, &options2.V2RayXHTTPBaseOptions, tlsConfig2)
		})
		getHTTPClient2 = func() (*httpClient, *XmuxClient) {
			xmuxClient2 := xmuxManager2.GetXmuxClient(ctx)
			return xmuxClient2.XmuxConn.(*httpClient), xmuxClient2
		}
	}
	ctx, cancel := context.WithCancel(ctx)
	if options.Mode == "auto" {
		options.Mode = "packet-up"
		if decideHTTPVersion(tlsConfig) != "1.1" {
			options.Mode = "stream-up"
		}
	}
	return &Client{cancel: cancel,
		ctx:             ctx,
		options:         &options,
		getHTTPClient:   getHTTPClient,
		getHTTPClient2:  getHTTPClient2,
		baseRequestURL:  baseRequestURL,
		baseRequestURL2: baseRequestURL2,
		xmuxManager:     xmuxManager,
		xmuxManager2:    xmuxManager2,
	}, nil
}

func (c *Client) Close() error {
	c.cancel()
	c.ResetPool()
	return nil
}
func (c *Client) ResetPool() {
	c.xmuxManager.Close()
	if c.xmuxManager2 != nil {
		c.xmuxManager2.Close()
	}
}

func decideHTTPVersion(tlsConfig tls.Config) string {
	if tlsConfig == nil || len(tlsConfig.NextProtos()) == 0 || tlsConfig.NextProtos()[0] == "http/1.1" {
		return "1.1"
	}
	if tlsConfig.NextProtos()[0] == "h3" {
		return "3"
	}
	return "2"
}

func getBaseRequestURL(options *V2RayXHTTPBaseOptions, dest M.Socksaddr, tlsConfig tls.Config) (url.URL, error) {
	var requestURL url.URL
	if tlsConfig == nil {
		requestURL.Scheme = "http"
	} else {
		requestURL.Scheme = "https"
	}
	requestURL.Host = options.Host
	if requestURL.Host == "" && tlsConfig != nil {
		requestURL.Host = tlsConfig.ServerName()
	}
	if requestURL.Host == "" {
		requestURL.Host = dest.AddrString()
		if dest.Addr.Is6() {
			requestURL.Host = "[" + requestURL.Host + "]"
		}
	}
	requestURL.Path = options.Path
	if err := sHTTP.URLSetPath(&requestURL, options.Path); err != nil {
		return requestURL, E.New(err, "parse path")
	}
	if !strings.HasPrefix(requestURL.Path, "/") {
		requestURL.Path = "/" + requestURL.Path
	}
	requestURL.Path = options.GetNormalizedPath()
	requestURL.RawQuery = options.GetNormalizedQuery()
	return requestURL, nil
}

func createHTTPClient(ctx context.Context, dest M.Socksaddr, dialer N.Dialer, options *V2RayXHTTPBaseOptions, tlsConfig tls.Config) *httpClient {
	httpVersion := decideHTTPVersion(tlsConfig)
	dialContext := func(ctxInner context.Context) (net.Conn, error) {
		conn, err := dialer.DialContext(ctxInner, "tcp", dest)
		if err != nil {
			return nil, err
		}
		if tlsConfig != nil && httpVersion != "3" {
			c, err := tls.ClientHandshake(ctxInner, conn, tlsConfig)
			if err != nil {
				conn.Close()
			}
			return c, err
		}
		return conn, nil
	}
	var keepAlivePeriod time.Duration
	if options.Xmux != nil {
		keepAlivePeriod = time.Duration(options.Xmux.HKeepAlivePeriod) * time.Second
	}
	var transport http.RoundTripper
	switch httpVersion {
	case "3":
		if keepAlivePeriod == 0 {
			keepAlivePeriod = 15 * time.Second
		}
		if keepAlivePeriod < 0 {
			keepAlivePeriod = 0
		}
		quicConfig := &quic.Config{
			MaxIdleTimeout: 90 * time.Second,
			// these two are defaults of quic-go/http3. the default of quic-go (no
			// http3) is different, so it is hardcoded here for clarity.
			// https://github.com/quic-go/quic-go/blob/b8ea5c798155950fb5bbfdd06cad1939c9355878/http3/client.go#L36-L39
			MaxIncomingStreams: -1,
			KeepAlivePeriod:    keepAlivePeriod,
		}
		transport = &http3.Transport{
			QUICConfig: quicConfig,
			Dial: func(ctx context.Context, addr string, tlsCfg *gotls.Config, cfg *quic.Config) (*quic.Conn, error) {
				udpConn, dErr := dialer.DialContext(ctx, N.NetworkUDP, dest)
				if dErr != nil {
					return nil, dErr
				}
				conn, dErr := qtls.DialEarly(ctx, udpConn, tlsConfig, cfg)
				if dErr != nil {
					_ = udpConn.Close()
					return nil, dErr
				}

				context.AfterFunc(conn.Context(), func() { udpConn.Close() })
				return conn, nil
			},
		}
	case "2":
		if keepAlivePeriod == 0 {
			keepAlivePeriod = 30 * time.Second
		}
		if keepAlivePeriod < 0 {
			keepAlivePeriod = 0
		}
		transport = &http2.Transport{
			DialTLSContext: func(ctxInner context.Context, network string, addr string, cfg *gotls.Config) (net.Conn, error) {
				return dialContext(ctxInner)
			},
			IdleConnTimeout: 90 * time.Second,
			ReadIdleTimeout: keepAlivePeriod,
		}
	default:
		httpDialContext := func(ctxInner context.Context, network string, addr string) (net.Conn, error) {
			return dialContext(ctxInner)
		}
		transport = &http.Transport{
			DialTLSContext:  httpDialContext,
			DialContext:     httpDialContext,
			IdleConnTimeout: 90 * time.Second,
		}
	}
	return &httpClient{rt: transport}
}

type httpClient struct {
	rt     http.RoundTripper
	closed atomic.Bool
}

func (h *httpClient) IsClosed() bool { return h.closed.Load() }
func (h *httpClient) Close() {
	if !h.closed.Swap(true) {
		if c, ok := h.rt.(interface{ CloseIdleConnections() }); ok {
			c.CloseIdleConnections()
		}
		if c, ok := h.rt.(io.Closer); ok {
			c.Close()
		}
	}
}
func (h *httpClient) sendStream(req *http.Request, w io.Writer) error {
	// Keep long-lived HTTP/1 streams off the reusable packet-upload pool.
	// HTTP/2 and HTTP/3 manage concurrent streams independently.
	_, req.Close = h.rt.(*http.Transport)
	return h.send(req, w)
}

func (h *httpClient) send(req *http.Request, w io.Writer) error {
	res, err := h.rt.RoundTrip(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return errors.New("XHTTP: " + res.Status)
	}
	_, err = io.Copy(w, res.Body)
	return err
}

type link struct {
	net.Conn
	cancel context.CancelFunc
}

func (l *link) Close() error { l.cancel(); return l.Conn.Close() }
func (c *Client) DialContext(dial context.Context) (net.Conn, error) {
	if err := dial.Err(); err != nil {
		return nil, err
	}
	if err := c.ctx.Err(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(c.ctx)
	app, wire := net.Pipe()
	context.AfterFunc(ctx, func() { wire.Close() })
	o := c.options
	id := ""
	if o.Mode != "stream-one" {
		id = GenerateSessionID(&o.V2RayXHTTPBaseOptions)
	}
	up, slot := c.getHTTPClient()
	if ctx.Err() != nil {
		slot.Close()
		slot.AddOpenUsage(-1)
		cancel()
		app.Close()
		return nil, ctx.Err()
	}
	go func() {
		defer cancel()
		defer slot.AddOpenUsage(-1)
		down, ds, opts := up, slot, &o.V2RayXHTTPBaseOptions
		if o.Download != nil {
			down, ds = c.getHTTPClient2()
			defer ds.AddOpenUsage(-1)
			opts = &o.Download.V2RayXHTTPBaseOptions
			if ctx.Err() != nil {
				ds.Close()
				return
			}
		}
		var body io.Reader
		method := "GET"
		if id == "" {
			method = o.UplinkHTTPMethod
			body = io.LimitReader(wire, 1<<62)
		} else {
			slot.AddOpenUsage(1)
			go func() {
				defer slot.AddOpenUsage(-1)
				defer cancel()
				c.upload(ctx, wire, id, up, slot)
			}()
		}
		req, err := http.NewRequestWithContext(ctx, method, c.baseRequestURL2.String(), body)
		if err != nil {
			return
		}
		FillStreamRequest(req, id, "", opts)
		ds.LeftRequests.Add(-1)
		down.sendStream(req, wire)
	}()
	return &link{app, cancel}, nil
}

func (c *Client) upload(ctx context.Context, r io.Reader, id string, up *httpClient, slot *XmuxClient) error {
	o := &c.options.V2RayXHTTPBaseOptions
	if c.options.Mode == "stream-up" {
		req, err := http.NewRequestWithContext(ctx, o.UplinkHTTPMethod, c.baseRequestURL.String(), io.LimitReader(r, 1<<62))
		if err != nil {
			return err
		}
		FillStreamRequest(req, id, "", o)
		slot.LeftRequests.Add(-1)
		return up.sendStream(req, io.Discard)
	}
	size := min(o.GetNormalizedScMaxEachPostBytes().Rand(), 64<<10)
	if o.UplinkDataPlacement == PlacementHeader || o.UplinkDataPlacement == PlacementCookie {
		size = min(size, 16384)
	}
	buf := make([]byte, size)
	var next time.Time
	for seq := uint64(0); ; seq++ {
		n, err := r.Read(buf)
		if err != nil {
			return err
		}
		if wait := time.Until(next); wait > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(wait):
			}
		}
		req, err := http.NewRequestWithContext(ctx, o.UplinkHTTPMethod, c.baseRequestURL.String(), nil)
		if err != nil {
			return err
		}
		if err = FillPacketRequest(req, id, strconv.FormatUint(seq, 10), buf[:n], o); err != nil {
			return err
		}
		next = time.Now().Add(time.Duration(o.GetNormalizedScMinPostsIntervalMs().Rand()) * time.Millisecond)
		slot.LeftRequests.Add(-1)
		// A stalled packet acknowledgement must not hold the tunnel forever.
		packetCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		err = up.send(req.WithContext(packetCtx), io.Discard)
		cancel()
		if err != nil {
			return err
		}
	}
}
