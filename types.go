package sdk

import "encoding/json"

// ProtocolVersion is the current plugin protocol version.
const ProtocolVersion = 1

// Request is the JSON envelope for plugin requests.
type Request struct {
	Action  string          `json:"action"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Response is the JSON envelope for plugin responses.
type Response struct {
	OK      bool   `json:"ok"`
	Payload any    `json:"payload,omitempty"`
	Error   string `json:"error,omitempty"`
}

// PluginInfo is returned in the handshake response.
type PluginInfo struct {
	Name            string `json:"name"`
	Type            string `json:"type"`
	ProtocolVersion int    `json:"protocol_version"`
	Deterministic   bool   `json:"deterministic"`
	Network         bool   `json:"network"`
}

// PluginMetadata is the structure of metadata.json.
type PluginMetadata struct {
	Name          string   `json:"name"`
	Type          string   `json:"type"`
	Formats       []string `json:"formats,omitempty"`
	Schemes       []string `json:"schemes,omitempty"`
	Deterministic bool     `json:"deterministic"`
	Network       bool     `json:"network"`
}

// Context is passed to plugins in action payloads (command, working dir, config).
type Context struct {
	Command    string         `json:"command"`
	WorkingDir string         `json:"working_dir,omitempty"`
	Config     map[string]any `json:"config,omitempty"`
}

// Value represents an IR value in the plugin protocol.
type Value struct {
	Kind      string         `json:"kind"`
	String    *string        `json:"string,omitempty"`
	Number    *float64       `json:"number,omitempty"`
	Bool      *bool          `json:"bool,omitempty"`
	Sensitive bool           `json:"sensitive,omitempty"`
	Type      string         `json:"type,omitempty"`
	Fields    []Field        `json:"fields,omitempty"`
	Elements  []Value        `json:"elements,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// Field is a key-value pair in an object Value.
type Field struct {
	Key   string `json:"key"`
	Value Value  `json:"value"`
}

// Output is an output IR value passed to emitter plugins.
type Output struct {
	Name        string `json:"name"`
	Format      string `json:"format"`
	Value       Value  `json:"value"`
	Destination string `json:"destination,omitempty"`
}

// SecretPayload is the payload for the "secret" action.
type SecretPayload struct {
	Ref     string  `json:"ref"`
	Context Context `json:"context"`
}
