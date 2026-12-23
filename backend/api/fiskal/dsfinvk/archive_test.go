package dsfinvk

import (
	"archive/zip"
	"bytes"
	"errors"
	"slices"
	"sort"
	"testing"

	"github.com/nicograef/jotti/backend/domain/event"
	"github.com/nicograef/jotti/backend/domain/kasse"
	"github.com/nicograef/jotti/backend/dsfinvkpruefung"
)

func TestBuildArchiveContents(t *testing.T) {
	zipBytes, err := BuildArchive(testSnapshot(), []event.Event{barverkaufEvent(t)}, nil)
	if err != nil {
		t.Fatalf("BuildArchive() error = %v", err)
	}

	reader, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}

	got := make([]string, 0, len(reader.File))
	for _, f := range reader.File {
		got = append(got, f.Name)
	}
	sort.Strings(got)

	want := []string{
		"allocation_groups.csv", "businesscases.csv", "cash_per_currency.csv", "cashpointclosing.csv",
		"cashregister.csv", "datapayment.csv", "gdpdu-01-09-2004.dtd", "index.xml",
		"itemamounts.csv", "lines.csv", "lines_vat.csv", "location.csv",
		"pa.csv", "payment.csv", "references.csv", "slaves.csv",
		"subitems.csv", "transactions.csv", "transactions_tse.csv", "transactions_vat.csv",
		"tse.csv", "vat.csv",
	}
	if !slices.Equal(got, want) {
		t.Errorf("archive files = %v\nwant %v", got, want)
	}

	// The archive's index.xml is byte-identical to the official template.
	for _, f := range reader.File {
		if f.Name != "index.xml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open index.xml: %v", err)
		}
		var buf bytes.Buffer
		if _, err := buf.ReadFrom(rc); err != nil {
			t.Fatalf("read index.xml: %v", err)
		}
		if err := rc.Close(); err != nil {
			t.Errorf("close index.xml: %v", err)
		}
		if !bytes.Equal(buf.Bytes(), amtlicheIndexXML) {
			t.Error("index.xml im Archiv weicht von der amtlichen Vorlage ab")
		}
	}
}

// TestBuildArchiveZeilenumbruchIstBefundfrei guards the round trip of a multi-line comment into
// BON_NOTIZ: the line breaks stand inside quotes, so the independent checker accepts them.
func TestBuildArchiveZeilenumbruchIstBefundfrei(t *testing.T) {
	zahlung := pfandEvent(t, 1, kasse.EventTypeZahlungKassiertV1, kasse.TischSessionSubject(3, 42), 1, 7, "anna", 0, kasse.ZahlungKassiertV1Data{
		ZahlungID: zahlungBonID, GesamtZahlungCents: 400, Kommentar: "zwei\nZeilen\r\nund \"drei\"",
		Positionen: []kasse.PositionEventData{pfandPosition("p1", 2)},
	})
	archiv, err := BuildArchive(testSnapshot(), []event.Event{zahlung}, nil)
	if err != nil {
		t.Fatalf("BuildArchive() error = %v", err)
	}
	befunde, err := dsfinvkpruefung.PruefenBytes(archiv)
	if err != nil {
		t.Fatalf("PruefenBytes() error = %v", err)
	}
	if len(befunde) != 0 {
		t.Errorf("Befunde = %v, want none", befunde)
	}
}

func TestBuildArchiveEmptySession(t *testing.T) {
	_, err := BuildArchive(testSnapshot(), nil, nil)
	if !errors.Is(err, ErrKeineVorgaenge) {
		t.Errorf("BuildArchive() error = %v, want ErrKeineVorgaenge", err)
	}
}
