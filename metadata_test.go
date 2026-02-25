package sdk

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMetadata_FromCwd(t *testing.T) {
	dir := t.TempDir()
	metaJSON := `{"name":"test","type":"emitter","formats":["dotenv"],"deterministic":true,"network":false}`
	if err := os.WriteFile(filepath.Join(dir, "metadata.json"), []byte(metaJSON), 0o644); err != nil {
		t.Fatalf("write metadata.json: %v", err)
	}
	prev, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	defer func() { _ = os.Chdir(prev) }()

	meta, err := LoadMetadata()
	if err != nil {
		t.Fatalf("LoadMetadata: %v", err)
	}
	if meta.Name != "test" || meta.Type != "emitter" {
		t.Errorf("got name=%q type=%q", meta.Name, meta.Type)
	}
}

func TestPluginInfoFromMetadata(t *testing.T) {
	tests := []struct {
		name              string
		meta              PluginMetadata
		wantErr           bool
		wantName          string
		wantType          string
		wantDeterministic bool
		wantNetwork       bool
	}{
		{
			name:              "valid emitter",
			meta:              PluginMetadata{Name: "test", Type: "emitter", Deterministic: true, Network: false},
			wantErr:           false,
			wantName:          "test",
			wantType:          "emitter",
			wantDeterministic: true,
			wantNetwork:       false,
		},
		{
			name:              "valid secret",
			meta:              PluginMetadata{Name: "vault", Type: "secret", Deterministic: false, Network: true},
			wantErr:           false,
			wantName:          "vault",
			wantType:          "secret",
			wantDeterministic: false,
			wantNetwork:       true,
		},
		{
			name:    "missing type",
			meta:    PluginMetadata{Name: "x"},
			wantErr: true,
		},
		{
			name:    "missing name",
			meta:    PluginMetadata{Type: "emitter"},
			wantErr: true,
		},
		{
			name:    "empty metadata",
			meta:    PluginMetadata{},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := PluginInfoFromMetadata(tt.meta)
			if (err != nil) != tt.wantErr {
				t.Errorf("PluginInfoFromMetadata() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}
			if info.Name != tt.wantName || info.Type != tt.wantType {
				t.Errorf("got name=%q type=%q, want name=%q type=%q", info.Name, info.Type, tt.wantName, tt.wantType)
			}
			if info.ProtocolVersion != ProtocolVersion {
				t.Errorf("got protocol_version %d", info.ProtocolVersion)
			}
			if info.Deterministic != tt.wantDeterministic || info.Network != tt.wantNetwork {
				t.Errorf("got deterministic=%v network=%v, want %v %v", info.Deterministic, info.Network, tt.wantDeterministic, tt.wantNetwork)
			}
		})
	}
}

func TestLoadPluginInfo(t *testing.T) {
	tests := []struct {
		name     string
		metaJSON string
		wantName string
		wantType string
		wantDet  bool
		wantNet  bool
	}{
		{
			name:     "secret plugin",
			metaJSON: `{"name":"test","type":"secret","schemes":["vault"],"deterministic":false,"network":true}`,
			wantName: "test",
			wantType: "secret",
			wantDet:  false,
			wantNet:  true,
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

			info, err := LoadPluginInfo()
			if err != nil {
				t.Fatalf("LoadPluginInfo: %v", err)
			}
			if info.Name != tt.wantName || info.Type != tt.wantType {
				t.Errorf("got name=%q type=%q", info.Name, info.Type)
			}
			if info.Deterministic != tt.wantDet || info.Network != tt.wantNet {
				t.Errorf("got deterministic=%v network=%v", info.Deterministic, info.Network)
			}
		})
	}
}
