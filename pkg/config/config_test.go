package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseSelector(t *testing.T) {
	tests := []struct {
		input     string
		wantKey   string
		wantValue string
	}{
		{"key=value", "key", "value"},
		{"region=us-west", "region", "us-west"},
		{"", "", ""},
		{"noequals", "", ""},
	}
	for _, tt := range tests {
		key, value := ParseSelector(tt.input)
		if key != tt.wantKey || value != tt.wantValue {
			t.Errorf("ParseSelector(%q) = %q, %q; want %q, %q", tt.input, key, value, tt.wantKey, tt.wantValue)
		}
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.DefaultOutput != "table" {
		t.Errorf("DefaultOutput = %q, want table", cfg.DefaultOutput)
	}
	if cfg.Concurrency != 5 {
		t.Errorf("Concurrency = %d, want 5", cfg.Concurrency)
	}
	if cfg.Timeout != "60s" {
		t.Errorf("Timeout = %q, want 60s", cfg.Timeout)
	}
}

func TestConfigSaveLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")

	cfg := DefaultConfig()
	cfg.DefaultOutput = "json"
	cfg.Concurrency = 3

	if err := cfg.Save(path); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if loaded.DefaultOutput != "json" {
		t.Errorf("DefaultOutput = %q, want json", loaded.DefaultOutput)
	}
	if loaded.Concurrency != 3 {
		t.Errorf("Concurrency = %d, want 3", loaded.Concurrency)
	}
}

func TestLoad_NonExistent(t *testing.T) {
	cfg, err := Load("/nonexistent/path/config.yaml")
	if err != nil {
		t.Fatalf("Load should not error for non-existent file: %v", err)
	}
	if cfg == nil {
		t.Fatal("Load should return default config")
	}
}

func TestParseDuration(t *testing.T) {
	_, err := ParseDuration("60s")
	if err != nil {
		t.Errorf("ParseDuration(60s) failed: %v", err)
	}
	_, err = ParseDuration("invalid")
	if err == nil {
		t.Error("ParseDuration(invalid) should fail")
	}
}

func TestGetConfigDir(t *testing.T) {
	dir, err := GetConfigDir()
	if err != nil {
		t.Fatalf("GetConfigDir failed: %v", err)
	}
	home, _ := os.UserHomeDir()
	want := filepath.Join(home, ".edgectl")
	if dir != want {
		t.Errorf("GetConfigDir = %q, want %q", dir, want)
	}
}
