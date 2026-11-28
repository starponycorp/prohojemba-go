package config

import (
	"os"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// Create a temporary config file for testing
	configContent := `{
		"host": "localhost",
		"port": 8080,
		"db_url": "postgresql://user:password@localhost:5432/myapp",
		"cache_db_url": "redis://localhost:6379/0"
	}`

	// Create temp file in current directory
	tempFile, err := os.CreateTemp("", "config.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tempFile.Name())

	_, err = tempFile.WriteString(configContent)
	if err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	err = tempFile.Close()
	if err != nil {
		t.Fatalf("Failed to close temp file: %v", err)
	}

	// Test loading the config
	cfg, err := LoadConfig(tempFile.Name())
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg == nil {
		t.Fatal("Config should not be nil")
	}

	// Verify values - using actual field names from struct
	if cfg.Host != "localhost" {
		t.Errorf("Expected host 'localhost', got '%s'", cfg.Host)
	}
	if cfg.Port != 8080 {
		t.Errorf("Expected port 8080, got %d", cfg.Port)
	}
	if cfg.PersistendDatabaseUrl != "postgresql://user:password@localhost:5432/myapp" {
		t.Errorf("Expected DB URL 'postgresql://user:password@localhost:5432/myapp', got '%s'", cfg.PersistendDatabaseUrl)
	}
	if cfg.CacheDatabaseUrl != "redis://localhost:6379/0" {
		t.Errorf("Expected cache DB URL 'redis://localhost:6379/0', got '%s'", cfg.CacheDatabaseUrl)
	}
}

func TestLoadConfigFileNotFound(t *testing.T) {
	_, err := LoadConfig("nonexistent.json")
	if err == nil {
		t.Error("Expected error when loading non-existent file, but got none")
	}
}
