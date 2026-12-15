package sub

import (
	"crypto/rand"
	"embed"
	"html/template"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/service"
	"github.com/gin-gonic/gin"
	qrcode "github.com/skip2/go-qrcode"
)

//go:embed material/*.js material/*.webp material/LICENSE
var liquidAssets embed.FS

//go:embed portal.html
var portalHTML string

//go:embed themes/*.html
var themeFiles embed.FS

var portalViews = func() map[string]*template.Template {
	base := template.Must(template.New("subscriber").Parse(portalHTML))
	views := make(map[string]*template.Template)
	files, err := themeFiles.ReadDir("themes")
	if err != nil {
		panic(err)
	}
	for _, file := range files {
		view := template.Must(base.Clone())
		views[strings.TrimSuffix(file.Name(), ".html")] = template.Must(view.ParseFS(themeFiles, path.Join("themes", file.Name())))
	}
	return views
}()

// Scan-only positions follow the three copyable subscription formats in the portal.
const (
	singBoxQRIndex   = 3
	happQRIndex      = 4
	ghostlaneQRIndex = 5
)

func (s *SubHandler) portal(c *gin.Context) {
	c.Header("Cache-Control", "private, no-store")
	var client model.Client
	if key := c.Param("key"); key == "" || database.GetDB().Where("portal_key = ? OR legacy_portal_key = ?", key, key).Take(&client).Error != nil {
		c.Status(404)
		return
	}
	s.renderPortal(c, client, false)
}
func (s *SubHandler) renderPortal(c *gin.Context, client model.Client, restricted bool) {
	c.Header("Referrer-Policy", "no-referrer")
	c.Header("X-Robots-Tag", "noindex, nofollow")
	c.Header("X-Content-Type-Options", "nosniff")
	nonce := rand.Text()
	c.Header("Content-Security-Policy", "default-src 'none'; connect-src 'self'; style-src 'unsafe-inline'; script-src 'nonce-"+nonce+"' 'strict-dynamic'; img-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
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
	policy, err := service.DistributionSettings()
	if err != nil {
		c.Status(503)
		return
	}
	var imports []service.Import
	var configs []string
	if active {
		rows, err := service.Assigned(&client)
		if err != nil {
			c.Status(500)
			return
		}
		imports = policy.Imports(&client, subscriptionAddress(c, client, base), rows)
		if !restricted && policy.Allows(&client, "links") && policy.Apps[0].Enabled && (!client.DeviceStrict || client.DeviceLimit == 0) {
			links, err := s.SubService.subscriptionLinks(&client)
			if err != nil {
				c.Status(500)
				return
			}
			configs = s.SubService.LinkService.GetLinks(&links, "all", "")
		}
	}
	if raw, ok := c.GetQuery("qr"); ok {
		i, err := strconv.Atoi(raw)
		switch raw {
		case "singbox":
			i, err = singBoxQRIndex, nil
		case "ghostlane":
			i, err = ghostlaneQRIndex, nil
		case "happ":
			i, err = happQRIndex, nil
		}
		all := make([]string, len(policy.Apps))
		for _, item := range imports {
			all[item.Index] = item.Code
		}
		if !restricted && policy.Apps[0].QR {
			all = append(all, configs...)
		}
		if err != nil || i < 0 || i >= len(all) || all[i] == "" {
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
	theme, err := s.SettingService.GetSubDashboardTheme()
	if err != nil {
		c.Status(500)
		return
	}
	view := portalViews[theme]
	if view == nil {
		view = portalViews["glass"]
	}
	for i := range imports {
		imports[i].Code = ""
	}
	var shop any
	var devices []model.Device
	if !restricted {
		shop, _ = service.SubscriberShop(database.GetDB(), &client)
		if client.DeviceLimit > 0 {
			devices, _ = service.Devices(&client, false)
		}
	}
	raw := policy.Apps[0]
	if !raw.Copy {
		for i := range configs {
			configs[i] = ""
		}
	}
	if !raw.Copy && !raw.QR {
		configs = nil
	}
	if err := view.Execute(c.Writer, gin.H{"Words": shopWords, "Nonce": nonce, "Data": gin.H{"devices": devices, "forget": !restricted && service.SelfManage(), "shop": shop, "name": client.Name, "restricted": restricted, "imports": imports, "offset": len(policy.Apps), "rawQR": raw.QR, "links": configs,
		"stats": gin.H{"upload": client.Up, "download": client.Down, "total": client.Volume, "expire": client.Expiry, "deviceLimit": client.DeviceLimit, "strict": client.DeviceStrict, "uploadMbps": client.UploadMbps, "downloadMbps": client.DownloadMbps, "ipLimit": client.IPLimit, "connectionLimit": client.ConnectionLimit, "nextReset": client.NextReset}, "active": active}}); err != nil {
		_ = c.Error(err)
	}
}
