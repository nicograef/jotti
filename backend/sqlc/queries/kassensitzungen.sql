-- name: InsertKassensitzung :one
INSERT INTO kassensitzungen (datum, bezeichnung, status, created_at, updated_at)
VALUES ($1, $2, $3, NOW(), NOW()) RETURNING z_nr;

-- name: UpdateKassensitzung :exec
UPDATE kassensitzungen SET status = $2, updated_at = NOW() WHERE z_nr = $1;

-- name: GetKassensitzungStatusForShare :one
-- Status-Guard für Event-Writes: FOR SHARE lässt den Wechsel auf 'wird_abgeschlossen' erst nach
-- dem Commit der laufenden Event-Transaktion durch; spätere Writes sehen den neuen Status.
SELECT status FROM kassensitzungen WHERE z_nr = $1 FOR SHARE;

-- name: GetAktiveKassensitzung :one
-- Dank idx_kassensitzungen_eine_aktiv gibt es höchstens eine.
SELECT z_nr, datum, bezeichnung, status, created_at, updated_at
FROM kassensitzungen WHERE status <> 'abgeschlossen' LIMIT 1;

-- name: SetKassensitzungWirdAbgeschlossen :execrows
-- Abschluss-Barriere: Der UPDATE wartet auf alle laufenden Buchungen (FOR SHARE) und ist idempotent,
-- ein Wiederholungs-Aufruf setzt also fort. 0 Zeilen heißen: bereits abgeschlossen.
UPDATE kassensitzungen SET status = 'wird_abgeschlossen', updated_at = NOW()
WHERE z_nr = $1 AND status IN ('offen', 'wird_abgeschlossen');

-- name: SetKassensitzungOffen :execrows
-- Hebt die Barriere nach einem Fehler im Abschluss auf, damit die Sitzung nicht im
-- Zwischenstatus hängen bleibt.
UPDATE kassensitzungen SET status = 'offen', updated_at = NOW()
WHERE z_nr = $1 AND status = 'wird_abgeschlossen';

-- name: GetAllKassensitzungen :many
SELECT z_nr, datum, bezeichnung, status, created_at, updated_at
FROM kassensitzungen ORDER BY datum DESC, created_at DESC;

-- name: GetAbgeschlosseneKassensitzungen :many
-- Das LEFT JOIN LATERAL bleibt tolerant, falls das tagesabschluss-erstellt:v1-Event fehlt.
SELECT
    ks.z_nr,
    ks.datum,
    ks.bezeichnung,
    ks.status,
    ks.created_at,
    ks.updated_at,
    COALESCE(ta.umsatz_gesamt_cents, 0)::int AS umsatz_gesamt_cents,
    ta.abgeschlossen_am AS abgeschlossen_am
FROM kassensitzungen ks
LEFT JOIN LATERAL (
    SELECT
        COALESCE((kj.data->>'umsatzGesamtCents')::int, 0) AS umsatz_gesamt_cents,
        kj.timestamp AS abgeschlossen_am
    FROM kassenjournal kj
    WHERE kj.kassensitzung_nr = ks.z_nr
      AND kj.type = 'tagesabschluss-erstellt:v1'
    ORDER BY kj.timestamp DESC
    LIMIT 1
) ta ON true
WHERE ks.status = 'abgeschlossen'
ORDER BY ks.datum DESC, ks.created_at DESC;

-- name: GetKassenbestand :one
-- Die Warenrücknahme (stornierung-erteilt) gibt Bargeld zurück und mindert den Bestand; geldneutrale
-- Vorgänge (bestellung-korrigiert, bestellung-umgebucht) berühren ihn nicht. Die Differenz ist als
-- Soll − Ist gebucht und wird subtrahiert: Danach entspricht der Soll-Bestand dem gezählten Ist-Bestand.
SELECT
    (
        COALESCE(SUM(kj_extract_eroeffnung_cents(type, data)), 0)::int
        + COALESCE(SUM(kj_extract_zahlung_cents(type, data)), 0)::int
        - COALESCE(SUM(kj_extract_stornierung_cents(type, data)), 0)::int
        + COALESCE(SUM(kj_extract_direktverkauf_cents(type, data)), 0)::int
        - COALESCE(SUM(kj_extract_direktverkauf_storno_cents(type, data)), 0)::int
        - COALESCE(SUM(kj_extract_pfandrueckgabe_cents(type, data)), 0)::int
        + COALESCE(SUM(kj_extract_pfandrueckgabe_storno_cents(type, data)), 0)::int
        + COALESCE(SUM(kj_extract_geldtransit_cents(type, data)), 0)::int
        - COALESCE(SUM(kj_extract_differenz_cents(type, data)), 0)::int
    )::int AS soll_bestand_cents,
    COALESCE(SUM(kj_extract_eroeffnung_cents(type, data)), 0)::int AS anfangsbestand_cents,
    (
        COALESCE(SUM(kj_extract_zahlung_cents(type, data)), 0)::int
        + COALESCE(SUM(kj_extract_direktverkauf_cents(type, data)), 0)::int
        - COALESCE(SUM(kj_extract_stornierung_cents(type, data)), 0)::int
        - COALESCE(SUM(kj_extract_direktverkauf_storno_cents(type, data)), 0)::int
        - COALESCE(SUM(kj_extract_pfandrueckgabe_cents(type, data)), 0)::int
        + COALESCE(SUM(kj_extract_pfandrueckgabe_storno_cents(type, data)), 0)::int
    )::int AS bareinnahmen_cents,
    COALESCE(SUM(CASE WHEN type = 'geldtransit-gebucht:v1' AND data->>'richtung' = 'einlage'
        THEN (data->>'betragCents')::int END), 0)::int AS einlagen_cents,
    COALESCE(SUM(CASE WHEN type = 'geldtransit-gebucht:v1' AND data->>'richtung' = 'entnahme'
        THEN (data->>'betragCents')::int END), 0)::int AS entnahmen_cents
FROM kassenjournal
WHERE kassensitzung_nr = $1
  AND type IN (
    'kassensitzung-eroeffnet:v1',
    'zahlung-kassiert:v1',
    'zahlung-kassiert:v2',
    'stornierung-erteilt:v1',
    'direktverkauf-getaetigt:v1',
    'direktverkauf-getaetigt:v2',
    'direktverkauf-storniert:v1',
    'pfand-zurueckgegeben:v1',
    'pfandrueckgabe-storniert:v1',
    'geldtransit-gebucht:v1',
    'differenz-soll-ist-gebucht:v1'
  );

-- name: GetGeldtransitListe :many
-- gebucht_von ist der eingefrorene Username aus dem Kassenjournal.
SELECT
    timestamp AS zeitpunkt,
    (data->>'richtung')::text AS richtung,
    (data->>'betragCents')::int AS betrag_cents,
    (data->>'kommentar')::text AS kommentar,
    user_name AS gebucht_von
FROM kassenjournal
WHERE kassensitzung_nr = $1
  AND type = 'geldtransit-gebucht:v1'
ORDER BY timestamp DESC, id DESC;
