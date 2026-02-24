package sdk

import (
	"testing"
)

func TestGetConfigString(t *testing.T) {
	tests := []struct {
		name   string
		cfg    map[string]any
		key    string
		expect string
	}{
		{"nil cfg", nil, "x", ""},
		{"missing key", map[string]any{"a": "b"}, "x", ""},
		{"string value", map[string]any{"key": "val"}, "key", "val"},
		{"number value", map[string]any{"n": 42}, "n", "42"},
		{"trimmed", map[string]any{"k": "  x  "}, "k", "x"},
		{"nil value", map[string]any{"k": nil}, "k", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetConfigString(tt.cfg, tt.key)
			if got != tt.expect {
				t.Errorf("GetConfigString(%v, %q) = %q, want %q", tt.cfg, tt.key, got, tt.expect)
			}
		})
	}
}
