package utils

import (
	"log"
	"net"
	"net/http"
	"strings"

	"github.com/saketV8/orbit-go/internal/logger"
)

func GetClientIP(r *http.Request) string {
	// 1. priority X-Forwarded-For
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// X-Forwarded-For, can contain multiple comma seperated ip
		// these shows that request is coming through multiple proxy
		// getting the first value of the many comma seperated value availanale
		// from XFF, first value is the real Ip originated from the client
		// ex. XFF ============> "client, proxy1, proxy2"
		//
		// log.Println(logger.Yellow+"clientIP (XFF): "+logger.Reset, xff)
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}

	// 2. priority X-Real-IP
	if xrip := r.Header.Get("X-Real-IP"); xrip != "" {
		// log.Println(logger.Yellow+"clientIP (XFF): "+logger.Reset, xrip)
		return xrip
	}

	// 3. if  X-Real-IP & X-Forwarded-For not avail then using this :)
	// using this SplitHostPort to get the Ip without port
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		// if its already the ip without port :)
		// log.Println(logger.Yellow+"clientIP (RemoteAddr): "+logger.Reset, r.RemoteAddr)
		return r.RemoteAddr
	}

	// log.Println(logger.Yellow+"clientIP (host : RemoteAddr): "+logger.Reset, host)
	return host
}

func GetClientIP_X_Real_IP(r *http.Request) string {
	if xrip := r.Header.Get("X-Real-IP"); xrip != "" {
		return xrip
	}

	// if x-real-ip not avail
	return ""
}

func GetClientIP_X_Forwarded_For(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}

	return ""
}

func GetClientIP_XRIP_XFF_HOST(r *http.Request) string {
	// 1. priority X-Real-IP
	if xrip := r.Header.Get("X-Real-IP"); xrip != "" {
		log.Println(logger.Yellow+"clientIP (XFF): "+logger.Reset, xrip)
		return xrip
	}

	// 2. priority X-Forwarded-For
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// X-Forwarded-For, can contain multiple comma seperated ip
		// these shows that request is coming through multiple proxy
		// getting the first value of the many comma seperated value availanale
		// from XFF, first value is the real Ip originated from the client
		// ex. XFF ============> "client, proxy1, proxy2"
		//
		log.Println(logger.Yellow+"clientIP (XFF): "+logger.Reset, xff)
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}

	// 3. if  X-Real-IP & X-Forwarded-For not avail then using this :)
	// using this SplitHostPort to get the Ip without port
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		// if its already the ip without port :)
		log.Println(logger.Yellow+"clientIP (RemoteAddr): "+logger.Reset, r.RemoteAddr)
		return r.RemoteAddr
	}

	log.Println(logger.Yellow+"clientIP (host : RemoteAddr): "+logger.Reset, host)
	return host
}
