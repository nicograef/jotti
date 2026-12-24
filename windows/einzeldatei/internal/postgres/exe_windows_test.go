package postgres

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFremd(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		pid  int
		bin  string
		want bool
	}{
		"eigener Programmordner": {os.Getpid(), filepath.Dir(exe), false},
		"anderer Programmordner": {os.Getpid(), filepath.Join(t.TempDir(), "v1.0.0", "postgres", "bin"), true},
		"PID ohne Prozess":       {0, filepath.Dir(exe), true},
	} {
		if got := fremd(tc.pid, tc.bin); got != tc.want {
			t.Errorf("%s: got %t, want %t", name, got, tc.want)
		}
	}
}
