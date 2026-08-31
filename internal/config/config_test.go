package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	return path
}

func TestLoadValid(t *testing.T) {
	path := writeTemp(t, `{
		"host": "127.0.0.1",
		"port": 3306,
		"user": "root",
		"password": "secret",
		"database": "mydb"
	}`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Host != "127.0.0.1" || cfg.Port != 3306 || cfg.User != "root" ||
		cfg.Password != "secret" || cfg.Database != "mydb" {
		t.Errorf("Load() parsed fields incorrectly: %+v", cfg)
	}
	if cfg.Timeout != DefaultTimeout {
		t.Errorf("Load() timeout = %v, want default %v", cfg.Timeout, DefaultTimeout)
	}
}

func TestLoadValidWithTimeout(t *testing.T) {
	path := writeTemp(t, `{
		"host": "db.example.com",
		"port": 3307,
		"user": "app",
		"password": "",
		"database": "appdb",
		"timeout": 10
	}`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Timeout != 10*time.Second {
		t.Errorf("Load() timeout = %v, want 10s", cfg.Timeout)
	}
}

func TestLoadMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "does-not-exist.json")
	if _, err := Load(path); err == nil {
		t.Fatal("Load() error = nil, want error for missing file")
	}
}

func TestLoadMalformedJSON(t *testing.T) {
	path := writeTemp(t, `{"host": "127.0.0.1",`)
	if _, err := Load(path); err == nil {
		t.Fatal("Load() error = nil, want error for malformed JSON")
	}
}

func TestLoadMissingRequiredField(t *testing.T) {
	path := writeTemp(t, `{
		"host": "127.0.0.1",
		"port": 3306,
		"user": "root"
	}`)
	if _, err := Load(path); err == nil {
		t.Fatal("Load() error = nil, want error for missing database field")
	}
}
