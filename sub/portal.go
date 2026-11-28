package sub

import (
	"crypto/rand"
	_ "embed"
	"html/template"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/gin-gonic/gin"
	qrcode "github.com/skip2/go-qrcode"
)

//go:embed portal.html
var portalHTML string
var portalView = template.Must(template.New("subscriber").Parse(portalHTML))

func (s *SubHandler) portal(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	c.Header("Referrer-Policy", "no-referrer")
	c.Header("X-Robots-Tag", "noindex, nofollow")
	c.Header("X-Content-Type-Options", "nosniff")
	nonce := rand.Text()
	c.Header("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'nonce-"+nonce+"'; img-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	var client model.Client
	if key := c.Param("key"); key == "" || database.GetDB().Where("portal_key = ?", key).Take(&client).Error != nil {
		c.Status(404)
		return
	}
	host := (&url.URL{Host: c.Request.Host}).Hostname()
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	base, err := s.SettingService.GetFinalSubURI(host)
	if err != nil {
		c.Status(500)
		return
	}
	active := client.Enable && (client.Expiry == 0 || client.Expiry > time.Now().Unix()) && (client.Volume == 0 || client.Up+client.Down < client.Volume)
	var appLinks, configs []string
	if active {
		address := client.SubscriptionAddress(base)
		appLinks = []string{address, address + "?format=json", address + "?format=clash", "sing-box://import-remote-profile?url=" + url.QueryEscape(address+"?format=json") + "#" + url.PathEscape(client.Name)}
		links, err := dropDisabledLinks(client.Links)
		if err != nil {
			c.Status(500)
			return
		}
		configs = s.SubService.LinkService.GetLinks(&links, "all", "")
	}
	if raw, ok := c.GetQuery("qr"); ok {
		i, err := strconv.Atoi(raw)
		all := append(appLinks, configs...)
		if err != nil || i < 0 || i >= len(all) {
			c.Status(404)
			return
		}
		png, err := qrcode.Encode(all[i], qrcode.Medium, 320)
		if err != nil {
			c.String(422, "Link too long for a QR code")
			return
		}
		c.Data(200, "image/png", png)
		return
	}
	c.Header("Content-Type", "text/html; charset=utf-8")
	if err := portalView.Execute(c.Writer, gin.H{"Nonce": nonce, "Data": gin.H{"name": client.Name, "apps": appLinks, "links": configs,
		"stats": gin.H{"upload": client.Up, "download": client.Down, "total": client.Volume, "expire": client.Expiry}, "active": active}}); err != nil {
		_ = c.Error(err)
	}
}
