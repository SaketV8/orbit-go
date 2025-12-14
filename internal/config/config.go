package config

import (
	// "log"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
	"github.com/saketV8/orbit-go/internal/logger"
)

var log = logger.NewLog("")

// most of the inspiration taken from here:
// https://github.com/sriniously/tasker/blob/main/apps/backend/internal/config/config.go

// ====================================================
// ====================================================
type Config struct {
	Application ApplicationConfig `koanf:"application"`
	Server      ServerConfig      `koanf:"server"`
	Backends    []BackendConfig   `koanf:"backends"`
	HealthCheck HealthCheckConfig `koanf:"health_check"`
	Prometheus  PrometheusConfig  `koanf:"prometheus"`
}

func NewConfig() *Config {
	return &Config{}
}

func DefaultConfig() *Config {
	return &Config{
		Application: DefaultApplicationConfig(),
		Server:      DefaultServerConfig(),
		HealthCheck: DefaultHealthCheckConfig(),
		// Prometheus:  DefaultPrometheusConfig(),
	}
}

// ====================================================
// ====================================================
type ApplicationConfig struct {
	Name    string `koanf:"name"`
	Version string `koanf:"version"`
}

func DefaultApplicationConfig() ApplicationConfig {
	return ApplicationConfig{
		Name:    "orbit-go",
		Version: "v0.0.1",
	}
}

// ====================================================
// ====================================================
type ServerConfig struct {
	Port     int    `koanf:"port"`
	Strategy string `koanf:"strategy"`
	// DefaultContextTimeout string `koanf:"DefaultContextTimeout"`
}

func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		Port:     8000,
		Strategy: "roundrobin",
	}
}

// ====================================================
// ====================================================
type BackendConfig struct {
	URL    string `koanf:"url"`
	Weight int32  `koanf:"weight"`
}

// ====================================================
// ====================================================
type HealthCheckConfig struct {
	Interval string `koanf:"interval"`
	Timeout  string `koanf:"timeout"`
}

func DefaultHealthCheckConfig() HealthCheckConfig {
	return HealthCheckConfig{
		Interval: "10s",
		Timeout:  "2s",
	}
}

// ====================================================
// ====================================================
type PrometheusConfig struct {
	Config string `koanf:"config"`
}

func DefaultPrometheusConfig() PrometheusConfig {
	return PrometheusConfig{
		Config: "prometheus.yml",
	}
}

func LoadConfig(configPath string) (*Config, error) {
	// init the koanf
	k := koanf.New(".")

	err := k.Load(file.Provider(configPath), yaml.Parser())
	// err := k.Load(file.Provider("./config.yaml"), yaml.Parser())
	if err != nil {
		log.Fatalf("error loading config: %v", err)
		return nil, err
	}

	// init the config
	// mainConfig := NewConfig()
	mainConfig := DefaultConfig()

	// now yaml comnfig will override the value which are not present
	err = k.Unmarshal("", mainConfig)
	if err != nil {
		return nil, err
	}

	return mainConfig, nil
}
