package config_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/aleksander.kopton/mockforge/internal/config"
)

const validJSON = `{"server":{"host":"127.0.0.1","port":9090},"endpoints":[{"method":"GET","path":"/health","response":{"status":200,"headers":{"Content-Type":"application/json"},"body":{"ok":true}}}]}`

func writeConfig(t *testing.T, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadValid(t *testing.T) {
	cfg, err := config.Load(writeConfig(t, validJSON+" \n\t"))
	if err != nil {
		t.Fatal(err)
	}
	want := config.Config{
		Server: config.ServerConfig{Host: "127.0.0.1", Port: 9090},
		Endpoints: []config.EndpointConfig{{
			Method: "GET", Path: "/health",
			Response: config.ResponseConfig{
				Status: 200, Headers: map[string]string{"Content-Type": "application/json"},
				Body: json.RawMessage(`{"ok":true}`),
			},
		}},
	}
	if !reflect.DeepEqual(cfg, want) {
		t.Fatalf("Load() = %#v; want %#v", cfg, want)
	}
}

func TestLoadInvalid(t *testing.T) {
	replace := func(old, new string) string { return strings.Replace(validJSON, old, new, 1) }
	tests := []struct {
		name string
		data string
		want string
	}{
		{"empty file", "", "decode configuration"},
		{"malformed JSON", `{"server":`, "decode configuration"},
		{"unknown root field", replace(`"server":`, `"extra":true,"server":`), `unknown field "extra"`},
		{"unknown server field", replace(`"host":`, `"extra":true,"host":`), `unknown field "extra"`},
		{"unknown endpoint field", replace(`"method":`, `"extra":true,"method":`), `unknown field "extra"`},
		{"unknown response field", replace(`"status":`, `"extra":true,"status":`), `unknown field "extra"`},
		{"trailing object", validJSON + `{}`, "trailing JSON value"},
		{"trailing null", validJSON + `null`, "trailing JSON value"},
		{"trailing number", validJSON + `42`, "trailing JSON value"},
		{"trailing garbage", validJSON + `broken`, "decode trailing data"},
		{"missing server", `{}`, "server.host"},
		{"null configuration", `null`, "server.host"},
		{"missing host", replace(`"host":"127.0.0.1",`, ``), "server.host"},
		{"empty host", replace(`"127.0.0.1"`, `""`), "server.host"},
		{"blank host", replace(`"127.0.0.1"`, `" \t"`), "server.host"},
		{"missing port", replace(`,"port":9090`, ``), "server.port"},
		{"zero port", replace(`9090`, `0`), "server.port"},
		{"negative port", replace(`9090`, `-1`), "server.port"},
		{"port too large", replace(`9090`, `65536`), "server.port"},
		{"fractional port", replace(`9090`, `9090.5`), "decode configuration"},
		{"string port", replace(`9090`, `"9090"`), "decode configuration"},
		{"missing method", replace(`"method":"GET",`, ``), "endpoints[0].method"},
		{"unsupported method", replace(`"GET"`, `"TRACE"`), "endpoints[0].method"},
		{"lowercase method", replace(`"GET"`, `"get"`), "endpoints[0].method"},
		{"padded method", replace(`"GET"`, `" GET "`), "endpoints[0].method"},
		{"missing path", replace(`"path":"/health",`, ``), "endpoints[0].path"},
		{"empty path", replace(`"/health"`, `""`), "endpoints[0].path"},
		{"relative path", replace(`"/health"`, `"health"`), "endpoints[0].path"},
		{"query string", replace(`"/health"`, `"/health?ready=true"`), "endpoints[0].path"},
		{"empty query", replace(`"/health"`, `"/health?"`), "endpoints[0].path"},
		{"fragment", replace(`"/health"`, `"/health#ready"`), "endpoints[0].path"},
		{"empty fragment", replace(`"/health"`, `"/health#"`), "endpoints[0].path"},
		{"missing response", `{"server":{"host":"localhost","port":9090},"endpoints":[{"method":"GET","path":"/"}]}`, "endpoints[0].response.status"},
		{"missing status", replace(`"status":200,`, ``), "endpoints[0].response.status"},
		{"zero status", replace(`"status":200`, `"status":0`), "endpoints[0].response.status"},
		{"status too small", replace(`"status":200`, `"status":199`), "endpoints[0].response.status"},
		{"status too large", replace(`"status":200`, `"status":600`), "endpoints[0].response.status"},
		{"non-string header", replace(`"application/json"`, `123`), "decode configuration"},
		{"invalid body JSON", replace(`{"ok":true}`, `{"ok":}`), "decode configuration"},
		{"duplicate endpoint", `{"server":{"host":"localhost","port":9090},"endpoints":[{"method":"GET","path":"/","response":{"status":200}},{"method":"GET","path":"/","response":{"status":201}}]}`, "endpoints[1]: duplicate method/path"},
		{"invalid second endpoint", `{"server":{"host":"localhost","port":9090},"endpoints":[{"method":"GET","path":"/","response":{"status":200}},{"method":"POST","path":"/","response":{"status":600}}]}`, "endpoints[1].response.status"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := config.Load(writeConfig(t, tt.data))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Load() error = %v; want containing %q", err, tt.want)
			}
			if !reflect.DeepEqual(cfg, config.Config{}) {
				t.Fatalf("Load() returned partial configuration on error: %#v", cfg)
			}
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")
	_, err := config.Load(path)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Load() error = %v; want wrapped os.ErrNotExist", err)
	}
	if !strings.Contains(err.Error(), path) {
		t.Fatalf("error does not identify file: %v", err)
	}
}

func TestLoadEmptyEndpoints(t *testing.T) {
	for _, endpoints := range []string{`,"endpoints":[]`, `,"endpoints":null`, ""} {
		t.Run(endpoints, func(t *testing.T) {
			cfg, err := config.Load(writeConfig(t, `{"server":{"host":"localhost","port":9090}`+endpoints+`}`))
			if err != nil {
				t.Fatal(err)
			}
			if len(cfg.Endpoints) != 0 {
				t.Fatalf("got %d endpoints; want 0", len(cfg.Endpoints))
			}
		})
	}
}

func TestLoadMethodsAndBoundaries(t *testing.T) {
	for _, method := range []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"} {
		t.Run(method, func(t *testing.T) {
			data := strings.Replace(validJSON, `"GET"`, `"`+method+`"`, 1)
			if _, err := config.Load(writeConfig(t, data)); err != nil {
				t.Fatal(err)
			}
		})
	}
	for _, tt := range []struct{ name, old, new string }{
		{"minimum port", `9090`, `1`},
		{"maximum port", `9090`, `65535`},
		{"maximum status", `"status":200`, `"status":599`},
		{"root path", `"/health"`, `"/"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := config.Load(writeConfig(t, strings.Replace(validJSON, tt.old, tt.new, 1))); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestLoadDistinctEndpoints(t *testing.T) {
	data := `{"server":{"host":"localhost","port":9090},"endpoints":[{"method":"GET","path":"/","response":{"status":200}},{"method":"POST","path":"/","response":{"status":201}},{"method":"GET","path":"/other","response":{"status":200}}]}`
	cfg, err := config.Load(writeConfig(t, data))
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Endpoints) != 3 {
		t.Fatalf("got %d endpoints; want 3", len(cfg.Endpoints))
	}
}

func TestLoadOptionalResponseFields(t *testing.T) {
	for _, tt := range []struct {
		name, fields, body string
		headers            map[string]string
	}{
		{"omitted", "", "", nil},
		{"headers only", `,"headers":{"X-Test":"yes"}`, "", map[string]string{"X-Test": "yes"}},
		{"body only", `,"body":false`, "false", nil},
		{"empty headers", `,"headers":{}`, "", map[string]string{}},
		{"null fields", `,"headers":null,"body":null`, "null", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data := `{"server":{"host":"localhost","port":9090},"endpoints":[{"method":"GET","path":"/","response":{"status":200` + tt.fields + `}}]}`
			cfg, err := config.Load(writeConfig(t, data))
			if err != nil {
				t.Fatal(err)
			}
			response := cfg.Endpoints[0].Response
			if string(response.Body) != tt.body || !reflect.DeepEqual(response.Headers, tt.headers) {
				t.Fatalf("response = %#v; want body %q, headers %v", response, tt.body, tt.headers)
			}
		})
	}
}

func TestLoadPreservesJSONBody(t *testing.T) {
	for _, tt := range []struct{ name, body string }{
		{"object", `{ "unknown": [1, {"nested":true}], "value": null }`},
		{"array", `[1, "two", false, null]`},
		{"string", `"hello\nworld"`},
		{"large integer", `9007199254740993`},
		{"decimal", `1.2300e+10`},
		{"boolean", `true`},
		{"null", `null`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data := strings.Replace(validJSON, `{"ok":true}`, tt.body, 1)
			cfg, err := config.Load(writeConfig(t, data))
			if err != nil {
				t.Fatal(err)
			}
			if got := string(cfg.Endpoints[0].Response.Body); got != tt.body {
				t.Fatalf("body = %q; want exact JSON %q", got, tt.body)
			}
		})
	}
}
