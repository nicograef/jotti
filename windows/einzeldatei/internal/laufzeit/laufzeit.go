// Package laufzeit stellt die Visual-C++-Laufzeit von Microsoft bereit, die Postgres braucht.
// jotti liefert sie nicht mit; fehlt sie, installiert Sicherstellen das Paket von Microsoft.
package laufzeit

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	paketName     = "VC_redist.x64.exe"
	paketURL      = "https://aka.ms/vc14/vc_redist.x64.exe"
	lizenzURL     = "https://aka.ms/VCRedistLicense"
	paketMaxBytes = 200 << 20
	// downloadTimeout lässt die rund 19 MB auch über ein langsames Handynetz zu.
	downloadTimeout = 15 * time.Minute
)

// Exit-Codes von Windows Installer, mit denen die Laufzeit trotzdem bereitsteht.
const (
	codeOK            = 0
	codeNeuereVersion = 1638
	codeNeustart      = 3010
)

// laufzeitDLLs braucht Postgres samt ICU; fehlt eine, startet initdb nicht.
var laufzeitDLLs = []string{"vcruntime140.dll", "vcruntime140_1.dll", "msvcp140.dll"}

// Installer prüft und installiert die Laufzeit.
type Installer struct {
	// Neben ist der Ordner von jotti.exe; ein Paket dort ersetzt den Download.
	Neben string
	// Arbeit ist ein eigener Ordner, in den nur Administratoren schreiben. Sicherstellen leert und löscht ihn.
	Arbeit string
	Out    io.Writer
	// Bestaetigen wartet auf Enter und liefert false, wenn der Benutzer abbricht.
	Bestaetigen func(ctx context.Context) bool

	system32 func() (string, error)
	url      string
	// sperren prüft die Signatur und hält die Datei bis zum Aufruf von freigeben unveränderlich offen.
	sperren    func(path string) (freigeben func(), err error)
	ausfuehren func(ctx context.Context, path string, args ...string) (code int, err error)
}

// New liefert den Installer für dieses Windows.
func New(neben, arbeit string, out io.Writer, bestaetigen func(ctx context.Context) bool) Installer {
	return Installer{
		Neben: neben, Arbeit: arbeit, Out: out, Bestaetigen: bestaetigen,
		system32: system32, url: paketURL, sperren: sperren, ausfuehren: ausfuehren,
	}
}

// Sicherstellen kehrt ohne Fehler zurück, wenn alle drei Laufzeit-DLLs in System32 liegen.
// Der Fehler nennt den Grund und den Weg per Download oder USB-Stick.
func (i Installer) Sicherstellen(ctx context.Context) error {
	system, err := i.system32()
	if err != nil {
		return fmt.Errorf("ermitteln des System32-Ordners: %w", err)
	}
	da, err := vorhanden(system)
	if err != nil {
		return err
	}
	if da {
		return nil
	}
	if err := i.installieren(ctx, system); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("%w\n"+
			"  So geht es weiter: jotti.exe erneut starten, sobald dieser Rechner Internet hat.\n"+
			"  Oder an einem anderen Rechner herunterladen: %s\n"+
			"  Die Datei %s per USB-Stick neben jotti.exe legen und jotti.exe erneut starten", err, paketURL, paketName)
	}
	return nil
}

func (i Installer) installieren(ctx context.Context, system string) error {
	daneben := filepath.Join(i.Neben, paketName)
	liegtDaneben, err := dateiVorhanden(daneben)
	if err != nil {
		return err
	}
	quelle := i.url
	if liegtDaneben {
		quelle = daneben
	}
	i.sage("Auf diesem Rechner fehlt die Visual-C++-Laufzeit von Microsoft.")
	i.sage("Die Datenbank von jotti braucht sie; jotti installiert sie jetzt.")
	i.sage("  Herausgeber: Microsoft Corporation")
	i.sage("  Quelle: " + quelle)
	i.sage("  Lizenzbedingungen: " + lizenzURL)
	i.sage("Enter stimmt den Lizenzbedingungen zu und installiert. Fenster schliessen bricht ab.")
	if !i.Bestaetigen(ctx) {
		return context.Canceled
	}

	if err := os.RemoveAll(i.Arbeit); err != nil {
		return err
	}
	defer os.RemoveAll(i.Arbeit) //nolint:errcheck // der nächste Lauf leert den Ordner
	if err := os.MkdirAll(i.Arbeit, 0o750); err != nil {
		return err
	}
	// Auch die Datei neben jotti.exe wird kopiert: Ihr Ordner kann jedem Benutzer offenstehen.
	paket := filepath.Join(i.Arbeit, paketName)
	if liegtDaneben {
		err = kopieren(daneben, paket)
	} else {
		i.sage("Visual-C++-Laufzeit wird heruntergeladen ...")
		err = i.laden(ctx, paket)
	}
	if err != nil {
		return err
	}
	return i.starten(ctx, paket, quelle, system)
}

// starten hält die geprüfte Datei bis zum Ende der Installation gesperrt, damit genau
// die geprüften Bytes laufen.
func (i Installer) starten(ctx context.Context, paket, quelle, system string) error {
	freigeben, err := i.sperren(paket)
	if err != nil {
		return fmt.Errorf("%s ist nicht gueltig von Microsoft signiert und wird nicht gestartet: %w", quelle, err)
	}
	defer freigeben()

	i.sage("Visual-C++-Laufzeit wird installiert ...")
	// Eine abgebrochene Installation bliebe halb im System.
	code, err := i.ausfuehren(context.WithoutCancel(ctx), paket, "/install", "/quiet", "/norestart")
	if err != nil {
		return fmt.Errorf("%s startet nicht: %w", paketName, err)
	}
	switch code {
	case codeOK, codeNeuereVersion:
	case codeNeustart:
		i.sage("Windows empfiehlt einen Neustart; jotti startet trotzdem.")
	default:
		return fmt.Errorf("%s endet mit Code %d", paketName, code)
	}
	da, err := vorhanden(system)
	if err != nil {
		return err
	}
	if !da {
		return fmt.Errorf("%s endet mit Code %d, die Laufzeit fehlt aber weiter in %s", paketName, code, system)
	}
	i.sage("Visual-C++-Laufzeit ist installiert.")
	return nil
}

func (i Installer) laden(ctx context.Context, ziel string) error {
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, i.url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("download fehlgeschlagen: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck // nur gelesen
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download fehlgeschlagen: %s antwortet mit Status %d", i.url, resp.StatusCode)
	}
	if err := schreiben(ziel, io.LimitReader(resp.Body, paketMaxBytes)); err != nil {
		return fmt.Errorf("download fehlgeschlagen: %w", err)
	}
	return nil
}

func (i Installer) sage(zeile string) {
	_, _ = fmt.Fprintln(i.Out, zeile)
}

func kopieren(quelle, ziel string) error {
	in, err := os.Open(quelle)
	if err != nil {
		return err
	}
	defer in.Close() //nolint:errcheck // nur gelesen
	return schreiben(ziel, in)
}

func schreiben(ziel string, r io.Reader) error {
	out, err := os.OpenFile(ziel, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, r); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func vorhanden(system string) (bool, error) {
	for _, dll := range laufzeitDLLs {
		da, err := dateiVorhanden(filepath.Join(system, dll))
		if err != nil || !da {
			return false, err
		}
	}
	return true, nil
}

func dateiVorhanden(path string) (bool, error) {
	_, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}
