package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/nicograef/jotti/backend/app"
	"github.com/nicograef/jotti/backend/bootstrap"
	"github.com/nicograef/jotti/backend/config"
	dbpkg "github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/dsfinvkpruefung"
	"github.com/nicograef/jotti/backend/internal/logging"
	"github.com/nicograef/jotti/backend/repository/user_repo"
	"github.com/nicograef/jotti/backend/seed"
)

// version wird per ldflags einkompiliert (-X main.version=<tag>).
var version = "dev"

// befehle maps each subcommand that needs the database to its function; without a subcommand the server starts.
var befehle = map[string]func(db *sql.DB, args []string){
	"admin-zuruecksetzen": adminZuruecksetzen,
	"seed":                seedBefehl,
}

func main() {
	// Runs before config.Load: the checker needs neither environment nor database.
	if len(os.Args) > 1 && os.Args[1] == "dsfinvk-pruefen" {
		os.Exit(dsfinvkpruefung.Befehl(os.Args[2:], os.Stdin, os.Stdout, os.Stderr))
	}

	slog.SetDefault(logging.New(os.Stdout))

	subcommand, err := parseSubcommand(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "FEHLER:", err)
		os.Exit(2)
	}
	if subcommand == "admin-zuruecksetzen" {
		// A volunteer reads this console: only the result and failures belong there.
		slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn})))
	}

	cfg := config.Load()

	psqlconn := dbpkg.ConnString(cfg.Postgres.Host, strconv.Itoa(cfg.Postgres.Port), cfg.Postgres.User, cfg.Postgres.Password, cfg.Postgres.DBName)

	db, err := dbpkg.Open(context.Background(), psqlconn)
	if err != nil {
		fatal("Failed to connect to Postgres", "error", err)
	}

	slog.Info("Connected to database")

	if subcommand != "" {
		befehle[subcommand](db, os.Args[2:])
		return
	}

	if err := run(cfg, db); err != nil {
		fatal("Application error", "error", err)
	}
}

// parseSubcommand rejects an unknown name: falling through would start a second server on the live database.
func parseSubcommand(args []string) (string, error) {
	if len(args) == 0 {
		return "", nil
	}
	if _, ok := befehle[args[0]]; !ok {
		return "", fmt.Errorf("unbekannter Unterbefehl %q", args[0])
	}
	return args[0], nil
}

func run(cfg config.Config, db *sql.DB) error {
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("Failed to close database connection", "error", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	return app.Serve(ctx, cfg, db, version)
}

func seedBefehl(db *sql.DB, _ []string) {
	if !seed.AllowedByEnv(os.Getenv) {
		fatal(fmt.Sprintf("seed refused: set %s=1 to allow demo seeding (never do this in production)", seed.AllowSeedEnv))
	}
	if err := seedDemodaten(db); err != nil {
		fatal("Failed to seed demo data", "error", err)
	}
}

func seedDemodaten(db *sql.DB) error {
	defer func() {
		if err := db.Close(); err != nil {
			slog.Error("Failed to close database connection", "error", err)
		}
	}()

	slog.Info("Seeding demo data...")

	if err := seed.Run(context.Background(), db); err != nil {
		return fmt.Errorf("seed demo data: %w", err)
	}

	slog.Info("Demo data seeded successfully")
	return nil
}

// adminZuruecksetzen writes to the console only: the one-time password must not reach the log.
func adminZuruecksetzen(db *sql.DB, args []string) {
	username := ""
	if len(args) > 0 {
		username = args[0]
	}
	name, code, err := bootstrap.ResetAdmin(context.Background(), user_repo.NewRepository(db), username)
	if err != nil {
		fmt.Fprintln(os.Stderr, "FEHLER:", err)
		os.Exit(1)
	}
	fmt.Printf("Benutzername:   %s\nEinmalpasswort: %s\n", name, code)
}

func fatal(msg string, args ...any) {
	slog.Error(msg, args...)
	os.Exit(1)
}
