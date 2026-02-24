package sdk

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunWithIO(t *testing.T) {
	tests := []struct {
		name            string
		action          string
		payload         json.RawMessage
		setupMetadata   string
		wantOK          bool
		wantErrContains string
	}{
		{
			name:            "handshake",
			action:          "handshake",
			payload:         json.RawMessage(`{}`),
			setupMetadata:   `{"name":"test","type":"emitter","deterministic":true,"network":false}`,
			wantOK:          true,
			wantErrContains: "",
		},
		{
			name:            "unsupported action",
			action:          "unknown",
			payload:         nil,
			wantOK:          false,
			wantErrContains: "unsupported action",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setupMetadata != "" {
				dir := t.TempDir()
				if err := os.WriteFile(filepath.Join(dir, "metadata.json"), []byte(tt.setupMetadata), 0o644); err != nil {
					t.Fatalf("write metadata: %v", err)
				}
				prev, _ := os.Getwd()
				_ = os.Chdir(dir)
				defer func() { _ = os.Chdir(prev) }()
			}

			req := Request{Action: tt.action, Payload: tt.payload}
			reqBytes, _ := json.Marshal(req)
			stdin := bytes.NewReader(append(reqBytes, '\n'))
			stdout := &bytes.Buffer{}

			RunWithIO(stdin, stdout, func(r Request) Response {
				if r.Action != "handshake" {
					return ResponseUnsupportedAction(r.Action)
				}
				info, err := LoadPluginInfo()
				if err != nil {
					return ResponseErr(err)
				}
				return ResponseOK(map[string]any{"plugin": info})
			})

			var resp Response
			if err := json.Unmarshal(stdout.Bytes(), &resp); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if resp.OK != tt.wantOK {
				t.Errorf("OK = %v, want %v", resp.OK, tt.wantOK)
			}
			if tt.wantErrContains != "" && !strings.Contains(resp.Error, tt.wantErrContains) {
				t.Errorf("Error = %q, want substring %q", resp.Error, tt.wantErrContains)
			}
		})
	}
}
