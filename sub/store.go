package sub

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"github.com/Sownix21/xS-UI/config"
	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/internal/botstate"
	"github.com/Sownix21/xS-UI/middleware"
	"github.com/Sownix21/xS-UI/service"
	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
	"html/template"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

//go:embed shop_words.json
var shopWords json.RawMessage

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
func registerStore(g, short *gin.RouterGroup) {
	limit := rate.NewLimiter(3, 25)
	headers := func(c *gin.Context) {
		c.Header("Cache-Control", "private, no-store")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("X-Content-Type-Options", "nosniff")
	}
	store := g.Group("/store", headers)
	const cookie = "__Host-xs-shop"
	page := func(mini bool) gin.HandlerFunc {
		return func(c *gin.Context) {
			open := service.StoreEnabled(mini)
			key, _ := c.Cookie(cookie)
			if !open && (mini || len(key) != 32) {
				c.Status(404)
				return
			}
			if !mini && len(key) != 32 {
				key = model.NewAccessToken()
				c.SetSameSite(http.SameSiteLaxMode)
				c.SetCookie(cookie, key, 86400*30, "/", "", true, true)
			}
			var shop *service.Shop
			if !mini {
				shop, _ = service.SubscriberShop(database.GetDB(), &model.Client{Enable: true, PortalKey: key})
			}
			// Buyers with an existing cookie can still collect their paid order.
			if !open && (shop == nil || len(shop.History) == 0) {
				c.Status(404)
				return
			}
			nonce := rand.Text()
			policy := "default-src 'none'; script-src 'nonce-" + nonce + "'; style-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'"
			if mini {
				policy = "default-src 'none'; script-src 'nonce-" + nonce + "' https://telegram.org; style-src 'unsafe-inline'; connect-src 'self'; base-uri 'none'; frame-ancestors https://web.telegram.org https://*.telegram.org"
			}
			c.Header("Content-Security-Policy", policy)
			c.Header("Content-Type", "text/html; charset=utf-8")
			storeView.Execute(c.Writer, gin.H{"Words": shopWords, "Nonce": nonce, "Mini": mini, "Shop": shop})
		}
	}
	store.GET("/", page(false))
	store.GET("/mini", page(true))
	store.POST("/checkout", middleware.SameOrigin(), func(c *gin.Context) {
		if !limit.Allow() {
			c.Status(429)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1300000)
		var r service.CheckoutRequest
		key, err := c.Cookie(cookie)
		if err != nil || c.ContentType() != "application/json" || c.ShouldBindJSON(&r) != nil || (r.ID == "" && !service.StoreEnabled(false)) || service.StoreCheckout(key, r) != nil {
			c.Status(409)
			return
		}
		c.Status(204)
	})
	stars := func(c *gin.Context) {
		if !service.StoreEnabled(true) {
			c.Status(404)
			return
		}
		if !limit.Allow() {
			c.Status(429)
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16384)
		var r struct {
			Init, Revision string
			ClientID       uint
			Born           int64
			Stars          int64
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
		ids, e := botstate.Assigned(filepath.Join(config.GetDBFolderPath(), "telegram", "data"), uid)
		if e != nil || r.ClientID > 0 && !slices.Contains(ids, r.ClientID) {
			c.Status(403)
			return
		}
		type account struct {
			Center                              string `gorm:"-"`
			Id                                  uint
			Name                                string
			CreatedAt, Volume, Up, Down, Expiry int64
		}
		var accounts []account
		if len(ids) > 0 {
			if len(ids) > 800 || database.GetDB().Model(&model.Client{}).Select("id,name,created_at,volume,up,down,expiry").Where("id IN ?", ids).Order("name").Find(&accounts).Error != nil {
				c.Status(409)
				return
			}
		}
		if r.ClientID > 0 && !slices.ContainsFunc(accounts, func(a account) bool { return a.Id == r.ClientID && a.CreatedAt == r.Born }) {
			c.Status(403)
			return
		}
		if r.ClientID > 0 {
			var selected model.Client
			if database.GetDB().Where("id=? AND created_at=? AND enable=?", r.ClientID, r.Born, true).Take(&selected).Error == nil {
				if base, e := (&service.SettingService{}).GetFinalSubURI((&url.URL{Host: c.Request.Host}).Hostname()); e == nil {
					for i := range accounts {
						if accounts[i].Id == r.ClientID {
							accounts[i].Center = selected.SubscriptionAddress(base) + "?format=page"
						}
					}
				}
			}
		}
		action := "menu"
		if r.Revision != "" {
			if r.Stars <= 0 {
				c.Status(400)
				return
			}
			action = "invoice"
		}
		result, err := service.BotPayments(service.BotPayment{Mini: true, Action: action, UID: uid, ClientID: r.ClientID, Born: r.Born, Stars: r.Stars, Revision: r.Revision, Index: r.Index})
		if err != nil {
			c.Status(409)
			return
		}
		if action == "menu" {
			c.JSON(200, struct {
				service.StarMenu
				Accounts []account
			}{result.(service.StarMenu), accounts})
			return
		}
		link := service.StarLink(result.(model.Invoice), token)
		if link == "" {
			c.Status(502)
			return
		}
		c.JSON(200, gin.H{"url": link})
	}
	store.POST("/stars", middleware.SameOrigin(), stars)
	// A short launch URL for BotFather. Serve directly so Telegram's URL
	// fragment survives and no subscription path or account key is disclosed.
	if short != nil {
		short.GET("/", headers, page(true))
		short.POST("/stars", headers, middleware.SameOrigin(), stars)
	}
}
