package middleware

import (
	// "log"
	"net/http"

	"github.com/saketV8/orbit-go/internal/logger"
)

var log = logger.NewLog("")

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
