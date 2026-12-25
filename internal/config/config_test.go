package config

import (
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("API_PORT", "")
	t.Setenv("APP_ENV", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Port != "8080" || cfg.Environment != "development" {
		t.Fatalf("Load() = %+v, want default port and environment", cfg)
	}
}

func TestLoadRejectsInvalidPort(t *testing.T) {
	for _, port := range []string{"abc", "0", "65536"} {
		t.Run(port, func(t *testing.T) {
			t.Setenv("API_PORT", port)
			_, err := Load()
			if err == nil {
				t.Fatalf("Load() accepted invalid API_PORT %q", port)
			}
		})
	}
}
