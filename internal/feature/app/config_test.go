package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadChklistConfig_defaults(t *testing.T) {
	cfg := LoadChklistConfig(t.TempDir())
	if cfg.MaxRetries != DefaultMaxRetries {
		t.Errorf("expected MaxRetries %d, got %d", DefaultMaxRetries, cfg.MaxRetries)
	}
	if cfg.DBTimeout != DefaultDBTimeout {
		t.Errorf("expected DBTimeout %d, got %d", DefaultDBTimeout, cfg.DBTimeout)
	}
}

func TestLoadChklistConfig_custom(t *testing.T) {
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"max_retries": 5, "db_timeout": 10}`), 0644)
	if err != nil {
		t.Fatal(err)
	}
	cfg := LoadChklistConfig(dir)
	if cfg.MaxRetries != 5 {
		t.Errorf("expected MaxRetries 5, got %d", cfg.MaxRetries)
	}
	if cfg.DBTimeout != 10 {
		t.Errorf("expected DBTimeout 10, got %d", cfg.DBTimeout)
	}
}

func TestLoadChklistConfig_invalid_json(t *testing.T) {
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`not json`), 0644)
	if err != nil {
		t.Fatal(err)
	}
	cfg := LoadChklistConfig(dir)
	if cfg.MaxRetries != DefaultMaxRetries {
		t.Errorf("expected default MaxRetries on bad JSON, got %d", cfg.MaxRetries)
	}
}

func TestLoadChklistConfig_zero_values_use_defaults(t *testing.T) {
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"max_retries": 0, "db_timeout": 0}`), 0644)
	if err != nil {
		t.Fatal(err)
	}
	cfg := LoadChklistConfig(dir)
	if cfg.MaxRetries != DefaultMaxRetries {
		t.Errorf("expected default MaxRetries for 0 value, got %d", cfg.MaxRetries)
	}
	if cfg.DBTimeout != DefaultDBTimeout {
		t.Errorf("expected default DBTimeout for 0 value, got %d", cfg.DBTimeout)
	}
}
