package config

import "testing"

func TestFromEnvDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("HOST", "")
	t.Setenv("APP_NAME", "")
	t.Setenv("APP_ENV", "")

	configuration, err := FromEnv()
	if err != nil {
		t.Fatalf("FromEnv returned error: %v", err)
	}

	if configuration.Port != 8080 {
		t.Fatalf("expected default port 8080, got %d", configuration.Port)
	}

	if configuration.Address() != "127.0.0.1:8080" {
		t.Fatalf("unexpected address: %s", configuration.Address())
	}
}

func TestFromEnvRejectsInvalidPort(t *testing.T) {
	t.Setenv("PORT", "70000")

	if _, err := FromEnv(); err == nil {
		t.Fatal("expected an error for an out-of-range port")
	}
}
