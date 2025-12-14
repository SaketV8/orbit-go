package healthcheck

import (
	"context"
	// "log"
	"net/http"
	"time"

	"github.com/saketV8/orbit-go/internal/backend"
	"github.com/saketV8/orbit-go/internal/logger"
	"github.com/saketV8/orbit-go/internal/server"
)

var log = logger.NewLog("")

func StartHealthCheck(ctx context.Context, server *server.Server) {
	interval, err := time.ParseDuration(server.Config.HealthCheck.Interval)
	if err != nil {
		log.Printf("[HEALTH CHECK] error in parsing the time ERROR: %v", err)
	}

	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()

		// infinite loop
		for {
			select {
			// when we get signal from the context
			case <-ctx.Done():
				log.Println("[HEALTH CHECK] Stopped")
				// stops the loop
				return

				// when the interval occurs
			case <-ticker.C:
				backends := server.ServerPool.GetAllBackend()

				log.Printf("[HEALTH CHECK] ================================================ \n")
				for _, backend := range backends {
					alive_status := checkBackendHealth(backend, server)

					log.Printf("[HEALTH CHECK] Backend %v, Healthy : %t\n", backend.Url.String(), alive_status)
					backend.SetAlive(alive_status)
				}
				log.Printf("[HEALTH CHECK] ================================================ \n")
			}
		}
	}()
}

// for range ticker.C {
// 			backends := server.ServerPool.GetAllBackend()

// 			for _, backend := range backends {
// 				alive_status := checkBackendHealth(backend)
//			log.Printf("[HEALTH CHECK] Backend %v, Healthy : %t\n", backend.Url.String(), alive_status)
//			backend.SetAlive(alive_status)
//		}
//	}

// check for one backend at a time
func checkBackendHealth(b *backend.Backend, server *server.Server) bool {

	timeout, err := time.ParseDuration(server.Config.HealthCheck.Timeout)
	_ = timeout
	if err != nil {
		log.Printf("[HEALTH CHECK] error in parsing the time ERROR: %v", err)
	}
	// log.Print("[HEALTH CHECK] timeout ", timeout)

	client := http.Client{
		Timeout: 4 * time.Second,
		// Timeout: timeout,
	}

	resp, err := client.Get(b.Url.String() + "/health")
	if err != nil {
		return false
	}

	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}
