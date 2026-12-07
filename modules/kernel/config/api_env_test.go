package config_test

import (
	"testing"
	"time"

	"github.com/shl6688/devbase/modules/kernel/config"
)

func TestAPILimitsFromEnv(t *testing.T) {
	t.Setenv("API_CONCURRENCY", "7")
	t.Setenv("API_TIMEOUT", "3s")
	t.Setenv("API_BODY_LIMIT", "2048")
	t.Setenv("API_RATE_LIMIT", "120")

	configuration, err := config.FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}

	if configuration.APIConcurrency != 7 {
		t.Fatalf("concurrency = %d, want 7", configuration.APIConcurrency)
	}

	if configuration.APITimeout != 3*time.Second {
		t.Fatalf("timeout = %v, want 3s", configuration.APITimeout)
	}

	if configuration.APIBodyLimit != 2048 {
		t.Fatalf("body limit = %d, want 2048", configuration.APIBodyLimit)
	}

	if configuration.APIRateLimit != 120 {
		t.Fatalf("rate limit = %d, want 120", configuration.APIRateLimit)
	}
}

func TestAPILimitsRejectInvalidValues(t *testing.T) {
	cases := map[string]string{
		"API_CONCURRENCY": "-1",
		"API_TIMEOUT":     "soon",
		"API_BODY_LIMIT":  "0",
		"API_RATE_LIMIT":  "-5",
	}

	for key, value := range cases {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, value)

			if _, err := config.FromEnv(); err == nil {
				t.Fatalf("%s=%q unexpectedly parsed", key, value)
			}
		})
	}
}

func TestAPILimitsDefaults(t *testing.T) {
	configuration, err := config.FromEnv()
	if err != nil {
		t.Fatalf("FromEnv: %v", err)
	}

	if configuration.APIConcurrency != 64 {
		t.Fatalf("concurrency = %d, want 64", configuration.APIConcurrency)
	}

	if configuration.APITimeout != 15*time.Second {
		t.Fatalf("timeout = %v, want 15s", configuration.APITimeout)
	}

	if configuration.APIBodyLimit != 1<<20 {
		t.Fatalf("body limit = %d, want %d", configuration.APIBodyLimit, 1<<20)
	}

	if configuration.APIRateLimit != 600 {
		t.Fatalf("rate limit = %d, want 600", configuration.APIRateLimit)
	}
}