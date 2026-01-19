package config

import (
	"os"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg == nil {
		t.Fatal("DefaultConfig() returned nil")
	}

	if cfg.Port != 50051 {
		t.Errorf("Default port = %d, want 50051", cfg.Port)
	}

	if !cfg.Enabled.LoadAverage {
		t.Error("LoadAverage should be enabled by default")
	}
	if !cfg.Enabled.CPU {
		t.Error("CPU should be enabled by default")
	}
	if !cfg.Enabled.Disk {
		t.Error("Disk should be enabled by default")
	}
	if !cfg.Enabled.Network {
		t.Error("Network should be enabled by default")
	}
}

func TestConfig_SaveAndLoad(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Port = 8080
	cfg.Enabled.LoadAverage = false

	tmpFile := "/tmp/test_config.json"
	defer os.Remove(tmpFile)

	if err := cfg.SaveToFile(tmpFile); err != nil {
		t.Fatalf("SaveToFile() error = %v", err)
	}

	loaded, err := LoadFromFile(tmpFile)
	if err != nil {
		t.Fatalf("LoadFromFile() error = %v", err)
	}

	if loaded.Port != 8080 {
		t.Errorf("Loaded port = %d, want 8080", loaded.Port)
	}

	if loaded.Enabled.LoadAverage {
		t.Error("Loaded LoadAverage should be disabled")
	}
}
