package sub

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/middleware"
	"github.com/Sownix21/xS-UI/service"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
	"html/template"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed store.html
var storefront string
var storeView = template.Must(template.New("store").Parse(storefront))

func miniUser(raw, token string, now int64) int64 {
	data, e := url.ParseQuery(raw)
	if e != nil || token == "" || len(data["hash"]) != 1 {
		return 0
	}
	stamp, e := strconv.ParseInt(data.Get("auth_date"), 10, 64)
	if e != nil || stamp < now-600 || stamp > now+30 {
		return 0
	}
	signed, e := hex.DecodeString(data.Get("hash"))
	if e != nil {
		return 0
	}
	data.Del("hash")
	var lines []string
	for k, v := range data {
		if len(v) != 1 {
			return 0
		}
		lines = append(lines, k+"="+v[0])
	}
	sort.Strings(lines)
	key := hmac.New(sha256.New, []byte("WebAppData"))
	key.Write([]byte(token))
	m := hmac.New(sha256.New, key.Sum(nil))
	m.Write([]byte(strings.Join(lines, "\n")))
	if !hmac.Equal(signed, m.Sum(nil)) {
		return 0
	}
	var u struct{ ID int64 }
	if json.Unmarshal([]byte(data.Get("user")), &u) != nil {
		return 0
	}
	return u.ID
}
func registerStore(g *gin.RouterGroup) {
	limit := rate.NewLimiter(3, 25)
	store := g.Group("/store", func(c *gin.Context) {
		c.Header("Cache-Control", "private, no-store")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("X-Content-Type-Options", "nosniff")
	})
	const cookie = "__Host-xs-shop"
	page := func(c *gin.Context) {
		if !service.StoreEnabled() {
			c.Status(404)
			return
		}
		mini := strings.HasSuffix(c.Request.URL.Path, "/mini")
		key, _ := c.Cookie(cookie)
		if !mini && len(key) != 32 {
			key = model.NewAccessToken()
			c.SetSameSite(http.SameSiteLaxMode)
			c.SetCookie(cookie, key, 86400*30, "/", "", true, true)
		}
		var shop *service.Shop
		if !mini {
			shop, _ = service.SubscriberShop(database.GetDB(), &model.Client{Enable: true, PortalKey: key})
		}
		nonce := rand.Text()
		policy := "default-src 'none'; script-src 'nonce-" + nonce + "'; style-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'"
		if mini {
			policy = "default-src 'none'; script-src 'nonce-" + nonce + "' https://telegram.org; style-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; frame-ancestors https://web.telegram.org https://*.telegram.org"
		}
		c.Header("Content-Security-Policy", policy)
		c.Header("Content-Type", "text/html; charset=utf-8")
		storeView.Execute(c.Writer, gin.H{"Nonce": nonce, "Mini": mini, "Shop": shop})
	}
	store.GET("/", page)
	store.GET("/mini", page)
	store.POST("/checkout", middleware.SameOrigin(), func(c *gin.Context) {
		if !limit.Allow() {
			c.Status(429)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1300000)
		var r service.CheckoutRequest
		key, err := c.Cookie(cookie)
		if !service.StoreEnabled() || err != nil || c.ContentType() != "application/json" || c.ShouldBindJSON(&r) != nil || service.StoreCheckout(key, r) != nil {
			c.Status(409)
			return
		}
		c.Status(204)
	})
	store.POST("/stars", middleware.SameOrigin(), func(c *gin.Context) {
		if !limit.Allow() || !service.StoreEnabled() {
			c.Status(429)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16384)
		var r struct {
			Init, Revision string
			Index          int
		}
		if c.ContentType() != "application/json" || c.ShouldBindJSON(&r) != nil {
			c.Status(400)
			return
		}
		token, _ := service.BotCredentials()
		uid := miniUser(r.Init, token, time.Now().Unix())
		if uid <= 0 {
			c.Status(403)
			return
		}
		action := "menu"
		if r.Revision != "" {
			action = "invoice"
		}
		result, err := service.BotPayments(service.BotPayment{Action: action, UID: uid, Revision: r.Revision, Index: r.Index})
		if err != nil {
			c.Status(409)
			return
		}
		if action == "menu" {
			c.JSON(200, result)
			return
		}
		link := service.StarLink(result.(model.Invoice), token)
		if link == "" {
			c.Status(502)
			return
		}
		c.JSON(200, gin.H{"url": link})
	})
}
