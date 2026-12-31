// Adapted for xS-UI from sing-box-extended. See NOTICE.md for attribution.
package xhttp

import (
	"github.com/sagernet/sing-box/option"
	E "github.com/sagernet/sing/common/exceptions"
	"github.com/sagernet/sing/common/json"
	"math"
	"net/http"
	"net/netip"
	"strings"
)

type V2RayXHTTPBaseOptions struct {
	Host                 string                 `json:"host,omitempty"`
	Path                 string                 `json:"path,omitempty"`
	Headers              map[string]string      `json:"headers,omitempty"`
	XPaddingBytes        Interval               `json:"x_padding_bytes"`
	NoGRPCHeader         bool                   `json:"no_grpc_header,omitempty"`
	NoSSEHeader          bool                   `json:"no_sse_header,omitempty"`
	ScMaxEachPostBytes   *Interval              `json:"sc_max_each_post_bytes"`
	ScMinPostsIntervalMs *Interval              `json:"sc_min_posts_interval_ms"`
	ScMaxBufferedPosts   int64                  `json:"sc_max_buffered_posts,omitempty"`
	ScStreamUpServerSecs *Interval              `json:"sc_stream_up_server_secs"`
	ServerMaxHeaderBytes int                    `json:"server_max_header_bytes"`
	TrustedProxies       []netip.Prefix         `json:"trusted_proxies,omitempty"`
	ClientIPHeader       string                 `json:"client_ip_header,omitempty"`
	Xmux                 *V2RayXHTTPXmuxOptions `json:"xmux"`
	XPaddingObfsMode     bool                   `json:"x_padding_obfs_mode,omitempty"`
	XPaddingKey          string                 `json:"x_padding_key,omitempty"`
	XPaddingHeader       string                 `json:"x_padding_header,omitempty"`
	XPaddingPlacement    string                 `json:"x_padding_placement,omitempty"`
	XPaddingMethod       string                 `json:"x_padding_method,omitempty"`
	UplinkHTTPMethod     string                 `json:"uplink_http_method,omitempty"`
	SessionPlacement     string                 `json:"session_placement,omitempty"`
	SessionKey           string                 `json:"session_key,omitempty"`
	SeqPlacement         string                 `json:"seq_placement,omitempty"`
	SeqKey               string                 `json:"seq_key,omitempty"`
	UplinkDataPlacement  string                 `json:"uplink_data_placement,omitempty"`
	UplinkDataKey        string                 `json:"uplink_data_key,omitempty"`
	UplinkChunkSize      *Interval              `json:"uplink_chunk_size,omitempty"`
	SessionIDTable       string                 `json:"session_id_table,omitempty"`
	SessionIDLength      Interval               `json:"session_id_length,omitempty"`
}

type _V2RayXHTTPOptions struct {
	Mode string `json:"mode"`
	V2RayXHTTPBaseOptions
	Download *V2RayXHTTPDownloadOptions `json:"download"`
}

type V2RayXHTTPOptions _V2RayXHTTPOptions

type V2RayXHTTPDownloadOptions struct {
	V2RayXHTTPBaseOptions
	option.ServerOptions
	option.OutboundTLSOptionsContainer
	Detour string `json:"detour,omitempty"`
}

const (
	PlacementQueryInHeader = "queryInHeader"
	PlacementCookie        = "cookie"
	PlacementHeader        = "header"
	PlacementQuery         = "query"
	PlacementPath          = "path"
	PlacementBody          = "body"
	PlacementAuto          = "auto"
)

var V2RayXHTTPPredefinedSessionIDTable = map[string]string{
	"ALPHABET": "ABCDEFGHIJKLMNOPQRSTUVWXYZ",
	"Alphabet": "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz",
	"BASE36":   "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ",
	"Base62":   "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz",
	"HEX":      "0123456789ABCDEF",
	"alphabet": "abcdefghijklmnopqrstuvwxyz",
	"base36":   "0123456789abcdefghijklmnopqrstuvwxyz",
	"hex":      "0123456789abcdef",
	"number":   "0123456789",
}

func (c V2RayXHTTPOptions) MarshalJSON() ([]byte, error) {
	return json.Marshal((*_V2RayXHTTPOptions)(&c))
}

func (c *V2RayXHTTPOptions) UnmarshalJSON(bytes []byte) error {
	err := json.UnmarshalDisallowUnknownFields(bytes, (*_V2RayXHTTPOptions)(c))
	if err != nil {
		return err
	}
	return c.Validate()
}

func (c *V2RayXHTTPOptions) Validate() error {
	switch c.Mode {
	case "":
		c.Mode = "auto"
	case "auto", "packet-up", "stream-up", "stream-one":
	default:
		return E.New("unsupported mode: " + c.Mode)
	}
	if c.Download != nil && c.Mode == "stream-one" {
		return E.New(`can not use "download" in "stream-one" mode`)
	}
	err := checkV2RayXHTTPBaseOptions(c.Mode, &c.V2RayXHTTPBaseOptions)
	if err != nil {
		return err
	}
	if c.Download != nil {
		err = checkV2RayXHTTPBaseOptions(c.Mode, &c.Download.V2RayXHTTPBaseOptions)
		if err != nil {
			return err
		}
	}
	return nil
}

func checkV2RayXHTTPBaseOptions(mode string, options *V2RayXHTTPBaseOptions) error {
	// Priority (client): host > serverName > address
	for k := range options.Headers {
		if strings.ToLower(k) == "host" {
			return E.New(`"headers" can't contain "host"`)
		}
	}

	if options.XPaddingBytes == (Interval{}) {
		options.XPaddingBytes = options.GetNormalizedXPaddingBytes()
	}
	if err := options.checkBounds(); err != nil {
		return err
	}
	if options.XPaddingBytes.From <= 0 || options.XPaddingBytes.To <= 0 {
		return E.New("x_padding_bytes cannot be disabled")
	}

	if options.XPaddingKey == "" {
		options.XPaddingKey = "x_padding"
	}

	if options.XPaddingHeader == "" {
		options.XPaddingHeader = "X-Padding"
	}

	switch options.XPaddingPlacement {
	case "":
		options.XPaddingPlacement = "queryInHeader"
	case "cookie", "header", "query", "queryInHeader":
	default:
		return E.New("unsupported padding placement: " + options.XPaddingPlacement)
	}

	switch options.XPaddingMethod {
	case "":
		options.XPaddingMethod = "repeat-x"
	case "repeat-x", "tokenish":
	default:
		return E.New("unsupported padding method: " + options.XPaddingMethod)
	}

	switch options.UplinkDataPlacement {
	case "":
		options.UplinkDataPlacement = PlacementAuto
	case PlacementAuto, PlacementBody:
	case PlacementCookie, PlacementHeader:
		if mode != "packet-up" {
			return E.New("UplinkDataPlacement can be " + options.UplinkDataPlacement + " only in packet-up mode")
		}
	default:
		return E.New("unsupported uplink data placement: " + options.UplinkDataPlacement)
	}

	if options.UplinkHTTPMethod == "" {
		options.UplinkHTTPMethod = "POST"
	}
	options.UplinkHTTPMethod = strings.ToUpper(options.UplinkHTTPMethod)

	if options.UplinkHTTPMethod != "GET" && options.UplinkHTTPMethod != "POST" {
		return E.New("XHTTP requires GET or POST")
	}
	if options.UplinkHTTPMethod == "GET" && mode != "packet-up" {
		return E.New("uplink_http_method can be GET only in packet-up mode")
	}

	switch options.SessionPlacement {
	case "":
		options.SessionPlacement = "path"
	case "path", "cookie", "header", "query":
	default:
		return E.New("unsupported session placement: " + options.SessionPlacement)
	}

	switch options.SeqPlacement {
	case "":
		options.SeqPlacement = "path"
	case "path", "cookie", "header", "query":
	default:
		return E.New("unsupported seq placement: " + options.SeqPlacement)
	}

	if options.SessionPlacement != "path" && options.SessionKey == "" {
		switch options.SessionPlacement {
		case "cookie", "query":
			options.SessionKey = "x_session"
		case "header":
			options.SessionKey = "X-Session"
		}
	}

	if options.SessionIDTable != "" {
		if predefined, ok := V2RayXHTTPPredefinedSessionIDTable[options.SessionIDTable]; ok {
			options.SessionIDTable = predefined
		}
		if options.SessionIDLength.From <= 0 {
			return E.New("session_id_length.from must be greater than 0")
		}
		// IDs pair independent HTTP requests. Reject weak or ambiguous
		// alphabets, including repeated characters and path separators.
		seen := make(map[rune]bool)
		for _, ch := range options.SessionIDTable {
			if seen[ch] || !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '-' || ch == '_') {
				return E.New("session_id_table requires unique URL-safe characters")
			}
			seen[ch] = true
		}
		if math.Log2(float64(len(seen)))*float64(options.SessionIDLength.From) < 96 {
			return E.New("XHTTP session IDs need at least 96 bits of randomness")
		}
	}

	if options.SeqPlacement != "path" && options.SeqKey == "" {
		switch options.SeqPlacement {
		case "cookie", "query":
			options.SeqKey = "x_seq"
		case "header":
			options.SeqKey = "X-Seq"
		}
	}

	if options.UplinkDataPlacement != PlacementBody && options.UplinkDataKey == "" {
		switch options.UplinkDataPlacement {
		case PlacementCookie:
			options.UplinkDataKey = "x_data"
		case PlacementAuto, PlacementHeader:
			options.UplinkDataKey = "X-Data"
		}
	}

	if options.ServerMaxHeaderBytes < 0 {
		return E.New("invalid negative value of maxHeaderBytes")
	}

	if mode != "stream-one" && mode != "stream-up" && options.GetNormalizedScMaxEachPostBytes().From <= 0 {
		return E.New("`scMaxEachPostBytes` should be bigger than 0")
	}

	if options.Xmux == nil {
		options.Xmux = &V2RayXHTTPXmuxOptions{}
	}
	if options.Xmux.MaxConnections.To > 0 && options.Xmux.MaxConcurrency.To > 0 {
		return E.New("max_connections cannot be specified together with max_concurrency")
	}
	if *options.Xmux == (V2RayXHTTPXmuxOptions{}) {
		options.Xmux.MaxConnections.From = 3
		options.Xmux.MaxConnections.To = 3
		options.Xmux.HMaxRequestTimes.From = 600
		options.Xmux.HMaxRequestTimes.To = 900
		options.Xmux.HMaxReusableSecs.From = 1800
		options.Xmux.HMaxReusableSecs.To = 3000
	}
	return nil
}

func (c *V2RayXHTTPBaseOptions) GetNormalizedPath() string {
	pathAndQuery := strings.SplitN(c.Path, "?", 2)
	path := pathAndQuery[0]
	if path == "" || path[0] != '/' {
		path = "/" + path
	}
	if c.GetNormalizedSessionPlacement() == PlacementPath || c.GetNormalizedSeqPlacement() == PlacementPath {
		if path[len(path)-1] != '/' {
			path = path + "/"
		}
	}
	return path
}

func (c *V2RayXHTTPBaseOptions) GetNormalizedQuery() string {
	pathAndQuery := strings.SplitN(c.Path, "?", 2)
	query := ""
	if len(pathAndQuery) > 1 {
		query = pathAndQuery[1]
	}
	return query
}

func (c *V2RayXHTTPBaseOptions) GetRequestHeader() http.Header {
	header := http.Header{}
	for k, v := range c.Headers {
		header.Add(k, v)
	}

	return header
}

func (c *V2RayXHTTPBaseOptions) GetNormalizedXPaddingBytes() Interval {
	if c.XPaddingBytes.To == 0 {
		return Interval{
			From: 100,
			To:   1000,
		}
	}
	return c.XPaddingBytes
}

func (c *V2RayXHTTPBaseOptions) GetNormalizedUplinkHTTPMethod() string {
	if c.UplinkHTTPMethod == "" {
		return "POST"
	}
	return c.UplinkHTTPMethod
}

func (c *V2RayXHTTPBaseOptions) GetNormalizedScMaxEachPostBytes() Interval {
	if c.ScMaxEachPostBytes == nil || c.ScMaxEachPostBytes.To == 0 {
		return Interval{
			From: 1000000,
			To:   1000000,
		}
	}
	return *c.ScMaxEachPostBytes
}

func (c *V2RayXHTTPBaseOptions) GetNormalizedScMinPostsIntervalMs() Interval {
	if c.ScMinPostsIntervalMs == nil || c.ScMinPostsIntervalMs.To == 0 {
		return Interval{
			From: 30,
			To:   30,
		}
	}
	return *c.ScMinPostsIntervalMs
}

func (c *V2RayXHTTPBaseOptions) GetNormalizedScMaxBufferedPosts() int {
	if c.ScMaxBufferedPosts == 0 {
		return 30
	}

	return int(c.ScMaxBufferedPosts)
}

func (c *V2RayXHTTPBaseOptions) GetNormalizedScStreamUpServerSecs() Interval {
	if c.ScStreamUpServerSecs == nil || c.ScStreamUpServerSecs.To == 0 {
		return Interval{
			From: 20,
			To:   80,
		}
	}
	return *c.ScStreamUpServerSecs
}

func (c *V2RayXHTTPBaseOptions) GetNormalizedUplinkChunkSize() Interval {
	if c.UplinkChunkSize == nil || c.UplinkChunkSize.To == 0 {
		switch c.UplinkDataPlacement {
		case PlacementCookie:
			return Interval{
				From: 2 * 1024, // 2 KiB
				To:   3 * 1024, // 3 KiB
			}
		case PlacementHeader:
			return Interval{
				From: 3 * 1000, // 3 KB
				To:   4 * 1000, // 4 KB
			}
		default:
			return c.GetNormalizedScMaxEachPostBytes()
		}
	} else if c.UplinkChunkSize.From < 64 {
		return Interval{
			From: 64,
			To:   max(64, c.UplinkChunkSize.To),
		}
	}

	return *c.UplinkChunkSize
}

func (c *V2RayXHTTPBaseOptions) GetNormalizedServerMaxHeaderBytes() int {
	if c.ServerMaxHeaderBytes <= 0 {
		return 65536
	} else {
		return c.ServerMaxHeaderBytes
	}
}

func (c *V2RayXHTTPBaseOptions) GetNormalizedSessionPlacement() string {
	if c.SessionPlacement == "" {
		return PlacementPath
	}
	return c.SessionPlacement
}

func (c *V2RayXHTTPBaseOptions) GetNormalizedSeqPlacement() string {
	if c.SeqPlacement == "" {
		return PlacementPath
	}
	return c.SeqPlacement
}

func (c *V2RayXHTTPBaseOptions) GetNormalizedUplinkDataPlacement() string {
	if c.UplinkDataPlacement == "" {
		return PlacementBody
	}
	return c.UplinkDataPlacement
}

func (c *V2RayXHTTPBaseOptions) GetNormalizedSessionKey() string {
	if c.SessionKey != "" {
		return c.SessionKey
	}
	switch c.GetNormalizedSessionPlacement() {
	case PlacementHeader:
		return "X-Session"
	case PlacementCookie, PlacementQuery:
		return "x_session"
	default:
		return ""
	}
}

func (c *V2RayXHTTPBaseOptions) GetNormalizedSeqKey() string {
	if c.SeqKey != "" {
		return c.SeqKey
	}
	switch c.GetNormalizedSeqPlacement() {
	case PlacementHeader:
		return "X-Seq"
	case PlacementCookie, PlacementQuery:
		return "x_seq"
	default:
		return ""
	}
}

type V2RayXHTTPXmuxOptions struct {
	MaxConcurrency   Interval `json:"max_concurrency"`
	MaxConnections   Interval `json:"max_connections"`
	CMaxReuseTimes   Interval `json:"c_max_reuse_times"`
	HMaxRequestTimes Interval `json:"h_max_request_times"`
	HMaxReusableSecs Interval `json:"h_max_reusable_secs"`
	HKeepAlivePeriod int64    `json:"h_keep_alive_period"`
}

func (m *V2RayXHTTPXmuxOptions) GetNormalizedMaxConcurrency() Interval {
	return m.MaxConcurrency
}

func (m *V2RayXHTTPXmuxOptions) GetNormalizedMaxConnections() Interval {
	return m.MaxConnections
}

func (m *V2RayXHTTPXmuxOptions) GetNormalizedCMaxReuseTimes() Interval {
	return m.CMaxReuseTimes
}

func (m *V2RayXHTTPXmuxOptions) GetNormalizedHMaxRequestTimes() Interval {
	return m.HMaxRequestTimes
}

func (m *V2RayXHTTPXmuxOptions) GetNormalizedHMaxReusableSecs() Interval {
	return m.HMaxReusableSecs
}
