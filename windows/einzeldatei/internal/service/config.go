package service

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/nicograef/jotti/backend/config"
	dbpkg "github.com/nicograef/jotti/backend/db"
)

// Feste Loopback-Ports unterhalb des dynamischen Portbereichs von Windows (ab 49152).
const (
	Loopback     = "127.0.0.1"
	BackendPort  = 13000
	PostgresPort = 15432
	StatusPort   = 8484
	databaseName = "jotti"
)

// LoadConfig liest die Zugangsdaten aus zugangsdaten.env und ergänzt die festen Werte der Einzeldatei.
func LoadConfig(envPath string) (config.Config, error) {
	env, err := readEnv(envPath)
	if err != nil {
		return config.Config{}, fmt.Errorf("konfiguration nicht lesbar: %w", err)
	}
	cfg := config.Config{
		ListenHost:     Loopback,
		Port:           BackendPort,
		JWTSecret:      env["JWT_SECRET"],
		RelayToken:     env["RELAY_AUTH_TOKEN"],
		FiskalyBaseURL: config.DefaultFiskalyBaseURL,
		RelayImProzess: true,
	}
	cfg.Postgres.Host = Loopback
	cfg.Postgres.Port = PostgresPort
	cfg.Postgres.User = env["POSTGRES_USER"]
	cfg.Postgres.Password = env["POSTGRES_PASSWORD"]
	cfg.Postgres.DBName = databaseName
	if err := config.ValidateSecrets(cfg); err != nil {
		return config.Config{}, fmt.Errorf("konfiguration %s ungueltig: %w", envPath, err)
	}
	return cfg, nil
}

// ConnString verbindet mit der Datenbank dbname im eingebetteten Postgres.
func ConnString(cfg config.Config, dbname string) string {
	pg := cfg.Postgres
	return dbpkg.ConnString(pg.Host, strconv.Itoa(pg.Port), pg.User, pg.Password, dbname)
}

// readEnv liest KEY=VALUE-Zeilen; Kommentare, Leerzeilen und ein UTF-8-BOM zählen nicht.
func readEnv(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	env := map[string]string{}
	for line := range strings.Lines(strings.TrimPrefix(string(data), "\xef\xbb\xbf")) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		env[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	return env, nil
}
