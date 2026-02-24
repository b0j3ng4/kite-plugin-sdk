package sdk

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
)

// Handler processes a request and returns a response.
type Handler func(Request) Response

// Run starts the plugin main loop, reading requests from stdin and writing
// responses to stdout. It blocks until stdin is closed or an error occurs.
// Uses os.Stdin and os.Stdout.
func Run(handler Handler) {
	RunWithIO(os.Stdin, os.Stdout, handler)
}

// RunWithIO runs the plugin loop with the given reader and writer.
// Useful for testing with in-memory buffers.
func RunWithIO(stdin io.Reader, stdout io.Writer, handler Handler) {
	dec := json.NewDecoder(bufio.NewReader(stdin))
	enc := json.NewEncoder(stdout)
	for {
		var req Request
		if err := dec.Decode(&req); err != nil {
			return
		}
		resp := handler(req)
		_ = enc.Encode(resp)
	}
}
