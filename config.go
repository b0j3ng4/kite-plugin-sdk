package sdk

import (
	"fmt"
	"strings"
)

// GetConfigString returns a trimmed string value for key from the plugin config map.
// nil-safe; returns empty string if cfg is nil or key is missing.
func GetConfigString(cfg map[string]any, key string) string {
	if cfg == nil {
		return ""
	}
	v := cfg[key]
	if v == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(v))
}

// GetConfigInt returns an int value for key from the plugin config map.
// Handles int, int64, and float64 (from JSON unmarshaling). Returns 0 if cfg is nil,
// key is missing, or value is not a numeric type.
func GetConfigInt(cfg map[string]any, key string) int {
	if cfg == nil {
		return 0
	}
	v := cfg[key]
	if v == nil {
		return 0
	}
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}

// GetConfigBool returns a bool value for key from the plugin config map.
// Handles bool and string "true"/"false" (case-insensitive). Returns false if cfg
// is nil, key is missing, or value is not bool or a recognized string.
func GetConfigBool(cfg map[string]any, key string) bool {
	if cfg == nil {
		return false
	}
	v := cfg[key]
	if v == nil {
		return false
	}
	switch b := v.(type) {
	case bool:
		return b
	case string:
		return strings.EqualFold(strings.TrimSpace(b), "true")
	default:
		return false
	}
}

// GetConfigStringSlice returns a []string for key from the plugin config map.
// Expects cfg[key] to be []any (e.g., from JSON array). Non-string elements are
// skipped. Returns nil if cfg is nil, key is missing, or value is not a slice.
func GetConfigStringSlice(cfg map[string]any, key string) []string {
	if cfg == nil {
		return nil
	}
	v := cfg[key]
	if v == nil {
		return nil
	}
	arr, ok := v.([]any)
	if !ok || len(arr) == 0 {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, e := range arr {
		if s, ok := e.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}
