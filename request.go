package sdk

// ResponseHandshakeOk returns the plugin info.
func ResponseHandshakeOk(info PluginInfo) Response {
	return ResponseOK(map[string]any{"plugin": info})
}

// HandleHandshake handles the handshake request.
func HandleHandshake(_ Request, extra map[string]any) Response {
	info, err := LoadPluginInfo()
	if err != nil {
		return ResponseErr(err)
	}
	return ResponseHandshakeOk(info)
}
