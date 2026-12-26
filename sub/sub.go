package sub

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Sownix21/xS-UI/config"
	"github.com/Sownix21/xS-UI/logger"
	"github.com/Sownix21/xS-UI/middleware"
	"github.com/Sownix21/xS-UI/network"
	"github.com/Sownix21/xS-UI/service"
	"github.com/Sownix21/xS-UI/util/common"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"golang.org/x/net/http/httpguts"
)

type Server struct {
	httpServer *http.Server
	listener   net.Listener
	serveDone  <-chan struct{}
	ctx        context.Context
	cancel     context.CancelFunc

	service.SettingService
}

func NewServer() *Server {
	ctx, cancel := context.WithCancel(context.Background())
	return &Server{
		ctx:    ctx,
		cancel: cancel,
	}
}

func (s *Server) initRouter() (http.Handler, error) {
	if config.IsDebug() {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.DefaultWriter = io.Discard
		gin.DefaultErrorWriter = io.Discard
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.Default()
	trusted, err := s.GetTrustedProxies()
	if err != nil {
		return nil, err
	}
	cidrs := make([]string, 0, len(trusted))
	for _, network := range trusted {
		cidrs = append(cidrs, network.String())
	}
	if err = engine.SetTrustedProxies(cidrs); err != nil {
		return nil, err
	}
	engine.Use(middleware.BufferResponse, gzip.Gzip(gzip.DefaultCompression))

	customHeadersStr, err := s.SettingService.GetSubCustomHeaders()
	if err != nil {
		return nil, err
	}

	subPath, err := s.SettingService.GetSubPath()
	if err != nil {
		return nil, err
	}

	subDomain, err := s.SettingService.GetSubDomain()
	if err != nil {
		return nil, err
	}

	g := engine.Group(subPath)
	(&SubHandler{customHeaders: parseCustomHeaders(customHeadersStr)}).initRouter(g, engine.Group("/m"))

	if subDomain != "" {
		// Wrapped around the engine rather than added with engine.Use:
		// gin answers some requests without running any middleware.
		return middleware.DomainValidator(subDomain, engine), nil
	}

	return engine, nil
}

type customHeader struct {
	key   string
	value string
}

func parseCustomHeaders(raw string) []customHeader {
	var headers []customHeader
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if value == "" || !httpguts.ValidHeaderFieldName(key) || !httpguts.ValidHeaderFieldValue(value) {
			continue
		}
		headers = append(headers, customHeader{key: key, value: value})
	}
	return headers
}

func (s *Server) Start() (err error) {
	//This is an anonymous function, no function name
	defer func() {
		if err != nil {
			s.Stop()
		}
	}()

	engine, err := s.initRouter()
	if err != nil {
		return err
	}

	certFile, err := s.SettingService.GetSubCertFile()
	if err != nil {
		return err
	}
	keyFile, err := s.SettingService.GetSubKeyFile()
	if err != nil {
		return err
	}
	listen, err := s.SettingService.GetSubListen()
	if err != nil {
		return err
	}
	port, err := s.SettingService.GetSubPort()
	if err != nil {
		return err
	}

	listenAddr := net.JoinHostPort(listen, strconv.Itoa(port))
	listener, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return err
	}

	// Both or neither, same as the panel: an OR here started TLS with half a
	// configuration and failed with an error that named neither setting.
	switch {
	case certFile != "" && keyFile != "":
		subDomain, err := s.SettingService.GetSubDomain()
		if err != nil {
			listener.Close()
			return err
		}
		c, err := network.NewTLSConfig(certFile, keyFile, subDomain)
		if err != nil {
			listener.Close()
			return err
		}
		listener = network.NewAutoHttpsListener(listener)
		listener = tls.NewListener(listener, c)
		logger.Info("Sub server run https on", listener.Addr())
	case certFile != "" || keyFile != "":
		listener.Close()
		missing, set := "subKeyFile", "subCertFile"
		if certFile == "" {
			missing, set = "subCertFile", "subKeyFile"
		}
		return common.NewError("TLS needs both a certificate and a key: ", set,
			" is set but ", missing, " is empty. Set both to serve HTTPS, or clear both to serve HTTP.")
	default:
		logger.Info("Sub server run http on", listener.Addr())
	}
	s.listener = listener

	s.httpServer = &http.Server{
		Handler: engine,
		// This port faces every client of the panel, not just the operator.
		ReadHeaderTimeout: 20 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	done := make(chan struct{})
	s.serveDone = done
	go func(server *http.Server) {
		defer close(done)
		_ = server.Serve(listener)
	}(s.httpServer)

	return nil
}

func (s *Server) Stop() error {
	var err error
	if s.httpServer != nil {
		shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 30*time.Second)
		err = s.httpServer.Shutdown(shutdownCtx)
		cancelShutdown()
		if err != nil {
			// Shutdown only stops waiting at its deadline; connections with a
			// request in progress stay open. Close them here, or such a request
			// keeps running in the old handlers after an in-process restart,
			// with the settings this server was started with.
			_ = s.httpServer.Close()
			s.cancel()
			if s.listener != nil {
				_ = s.listener.Close()
			}
			return err
		}
		// During a failed restart, Shutdown can run before Serve registers
		// its listener. Wait for Serve to release the port before rollback.
		if s.serveDone != nil {
			<-s.serveDone
		}
	} else if s.listener != nil {
		err = s.listener.Close()
		if err != nil {
			s.cancel()
			return err
		}
	}
	s.cancel()
	return nil
}

func (s *Server) GetCtx() context.Context {
	return s.ctx
}
