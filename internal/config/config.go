package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config holds the configuration parameters for the web application
type Config struct {
	Host                  string `json:"host"`
	Port                  int    `json:"port"`
	PersistendDatabaseUrl string `json:"db_url"`
	CacheDatabaseUrl      string `json:"cache_db_url"`
}

// LoadConfig reads a JSON configuration file and returns a populated Config struct
func LoadConfig(filePath string) (*Config, error) {
	config := &Config{}

	// Read the JSON file
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", filePath, err)
	}

	// Parse the JSON data into the Config struct
	err = json.Unmarshal(data, config)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", filePath, err)
	}

	return config, nil
}
