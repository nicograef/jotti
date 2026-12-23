package uebernahme

import (
	"cmp"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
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
	return "die uebernommenen Daten weichen ab (" + strings.Join(texte, "; ") + ")"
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
	for name := range quelle.Zeilen {
		vergleiche("Zeilen in "+name, zeilen(quelle, name), zeilen(ziel, name))
	}
	for name := range ziel.Zeilen {
		if _, da := quelle.Zeilen[name]; !da {
			vergleiche("Zeilen in "+name, zeilen(quelle, name), zeilen(ziel, name))
		}
	}
	slices.SortStableFunc(a, func(x, y Abweichung) int { return cmp.Compare(x.Was, y.Was) })
	return a
}

func zeilen(k Kennzahlen, tabelle string) string {
	n, da := k.Zeilen[tabelle]
	if !da {
		return "keine Tabelle"
	}
	return strconv.FormatInt(n, 10)
}
