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

func TestGetConfigInt(t *testing.T) {
	tests := []struct {
		name   string
		cfg    map[string]any
		key    string
		expect int
	}{
		{"nil cfg", nil, "x", 0},
		{"missing key", map[string]any{"a": 1}, "x", 0},
		{"int value", map[string]any{"n": 42}, "n", 42},
		{"int64 value", map[string]any{"n": int64(100)}, "n", 100},
		{"float64 value", map[string]any{"n": 3.14}, "n", 3},
		{"string value", map[string]any{"n": "42"}, "n", 0},
		{"nil value", map[string]any{"n": nil}, "n", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetConfigInt(tt.cfg, tt.key)
			if got != tt.expect {
				t.Errorf("GetConfigInt(%v, %q) = %d, want %d", tt.cfg, tt.key, got, tt.expect)
			}
		})
	}
}

func TestGetConfigBool(t *testing.T) {
	tests := []struct {
		name   string
		cfg    map[string]any
		key    string
		expect bool
	}{
		{"nil cfg", nil, "x", false},
		{"missing key", map[string]any{"a": true}, "x", false},
		{"bool true", map[string]any{"b": true}, "b", true},
		{"bool false", map[string]any{"b": false}, "b", false},
		{"string true", map[string]any{"b": "true"}, "b", true},
		{"string TRUE", map[string]any{"b": "TRUE"}, "b", true},
		{"string false", map[string]any{"b": "false"}, "b", false},
		{"string invalid", map[string]any{"b": "maybe"}, "b", false},
		{"nil value", map[string]any{"b": nil}, "b", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetConfigBool(tt.cfg, tt.key)
			if got != tt.expect {
				t.Errorf("GetConfigBool(%v, %q) = %v, want %v", tt.cfg, tt.key, got, tt.expect)
			}
		})
	}
}

func TestGetConfigStringSlice(t *testing.T) {
	tests := []struct {
		name   string
		cfg    map[string]any
		key    string
		expect []string
	}{
		{"nil cfg", nil, "x", nil},
		{"missing key", map[string]any{"a": []any{"x"}}, "x", nil},
		{"valid slice", map[string]any{"p": []any{"a", "b", "c"}}, "p", []string{"a", "b", "c"}},
		{"skips non-strings", map[string]any{"p": []any{"a", 42, "b", nil, "c"}}, "p", []string{"a", "b", "c"}},
		{"skips empty strings", map[string]any{"p": []any{"a", "", "b"}}, "p", []string{"a", "b"}},
		{"not slice", map[string]any{"p": "string"}, "p", nil},
		{"empty slice", map[string]any{"p": []any{}}, "p", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetConfigStringSlice(tt.cfg, tt.key)
			if len(got) != len(tt.expect) {
				t.Errorf("GetConfigStringSlice(%v, %q) = %v, want %v", tt.cfg, tt.key, got, tt.expect)
				return
			}
			for i := range got {
				if got[i] != tt.expect[i] {
					t.Errorf("GetConfigStringSlice(%v, %q)[%d] = %q, want %q", tt.cfg, tt.key, i, got[i], tt.expect[i])
				}
			}
		})
	}
}
