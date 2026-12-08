// Package config loads and validates MockForge configuration files.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// Config contains the server address and endpoint definitions.
type Config struct {
	Server    ServerConfig     `json:"server"`
	Endpoints []EndpointConfig `json:"endpoints"`
}

// ServerConfig specifies the address for the future HTTP server.
type ServerConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

// EndpointConfig describes one method/path combination and its response.
type EndpointConfig struct {
	Method   string         `json:"method"`
	Path     string         `json:"path"`
	Response ResponseConfig `json:"response"`
}

// ResponseConfig describes a response without interpreting its JSON body.
type ResponseConfig struct {
	Status  int               `json:"status"`
	Headers map[string]string `json:"headers,omitempty"`
	Body    json.RawMessage   `json:"body,omitempty"`
}

// Load reads exactly one JSON configuration and validates it without defaults.
// On failure, it returns a zero Config and a descriptive error.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read configuration %q: %w", path, err)
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var cfg Config
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode configuration %q: %w", path, err)
	}

	var extra json.RawMessage
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err != nil {
			return Config{}, fmt.Errorf("decode trailing data in configuration %q: %w", path, err)
		}
		return Config{}, fmt.Errorf("configuration %q: unexpected trailing JSON value", path)
	}

	if err := validate(cfg); err != nil {
		return Config{}, fmt.Errorf("validate configuration %q: %w", path, err)
	}
	return cfg, nil
}

func validate(cfg Config) error {
	if strings.TrimSpace(cfg.Server.Host) == "" {
		return fmt.Errorf("server.host must not be empty or whitespace-only")
	}
	if cfg.Server.Port < 1 || cfg.Server.Port > 65535 {
		return fmt.Errorf("server.port must be between 1 and 65535 (got %d)", cfg.Server.Port)
	}

	seen := make(map[string]int)
	for i, endpoint := range cfg.Endpoints {
		switch endpoint.Method {
		case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
		default:
			return fmt.Errorf("endpoints[%d].method: unsupported HTTP method %q", i, endpoint.Method)
		}
		if !strings.HasPrefix(endpoint.Path, "/") || strings.ContainsAny(endpoint.Path, "?#") {
			return fmt.Errorf("endpoints[%d].path must start with '/' and contain no query string or fragment (got %q)", i, endpoint.Path)
		}

		key := endpoint.Method + " " + endpoint.Path
		if previous, exists := seen[key]; exists {
			return fmt.Errorf("endpoints[%d]: duplicate method/path %q (already defined at endpoints[%d])", i, key, previous)
		}
		seen[key] = i

		if endpoint.Response.Status < 200 || endpoint.Response.Status > 599 {
			return fmt.Errorf("endpoints[%d].response.status must be between 200 and 599 (got %d)", i, endpoint.Response.Status)
		}
	}
	return nil
}
