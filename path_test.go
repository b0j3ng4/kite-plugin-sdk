package sdk

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExpandPath(t *testing.T) {
	home := os.Getenv("HOME")
	if home == "" {
		t.Skip("HOME not set, skipping path expansion tests")
	}

	tests := []struct {
		name   string
		path   string
		env    map[string]string
		expect string
	}{
		{"tilde only", "~", nil, home},
		{"tilde slash", "~/foo", nil, filepath.Join(home, "foo")},
		{"plain path", "/absolute/path", nil, "/absolute/path"},
		{"relative path", "./rel", nil, "./rel"},
		{"env var", "$HOME/bar", nil, filepath.Join(home, "bar")},
		{"env var custom", "$TMPDIR/x", map[string]string{"TMPDIR": "/tmp"}, filepath.Join("/tmp", "x")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			got := ExpandPath(tt.path)
			if got != tt.expect {
				t.Errorf("ExpandPath(%q) = %q, want %q", tt.path, got, tt.expect)
			}
		})
	}
}
