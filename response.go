package sdk

import "fmt"

// ResponseOK builds a successful response with the given payload.
func ResponseOK(payload any) Response {
	return Response{OK: true, Payload: payload}
}

// ResponseErr builds an error response.
func ResponseErr(err error) Response {
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	return Response{OK: false, Error: msg}
}

// ResponseUnsupportedAction builds a response for unsupported actions.
func ResponseUnsupportedAction(action string) Response {
	return Response{OK: false, Error: fmt.Sprintf("unsupported action %q", action)}
}
