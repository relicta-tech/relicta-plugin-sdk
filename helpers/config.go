// Package helpers provides utility functions for building Relicta plugins.
package helpers

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

// ConfigParser helps parse plugin configuration with type safety and defaults.
type ConfigParser struct {
	config map[string]any
}

// NewConfigParser creates a new config parser from a config map.
func NewConfigParser(config map[string]any) *ConfigParser {
	if config == nil {
		config = make(map[string]any)
	}
	return &ConfigParser{config: config}
}

// GetString returns a string value from config, with optional environment variable fallback.
// Priority: config value > environment variable > default value
func (p *ConfigParser) GetString(key, envKey, defaultVal string) string {
	if val, ok := p.config[key]; ok {
		if s, ok := val.(string); ok && s != "" {
			return s
		}
	}
	if envKey != "" {
		if val := os.Getenv(envKey); val != "" {
			return val
		}
	}
	return defaultVal
}

// GetBool returns a boolean value from config.
func (p *ConfigParser) GetBool(key string, defaultVal bool) bool {
	if val, ok := p.config[key]; ok {
		switch v := val.(type) {
		case bool:
			return v
		case string:
			b, _ := strconv.ParseBool(v)
			return b
		}
	}
	return defaultVal
}

// GetInt returns an integer value from config.
func (p *ConfigParser) GetInt(key string, defaultVal int) int {
	if val, ok := p.config[key]; ok {
		switch v := val.(type) {
		case int:
			return v
		case int64:
			return int(v)
		case float64:
			return int(v)
		case string:
			i, _ := strconv.Atoi(v)
			return i
		}
	}
	return defaultVal
}

// GetFloat returns a float value from config.
func (p *ConfigParser) GetFloat(key string, defaultVal float64) float64 {
	if val, ok := p.config[key]; ok {
		switch v := val.(type) {
		case float64:
			return v
		case float32:
			return float64(v)
		case int:
			return float64(v)
		case string:
			f, _ := strconv.ParseFloat(v, 64)
			return f
		}
	}
	return defaultVal
}

// GetStringSlice returns a string slice from config.
func (p *ConfigParser) GetStringSlice(key string, defaultVal []string) []string {
	if val, ok := p.config[key]; ok {
		switch v := val.(type) {
		case []string:
			return v
		case []any:
			result := make([]string, 0, len(v))
			for _, item := range v {
				if s, ok := item.(string); ok {
					result = append(result, s)
				}
			}
			return result
		}
	}
	return defaultVal
}

// GetMap returns a map from config.
func (p *ConfigParser) GetMap(key string) map[string]any {
	if val, ok := p.config[key]; ok {
		if m, ok := val.(map[string]any); ok {
			return m
		}
	}
	return nil
}

// Has returns true if the key exists in the config.
func (p *ConfigParser) Has(key string) bool {
	_, ok := p.config[key]
	return ok
}

// Unmarshal decodes the config into a struct.
func (p *ConfigParser) Unmarshal(v any) error {
	data, err := json.Marshal(p.config)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("failed to unmarshal config: %w", err)
	}
	return nil
}

// RequiredEnvVars checks that required environment variables are set.
// Returns a list of missing variables.
func RequiredEnvVars(keys ...string) []string {
	var missing []string
	for _, key := range keys {
		if os.Getenv(key) == "" {
			missing = append(missing, key)
		}
	}
	return missing
}
