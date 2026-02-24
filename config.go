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
