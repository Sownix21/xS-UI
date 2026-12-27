package api

import (
	"errors"
	"github.com/Sownix21/xS-UI/database"
	"net/http"
	"strconv"

	"github.com/Sownix21/xS-UI/middleware"
	"github.com/Sownix21/xS-UI/service"
	"github.com/Sownix21/xS-UI/util/common"

	"github.com/gin-gonic/gin"
)

type APIHandler struct {
	ApiService
	apiv2 *APIv2Handler
}

func NewAPIHandler(g *gin.RouterGroup, a2 *APIv2Handler) {
	a := &APIHandler{
		apiv2: a2,
	}
	a.initRouter(g)
}

func (a *APIHandler) initRouter(g *gin.RouterGroup) {
	g.Use(func(c *gin.Context) {
		// Nothing but POST login and GET logout goes without a session. The
		// route parameters are what the handlers dispatch on; the suffix
		// test on the path that stood here also waved through every action
		// name that merely ended in "login" or "logout".
		if c.Param("postAction") != "login" && c.Param("getAction") != "logout" {
			checkLogin(c)
		}
	})
	g.POST("/:postAction", a.postHandler)
	g.GET("/:getAction", a.getHandler)
}

func (a *APIHandler) postHandler(c *gin.Context) {
	loginUser := GetLoginUser(c)
	action := c.Param("postAction")
	if action != "login" && action != "logout" && !stepUp(c, loginUser) {
		return
	}

	switch action {
	case "operations":
		operations(c, loginUser)
	case "payments":
		var req struct {
			Revision, ID, Reference string
			Approve                 bool
			Config                  *service.PaymentConfig
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			jsonMsg(c, "payments", err)
			return
		}
		if req.Config != nil {
			jsonMsg(c, "payments", service.SavePaymentConfig(*req.Config, req.Revision, loginUser))
			return
		}
		jsonMsg(c, "payments", service.ReviewInvoice(req.ID, req.Reference, loginUser, req.Approve))
	case "login":
		a.ApiService.Login(c)
	case "changePass":
		a.ApiService.ChangePass(c)
	case "wireguardPublicKey":
		a.ApiService.WireguardPublicKey(c)
	case "save":
		a.ApiService.Save(c, loginUser)
	case "confirmListener":
		jsonMsg(c, "confirmListener", service.ConfirmListenerTrial(c.PostForm("id")))
	case "restartApp":
		a.ApiService.RestartApp(c)
	case "restartSb":
		a.ApiService.RestartSb(c)
	case "maintenance":
		a.ApiService.SetMaintenance(c)
	case "resetTraffic":
		a.ApiService.ResetTraffic(c)
	case "linkConvert":
		a.ApiService.LinkConvert(c)
	case "subConvert":
		a.ApiService.SubConvert(c)
	case "previewdb":
		c.Header("Cache-Control", "no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<30)
		file, _, err := c.Request.FormFile("db")
		if err != nil {
			jsonObj(c, nil, errors.New("invalid backup"))
			return
		}
		defer file.Close()
		info, err := database.PreviewImport(file)
		if err != nil {
			jsonObj(c, nil, errors.New("incompatible backup"))
			return
		}
		jsonObj(c, info, nil)
	case "importdb":
		a.ApiService.ImportDb(c)
		// The import swapped the database under the token API's cached list;
		// the restart that would refresh it only comes a few seconds later.
		a.apiv2.ReloadTokens()
	case "addToken":
		a.ApiService.AddToken(c)
		a.apiv2.ReloadTokens()
	case "deleteToken":
		a.ApiService.DeleteToken(c)
		a.apiv2.ReloadTokens()
	case "delChanges":
		a.ApiService.DelChanges(c)
	case "closeSessions":
		a.ApiService.CloseSessions(c)
	case "update":
		a.ApiService.Upgrade(c)
	case "getCertPing":
		a.ApiService.GetCertPing(c)
	default:
		jsonMsg(c, "failed", common.NewError("unknown action: ", action))
	}
}

func (a *APIHandler) getHandler(c *gin.Context) {
	action := c.Param("getAction")
	if (action == "getdb" || action == "payments" || action == "users") && !stepUp(c, GetLoginUser(c)) {
		return
	}

	switch action {
	case "plans":
		plans, err := service.Plans()
		jsonObj(c, plans, err)
	case "pulseTrend":
		asn, e := strconv.ParseUint(c.Query("asn"), 10, 32)
		hours, _ := strconv.Atoi(c.Query("hours"))
		if e != nil || asn == 0 || hours < 1 || hours > 2160 {
			c.Status(400)
			return
		}
		points, e := service.PulseTrend(uint32(asn), hours, c.Query("inbound"), c.Query("protocol"))
		jsonObj(c, points, e)
	case "pulseNetworks":
		hours, err := strconv.Atoi(c.DefaultQuery("hours", "24"))
		if err != nil || hours < 1 || hours > 2160 {
			c.Status(400)
			return
		}
		v, err := service.PulseNetworks(hours)
		jsonObj(c, v, err)
	case "pulse":
		jsonObj(c, service.Pulse(), nil)
	case "payments":
		c.Header("Cache-Control", "no-store")
		if id := c.Query("receipt"); id != "" {
			raw, e := service.PaymentReceipt(id)
			if e != nil {
				c.Status(404)
				return
			}
			c.Header("X-Content-Type-Options", "nosniff")
			c.Data(200, "image/jpeg", raw)
			return
		}
		a, err := service.PaymentOverview()
		jsonObj(c, a, err)
	case "logout":
		a.ApiService.Logout(c)
	case "load":
		a.ApiService.LoadData(c)
	case "inbounds", "outbounds", "endpoints", "services", "tls", "clients", "config", "rules", "dnsservers", "dnsrules":
		err := a.ApiService.LoadPartialData(c, []string{action})
		if err != nil {
			jsonMsg(c, action, err)
		}
		return
	case "users":
		a.ApiService.GetUsers(c)
	case "listenerTrial":
		trial, err := service.CurrentListenerTrial()
		jsonObj(c, trial, err)
	case "settings":
		a.ApiService.GetSettings(c)
	case "stats":
		a.ApiService.GetStats(c)
	case "status":
		a.ApiService.GetStatus(c)
	case "onlines":
		a.ApiService.GetOnlines(c)
	case "clientIPs":
		c.Header("Cache-Control", "private, no-store")
		user := c.Query("user")
		if user == "" {
			jsonObj(c, nil, errors.New("missing client name"))
			return
		}
		jsonObj(c, a.ApiService.StatsService.ClientIPs(user), nil)
	case "sessions":
		a.ApiService.GetSessions(c)
	case "logs":
		a.ApiService.GetLogs(c)
	case "changes":
		a.ApiService.CheckChanges(c)
	case "keypairs":
		a.ApiService.GetKeypairs(c)
	case "checkUpdate":
		a.ApiService.CheckUpdate(c)
	case "getdb":
		a.ApiService.GetDb(c)
	case "tokens":
		a.ApiService.GetTokens(c)
	case "singbox-config":
		a.ApiService.GetSingboxConfig(c)
	case "checkOutbound":
		// SameOrigin passes this because it is a GET, yet it is no read: the
		// server connects to the address given in the query. Unchecked, any
		// page the session cookie is sent from -- a sibling subdomain, another
		// port of this host -- could point that at loopback or the LAN.
		if !middleware.FromOwnPage(c) {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}
		a.ApiService.GetCheckOutbound(c)
	default:
		jsonMsg(c, "failed", common.NewError("unknown action: ", action))
	}
}
