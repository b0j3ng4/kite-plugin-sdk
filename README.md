# kite-plugin-sdk

Go SDK for building [Kite](https://github.com/b0j3ng4/kite) plugins. Plugins communicate over stdin/stdout using a JSON request/response protocol.

## Install

```bash
go get github.com/b0j3ng4/kite-plugin-sdk
```

## Usage

Implement a `sdk.Handler` and run the plugin loop:

```go
package main

import (
	"fmt"

	"github.com/b0j3ng4/kite-plugin-sdk"
)

func main() {
	sdk.Run(func(req sdk.Request) sdk.Response {
		switch req.Action {
		case "handshake":
			return sdk.HandleHandshake(req, nil)
		case "emit":
			// Handle emit action using req.Payload
			return sdk.ResponseOK(nil)
		default:
			return sdk.ResponseErr(fmt.Errorf("unknown action: %s", req.Action))
		}
	})
}
```

Provide a `metadata.json` next to the plugin binary (or as `<exe>.metadata.json`) so the host can discover the plugin. Use `sdk.LoadMetadata()` or `sdk.LoadPluginInfo()` for handshake responses.

## Development

```bash
make test
make lint
make fmt
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.
