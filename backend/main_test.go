package main

import "testing"

func TestParseSubcommand(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    string
		wantErr string
	}{
		{name: "no argument starts the server", args: nil, want: ""},
		{name: "known subcommand with an argument", args: []string{"admin-zuruecksetzen", "anna"}, want: "admin-zuruecksetzen"},
		{name: "typo", args: []string{"admin-zuruecksetzten"}, wantErr: `unbekannter Unterbefehl "admin-zuruecksetzten"`},
		{name: "empty name", args: []string{""}, wantErr: `unbekannter Unterbefehl ""`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseSubcommand(tt.args)
			if got != tt.want {
				t.Errorf("expected subcommand %q, got %q", tt.want, got)
			}
			gotErr := ""
			if err != nil {
				gotErr = err.Error()
			}
			if gotErr != tt.wantErr {
				t.Errorf("expected error %q, got %q", tt.wantErr, gotErr)
			}
		})
	}
}
