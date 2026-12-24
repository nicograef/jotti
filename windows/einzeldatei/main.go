// Command jotti ist die Windows-Einzeldatei: Postgres, Migrationen, Backend, Caddy mit der App,
// Status-Seite und Relay laufen als Windows-Dienst aus diesem einen Programm. Der Doppelklick
// ohne Argument öffnet die Konsole, die den Dienst einrichtet und steuert.
package main

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"syscall"

	"github.com/nicograef/jotti/windows/einzeldatei/assets"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/core"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/host"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/logfile"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/service"
)

// version wird beim Build per -ldflags "-X main.version=vX.Y.Z" gesetzt.
var version = "dev"

const (
	logMaxBytes = 5 << 20
	logDateien  = 3
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == service.Argument {
		if err := dienst(); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		return
	}

	// Schließen des Konsolenfensters kommt unter Windows als SIGTERM an.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	// Das Backend loggt JSON-Zeilen; in der Konsole stehen nur ihre eigenen Texte.
	slog.SetDefault(slog.New(slog.DiscardHandler))
	ein := liesEingaben(os.Stdin)
	code := 0
	if err := konsole(ctx, ein); err != nil {
		code = 1
		fmt.Println()
		zeigeFehler(err)
		// Ein per Doppelklick geöffnetes Fenster schließt beim Exit; die Meldung bleibt bis Enter lesbar.
		fmt.Println("\nEnter schliesst dieses Fenster.")
		ein.Zeile(ctx)
	}
	stop()
	os.Exit(code)
}

// pfade liefert die Pfade der Version v; das Datenverzeichnis teilen sich alle.
func pfade(v string) (layout.Paths, error) {
	programFiles, programData, _, err := systemOrdner()
	if err != nil {
		return layout.Paths{}, err
	}
	dataDir := core.StateDir(runtime.GOOS, programData, "")
	return layout.NewPaths(programFiles, dataDir, v), nil
}

func dienstSID() string {
	return core.ServiceSID(service.Name)
}

// dienst ist der Prozess, den Windows als Dienst startet.
func dienst() error {
	paths, err := pfade(version)
	if err != nil {
		return err
	}
	migrations, err := fs.Sub(assets.FS, "files/migrations")
	if err != nil {
		return err
	}
	stack := service.Stack{
		Paths:      paths,
		Version:    version,
		Migrations: migrations,
		PrepareDir: func(dir string) error { return host.PreparePrivateDir(dir, dienstSID()) },
	}
	return service.Run(func(ctx context.Context) error {
		// Ein Dienst hat kein stderr; ein Absturz der Laufzeit landet deshalb in einer eigenen Datei.
		if absturz, err := os.OpenFile(filepath.Join(paths.Logs, "absturz.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
			_ = debug.SetCrashOutput(absturz, debug.CrashOptions{})
			_ = absturz.Close()
		}
		log := logfile.New(paths.Logs, logMaxBytes, logDateien)
		slog.SetDefault(slog.New(slog.NewJSONHandler(log, nil)))
		slog.Info(startmarke, "version", version)
		if _, err := os.Stat(filepath.Join(paths.Logs, logfile.Name)); err != nil {
			return service.ErrOhneLog
		}
		return stack.Run(ctx)
	})
}
