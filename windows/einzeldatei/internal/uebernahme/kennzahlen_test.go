package uebernahme

import (
	"slices"
	"testing"
)

func TestAbgleich(t *testing.T) {
	kennzahlen := func(aendere func(k *Kennzahlen)) Kennzahlen {
		k := Kennzahlen{
			Schema: 20, Journal: 412, Seriennummer: "0f1e2d3c-4b5a-4978-8695-a4b3c2d1e0f0",
			Zeilen: map[string]int64{"kassenjournal": 410, "produkte": 12},
			Inhalt: "9e10", Zaehler: map[string]int64{"kassenjournal_id_seq": 412}, Trigger: 9,
		}
		if aendere != nil {
			aendere(&k)
		}
		return k
	}
	for _, tc := range []struct {
		name    string
		aendere func(k *Kennzahlen)
		want    []Abweichung
	}{
		{"gleich", nil, nil},
		{"Zeilenzahl", func(k *Kennzahlen) { k.Zeilen["kassenjournal"] = 409 }, []Abweichung{{"Zeilen in kassenjournal", "410", "409"}}},
		{"Tabelle fehlt", func(k *Kennzahlen) { delete(k.Zeilen, "produkte") }, []Abweichung{{"Zeilen in produkte", "12", "keine Tabelle"}}},
		{"Tabelle zu viel", func(k *Kennzahlen) { k.Zeilen["marke"] = 1 }, []Abweichung{{"Zeilen in marke", "keine Tabelle", "1"}}},
		{"Journal-ID", func(k *Kennzahlen) { k.Journal = 411 }, []Abweichung{{"hoechste Journal-ID", "412", "411"}}},
		{"Seriennummer", func(k *Kennzahlen) { k.Seriennummer = "x" }, []Abweichung{{"Seriennummer der Kasse", "0f1e2d3c-4b5a-4978-8695-a4b3c2d1e0f0", "x"}}},
		{"Buchung", func(k *Kennzahlen) { k.Inhalt = "9e11" }, []Abweichung{{"Pruefsumme der Buchungen", "9e10", "9e11"}}},
		{"Zaehler", func(k *Kennzahlen) { k.Zaehler["kassenjournal_id_seq"] = 1 }, []Abweichung{{"Zaehler kassenjournal_id_seq", "412", "1"}}},
		{"Trigger", func(k *Kennzahlen) { k.Trigger = 8 }, []Abweichung{{"aktive Trigger", "9", "8"}}},
		{"Schema-Version", func(k *Kennzahlen) { k.Schema = 19 }, []Abweichung{{"Schema-Version", "20", "19"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Abgleich(kennzahlen(nil), kennzahlen(tc.aendere)); !slices.Equal(got, tc.want) {
				t.Fatalf("Abgleich = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestAbgleich_QuelleOhneSequenz(t *testing.T) {
	got := Abgleich(Kennzahlen{}, Kennzahlen{Zaehler: map[string]int64{"produkte_id_seq": 12}})
	if want := []Abweichung{{"Zaehler produkte_id_seq", "keiner", "12"}}; !slices.Equal(got, want) {
		t.Fatalf("Abgleich = %v, want %v", got, want)
	}
}
