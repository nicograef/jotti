package dsfinvkpruefung

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBefehl(t *testing.T) {
	befundfrei := baueZip(t, gutesInhaltArchiv())
	ohneTSE := baueZip(t, ersetze(gutesInhaltArchiv(), "tse.csv",
		"TSE_ID;TSE_SERIAL;TSE_SIG_ALGO;TSE_PUBLIC_KEY;TSE_ZERTIFIKAT_I\r\n1;TSE-SN-1;ecdsa-plain-SHA256;PUBKEY==;\r\n"))
	ohneTSEUndBediener := baueZip(t, ersetze(ersetze(gutesInhaltArchiv(), "tse.csv",
		"TSE_ID;TSE_SERIAL;TSE_SIG_ALGO;TSE_PUBLIC_KEY;TSE_ZERTIFIKAT_I\r\n1;TSE-SN-1;ecdsa-plain-SHA256;PUBKEY==;\r\n"),
		"transactions.csv", strings.Replace(gutTransactionsCSV, "verkauf-1;Beleg;;0;4;maria;", "verkauf-1;Beleg;;0;4;;", 1)))
	const (
		tseBefund      = "[tse-stammdaten-unvollstaendig] tse.csv: TSE \"1\": Pflichtfeld TSE_ZERTIFIKAT_I ist leer\n"
		bedienerBefund = "[bediener-feld-leer] transactions.csv: Bon \"verkauf-1\": BEDIENER_NAME ist leer (der eingefrorene Bedienername ist verpflichtend)\n"
	)

	pfad := filepath.Join(t.TempDir(), "export.zip")
	if err := os.WriteFile(pfad, befundfrei, 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		args    []string
		stdin   []byte
		ende    int
		ausgabe string
	}{
		{"befundfrei von stdin", []string{"-"}, befundfrei, 0, "Befunde: 0\n"},
		{"befundfrei aus Datei", []string{pfad}, nil, 0, "Befunde: 0\n"},
		{"Kasse ohne TSE", []string{"-"}, ohneTSE, 1, tseBefund + "Befunde: 1\n"},
		{"Kasse ohne TSE mit Schalter", []string{"-ohne-tse", "-"}, ohneTSE, 0, "Befunde: 0\n"},
		{"anderer Befund trotz Schalter", []string{"-ohne-tse", "-"}, ohneTSEUndBediener, 1, bedienerBefund + "Befunde: 1\n"},
		{"kein ZIP", []string{"-"}, []byte("kein zip"), 2, ""},
		{"kein ZIP mit Schalter", []string{"-ohne-tse", "-"}, []byte("kein zip"), 2, ""},
		{"Datei fehlt", []string{pfad + ".fehlt"}, nil, 2, ""},
		{"ohne Datei", nil, nil, 2, ""},
		{"unbekannter Schalter", []string{"-falsch", "-"}, befundfrei, 2, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			ende := Befehl(tt.args, bytes.NewReader(tt.stdin), &stdout, &stderr)
			if ende != tt.ende {
				t.Errorf("Ende = %d, erwartet %d; stderr:\n%s", ende, tt.ende, stderr.String())
			}
			if stdout.String() != tt.ausgabe {
				t.Errorf("Ausgabe = %q, erwartet %q", stdout.String(), tt.ausgabe)
			}
			if (stderr.Len() > 0) != (tt.ende == 2) {
				t.Errorf("stderr = %q bei Ende %d", stderr.String(), ende)
			}
		})
	}
}
