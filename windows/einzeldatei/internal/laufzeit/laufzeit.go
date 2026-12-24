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
	// downloadTimeout gilt je Versuch und lässt die rund 19 MB auch mit 0,5 Mbit/s zu.
	downloadTimeout  = 5 * time.Minute
	downloadVersuche = 3
)

// Exit-Codes von Windows Installer, mit denen die Laufzeit trotzdem bereitsteht.
const (
	codeOK            = 0
	codeNeuereVersion = 1638
	codeNeustart      = 3010
)

// errSignatur trennt eine abgelehnte Signatur von einer Datei, die sich nicht öffnen lässt.
var errSignatur = errors.New("signatur abgelehnt")

// ErrUnklar heißt: Windows verriet nicht, ob die Laufzeit da ist; installiert wurde nichts.
var ErrUnklar = errors.New("Windows sagt nicht, ob Visual C++ von Microsoft installiert ist") //nolint:staticcheck // Konsolentext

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
	pause    time.Duration // zwischen zwei Download-Versuchen
	// sperren prüft die Signatur (Fehler: errSignatur) und hält die Datei bis zum Aufruf von freigeben unveränderlich offen.
	sperren    func(path string) (freigeben func(), err error)
	ausfuehren func(ctx context.Context, path string, args ...string) (code int, err error)
}

// New liefert den Installer für dieses Windows.
func New(neben, arbeit string, out io.Writer, bestaetigen func(ctx context.Context) bool) Installer {
	return Installer{
		Neben: neben, Arbeit: arbeit, Out: out, Bestaetigen: bestaetigen,
		system32: system32, url: paketURL, pause: 5 * time.Second, sperren: sperren, ausfuehren: ausfuehren,
	}
}

// Sicherstellen kehrt ohne Fehler zurück, wenn alle drei Laufzeit-DLLs in System32 liegen.
// Der Fehler nennt den Grund und den Weg per Download oder USB-Stick, ErrUnklar nur den Grund.
func (i Installer) Sicherstellen(ctx context.Context) error {
	system, err := i.system32()
	if err != nil {
		return fmt.Errorf("%w: ermitteln des System32-Ordners: %w", ErrUnklar, err)
	}
	da, err := vorhanden(system)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnklar, err)
	}
	if da {
		return nil
	}
	daneben := filepath.Join(i.Neben, paketName)
	liegtDaneben, err := dateiVorhanden(daneben)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnklar, err)
	}
	quelle := i.url
	if liegtDaneben {
		quelle = daneben
	}
	err = i.installieren(ctx, system, quelle, liegtDaneben)
	switch {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		return ctx.Err()
	case liegtDaneben:
		// Der nächste Start nähme sonst wieder dieselbe Datei.
		return fmt.Errorf("  So geht es weiter: Diese Datei loeschen und jotti.exe mit Internet erneut starten:\n"+
			"  %s\n"+
			"  Ohne Internet: Die Datei durch einen frischen Download von einem anderen Rechner ersetzen,\n"+
			"  etwa per USB-Stick: %s\n"+
			"  Ursache: %w", daneben, paketURL, err)
	default:
		return fmt.Errorf("  So geht es weiter: jotti.exe erneut starten, sobald dieser Rechner Internet hat.\n"+
			"  Oder an einem anderen Rechner herunterladen: %s\n"+
			"  Die Datei %s per USB-Stick neben jotti.exe legen und jotti.exe erneut starten.\n"+
			"  Ursache: %w", paketURL, paketName, err)
	}
}

func (i Installer) installieren(ctx context.Context, system, quelle string, liegtDaneben bool) error {
	i.sage("Auf diesem Rechner fehlt Visual C++, ein Paket von Microsoft.")
	i.sage("Die Datenbank von jotti braucht es; jotti installiert es jetzt.")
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
	var err error
	if liegtDaneben {
		err = kopieren(quelle, paket)
	} else {
		err = i.herunterladen(ctx, paket)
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
	if err != nil && !errors.Is(err, errSignatur) {
		return fmt.Errorf("%s laesst sich nicht oeffnen: %w", paket, err)
	}
	if err != nil {
		return fmt.Errorf("%s ist nicht gueltig von Microsoft signiert und wird nicht gestartet: %w", quelle, err)
	}
	defer freigeben()

	i.sage("Visual C++ wird installiert ...")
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
		return fmt.Errorf("%s endet mit Code %d, Visual C++ fehlt aber weiter in %s", paketName, code, system)
	}
	i.sage("Visual C++ ist installiert.")
	return nil
}

func (i Installer) herunterladen(ctx context.Context, ziel string) error {
	i.sage("Visual C++ wird heruntergeladen (rund 19 MB, bei langsamem Internet einige Minuten) ...")
	for versuch := 1; ; versuch++ {
		err := i.laden(ctx, ziel)
		if err == nil {
			return nil
		}
		if versuch == downloadVersuche {
			return fmt.Errorf("download fehlgeschlagen: %w", err)
		}
		i.sage(fmt.Sprintf("Versuch %d von %d fehlgeschlagen (%v), neuer Versuch ...", versuch, downloadVersuche, err))
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(i.pause):
		}
	}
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
		return err
	}
	defer resp.Body.Close() //nolint:errcheck // nur gelesen
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s antwortet mit Status %d", i.url, resp.StatusCode)
	}
	return schreiben(ziel, io.LimitReader(resp.Body, paketMaxBytes))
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
	out, err := os.OpenFile(ziel, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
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
