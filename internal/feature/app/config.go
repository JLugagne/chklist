package app

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	DefaultMaxRetries = 3
	DefaultDBTimeout  = 2 // seconds
)

// ChklistConfig holds user-configurable settings loaded from .chklist/config.json.
type ChklistConfig struct {
	MaxRetries int `json:"max_retries"`
	DBTimeout  int `json:"db_timeout"` // seconds, 0 means use default
}

// LoadChklistConfig reads config from the given directory (where tasks.db lives).
// Returns defaults if the file doesn't exist.
func LoadChklistConfig(dir string) ChklistConfig {
	cfg := ChklistConfig{MaxRetries: DefaultMaxRetries, DBTimeout: DefaultDBTimeout}
	data, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(data, &cfg)
	if cfg.MaxRetries <= 0 {
		cfg.MaxRetries = DefaultMaxRetries
	}
	if cfg.DBTimeout <= 0 {
		cfg.DBTimeout = DefaultDBTimeout
	}
	return cfg
}
