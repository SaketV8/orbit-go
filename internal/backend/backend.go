package backend

import (
	// "log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"

	"github.com/saketV8/orbit-go/internal/logger"
	"github.com/saketV8/orbit-go/internal/utils"
)

var log = logger.NewLog("")

type Backend struct {
	Url             *url.URL
	Alive           atomic.Bool
	ConnectionCount atomic.Int64 // int64 have default value 0, so no need to set when initializing
	Weight          atomic.Int32

	// using when trying to acess multiple fields to have consistent result
	// at given time
	mu sync.RWMutex

	//shared Proxy (so we have not to create on each request)
	Proxy *httputil.ReverseProxy
}

func NewBackend(rawUrl string) *Backend {
	finalUrl, err := url.Parse(rawUrl)
	if err != nil {
		log.Printf("Error in parsing backend url %v", err)
	}

	// shared Proxy and Transport
	proxy := httputil.NewSingleHostReverseProxy(finalUrl)

	/////////////////////////////////////////////////////////////////////////////////////
	// start
	//modifying the x-forwared header for main backend to see
	/////////////////////////////////////////////////////////////////////////////////////
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)

		// Rewrite request for selected backend
		req.URL.Scheme = finalUrl.Scheme
		req.URL.Host = finalUrl.Host
		req.Host = finalUrl.Host

		// clientIP := r.RemoteAddr
		// extracting the client ip from incoming request
		clientIP := utils.GetClientIP(req)
		// log.Println(logger.Yellow+"clientIP (utils) (XFF > XRIP > remoteAddr): "+logger.Reset, clientIP)

		// we can get the clientIP from this X-Real-IP header, but for now
		xrip := utils.GetClientIP_X_Real_IP(req)
		if xrip == "" {
			xrip = clientIP
		}
		// log.Println(logger.Yellow+"XRIP: "+logger.Reset, xrip)

		xff := utils.GetClientIP_X_Forwarded_For(req)
		if xff == "" {
			xff = clientIP
		}
		// log.Println(logger.Yellow+"XFF: "+logger.Reset, xff)

		// Setting the header
		req.Header.Set("X-Forwarded-For", xff)
		// req.Header.Set("X-Forwarded-For", clientIP)
		req.Header.Set("X-Real-IP", xrip)
		// http or https
		req.Header.Set("X-Forwarded-Proto", finalUrl.Scheme)
		req.Header.Set("X-Forwarded-Host", req.Host)

	}
	/////////////////////////////////////////////////////////////////////////////////////
	// end
	/////////////////////////////////////////////////////////////////////////////////////
	proxy.Transport = SharedTransport
	backend := &Backend{
		Url:   finalUrl,
		Proxy: proxy,
	}

	// later this will be updated by the health checker
	backend.Alive.Store(true)

	// TODO:
	// get this weight from the function param
	backend.Weight.Store(1)

	return backend
}

func NewBackendWithWeight(rawUrl string, weight int32) *Backend {
	finalUrl, err := url.Parse(rawUrl)
	if err != nil {
		log.Printf("Error in parsing backend url %v", err)
	}

	// shared Proxy and Transport
	proxy := httputil.NewSingleHostReverseProxy(finalUrl)

	/////////////////////////////////////////////////////////////////////////////////////
	// start
	//modifying the x-forwared header for main backend to see
	/////////////////////////////////////////////////////////////////////////////////////
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)

		// Rewrite request for selected backend
		req.URL.Scheme = finalUrl.Scheme
		req.URL.Host = finalUrl.Host
		req.Host = finalUrl.Host

		// clientIP := r.RemoteAddr
		// extracting the client ip from incoming request
		clientIP := utils.GetClientIP(req)
		// log.Println(logger.Yellow+"clientIP (utils) (XFF > XRIP > remoteAddr): "+logger.Reset, clientIP)

		// we can get the clientIP from this X-Real-IP header, but for now
		xrip := utils.GetClientIP_X_Real_IP(req)
		if xrip == "" {
			xrip = clientIP
		}
		// log.Println(logger.Yellow+"XRIP: "+logger.Reset, xrip)

		xff := utils.GetClientIP_X_Forwarded_For(req)
		if xff == "" {
			xff = clientIP
		}
		// log.Println(logger.Yellow+"XFF: "+logger.Reset, xff)

		// Setting the header
		req.Header.Set("X-Forwarded-For", xff)
		// req.Header.Set("X-Forwarded-For", clientIP)
		req.Header.Set("X-Real-IP", xrip)
		// http or https
		req.Header.Set("X-Forwarded-Proto", finalUrl.Scheme)
		req.Header.Set("X-Forwarded-Host", req.Host)

	}
	/////////////////////////////////////////////////////////////////////////////////////
	// end
	/////////////////////////////////////////////////////////////////////////////////////

	proxy.Transport = SharedTransport
	backend := &Backend{
		Url:   finalUrl,
		Proxy: proxy,
	}

	// backend := &Backend{
	// 	Url: finalUrl,
	// }

	// later this will be updated by the health checker
	backend.Alive.Store(true)

	// TODO:
	// get this weight from the function param
	// backend.Weight.Store(1)

	// getting weight from param
	if weight >= 0 {
		backend.Weight.Store(weight)
	} else {
		backend.Weight.Store(1)
	}

	return backend
}

// getter of Alive
func (backend *Backend) IsAlive() bool {
	return backend.Alive.Load()
}

// setter of Alive
func (backend *Backend) SetAlive(alive bool) {
	backend.Alive.Store(alive)
}

// getter of ConnectionCount
func (backend *Backend) GetConnCount() int64 {
	return backend.ConnectionCount.Load()
}

// setter of ConnectionCount [Increment]
func (backend *Backend) IncConnCount() {
	backend.ConnectionCount.Add(1)
}

// setter of ConnectionCount [Decrement]
func (backend *Backend) DecConnCount() {
	backend.ConnectionCount.Add(-1)
}
