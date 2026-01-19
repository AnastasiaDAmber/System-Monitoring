package config

import (
	"encoding/json"
	"fmt"
	"os"
)

// Config представляет конфигурацию демона
type Config struct {
	Port    int               `json:"port"`
	Enabled EnabledCollectors `json:"enabled"`
}

// EnabledCollectors определяет, какие сборщики статистики включены
type EnabledCollectors struct {
	LoadAverage bool `json:"load_average"`
	CPU         bool `json:"cpu"`
	Disk        bool `json:"disk"`
	Network     bool `json:"network"`
}

// DefaultConfig возвращает конфигурацию по умолчанию
func DefaultConfig() *Config {
	return &Config{
		Port: 50051,
		Enabled: EnabledCollectors{
			LoadAverage: true,
			CPU:         true,
			Disk:        true,
			Network:     true,
		},
	}
}

// LoadFromFile загружает конфигурацию из файла
func LoadFromFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &cfg, nil
}

// SaveToFile сохраняет конфигурацию в файл
func (c *Config) SaveToFile(path string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	//nolint:gosec // Config file needs to be readable by user
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}
