package sub

import (
	"encoding/json"
	"html/template"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Sownix21/xS-UI/database"
	"github.com/Sownix21/xS-UI/database/model"
	"github.com/Sownix21/xS-UI/service"
	"github.com/gin-gonic/gin"
	"golang.org/x/text/language"
)

var shopTranslations = func() map[string]map[string]string {
	var m map[string]map[string]string
	if e := json.Unmarshal(shopWords, &m); e != nil {
		panic(e)
	}
	return m
}()
var shopMatcher = language.NewMatcher([]language.Tag{language.English, language.Persian, language.Vietnamese, language.SimplifiedChinese, language.TraditionalChinese, language.Russian})

func shopLocale(c *gin.Context) string {
	_, i := language.MatchStrings(shopMatcher, c.Query("lang"), c.GetHeader("Accept-Language"))
	return [...]string{"en", "fa", "vi", "zh", "zh-Hant", "ru"}[i]
}

var invoiceView = template.Must(template.New("invoice").Parse(`<!doctype html>
<html lang="{{.Lang}}" dir="{{if eq .Lang "fa"}}rtl{{else}}ltr{{end}}"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>xS-Pay · {{.Words.invoice}}</title>
<style>
:root{color-scheme:light dark;font:16px/1.6 system-ui;background:radial-gradient(ellipse at top left,#35c4ab30,transparent 70%),Canvas}
body{display:grid;place-items:center;min-height:100svh;margin:0}
main{width:min(86vw,410px);box-sizing:border-box;padding:28px;border:1px solid #769e9944;border-radius:26px;background:#769e9914;overflow-wrap:anywhere}
h1{font-size:1.55rem}small{opacity:.75}a,button{display:inline-block;font:inherit;border:0;border-radius:40px;padding:.65rem 1rem;background:#79dfc1;color:#09221f;text-decoration:none;cursor:pointer}
</style><main><b>xS-Pay</b> · <small data-state="{{.State}}">{{index .Words .State}}</small><h1>{{.Title}}</h1>
<p>{{if and (eq .Method "kartik") .Units}}{{.Units}}{{else}}{{.Amount}}{{end}} {{.Words.toman}} · {{with index .Words .Method}}{{.}}{{else}}{{.Method}}{{end}}</p>
{{if eq .State "open"}}{{if eq .Method "paystar"}}
<form action="https://core.paystar.ir/api/pardakht/payment/" method="post"><input type="hidden" name="token" value="{{.PaymentURL}}"><button>{{.Words.pay}} · PayStar</button></form>
{{else if .PaymentURL}}<a href="{{.PaymentURL}}" rel="noreferrer">{{.Words.pay}}</a>
{{else if .Card}}<p>{{.Holder}}<br>{{.Card}}</p><small>{{.Words.bank}} · {{.Words.dashboard}}</small>
{{else if .Address}}<p>{{.Address}}</p><small>{{.Words.checking}}</small>{{end}}{{end}}
<p><small>{{.Words.return}}</small></p></main></html>`))

func registerPayments(g *gin.RouterGroup) {
	pay := g.Group("/pay", func(c *gin.Context) {
		c.Header("Cache-Control", "private, no-store")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("X-Robots-Tag", "noindex, nofollow")
		c.Header("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'; form-action https://core.paystar.ir")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16384)
	})
	pay.GET("/invoice/:id", func(c *gin.Context) {
		var i model.Invoice
		if len(c.Param("id")) != 32 || database.GetDB().Omit("receipt").Where("id=?", c.Param("id")).Take(&i).Error != nil {
			c.Status(404)
			return
		}
		if i.State == "open" && i.Expires <= time.Now().Unix() {
			i.State = "expired"
		}
		c.Header("Content-Type", "text/html; charset=utf-8")
		lang := shopLocale(c)
		_ = invoiceView.Execute(c.Writer, struct {
			model.Invoice
			Lang  string
			Words map[string]string
		}{i, lang, shopTranslations[lang]})
	})
	callback := func(c *gin.Context) {
		values := url.Values{}
		if c.ContentType() == "application/json" {
			var data map[string]any
			dec := json.NewDecoder(c.Request.Body)
			dec.UseNumber()
			if dec.Decode(&data) != nil {
				c.Status(400)
				return
			}
			switch v := data["payment_id"].(type) {
			case string:
				values.Set("payment_id", v)
			case json.Number:
				values.Set("payment_id", v.String())
			}
		} else {
			if c.Request.ParseForm() != nil {
				c.Status(400)
				return
			}
			values = c.Request.Form
		}
		if service.VerifyPayment(c.Param("token"), values) != nil {
			c.String(409, "%s", shopTranslations[shopLocale(c)]["paymentPending"])
			return
		}
		c.String(200, "%s", shopTranslations[shopLocale(c)]["paymentReceived"])
	}
	pay.GET("/callback/:token", callback)
	pay.POST("/callback/:token", callback)
	pay.POST("/deposit", func(c *gin.Context) {
		var body struct{ Text, Event string }
		auth := c.GetHeader("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") || c.ShouldBindJSON(&body) != nil || service.MatchMessage(strings.TrimPrefix(auth, "Bearer "), body.Text, body.Event) != nil {
			c.Status(400)
			return
		}
		c.Status(204)
	})
}
