package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"time"
)

const (
	defaultConcurrency = 64
	defaultTimeout     = 15 * time.Second
	defaultBodyLimit   = 1 << 20
	defaultRateLimit   = 600
)

type Config struct {
	AppName     string
	Environment string
	Host        string
	Port        int
	DataDir     string
	CORSOrigin  string

	// API reliability limits. Zero disables the concurrency or rate limit.
	APIConcurrency int
	APITimeout     time.Duration
	APIBodyLimit   int64
	APIRateLimit   int
}

func FromEnv() (Config, error) {
	port, err := portFromEnv()
	if err != nil {
		return Config{}, err
	}

	concurrency, err := intFromEnv("API_CONCURRENCY", defaultConcurrency)
	if err != nil || concurrency < 0 {
		return Config{}, fmt.Errorf("config: API_CONCURRENCY must be a non-negative integer")
	}

	timeout, err := durationFromEnv("API_TIMEOUT", defaultTimeout)
	if err != nil || timeout <= 0 {
		return Config{}, fmt.Errorf("config: API_TIMEOUT must be a positive duration, such as 15s")
	}

	bodyLimit, err := int64FromEnv("API_BODY_LIMIT", defaultBodyLimit)
	if err != nil || bodyLimit <= 0 {
		return Config{}, fmt.Errorf("config: API_BODY_LIMIT must be a positive integer")
	}

	rateLimit, err := intFromEnv("API_RATE_LIMIT", defaultRateLimit)
	if err != nil || rateLimit < 0 {
		return Config{}, fmt.Errorf("config: API_RATE_LIMIT must be a non-negative integer")
	}

	configuration := Config{
		AppName:     valueOrDefault("APP_NAME", "devbase"),
		Environment: valueOrDefault("APP_ENV", "development"),
		Host:        valueOrDefault("HOST", "127.0.0.1"),
		Port:        port,
		DataDir:     valueOrDefault("DATA_DIR", "./storage"),
		CORSOrigin:  valueOrDefault("CORS_ORIGIN", "http://127.0.0.1:5173"),

		APIConcurrency: concurrency,
		APITimeout:     timeout,
		APIBodyLimit:   bodyLimit,
		APIRateLimit:   rateLimit,
	}

	return configuration, nil
}

func (c Config) Address() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

func (c Config) AsMap() map[string]string {
	return map[string]string{
		"app.name":        c.AppName,
		"app.environment": c.Environment,
		"data.dir":        c.DataDir,
	}
}

func portFromEnv() (int, error) {
	raw := os.Getenv("PORT")
	if raw == "" {
		return 8080, nil
	}

	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed < 1 || parsed > 65535 {
		return 0, fmt.Errorf("config: PORT must be an integer between 1 and 65535")
	}

	return parsed, nil
}

func intFromEnv(key string, fallback int) (int, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}

	return strconv.Atoi(raw)
}

func int64FromEnv(key string, fallback int64) (int64, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}

	return strconv.ParseInt(raw, 10, 64)
}

func durationFromEnv(key string, fallback time.Duration) (time.Duration, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}

	return time.ParseDuration(raw)
}

func valueOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
