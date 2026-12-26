package sub

import (
	"fmt"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"net/http"
	"net/url"
	"strings"

	"github.com/Sownix21/xS-UI/logger"
	"github.com/Sownix21/xS-UI/middleware"
	"github.com/Sownix21/xS-UI/service"

	"github.com/gin-gonic/gin"
)

type SubHandler struct {
	service.SettingService
	SubService
	JsonService
	ClashService
	customHeaders []customHeader
}

func NewSubHandler(g *gin.RouterGroup, customHeaders ...customHeader) {
	a := &SubHandler{customHeaders: customHeaders}
	a.initRouter(g, nil)
}

func (s *SubHandler) initRouter(g, mini *gin.RouterGroup) {
	for _, file := range []string{"portal.js", "material.js", "optics.js", "day.webp", "night.webp", "LICENSE"} {
		g.GET("/_xs-material/"+file, func(c *gin.Context) { c.FileFromFS("material/"+file, http.FS(liquidAssets)) })
	}
	g.GET("/p/:key", s.portal)
	g.POST("/p/:key/checkout", middleware.SameOrigin(), func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1300000)
		var req service.CheckoutRequest
		if c.ContentType() != "application/json" || c.ShouldBindJSON(&req) != nil {
			c.Status(400)
			return
		}
		if service.Checkout(c.Param("key"), req) != nil {
			c.Status(409)
			return
		}
		c.Status(204)
	})
	g.GET("/t/:token", s.subs)
	registerPayments(g)
	registerStore(g, mini)
	g.HEAD("/t/:token", s.subHeaders)
	g.GET("/:subid", s.subs)
	g.HEAD("/:subid", s.subHeaders)
}

func (s *SubHandler) subs(c *gin.Context) {
	var headers []string
	var result *string
	var err error
	subId := c.Param("subid")
	if token := c.Param("token"); token != "" {
		subId = "/t/" + token
	}
	c.Header("Cache-Control", "private, no-store")
	client, lookup := s.SubService.getClientBySubId(subId)
	if lookup != nil {
		c.String(400, "Error!")
		return
	}
	format, ok := s.negotiate(c, client)
	if !ok || !s.authorizeDevice(c, client) {
		return
	}
	var scope []string
	if v, ok := c.Get("scope"); ok {
		scope = v.([]string)
	}
	// These are request-local copies. Concurrent refreshes may come from different ISPs.
	scores := s.SettingService.SubscriptionScores(c.Request.Context(), c.ClientIP())
	links, native, clash := s.SubService, s.JsonService, s.ClashService
	links.scores, native.scores, clash.JsonService.scores = scores, scores, scores
	native.version = singVersion(c.Request.UserAgent())
	switch {
	case format == "json":
		result, headers, err = native.GetJson(subId, scope...)
	case format == "clash":
		result, headers, err = clash.GetClash(subId, scope...)
	case format == "happ":
		result, headers, err = links.getSubs(subId, happLinks, scope...)
	case format == "links" || format == "ghostlane":
		result, headers, err = links.getSubs(subId, nil, scope...)
	}
	if err != nil || result == nil {
		logger.Error(err)
		c.String(400, "Error!")
		return
	}

	s.addHeaders(c, headers)

	c.String(200, *result)
}

func (s *SubHandler) subHeaders(c *gin.Context) {
	subId := c.Param("subid")
	if token := c.Param("token"); token != "" {
		subId = "/t/" + token
	}
	client, err := s.SubService.getClientBySubId(subId)
	if err != nil {
		logger.Error(err)
		c.String(400, "Error!")
		return
	}

	if _, ok := s.negotiate(c, client); !ok {
		return
	}
	headers := s.SubService.getClientHeaders(client)
	s.addHeaders(c, headers)

	c.Status(200)
}

func (s *SubHandler) addHeaders(c *gin.Context, headers []string) {
	// Custom headers from the settings are part of a subscription, so they
	// are written here, next to the built-in ones, and not for the whole
	// engine: there they were also sent with the 403 of the domain check
	// and with the 404/400 for an unknown path or client. They come first
	// so that a built-in header below still wins over one of the same name.
	for _, h := range s.customHeaders {
		c.Writer.Header().Set(h.key, h.value)
	}
	c.Writer.Header().Set("Subscription-Userinfo", headers[0])
	c.Writer.Header().Set("Profile-Update-Interval", headers[1])
	c.Writer.Header().Set("Profile-Title", headers[2])
	c.Writer.Header().Set("Content-Disposition", contentDispositionHeader(headers[2]))
}

func contentDispositionHeader(name string) string {
	filename := strings.TrimSpace(name)
	if filename == "" {
		filename = "subscription"
	}

	return fmt.Sprintf("attachment; filename=\"%s\"; filename*=UTF-8''%s", asciiSafeFilename(filename), rfc5987Encode(filename))
}

func asciiSafeFilename(filename string) string {
	var builder strings.Builder
	for _, r := range filename {
		switch {
		case r == '"' || r == '\\':
			builder.WriteByte('_')
		case r >= 0x20 && r <= 0x7e:
			builder.WriteRune(r)
		}
	}

	fallback := strings.TrimSpace(builder.String())
	if fallback == "" {
		return "subscription"
	}

	return fallback
}

func rfc5987Encode(filename string) string {
	const hex = "0123456789ABCDEF"

	var builder strings.Builder
	for _, b := range []byte(filename) {
		if isRFC5987AttrChar(b) {
			builder.WriteByte(b)
			continue
		}

		builder.WriteByte('%')
		builder.WriteByte(hex[b>>4])
		builder.WriteByte(hex[b&0x0f])
	}

	return builder.String()
}

func isRFC5987AttrChar(b byte) bool {
	switch {
	case b >= 'a' && b <= 'z':
		return true
	case b >= 'A' && b <= 'Z':
		return true
	case b >= '0' && b <= '9':
		return true
	}

	switch b {
	case '!', '#', '$', '&', '+', '-', '.', '^', '_', '`', '|', '~':
		return true
	default:
		return false
	}
}

func (s *SubHandler) authorizeDevice(c *gin.Context, client *model.Client) bool {
	if service.AdmitDevice(database.GetDB(), client, c.GetHeader("X-HWID"), c.GetHeader("X-Device-Model"), c.GetHeader("X-Device-OS")+" "+c.GetHeader("X-OS-Version"), c.Request.UserAgent(), c.ClientIP()) != nil {
		c.Status(403)
		return false
	}
	return true
}

// Negotiate before device admission so browser views and blocked formats
// neither register a hardware ID nor consume a device slot.
func (s *SubHandler) negotiate(c *gin.Context, client *model.Client) (string, bool) {
	c.Header("Cache-Control", "private, no-store")
	c.Writer.Header().Add("Vary", "User-Agent")
	c.Writer.Header().Add("Vary", "Accept")
	policy, err := service.DistributionSettings()
	if err != nil {
		c.Status(503)
		return "", false
	}
	f, explicit := c.GetQuery("format")
	if !explicit {
		f = formatForUserAgent(c.Request.UserAgent())
		if f == "" {
			f = "links"
			if policy.Browser && strings.Contains(strings.ToLower(c.GetHeader("Accept")), "text/html") && (strings.HasPrefix(c.Request.UserAgent(), "Mozilla/") || c.GetHeader("Sec-Fetch-Dest") == "document") {
				f = "page"
			}
		}
	}
	if f == "page" {
		if c.Request.Method == http.MethodHead {
			c.Status(200)
		} else {
			s.renderPortal(c, *client, true)
		}
		return "", false
	}
	if !policy.Allows(client, f) {
		c.Status(http.StatusForbidden)
		return "", false
	}
	if id := c.Query("app"); id != "" {
		matched := false
		for _, a := range policy.Apps {
			if a.ID == id && a.Enabled && a.Format == f {
				matched = true
				c.Set("scope", a.Protocols)
				break
			}
		}
		if !matched {
			c.Status(403)
			return "", false
		}
	}
	if policy.Profile {
		if base, e := s.SettingService.GetFinalSubURI((&url.URL{Host: c.Request.Host}).Hostname()); e == nil {
			c.Header("Profile-Web-Page-Url", subscriptionAddress(c, *client, base)+"?format=page")
		}
	}
	return f, true
}

// An old name URL must never disclose its replacement token during migration.
func subscriptionAddress(c *gin.Context, client model.Client, base string) string {
	if c.Param("subid") != "" {
		client.SubscriptionToken = ""
	}
	return client.SubscriptionAddress(base)
}
