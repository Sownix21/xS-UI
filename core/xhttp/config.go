package xhttp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/common/tls"
	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-box/transport/v2ray"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	"golang.org/x/net/http/httpguts"
	"math/rand/v2"
	"strconv"
	"strings"
)

type Interval struct{ From, To int }

func (i Interval) Rand() int { return i.From + rand.IntN(i.To-i.From+1) }
func (i *Interval) UnmarshalJSON(b []byte) error {
	s := string(b)
	if strings.HasPrefix(s, "\"") {
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
	}
	a, z, ok := strings.Cut(s, "-")
	if !ok {
		z = a
	}
	lo, e1 := strconv.Atoi(a)
	hi, e2 := strconv.Atoi(z)
	if e1 != nil || e2 != nil || lo < 0 || hi < lo || hi > 100000000 {
		return errors.New("invalid XHTTP interval")
	}
	*i = Interval{lo, hi}
	return nil
}
func (i Interval) MarshalJSON() ([]byte, error) {
	if i.From == i.To {
		return json.Marshal(i.From)
	}
	return json.Marshal(fmt.Sprintf("%d-%d", i.From, i.To))
}
func (o *V2RayXHTTPBaseOptions) checkBounds() error {
	if o.ScMaxBufferedPosts < 0 || o.ScMaxBufferedPosts > 128 || o.GetNormalizedScMaxEachPostBytes().To > 8<<20 || o.XPaddingBytes.To > 65536 || o.ServerMaxHeaderBytes > 1<<20 || o.SessionIDLength.To > 256 || len(o.SessionIDTable) > 256 || o.Xmux != nil && (o.Xmux.MaxConnections.To > 256 || o.Xmux.HKeepAlivePeriod > 86400) {
		return errors.New("XHTTP buffering, padding, session or pool range exceeds limits")
	}
	if o.Host != "" && !httpguts.ValidHostHeader(o.Host) || strings.ContainsAny(o.Path, "\r\n#") {
		return errors.New("invalid XHTTP host or path")
	}
	for k, v := range o.Headers {
		if !httpguts.ValidHeaderFieldName(k) || !httpguts.ValidHeaderFieldValue(v) {
			return errors.New("invalid XHTTP header")
		}
	}
	if o.ClientIPHeader != "" && (len(o.TrustedProxies) == 0 || !httpguts.ValidHeaderFieldName(o.ClientIPHeader)) {
		return errors.New("client_ip_header requires trusted_proxies and a valid field name")
	}
	for _, p := range o.TrustedProxies {
		if !p.IsValid() || p.Bits() == 0 {
			return errors.New("invalid trusted proxy network")
		}
	}
	return nil
}

// Keep stock transports on the exact core codec. Keep XHTTP defaults out of serialized configs.
type Transport struct {
	Type     string
	Standard option.V2RayTransportOptions
	XHTTP    *V2RayXHTTPOptions
	raw      json.RawMessage
}

func (t *Transport) UnmarshalJSON(b []byte) error {
	var h struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(b, &h); err != nil {
		return err
	}
	*t = Transport{Type: h.Type}
	if h.Type != "xhttp" && h.Type != "splithttp" {
		return json.Unmarshal(b, &t.Standard)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	delete(m, "type")
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	t.Type = "xhttp"
	t.raw = append(json.RawMessage{}, b...)
	return json.Unmarshal(data, &t.XHTTP)
}
func (t Transport) MarshalJSON() ([]byte, error) {
	if t.XHTTP == nil {
		return json.Marshal(t.Standard)
	}
	return t.raw, nil
}
func (t *Transport) NewServer(ctx context.Context, l log.ContextLogger, tc tls.ServerConfig, h adapter.V2RayServerTransportHandler) (adapter.V2RayServerTransport, error) {
	if t.XHTTP == nil {
		return v2ray.NewServerTransport(ctx, l, t.Standard, tc, h)
	}
	if t.XHTTP.Download != nil {
		return nil, errors.New("XHTTP download settings are outbound only")
	}
	return NewServer(ctx, l, *t.XHTTP, tc, h)
}
func (t *Transport) NewClient(ctx context.Context, l log.ContextLogger, d N.Dialer, a M.Socksaddr, tc tls.Config) (adapter.V2RayClientTransport, error) {
	if t.XHTTP == nil {
		return v2ray.NewClientTransport(ctx, d, a, t.Standard, tc)
	}
	return NewClient(ctx, l, d, a, *t.XHTTP, tc)
}
