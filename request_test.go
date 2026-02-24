package sdk

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHandleHandshake(t *testing.T) {
	tests := []struct {
		name       string
		metaJSON   string
		wantOK     bool
		wantName   string
	}{
		{
			name:     "success",
			metaJSON: `{"name":"test","type":"secret","schemes":["vault"],"deterministic":false,"network":true}`,
			wantOK:   true,
			wantName: "test",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "metadata.json"), []byte(tt.metaJSON), 0o644); err != nil {
				t.Fatalf("write metadata: %v", err)
			}
			prev, _ := os.Getwd()
			_ = os.Chdir(dir)
			defer func() { _ = os.Chdir(prev) }()

			resp := HandleHandshake(Request{}, nil)
			if resp.OK != tt.wantOK {
				t.Errorf("OK = %v, want %v", resp.OK, tt.wantOK)
				return
			}
			if !tt.wantOK {
				return
			}
			payload, ok := resp.Payload.(map[string]any)
			if !ok {
				t.Fatalf("payload type %T", resp.Payload)
			}
			plugin, ok := payload["plugin"].(PluginInfo)
			if !ok {
				t.Fatalf("plugin type %T", payload["plugin"])
			}
			if plugin.Name != tt.wantName {
				t.Errorf("plugin name = %q, want %q", plugin.Name, tt.wantName)
			}
		})
	}
}
