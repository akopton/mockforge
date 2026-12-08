package config_test

import (
	"reflect"
	"testing"

	"github.com/aleksander.kopton/mockforge/internal/config"
)

func TestCountByMethod(t *testing.T) {
	tests := []struct {
		name string
		data []config.EndpointConfig
		want map[string]int
	}{
		{"empty config", []config.EndpointConfig{}, map[string]int{}},
		{"correct values", []config.EndpointConfig{
			{Method: "GET", Path: "/users"},
			{Method: "GET", Path: "/products"},
			{Method: "POST", Path: "/orders"},
			{Method: "DELETE", Path: "/orders"},
		}, map[string]int{
			"GET":    2,
			"POST":   1,
			"DELETE": 1,
		}},
		{"no acceptable method", []config.EndpointConfig{
			{Path: "/users"},
		}, map[string]int{}},
		{"nil endpoints", nil, map[string]int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := config.CountByMethod(tt.data)
			if !reflect.DeepEqual(result, tt.want) {
				t.Fatalf("Function result %#v, expected %#v", result, tt.want)
			}
		})
	}
}
