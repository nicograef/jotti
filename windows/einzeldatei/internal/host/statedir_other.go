//go:build !windows

package host

import (
	"fmt"
	"os"
)

// Diese Fassungen dienen dem Linux-Dev-Lauf; die Zugriffsrechte von Windows setzt statedir_windows.go.
func PrepareStateDir(dir, _, _ string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("%s konnte nicht angelegt werden: %w", dir, err)
	}
	return nil
}

func PreparePrivateDir(dir, _ string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("%s konnte nicht angelegt werden: %w", dir, err)
	}
	return nil
}

func PrepareProgramDir(dir, _ string) error {
	return os.MkdirAll(dir, 0o750)
}

func requireOwner(string, string) error { return nil }

func foreignOwner(string, string) (bool, error) { return false, nil }
