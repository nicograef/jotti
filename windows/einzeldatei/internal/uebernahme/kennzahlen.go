package uebernahme

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Kennzahlen beschreiben den Inhalt einer Datenbank so genau, dass eine unvollständige Kopie auffällt.
type Kennzahlen struct {
	Schema       int              `json:"schema"`       // letzte Migration
	Journal      int64            `json:"journal"`      // höchste ID in kassenjournal
	Seriennummer string           `json:"seriennummer"` // der Kasse
	Zeilen       map[string]int64 `json:"zeilen"`       // je Tabelle im Schema public
	Inhalt       string           `json:"inhalt"`       // Prüfsumme über jede Buchung in kassenjournal
	Zaehler      map[string]int64 `json:"zaehler"`      // Stand je Sequenz; 0 heißt unbenutzt
	Trigger      int64            `json:"trigger"`      // aktive Trigger, darunter der Schutz des Journals
}

// Abweichung ist ein Wert, der in Quelle und Ziel verschieden ist.
type Abweichung struct {
	Was, Quelle, Ziel string
}

// AbweichungError heißt: Die übernommene Datenbank ist nicht die der Docker-Installation.
type AbweichungError []Abweichung

func (e AbweichungError) Error() string {
	texte := make([]string, len(e))
	for i, a := range e {
		texte[i] = fmt.Sprintf("%s: %s in Docker, %s hier", a.Was, a.Quelle, a.Ziel)
	}
	return "die Kopie stimmt nicht mit euren Daten in Docker ueberein (" + strings.Join(texte, "; ") + ")"
}

const (
	sqlOffen = "SELECT count(*) FROM public.kassensitzungen WHERE status <> 'abgeschlossen'"
	// sqlZaehlung liefert die Abfrage, die jede Tabelle zählt.
	sqlZaehlung = `SELECT string_agg(format('SELECT %L AS name, count(*) AS n FROM public.%I', relname, relname), ' UNION ALL ')
		FROM pg_class WHERE relnamespace = 'public'::regnamespace AND relkind IN ('r', 'p')`
	sqlKennzahlen = `SELECT json_build_object(
		'schema', (SELECT version FROM public.schema_migrations),
		'journal', (SELECT coalesce(max(id), 0) FROM public.kassenjournal),
		'seriennummer', (SELECT seriennummer FROM public.kassenidentitaet),
		'inhalt', (SELECT md5(coalesce(string_agg(md5(jsonb_build_array(id, user_id, user_name, type, subject, version,
			extract(epoch FROM timestamp), data, kassensitzung_nr)::text), '' ORDER BY id), '')) FROM public.kassenjournal),
		'zaehler', (SELECT json_object_agg(sequencename, coalesce(last_value, 0)) FROM pg_sequences WHERE schemaname = 'public'),
		'trigger', (SELECT count(*) FROM pg_trigger AS t JOIN pg_class AS c ON c.oid = t.tgrelid
			WHERE c.relnamespace = 'public'::regnamespace AND NOT t.tgisinternal AND t.tgenabled <> 'D'),
		'zeilen', (SELECT json_object_agg(name, n) FROM (%s) AS zaehlung))`
)

// abfrage liefert den einen Textwert, den sql ergibt.
type abfrage func(ctx context.Context, sql string) (string, error)

// LiesKennzahlen liest die Kennzahlen aus db.
func LiesKennzahlen(ctx context.Context, db *sql.DB) (Kennzahlen, error) {
	return liesKennzahlen(ctx, func(ctx context.Context, sql string) (wert string, err error) {
		err = db.QueryRowContext(ctx, sql).Scan(&wert)
		return wert, err
	})
}

func liesKennzahlen(ctx context.Context, frage abfrage) (Kennzahlen, error) {
	var k Kennzahlen
	zaehlung, err := frage(ctx, sqlZaehlung)
	if err != nil {
		return k, fmt.Errorf("tabellen: %w", err)
	}
	text, err := frage(ctx, fmt.Sprintf(sqlKennzahlen, zaehlung))
	if err != nil {
		return k, fmt.Errorf("kennzahlen: %w", err)
	}
	if err := json.Unmarshal([]byte(text), &k); err != nil {
		return k, fmt.Errorf("kennzahlen: %w", err)
	}
	if k.Schema == 0 || k.Seriennummer == "" {
		return k, errors.New("darin steckt keine jotti-Datenbank")
	}
	return k, nil
}

// Abgleich nennt jeden Wert, der in ziel anders ist als in quelle.
func Abgleich(quelle, ziel Kennzahlen) []Abweichung {
	var a []Abweichung
	vergleiche := func(was, q, z string) {
		if q != z {
			a = append(a, Abweichung{was, q, z})
		}
	}
	vergleiche("Schema-Version", strconv.Itoa(quelle.Schema), strconv.Itoa(ziel.Schema))
	vergleiche("hoechste Journal-ID", strconv.FormatInt(quelle.Journal, 10), strconv.FormatInt(ziel.Journal, 10))
	vergleiche("Seriennummer der Kasse", quelle.Seriennummer, ziel.Seriennummer)
	vergleiche("Pruefsumme der Buchungen", quelle.Inhalt, ziel.Inhalt)
	vergleiche("aktive Trigger", strconv.FormatInt(quelle.Trigger, 10), strconv.FormatInt(ziel.Trigger, 10))
	jeName := func(was, fehlt string, q, z map[string]int64) {
		alle := map[string]int64{} // q und z sind leer, wenn die Datenbank keine Sequenz hat
		maps.Copy(alle, q)
		maps.Copy(alle, z)
		for name := range alle {
			vergleiche(was+name, wert(q, name, fehlt), wert(z, name, fehlt))
		}
	}
	jeName("Zeilen in ", "keine Tabelle", quelle.Zeilen, ziel.Zeilen)
	jeName("Zaehler ", "keiner", quelle.Zaehler, ziel.Zaehler)
	slices.SortStableFunc(a, func(x, y Abweichung) int { return cmp.Compare(x.Was, y.Was) })
	return a
}

func wert(werte map[string]int64, name, fehlt string) string {
	n, da := werte[name]
	if !da {
		return fehlt
	}
	return strconv.FormatInt(n, 10)
}
