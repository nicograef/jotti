//go:build !windows

package main

import "errors"

func systemOrdner() (programFiles, programData, windir string, err error) {
	return "", "", "", errors.New("Diese Datei laeuft nur unter Windows") //nolint:staticcheck // Konsolentext
}
