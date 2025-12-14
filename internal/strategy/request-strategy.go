package strategy

import (

	// "log"
	"net/http"

	"github.com/saketV8/orbit-go/internal/backend"
	"github.com/saketV8/orbit-go/internal/logger"
	"github.com/saketV8/orbit-go/internal/utils"
)

// var log = logger.NewLog("[Strategy : IPHash]")

// for strategy which requires IP Address
type RequestStrategy interface {
	// NextBackendWithRequest([]*backend.Backend, *http.Request) *backend.Backend
	NextBackendWithRequest([]*backend.Backend, http.ResponseWriter, *http.Request) *backend.Backend
}

// ====================================================================================
// IP Hash
// ====================================================================================
type IpHash struct {
}

// for &strategy.IpHash{}
func NewIpHash() *IpHash {
	return &IpHash{}
}

func (iphash *IpHash) NextBackendWithRequest(backends []*backend.Backend, w http.ResponseWriter, req *http.Request) *backend.Backend {
	// edge case
	if len(backends) == 0 {
		return nil
	}

	// ip := utils.GetClientIP_X_Real_IP(req)
	// ip := utils.GetClientIP_XRIP_XFF_HOST(req)
	ip := utils.GetClientIP(req)

	clientkey := utils.GetClientKey(w, req)
	// hash := utils.HashString(ip)
	hash := utils.HashString(clientkey)
	log.Println(logger.Blue+"ip value: "+logger.Reset, ip)
	log.Println(logger.Blue+"cookies value: "+logger.Reset, clientkey)
	log.Println(logger.Blue+"hash value: "+logger.Reset, hash)

	index := int(hash) % len(backends)

	return backends[index]
}
