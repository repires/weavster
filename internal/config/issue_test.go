package config

import (
	"strings"
	"testing"
)

func TestSettingsNumberKey(t *testing.T) {
	tests := []struct {
		name string
		doc  string
		want string
	}{
		{
			name: "settings with number key under s",
			doc:  "settings:\n  s: {123: x}\n",
			want: "settings.s: not JSON-compatible",
		},
		{
			name: "settings with bool key under s",
			doc:  "settings:\n  s: {true: x}\n",
			want: "settings.s: not JSON-compatible",
		},
	}

	for _, tt := range tests {
		if err := Validate([]byte(tt.doc)); err != nil {
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("%s: got error containing %q, want %q", tt.name, err.Error(), tt.want)
			}
		} else {
			t.Errorf("%s: expected error, got nil", tt.name)
		}
	}
}

func TestFlowNotJSONCompatible(t *testing.T) {
	tests := []struct {
		name string
		doc  string
		want string
	}{
		{
			name: "flow with non-string name",
			doc:  "flows:\n  a: {name: {key: x}}\n",
		want: "cannot unmarshal object into Go struct field Flow.name of type string",
		},
	}

	for _, tt := range tests {
		if err := Validate([]byte(tt.doc)); err == nil {
			t.Errorf("%s: expected error, got nil", tt.name)
		} else if !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: got error containing %q, want %q", tt.name, err.Error(), tt.want)
		}
	}
}
