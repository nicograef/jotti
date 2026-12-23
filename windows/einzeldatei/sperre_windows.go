package main

import (
	"errors"

	"golang.org/x/sys/windows"
)

// sperreKonsole meldet false, wenn schon eine Konsole offen ist. Windows gibt die Sperre frei,
// sobald der Prozess endet, auch nach einem Absturz.
func sperreKonsole() (bool, error) {
	name, err := windows.UTF16PtrFromString(`Global\jotti-konsole`)
	if err != nil {
		return false, err
	}
	sperre, err := windows.CreateMutex(nil, false, name)
	switch {
	case errors.Is(err, windows.ERROR_ALREADY_EXISTS):
		// Dieses Fenster bleibt bis Enter offen und hielte die Sperre sonst länger als das erste.
		return false, windows.CloseHandle(sperre)
	case errors.Is(err, windows.ERROR_ACCESS_DENIED):
		return false, nil
	case err != nil:
		return false, err
	}
	return true, nil
}
