package sdk

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// LoadMetadata reads plugin metadata from the executable sidecar or ./metadata.json.
// Lookup order: <exe>.metadata.json, then ./metadata.json.
func LoadMetadata() (PluginMetadata, error) {
	if exe, err := os.Executable(); err == nil && exe != "" {
		if b, err := os.ReadFile(exe + ".metadata.json"); err == nil {
			return decodeMetadata(b)
		}
	}
	if b, err := os.ReadFile(filepath.Join(".", "metadata.json")); err == nil {
		return decodeMetadata(b)
	}
	return PluginMetadata{}, fmt.Errorf("metadata.json not found (expected next to executable as <exe>.metadata.json)")
}

func decodeMetadata(b []byte) (PluginMetadata, error) {
	var meta PluginMetadata
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&meta); err != nil {
		return PluginMetadata{}, fmt.Errorf("parse metadata.json: %w", err)
	}
	return meta, nil
}

// PluginInfoFromMetadata validates metadata and builds PluginInfo for handshake.
func PluginInfoFromMetadata(meta PluginMetadata) (PluginInfo, error) {
	if meta.Name == "" || meta.Type == "" {
		return PluginInfo{}, fmt.Errorf("invalid metadata: missing name/type")
	}
	return PluginInfo{
		Name:            meta.Name,
		Type:            meta.Type,
		ProtocolVersion: ProtocolVersion,
		Deterministic:   meta.Deterministic,
		Network:         meta.Network,
	}, nil
}

// LoadPluginInfo loads metadata and returns PluginInfo for handshake.
func LoadPluginInfo() (PluginInfo, error) {
	meta, err := LoadMetadata()
	if err != nil {
		return PluginInfo{}, err
	}
	return PluginInfoFromMetadata(meta)
}
