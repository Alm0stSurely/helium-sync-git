package config

import (
	"testing"
)

func TestDefaultHeliumPath(t *testing.T) {
	path := DefaultHeliumPath()
	if path == "" {
		t.Error("Expected non-empty default Helium path")
	}
}

func TestConfigDefaults(t *testing.T) {
	cfg := &Config{}
	// Test the logic normally used in loadFromDisk
	if cfg.SyncInterval <= 0 {
		cfg.SyncInterval = DefaultSyncInterval
	}
	if cfg.LogLevel == "" {
		cfg.LogLevel = "info"
	}

	if cfg.SyncInterval != 15 {
		t.Errorf("Expected default interval 15, got %d", cfg.SyncInterval)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("Expected default log level info, got %s", cfg.LogLevel)
	}
}
