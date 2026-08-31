// Package config loads the db-health connection configuration from a JSON file.
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// DefaultTimeout is used when the config file does not specify a timeout.
const DefaultTimeout = 5 * time.Second

// Config holds the MySQL connection settings read from the config file.
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
	Timeout  time.Duration
}

// Load reads and parses the JSON config file at path.
//
// The file must contain host, port, user, password and database fields.
// timeout is optional and defaults to DefaultTimeout when absent or <= 0.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}

	var raw struct {
		Host     string `json:"host"`
		Port     int    `json:"port"`
		User     string `json:"user"`
		Password string `json:"password"`
		Database string `json:"database"`
		Timeout  int    `json:"timeout"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}

	if raw.Host == "" || raw.Port == 0 || raw.User == "" || raw.Database == "" {
		return nil, fmt.Errorf("config %s: missing required field (host, port, user, database)", path)
	}

	timeout := time.Duration(raw.Timeout) * time.Second
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	return &Config{
		Host:     raw.Host,
		Port:     raw.Port,
		User:     raw.User,
		Password: raw.Password,
		Database: raw.Database,
		Timeout:  timeout,
	}, nil
}
