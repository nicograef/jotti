package reporting

import (
	"time"

	"github.com/nicograef/jotti/backend/domain/steuer"
)

// AbrechnungServicekraft is a Servicekraft's table-service cash settlement; AbzugebenCents: docs/handbuch.md §7.2.
type AbrechnungServicekraft struct {
	UserID              int
	UserName            string // eingefrorener Username
	Name                string // live aus users aufgelöster Klarname (nur Admin-Anzeige)
	KassiertCents       int
	RuecknahmenCents    int
	AnzahlStornierungen int
	PfandCents          int
	AbzugebenCents      int
}

// PfandServicekraft ist das am Tisch ausgezahlte Pfand einer Servicekraft, netto nach Stornierungen.
type PfandServicekraft struct {
	UserID     int
	UserName   string // eingefrorener Username
	Name       string // live aus users aufgelöster Klarname
	PfandCents int
}

type UmsatzSteuersatz struct {
	Satz        steuer.Steuersatz
	BruttoCents int
	NettoCents  int
	SteuerCents int
}

type StornierungPosition struct {
	ProduktName      string
	VarianteName     string
	Menge            int
	EinzelpreisCents int
}

// ServicekraftRef identifiziert eine Servicekraft: stabile Benutzer-ID,
// eingefrorener Username aus dem Event-Umschlag, live aus users aufgelöster
// Klarname (nur Admin-Anzeige, leer wenn der Benutzer fehlt).
type ServicekraftRef struct {
	UserID   int
	UserName string
	Name     string
}

// Die einzigen Werte für StornierungDetail.Quelle; sie müssen mit dem CASE-Ausdruck in
// GetStornierungen (backend/sqlc/queries/reporting.sql) übereinstimmen.
const (
	QuelleTisch         = "tisch"
	QuelleDirektverkauf = "direktverkauf"
)

type StornierungDetail struct {
	Zeitpunkt    time.Time
	Quelle       string // QuelleTisch oder QuelleDirektverkauf
	BarRueckgabe bool   // true bei kassenwirksamer Warenrücknahme, false bei geldneutraler Korrektur
	TischID      int
	TischName    string
	// Akteur ist die Servicekraft, die den Storno ausgelöst hat (Event-Umschlag).
	Akteur ServicekraftRef
	// Betroffene are the Servicekräfte whose Vorgang the Storno undoes; never empty, falls back to Akteur.
	// See docs/handbuch.md §7.2.
	Betroffene  []ServicekraftRef
	BetragCents int
	Kommentar   string
	Positionen  []StornierungPosition
}

type ProduktStatistikZeile struct {
	Kategorie        string
	ProduktName      string
	VarianteID       int
	VarianteName     string
	AusgegebeneMenge int
	UmsatzCents      int
}

// VarianteStatistik trägt Menge und Umsatz als bewusst getrennte Grundlagen
// (nicht ineinander umrechenbar).
type VarianteStatistik struct {
	VarianteID       int
	VarianteName     string
	AusgegebeneMenge int
	UmsatzCents      int
}

type ProduktStatistik struct {
	Kategorie        string
	ProduktName      string
	AusgegebeneMenge int
	UmsatzCents      int
	Varianten        []VarianteStatistik
}

type Summary struct {
	GesamtUmsatzCents        int
	GesamtBestellungenCents  int
	GesamtStornierungenCents int
	GeldtransitCents         int
	AnzahlBestellungen       int
	AnzahlStornierungen      int
	AnzahlDirektverkaeufe    int
	DirektverkaufUmsatzCents int
	AnzahlPfandrueckgaben    int
	// PfandrueckgabenCents ist die Nettosumme: Rückgaben minus deren Stornierungen.
	PfandrueckgabenCents int
}

type Breakdowns struct {
	AbrechnungProServicekraft []AbrechnungServicekraft
	PfandProServicekraft      []PfandServicekraft
}

// Alle Felder sind optional, solange die zugehörigen Events fehlen (z. B. offene Sitzung).
type Metadaten struct {
	EroeffnetAm               *time.Time
	AbgeschlossenAm           *time.Time
	AbgeschlossenVon          string // eingefrorener user_name des Tagesabschluss-Events
	KassensturzDifferenzCents *int
}

type ReportingData struct {
	KassensitzungNr     int
	Metadaten           Metadaten
	Summary             Summary
	Breakdowns          Breakdowns
	UmsatzProSteuersatz []UmsatzSteuersatz
	Stornierungen       []StornierungDetail
	ProduktStatistik    []ProduktStatistik
}

// AbgeschlossenAm ist optional, falls das tagesabschluss-erstellt:v1-Event ausnahmsweise fehlt.
type AbgeschlosseneSitzung struct {
	ZNr               int
	Datum             time.Time
	Bezeichnung       string
	UmsatzGesamtCents int
	AbgeschlossenAm   *time.Time
}

type OffenerTisch struct {
	TischID    int
	TischName  string
	SaldoCents int
}

type LiveReportingData struct {
	KassensitzungNr  int
	Bezeichnung      string
	Datum            time.Time
	OffeneTische     []OffenerTisch
	OffeneSaldiCents int
	Summary          Summary
	Breakdowns       Breakdowns
	Servicekraefte   []ServicekraftLive
	Stornierungen    []StornierungDetail
	ProduktStatistik []ProduktStatistik
}

// ServicekraftLive ist die Live-Sicht auf eine Servicekraft im Admin-Dashboard:
// Abrechnung plus offene eigene Arbeit (per user_id). Personen mit offener Arbeit
// ohne eigene Abrechnungszeile erscheinen mit Null-Beträgen.
type ServicekraftLive struct {
	UserID              int
	UserName            string // eingefrorener Username
	Name                string // live aus users aufgelöster Klarname (leer bei reiner offener Arbeit)
	KassiertCents       int
	RuecknahmenCents    int
	AnzahlStornierungen int
	PfandCents          int
	AbzugebenCents      int
	// OffenCents ist der offene (unbezahlte) Betrag der eigenen Positionen über alle OffeneTische.
	OffenCents int
	// OffeneTische sind die Tische mit offener eigener Arbeit, aufsteigend nach Tisch-ID.
	OffeneTische []OffeneArbeitTisch
	Erledigt     bool
}

type OffeneArbeitTisch struct {
	TischID   int
	TischName string
}

// EigeneUebersicht counts Rücknahmen by Storno-Zuordnung: those taken back from this Servicekraft's Zahlungen.
// See docs/handbuch.md §7.1.
type EigeneUebersicht struct {
	AnzahlBestellungen int
	BestellungenCents  int
	AnzahlZahlungen    int
	ZahlungenCents     int
	AnzahlRuecknahmen  int
	RuecknahmenCents   int
	// PfandCents ist das am Tisch ausgezahlte Pfand, netto nach Stornierungen.
	PfandCents int
	// AbzugebenCents ist ZahlungenCents − RuecknahmenCents − PfandCents und darf negativ werden.
	AbzugebenCents int
}
