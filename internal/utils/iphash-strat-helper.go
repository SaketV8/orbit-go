package utils

import (
	"hash/fnv"
	"log"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/saketV8/orbit-go/internal/logger"
)

const StickyCookieName = "orbit-go"

func GenerateKeyUUID() string {
	return uuid.NewString()
}

func GenerateKeyString(value string) string {
	h := fnv.New64a()
	h.Write([]byte(value))
	return strconv.FormatUint(h.Sum64(), 10)
}

func HashString(s string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(s))
	return h.Sum32()
}

func GetClientKey(w http.ResponseWriter, r *http.Request) string {
	// getting cookie first
	c, err := r.Cookie(StickyCookieName)
	if err == nil && c.Value != "" {
		log.Println(logger.Yellow + "Saved Cookies found" + logger.Reset)
		return c.Value
	}

	// key := GenerateKeyUUID()

	// if cookies not found then we try to get IP
	// key fromm from IP
	ip := GetClientIP(r)
	key := GenerateKeyString(ip)

	// setting cookies so that we can use it next time
	http.SetCookie(w, &http.Cookie{
		Name:     StickyCookieName,
		Value:    key,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		// for http HTTPS
		// Secure: true,
		// for 30 days
		// MaxAge: 86400 * 30,
	})

	return key
}
