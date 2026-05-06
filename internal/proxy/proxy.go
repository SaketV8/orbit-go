package proxy

import (
	"fmt"
	// "log"
	"net/http"

	"github.com/saketV8/orbit-go/internal/backend"
	"github.com/saketV8/orbit-go/internal/logger"
	"github.com/saketV8/orbit-go/internal/strategy"
	"github.com/saketV8/orbit-go/internal/utils"
)

var log = logger.NewLog("")

type ProxyHandler struct {
	ServerPool *backend.ServerPool
	// Strategy   strategy.Strategy
	// Strategy interface{}
	Strategy any
}

// func NewProxyHandler(serverpool *backend.ServerPool, strategy strategy.Strategy) *ProxyHandler {
func NewProxyHandler(serverpool *backend.ServerPool, strategy any) *ProxyHandler {
	return &ProxyHandler{
		ServerPool: serverpool,
		Strategy:   strategy,
	}
}

// any struct which implement this ServeHTTP method will satisfy the handler inderface of http
func (p *ProxyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	// utils for json response in http
	jsonResponse := utils.WriteJsonResponse

	// step 1: get the list of all available backends (alive)
	alive_availble_backends := p.ServerPool.GetAliveBackend()
	// log.Print("Get Alive backend called")

	// step 2: pass this <alive_avaialble_backend> in the Strategy
	// and based on strategy choosen the trategy.NextBackend return one backend
	var choosen_backend *backend.Backend

	// run time type assertion
	switch s := p.Strategy.(type) {
	case strategy.RequestStrategy:
		choosen_backend = s.NextBackendWithRequest(alive_availble_backends, w, r)
	case strategy.Strategy:
		choosen_backend = s.NextBackend(alive_availble_backends)
	default:
		// http.Error(w, "Invalid strategy", http.StatusInternalServerError)
		jsonResponse(w, http.StatusInternalServerError, map[string]string{
			"error": "Invalid strategy",
		})
		log.Fatal("Invalid strategy")
		return
	}

	if choosen_backend == nil {
		// http.Error(w, "Selected Backend failed", http.StatusServiceUnavailable)
		jsonResponse(w, http.StatusServiceUnavailable, map[string]string{
			"error": "Selected Backend failed",
		})
		return
	}

	// update connection counters for Least Connection connection count
	choosen_backend.IncConnCount()
	defer choosen_backend.DecConnCount()

	/////////////////////////////////////////////////////////////////////////////////
	/////////////////////////////////////////////////////////////////////////////////
	// Note:
	// below the code httputil.NewSingleHostReverseProxy() create a new create reverse proxies
	// for each request, which is expensive, so we we craete a reverseProxy once for each backend (when a newbackend init)
	// and uses that
	/////////////////////////////////////////////////////////////////////////////////
	/////////////////////////////////////////////////////////////////////////////////

	// // step 3: use the <choosen_backend> to redirect the request to this <choosen_backend>
	// proxy := httputil.NewSingleHostReverseProxy(choosen_backend.Url)

	// // modifying the x-forwared header for main backend to see
	// originalDirector := proxy.Director
	// proxy.Director = func(req *http.Request) {
	// 	originalDirector(req)

	// 	// Rewrite request for selected backend
	// 	req.URL.Scheme = choosen_backend.Url.Scheme
	// 	req.URL.Host = choosen_backend.Url.Host
	// 	req.Host = choosen_backend.Url.Host

	// 	// clientIP := r.RemoteAddr
	// 	// extracting the client ip from incoming request
	// 	clientIP := utils.GetClientIP(r)
	// 	// log.Println(logger.Yellow+"clientIP (utils) (XFF > XRIP > remoteAddr): "+logger.Reset, clientIP)

	// 	// we can get the clientIP from this X-Real-IP header, but for now
	// 	xrip := utils.GetClientIP_X_Real_IP(r)
	// 	if xrip == "" {
	// 		xrip = clientIP
	// 	}
	// 	// log.Println(logger.Yellow+"XRIP: "+logger.Reset, xrip)

	// 	xff := utils.GetClientIP_X_Forwarded_For(r)
	// 	if xff == "" {
	// 		xff = clientIP
	// 	}
	// 	// log.Println(logger.Yellow+"XFF: "+logger.Reset, xff)

	// 	// Setting the header
	// 	req.Header.Set("X-Forwarded-For", xff)
	// 	// req.Header.Set("X-Forwarded-For", clientIP)
	// 	req.Header.Set("X-Real-IP", xrip)
	// 	// http or https
	// 	req.Header.Set("X-Forwarded-Proto", r.URL.Scheme)
	// 	req.Header.Set("X-Forwarded-Host", r.Host)

	// }

	// // custom value for transport for timeout and connection reuse
	// proxy.Transport = &http.Transport{
	// 	Proxy:               http.ProxyFromEnvironment,
	// 	MaxIdleConns:        100,
	// 	TLSHandshakeTimeout: 10 * time.Second,
	// 	IdleConnTimeout:     90 * time.Second,
	// 	DisableCompression:  false,
	// 	// ForceAttemptHTTP2:   true,
	// }

	// // modifying the incoming response from the backend
	// proxy.ModifyResponse = func(resp *http.Response) error {
	// 	// log or modify response headers here, I will do it in future
	// 	return nil
	// }

	// // Error handler for this proxy
	// proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
	// 	log.Printf("Proxy error for %s: %v", choosen_backend.Url, err)
	// 	// http.Error(w, "Proxy error for current backend", http.StatusBadGateway)
	// 	jsonResponse(w, http.StatusBadGateway, map[string]string{
	// 		"error": fmt.Sprintf("Proxy error for %s: %v", choosen_backend.Url, err),
	// 	})
	// }

	choosen_backend.Proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("Proxy error for %s: %v", choosen_backend.Url, err)

		jsonResponse(w, http.StatusBadGateway, map[string]string{
			"error": fmt.Sprintf("Proxy error for %s: %v", choosen_backend.Url, err),
		})
	}

	log.Println(logger.Green+"proxying requested to backend"+logger.Reset, logger.Blue+choosen_backend.Url.String()+logger.Reset)
	choosen_backend.Proxy.ServeHTTP(w, r)

	// log.Println(logger.Green+"proxying requested to backend"+logger.Reset, logger.Blue+choosen_backend.Url.String()+logger.Reset)
	// proxy.ServeHTTP(w, r)
}
