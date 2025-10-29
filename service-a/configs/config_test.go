package configs

import "testing"

func TestLoadConfig(t *testing.T) {
	cfg := LoadConfig()

	if cfg == nil {
		t.Fatal("LoadConfig() returned nil")
	}

	if cfg.Port == "" {
		t.Error("Port should not be empty")
	}

	if cfg.ServiceBURL == "" {
		t.Error("ServiceBURL should not be empty")
	}
}
