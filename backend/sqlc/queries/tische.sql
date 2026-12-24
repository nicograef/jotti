-- name: GetTisch :one
SELECT id, name, status, created_at, updated_at
FROM tische WHERE id = $1 AND status != 'deleted';

-- name: GetAlleTische :many
SELECT id, name, status, created_at, updated_at
FROM tische WHERE status != 'deleted' ORDER BY id ASC;

-- name: GetAlleTischNamen :many
-- Historische Namensauflösung: ALLE Tische inklusive gelöschter. Der DSFinV-K-
-- Export benennt die Abrechnungskreise vergangener Kassensitzungen; ein nach
-- dem Tagesabschluss gelöschter Tisch muss dort weiterhin unter seinem Namen
-- erscheinen. GetAlleTische filtert 'deleted' bewusst weg und taugt dafür nicht.
SELECT id, name FROM tische ORDER BY id ASC;

-- name: GetTischSaldiAktiveSitzung :many
-- Liefert je Tisch mit offenem Saldo (> 0) den Betrag aus der tisch_sessions-
-- Projektion der aktiven Kassensitzung ('offen' oder 'wird_abgeschlossen'). Ohne
-- aktive Sitzung ist das Ergebnis leer. Reine Projektion; das Kassenjournal bleibt unberührt.
SELECT tss.tisch_id, tss.saldo_cents
FROM tisch_sessions tss
JOIN kassensitzungen k ON k.z_nr = tss.kassensitzung_nr AND k.status <> 'abgeschlossen'
WHERE tss.saldo_cents > 0;

-- name: TischHatOffenenSaldo :one
-- Schutz-Guard: true, wenn der Tisch in der aktiven Kassensitzung einen offenen
-- Saldo (> 0) trägt. Er gilt auch hinter der Abschluss-Barriere: Ein dort gelöschter
-- Tisch wäre nicht mehr kassierbar und würde jeden weiteren Abschluss sperren.
SELECT EXISTS (
    SELECT 1
    FROM tisch_sessions tss
    JOIN kassensitzungen k ON k.z_nr = tss.kassensitzung_nr AND k.status <> 'abgeschlossen'
    WHERE tss.tisch_id = $1
      AND tss.saldo_cents > 0
)::bool AS hat_offenen_saldo;

-- name: CreateTisch :one
INSERT INTO tische (name, status, created_at, updated_at)
VALUES ($1, $2, $3, $4) RETURNING id;

-- name: UpdateTisch :execresult
UPDATE tische SET name = $1, status = $2, updated_at = $3 WHERE id = $4;

-- name: GetTischStatusForUpdate :one
-- Row lock of a status change: a booking that raises the saldo waits for it (GetTischStatusForShare),
-- so the saldo check after this lock sees every committed booking.
SELECT status FROM tische WHERE id = $1 FOR UPDATE;

-- name: GetTischStatusForShare :one
-- A booking that raises the saldo reads the status under this lock; it waits for a concurrent
-- status change and then sees its result.
SELECT status FROM tische WHERE id = $1 FOR SHARE;
