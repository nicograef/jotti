package dsfinvkpruefung

import (
	"flag"
	"fmt"
	"io"
	"os"
)

const (
	endeBefundfrei = 0
	endeBefund     = 1
	endeFehler     = 2
)

// Befehl runs `jotti dsfinvk-pruefen` and returns its exit code: 0 without findings,
// 1 with findings, 2 on wrong usage or an unreadable ZIP.
func Befehl(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("dsfinvk-pruefen", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Aufruf: jotti dsfinvk-pruefen [-ohne-tse] [-signaturen] <Datei|->")
		flags.PrintDefaults()
	}
	ohneTSE := flags.Bool("ohne-tse", false, "fehlende TSE-Stammdaten nicht melden, für Kassen ohne eingerichtete TSE")
	mitSignaturen := flags.Bool("signaturen", false, "jede TSE-Signatur kryptografisch prüfen")
	if err := flags.Parse(args); err != nil {
		return endeFehler
	}
	if flags.NArg() != 1 {
		flags.Usage()
		return endeFehler
	}

	archiv, err := leseArchiv(flags.Arg(0), stdin)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Export nicht lesbar: %v\n", err)
		return endeFehler
	}
	befunde, err := PruefenBytes(archiv)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Export nicht lesbar: %v\n", err)
		return endeFehler
	}

	var signaturen SignaturErgebnis
	if *mitSignaturen {
		if signaturen, err = PruefeSignaturen(archiv); err != nil {
			_, _ = fmt.Fprintf(stderr, "Export nicht lesbar: %v\n", err)
			return endeFehler
		}
		befunde = append(befunde, signaturen.Befunde...)
	}

	anzahl := 0
	for _, b := range befunde {
		if *ohneTSE && b.Regel == regelTSEStammdaten {
			continue
		}
		anzahl++
		_, _ = fmt.Fprintln(stdout, b)
	}
	if *mitSignaturen {
		_, _ = fmt.Fprintf(stdout, "Signaturen: %d gültig, %d nicht prüfbar, %d ohne Signatur\n",
			signaturen.Gueltig, signaturen.NichtPruefbar, signaturen.OhneSignatur)
	}
	_, _ = fmt.Fprintf(stdout, "Befunde: %d\n", anzahl)
	if anzahl > 0 {
		return endeBefund
	}
	return endeBefundfrei
}

func leseArchiv(pfad string, stdin io.Reader) ([]byte, error) {
	if pfad == "-" {
		return leseHoechstens(stdin, maxInhalt)
	}
	datei, err := os.Open(pfad) //nolint:gosec // the operator names the file to check
	if err != nil {
		return nil, err
	}
	defer datei.Close() //nolint:errcheck // read-only
	return leseHoechstens(datei, maxInhalt)
}
