package config

import (
	"strings"
	"testing"
)

func TestFromEnvDefaults(t *testing.T) {
	t.Setenv("HOST", "")
	t.Setenv("PORT", "")
	t.Setenv("HEALTH_PORT", "")

	configuration, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv() error = %v", err)
	}

	if configuration.Address() != "127.0.0.1:8080" {
		t.Fatalf("Address() = %q, want %q", configuration.Address(), "127.0.0.1:8080")
	}

	if configuration.HealthAddress() != "127.0.0.1:8081" {
		t.Fatalf("HealthAddress() = %q, want %q", configuration.HealthAddress(), "127.0.0.1:8081")
	}
}

func TestFromEnvOverridesHealthPort(t *testing.T) {
	t.Setenv("HOST", "0.0.0.0")
	t.Setenv("HEALTH_PORT", "9091")

	configuration, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv() error = %v", err)
	}

	if configuration.HealthPort != 9091 {
		t.Fatalf("HealthPort = %d, want 9091", configuration.HealthPort)
	}

	if configuration.HealthAddress() != "0.0.0.0:9091" {
		t.Fatalf("HealthAddress() = %q, want %q", configuration.HealthAddress(), "0.0.0.0:9091")
	}
}

func TestFromEnvRejectsInvalidHealthPort(t *testing.T) {
	t.Setenv("HEALTH_PORT", "70000")

	_, err := FromEnv()
	if err == nil {
		t.Fatal("FromEnv() error = nil, want a HEALTH_PORT validation error")
	}

	if !strings.Contains(err.Error(), "HEALTH_PORT") {
		t.Fatalf("FromEnv() error = %q, want it to mention HEALTH_PORT", err)
	}
}

func TestFromEnvRejectsHealthPortEqualPort(t *testing.T) {
	t.Setenv("PORT", "9090")
	t.Setenv("HEALTH_PORT", "9090")

	_, err := FromEnv()
	if err == nil {
		t.Fatal("FromEnv() error = nil, want a duplicate port error")
	}
}

func TestFromEnvReadsUIDir(t *testing.T) {
	t.Setenv("UI_DIR", "  /srv/devbase/ui  ")

	configuration, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv() error = %v", err)
	}

	if configuration.UIDir != "/srv/devbase/ui" {
		t.Fatalf("UIDir = %q, want the trimmed UI_DIR value", configuration.UIDir)
	}
}
