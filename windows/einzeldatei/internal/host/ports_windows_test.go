package host

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestCheckPorts(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	program := strings.TrimSuffix(filepath.Base(exe), ".exe")
	for _, tt := range []struct {
		name, network, held, asked string
		free                       bool
	}{
		{"alle Schnittstellen, IPv4", "tcp4", "0.0.0.0", "", false},
		{"alle Schnittstellen, IPv6", "tcp6", "::", "", false},
		{"nur Loopback", "tcp4", "127.0.0.1", "", false},
		{"Loopback gegen alle Schnittstellen", "tcp4", "0.0.0.0", "127.0.0.1", false},
		{"Loopback gegen eine andere Adresse", "tcp4", "127.0.0.2", "127.0.0.1", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ln, err := (&net.ListenConfig{}).Listen(t.Context(), tt.network, net.JoinHostPort(tt.held, "0"))
			if err != nil {
				t.Fatal(err)
			}
			port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
			addr := net.JoinHostPort(tt.asked, port)
			msg := CheckPorts(t.Context(), []string{addr})
			if tt.free != (msg == "") || !tt.free && (!strings.Contains(msg, port) || !strings.Contains(msg, program)) {
				t.Errorf("CheckPorts(%s) = %q, want free = %v and otherwise the program %s", addr, msg, tt.free, program)
			}
			if err := ln.Close(); err != nil {
				t.Fatal(err)
			}
			if msg := CheckPorts(t.Context(), []string{addr}); msg != "" {
				t.Errorf("CheckPorts after Close = %q, want free", msg)
			}
		})
	}
}
