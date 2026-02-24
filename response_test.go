package sdk

import (
	"errors"
	"testing"
)

func TestResponseHelpers(t *testing.T) {
	errTest := errors.New("test error")
	tests := []struct {
		name    string
		resp    Response
		wantOK  bool
		wantErr string
	}{
		{
			name:    "ResponseOK",
			resp:    ResponseOK(map[string]string{"x": "y"}),
			wantOK:  true,
			wantErr: "",
		},
		{
			name:    "ResponseErr nil",
			resp:    ResponseErr(nil),
			wantOK:  false,
			wantErr: "",
		},
		{
			name:    "ResponseErr non-nil",
			resp:    ResponseErr(errTest),
			wantOK:  false,
			wantErr: "test error",
		},
		{
			name:    "ResponseUnsupportedAction",
			resp:    ResponseUnsupportedAction("foo"),
			wantOK:  false,
			wantErr: `unsupported action "foo"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.resp.OK != tt.wantOK {
				t.Errorf("OK = %v, want %v", tt.resp.OK, tt.wantOK)
			}
			if tt.wantOK && tt.resp.Payload == nil && tt.name == "ResponseOK" {
				t.Error("ResponseOK should have payload")
			}
			if tt.resp.Error != tt.wantErr {
				t.Errorf("Error = %q, want %q", tt.resp.Error, tt.wantErr)
			}
		})
	}
}
