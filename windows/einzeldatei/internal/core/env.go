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

// PostgresUser ist der Postgres-Rollenname, den EnvContent in zugangsdaten.env schreibt. Wert wie
// .env.example und scripts/init-env.sh.
const PostgresUser = "admin"

// EnvContent erzeugt den Inhalt von zugangsdaten.env mit frisch erzeugten Secrets. Die erste Zeile
// ist bewusst ein Kommentar: schreibt Notepad später ein UTF-8-BOM, landet es so
// vor dem Kommentar statt vor einem Key.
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

// MaterializeEnv schreibt zugangsdaten.env nach path, falls es sie noch nicht gibt. Eine
// vorhandene Datei wird nie überschrieben — die Secrets werden dann gar nicht erst
// erzeugt.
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
