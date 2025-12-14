package utils

import (
	"fmt"

	"github.com/saketV8/orbit-go/internal/config"
	"github.com/saketV8/orbit-go/internal/logger"
)

func PrintCurrentConfig(cfg *config.Config) {

	fmt.Println(logger.Cyan + "=================================================" + logger.Reset)
	fmt.Println(logger.Cyan + "                  Configuration                  " + logger.Reset)
	fmt.Println(logger.Cyan + "=================================================" + logger.Reset)
	fmt.Println("Application:", cfg.Application.Name)
	fmt.Println("Version:", cfg.Application.Version)

	// fmt.Println("Port:", cfg.Port)
	fmt.Println("Port:", cfg.Server.Port)
	fmt.Println("Strategy:", cfg.Server.Strategy)

	fmt.Println("Backends:")
	for _, b := range cfg.Backends {
		fmt.Printf("- URL: %s (Weight: %d)\n", b.URL, b.Weight)
	}

	fmt.Println("Health Interval:", cfg.HealthCheck.Interval)
	fmt.Println("Health Timeout:", cfg.HealthCheck.Timeout)

	// fmt.Println("Prometheus Config:", cfg.Prometheus.Config)
	fmt.Println(logger.Cyan + "=================================================" + logger.Reset)
	fmt.Println()
}
