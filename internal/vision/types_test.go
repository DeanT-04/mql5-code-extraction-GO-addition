package vision

import (
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.BaseURL != DefaultBaseURL {
		t.Errorf("BaseURL = %q, want %q", cfg.BaseURL, DefaultBaseURL)
	}
	if cfg.Model != DefaultModel {
		t.Errorf("Model = %q, want %q", cfg.Model, DefaultModel)
	}
	if cfg.Timeout != DefaultTimeout {
		t.Errorf("Timeout = %v, want %v", cfg.Timeout, DefaultTimeout)
	}
	if cfg.MaxImageBytes <= 0 {
		t.Errorf("MaxImageBytes = %d, want a positive default", cfg.MaxImageBytes)
	}
}

func TestConfigFromEnvOverrides(t *testing.T) {
	t.Setenv("VISION_BASE_URL", "http://127.0.0.1:9999")
	t.Setenv("VISION_MODEL", "other-model")
	t.Setenv("VISION_TIMEOUT", "30s")
	t.Setenv("VISION_MAX_IMAGE_BYTES", "12345")

	cfg := ConfigFromEnv()
	if cfg.BaseURL != "http://127.0.0.1:9999" {
		t.Errorf("BaseURL = %q", cfg.BaseURL)
	}
	if cfg.Model != "other-model" {
		t.Errorf("Model = %q", cfg.Model)
	}
	if cfg.Timeout != 30*time.Second {
		t.Errorf("Timeout = %v, want 30s", cfg.Timeout)
	}
	if cfg.MaxImageBytes != 12345 {
		t.Errorf("MaxImageBytes = %d, want 12345", cfg.MaxImageBytes)
	}
}

func TestConfigFromEnvIgnoresInvalid(t *testing.T) {
	t.Setenv("VISION_TIMEOUT", "not-a-duration")
	t.Setenv("VISION_MAX_IMAGE_BYTES", "-5")

	cfg := ConfigFromEnv()
	if cfg.Timeout != DefaultTimeout {
		t.Errorf("Timeout = %v, want default %v", cfg.Timeout, DefaultTimeout)
	}
	if cfg.MaxImageBytes != DefaultConfig().MaxImageBytes {
		t.Errorf("MaxImageBytes = %d, want default", cfg.MaxImageBytes)
	}
}
