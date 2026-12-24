// Package config loads host settings from the process environment.
package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

// Config is the host configuration needed at bootstrap.
type Config struct {
	AppName       string
	Environment   string
	Host          string
	Port          int
	HealthPort    int
	DatabaseDSN   string
	ClickhouseDSN string
	UIDir         string
}

// FromEnv reads the configuration. Every variable is optional and has a
// development-safe default; invalid values fail startup instead of being
// silently replaced.
func FromEnv() (Config, error) {
	port, err := portFromEnv("PORT", 8080)
	if err != nil {
		return Config{}, err
	}

	healthPort, err := portFromEnv("HEALTH_PORT", 8081)
	if err != nil {
		return Config{}, err
	}

	// The probe face and the business face share HOST; an equal port makes the
	// probe listener fail at bind time while the process keeps serving, so the
	// misconfiguration would otherwise stay silent.
	if healthPort == port {
		return Config{}, fmt.Errorf("config: HEALTH_PORT must differ from PORT")
	}

	return Config{
		AppName:       valueOrDefault("APP_NAME", "devbase"),
		Environment:   valueOrDefault("APP_ENV", "development"),
		Host:          valueOrDefault("HOST", "127.0.0.1"),
		Port:          port,
		HealthPort:    healthPort,
		DatabaseDSN:   strings.TrimSpace(os.Getenv("DATABASE_DSN")),
		ClickhouseDSN: strings.TrimSpace(os.Getenv("CLICKHOUSE_DSN")),
		UIDir:         strings.TrimSpace(os.Getenv("UI_DIR")),
	}, nil
}

func (c Config) Address() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

// HealthAddress is the listen address of the dedicated health probe face.
func (c Config) HealthAddress() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.HealthPort))
}

func portFromEnv(name string, fallback int) (int, error) {
	raw := os.Getenv(name)
	if raw == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed < 1 || parsed > 65535 {
		return 0, fmt.Errorf("config: %s must be an integer between 1 and 65535", name)
	}

	return parsed, nil
}

func valueOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
