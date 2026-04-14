package config

import (
	"testing"
)

func TestDetectFormat(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"json object", `{"key":"value"}`, "json"},
		{"json array", `[1,2,3]`, "json"},
		{"yaml", "key: value", "yaml"},
		{"empty", "", "yaml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DetectFormat([]byte(tt.input))
			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestParseJSON(t *testing.T) {
	data := `{"log":{"level":"debug"},"password":"secret"}`
	cfg, err := Parse([]byte(data), "json")
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if _, ok := cfg["log"]; !ok {
		t.Error("missing log field")
	}
	if _, ok := cfg["password"]; !ok {
		t.Error("missing password field")
	}
}

func TestParseYAML(t *testing.T) {
	data := "log:\n  level: debug\npassword: secret"
	cfg, err := Parse([]byte(data), "yaml")
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if _, ok := cfg["log"]; !ok {
		t.Error("missing log field")
	}
	if _, ok := cfg["password"]; !ok {
		t.Error("missing password field")
	}
}

func TestFindValueByPath(t *testing.T) {
	cfg := Config{
		"storage": Config{
			"digest-algorithm": "md5",
		},
	}
	val := FindValueByPath(cfg, "storage", "digest-algorithm")
	if val != "md5" {
		t.Errorf("expected md5, got %v", val)
	}

	val = FindValueByPath(cfg, "nonexistent")
	if val != nil {
		t.Errorf("expected nil, got %v", val)
	}
}
