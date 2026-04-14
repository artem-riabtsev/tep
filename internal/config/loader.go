package config

import (
	"encoding/json"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config map[string]interface{}

func DetectFormat(data []byte) string {
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		return "json"
	}
	return "yaml"
}

func Parse(data []byte, format string) (Config, error) {
	var cfg Config
	var err error

	switch format {
	case "json":
		err = json.Unmarshal(data, &cfg)
	case "yaml":
		err = yaml.Unmarshal(data, &cfg)
	default:
		return nil, fmt.Errorf("unknown format: %s", format)
	}

	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}
	return cfg, nil
}

func FindValueByPath(cfg Config, path ...string) interface{} {
	current := cfg
	for i, key := range path {
		val, ok := current[key]
		if !ok {
			return nil
		}
		if i == len(path)-1 {
			return val
		}
		next, ok := val.(Config)
		if !ok {
			return nil
		}
		current = next
	}
	return nil
}
