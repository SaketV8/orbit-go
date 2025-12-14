package router

import (
	"net/http"

	"github.com/saketV8/orbit-go/internal/handler"
	"github.com/saketV8/orbit-go/internal/middleware"
	"github.com/saketV8/orbit-go/internal/proxy"
	"github.com/saketV8/orbit-go/internal/server"
)

func SetupRouter(server *server.Server) *http.ServeMux {
	// step 4: passing the <serverpool> and <strat> in the proxy handler
	// NewProxyHandler initialize the <ProxyHandler> struct
	// proxyHandler := proxy.NewProxyHandler(server.ServerPool, strategy)
	proxyHandler := proxy.NewProxyHandler(server.ServerPool, server.Strategy)

	// middleware
	logRequest := middleware.LoggingMiddleware

	// init the mux router
	mux := http.NewServeMux()
	// step 5: pass this <proxy_handler> to the http serve as handler
	mux.Handle("/", proxyHandler)
	// [/new-backend] for adding the new backend on run time
	mux.Handle("/orbit-go/new-backend", logRequest(handler.AddBackendHandler(server)))
	// [/remove-backend] for adding the new backend on run time
	mux.Handle("/orbit-go/remove-backend", logRequest(handler.DeleteBackendHandler(server)))

	// port := ":" + strconv.Itoa(cfg.Port)

	return mux
}
