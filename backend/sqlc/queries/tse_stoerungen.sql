-- Der partielle Unique-Index (höchstens eine Zeile mit ende IS NULL) macht das Öffnen
-- idempotent: Bei aktivem Zeitraum ist es ein No-Op.
-- name: OpenTSEStoerung :exec
INSERT INTO tse_stoerungen (beginn, grund_art, fehlertext)
VALUES (NOW(), $1, $2)
ON CONFLICT DO NOTHING;

-- Jeder Schreiber schließt nur Zeiträume seiner eigenen Grund-Art.
-- name: CloseTSEStoerung :exec
UPDATE tse_stoerungen
SET ende = NOW()
WHERE ende IS NULL AND grund_art = $1;

-- name: GetAktiveTSEStoerung :one
SELECT beginn, grund_art, fehlertext
FROM tse_stoerungen
WHERE ende IS NULL;

-- name: GetAlleTSEStoerungen :many
SELECT id, beginn, ende, grund_art, fehlertext
FROM tse_stoerungen
ORDER BY beginn DESC
LIMIT 200;
