package core

import (
	"path/filepath"
	"strings"
)

// StateDir liefert das Datenverzeichnis, unter Windows %PROGRAMDATA%\jotti, sonst fallback.
func StateDir(goos, programData, fallback string) string {
	if goos == "windows" && programData != "" {
		return filepath.Join(programData, "jotti")
	}
	return fallback
}

// PostgresUser hat denselben Wert wie in .env.example und scripts/init-env.sh.
const PostgresUser = "admin"

// EnvContent beginnt bewusst mit einem Kommentar: Ein UTF-8-BOM, das Notepad später schreibt, landet so
// nicht vor einem Key.
func EnvContent() string {
	lines := []string{
		"# Diese Datei wurde automatisch von jotti erzeugt. Hier muss nichts geaendert werden.",
		"POSTGRES_USER=" + PostgresUser,
		"POSTGRES_PASSWORD=" + GenerateSecret(),
		"JWT_SECRET=" + GenerateSecret(),
		"RELAY_AUTH_TOKEN=" + GenerateSecret(),
		"",
	}
	return strings.Join(lines, "\n")
}

// MaterializeEnv schreibt zugangsdaten.env nach path; eine vorhandene Datei überschreibt es nie.
func MaterializeEnv(path string, exists func(string) (bool, error), write func(string, []byte) error) (created bool, err error) {
	present, err := exists(path)
	if err != nil {
		return false, err
	}
	if present {
		return false, nil
	}
	if err := write(path, []byte(EnvContent())); err != nil {
		return false, err
	}
	return true, nil
}
