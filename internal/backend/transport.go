package backend

import (
	"net/http"
	"time"
)

var SharedTransport = &http.Transport{
	MaxIdleConns:          10000,
	MaxIdleConnsPerHost:   2000,
	MaxConnsPerHost:       0,
	IdleConnTimeout:       90 * time.Second,
	TLSHandshakeTimeout:   10 * time.Second,
	ExpectContinueTimeout: 1 * time.Second,
	ForceAttemptHTTP2:     true,
}
