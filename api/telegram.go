package api

import (
	"crypto/subtle"
	"github.com/Sownix21/xS-UI/service"
	"io"
	"net/http"

	"github.com/Sownix21/xS-UI/telegram"
	"github.com/gin-gonic/gin"
)

// The worker gets a short-lived credential on its own loopback listener.
// It uses the same dispatch and authentication as API v2, independent of the public listener's TLS and bind settings.
func TelegramAPI(token, host string) http.Handler {
	router := gin.New()
	router.Use(gin.RecoveryWithWriter(io.Discard), func(c *gin.Context) {
		c.Request.Host = host
		c.Next()
	})
	handler := &APIv2Handler{tokens: []TokenInMemory{{Token: token, Username: "telegram"}}}
	handler.initRouter(router.Group("/apiv2"))
	router.POST("/payments", func(c *gin.Context) {
		if token == "" || subtle.ConstantTimeCompare([]byte(c.GetHeader("Token")), []byte(token)) != 1 {
			c.AbortWithStatus(401)
			return
		}
		var req service.BotPayment
		if c.ShouldBindJSON(&req) != nil {
			c.AbortWithStatus(400)
			return
		}
		if req.Action == "watch" {
			jsonObj(c, service.WatchCommerce(c.Request.Context(), req.Revision), nil)
			return
		}
		result, err := service.BotPayments(req)
		jsonObj(c, result, err)
	})
	return router
}

// Register after the session and same-origin middleware.
func RegisterTelegram(group *gin.RouterGroup, bot *telegram.Manager) {
	group.POST("/telegram/restart", func(c *gin.Context) {
		if !stepUp(c, GetLoginUser(c)) {
			return
		}
		jsonMsg(c, "telegram", bot.Start())
	})
	group.GET("/telegram", func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		jsonObj(c, bot.Status(), nil)
	})
	group.POST("/telegram", func(c *gin.Context) {
		if !stepUp(c, GetLoginUser(c)) {
			return
		}
		var cfg telegram.Settings
		if err := c.ShouldBindJSON(&cfg); err != nil {
			jsonMsg(c, "invalid settings", err)
			return
		}
		cfg.Host = c.Request.Host
		if err := bot.Save(cfg); err != nil {
			jsonMsg(c, "Telegram", err)
			return
		}
		jsonObj(c, bot.Status(), nil)
	})
}
