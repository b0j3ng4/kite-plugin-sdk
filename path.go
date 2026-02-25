package sdk

import (
	"os"
	"strings"
)

// ExpandPath expands ~ and ~/ to $HOME, then applies os.ExpandEnv to the path.
// Useful for resolving paths from plugin config or refs (e.g., file://, token_path).
func ExpandPath(path string) string {
	if path == "~" {
		path = "$HOME"
	} else if strings.HasPrefix(path, "~/") {
		path = "$HOME" + path[1:]
	}
	return os.ExpandEnv(path)
}
