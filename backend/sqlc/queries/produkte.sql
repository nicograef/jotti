-- name: GetProdukt :one
-- Die varianten-Einträge liefert die View produkt_varianten_json (Migration 18).
SELECT
    p.id,
    p.name,
    p.kategorie,
    p.steuersatz,
    p.pfand,
    p.status,
    p.created_at,
    p.updated_at,
    COALESCE(
        (SELECT json_agg(pv.eintrag ORDER BY pv.reihenfolge, pv.id)
        FROM produkt_varianten_json pv
        WHERE pv.produkt_id = p.id AND pv.status != 'deleted'),
        '[]'
    )::json AS varianten
FROM produkte p
WHERE p.id = $1 AND p.status != 'deleted';

-- name: GetAlleProdukte :many
WITH varianten_json AS (
    SELECT produkt_id, json_agg(eintrag ORDER BY reihenfolge, id) AS varianten
    FROM produkt_varianten_json
    WHERE status != 'deleted'
    GROUP BY produkt_id
)
SELECT
    p.id,
    p.name,
    p.kategorie,
    p.steuersatz,
    p.pfand,
    p.status,
    p.created_at,
    p.updated_at,
    COALESCE(vj.varianten, '[]')::json AS varianten
FROM produkte p
LEFT JOIN varianten_json vj ON vj.produkt_id = p.id
WHERE p.status != 'deleted'
ORDER BY p.kategorie, p.reihenfolge, p.id;

-- name: GetAktiveProdukte :many
-- Der INNER JOIN blendet aktive Produkte ohne aktive Variante aus, da sie nicht bestellbar sind.
-- Die Admin-Sicht (GetAlleProdukte) zeigt sie via LEFT JOIN.
WITH varianten_json AS (
    SELECT produkt_id, json_agg(eintrag ORDER BY reihenfolge, id) AS varianten
    FROM produkt_varianten_json
    WHERE status = 'active'
    GROUP BY produkt_id
)
SELECT
    p.id,
    p.name,
    p.kategorie,
    p.steuersatz,
    p.pfand,
    p.status,
    p.created_at,
    p.updated_at,
    vj.varianten::json AS varianten
FROM produkte p
INNER JOIN varianten_json vj ON vj.produkt_id = p.id
WHERE p.status = 'active'
ORDER BY p.kategorie, p.reihenfolge, p.id;

-- name: CreateProdukt :one
-- Parallele Inserts können denselben Wert ziehen; NormalisiereProduktReihenfolge löst das vor jedem Tausch auf.
INSERT INTO produkte (name, kategorie, steuersatz, pfand, status, created_at, updated_at, reihenfolge)
VALUES ($1, $2, $3, $7, $4, $5, $6,
    COALESCE((SELECT MAX(reihenfolge) + 1 FROM produkte WHERE kategorie = $2), 1))
RETURNING id;

-- name: UpdateProdukt :execresult
-- Ein Produkt, das die Kategorie wechselt, hängt sich ans Ende der neuen an: Seine alte
-- Reihenfolge träfe dort womöglich auf den Wert einer bestehenden Zeile.
UPDATE produkte p SET
    name = $1,
    kategorie = $2,
    steuersatz = $3,
    pfand = $7,
    status = $4,
    updated_at = $5,
    reihenfolge = CASE
        WHEN p.kategorie = $2 THEN p.reihenfolge
        ELSE COALESCE((SELECT MAX(zk.reihenfolge) + 1 FROM produkte zk WHERE zk.kategorie = $2), 1)
    END
WHERE p.id = $6;

-- name: GetProduktReihenfolge :one
SELECT id, kategorie, reihenfolge FROM produkte WHERE id = $1 AND status != 'deleted';

-- name: GetProduktVorgaenger :one
SELECT id, reihenfolge FROM produkte
WHERE kategorie = sqlc.arg(kategorie)
  AND status != 'deleted'
  AND (reihenfolge < sqlc.arg(reihenfolge)
       OR (reihenfolge = sqlc.arg(reihenfolge) AND id < sqlc.arg(id)))
ORDER BY reihenfolge DESC, id DESC
LIMIT 1;

-- name: GetProduktNachfolger :one
SELECT id, reihenfolge FROM produkte
WHERE kategorie = sqlc.arg(kategorie)
  AND status != 'deleted'
  AND (reihenfolge > sqlc.arg(reihenfolge)
       OR (reihenfolge = sqlc.arg(reihenfolge) AND id > sqlc.arg(id)))
ORDER BY reihenfolge ASC, id ASC
LIMIT 1;

-- name: NormalisiereProduktReihenfolge :exec
-- Läuft vor jedem Tausch: Zwei Zeilen mit demselben Wert machten das Verschieben sonst wirkungslos.
-- updated_at bleibt unberührt, weil sich die sichtbare Reihenfolge nicht ändert.
UPDATE produkte p
SET reihenfolge = neu.rang
FROM (
    SELECT pk.id, (row_number() OVER (ORDER BY pk.reihenfolge, pk.id))::int AS rang
    FROM produkte pk
    WHERE pk.kategorie = sqlc.arg(kategorie) AND pk.status != 'deleted'
) neu
WHERE p.id = neu.id;

-- name: SetProduktReihenfolge :execresult
UPDATE produkte SET reihenfolge = sqlc.arg(reihenfolge), updated_at = sqlc.arg(updated_at) WHERE id = sqlc.arg(id);

-- name: GetVariante :one
SELECT id, name, preis_cents, status, pfand_variante_id, created_at, updated_at
FROM produkt_varianten WHERE id = $1 AND status != 'deleted';

-- name: CreateVariante :one
INSERT INTO produkt_varianten (produkt_id, name, preis_cents, status, created_at, updated_at, pfand_variante_id, reihenfolge)
VALUES ($1, $2, $3, $4, $5, $6, $7,
    COALESCE((SELECT MAX(reihenfolge) + 1 FROM produkt_varianten WHERE produkt_id = $1), 1))
RETURNING id;

-- name: UpdateVariante :execresult
UPDATE produkt_varianten SET name = $1, preis_cents = $2, status = $3, updated_at = $4, pfand_variante_id = $6 WHERE id = $5;

-- name: EntfernePfandVerweise :exec
-- Löst jede Pfand-Verknüpfung auf eine Variante, etwa weil sie gelöscht wird. Eine ID je Aufruf:
-- sie läuft in db.WithTx, und ein Array-Parameter bräuchte in sqlc-Code für database/sql lib/pq.
UPDATE produkt_varianten SET pfand_variante_id = NULL, updated_at = sqlc.arg(updated_at)
WHERE pfand_variante_id = sqlc.arg(pfand_variante_id)::int;

-- name: GetVarianteReihenfolge :one
SELECT id, produkt_id, reihenfolge FROM produkt_varianten WHERE id = $1 AND status != 'deleted';

-- name: GetVarianteVorgaenger :one
SELECT id, reihenfolge FROM produkt_varianten
WHERE produkt_id = sqlc.arg(produkt_id)
  AND status != 'deleted'
  AND (reihenfolge < sqlc.arg(reihenfolge)
       OR (reihenfolge = sqlc.arg(reihenfolge) AND id < sqlc.arg(id)))
ORDER BY reihenfolge DESC, id DESC
LIMIT 1;

-- name: GetVarianteNachfolger :one
SELECT id, reihenfolge FROM produkt_varianten
WHERE produkt_id = sqlc.arg(produkt_id)
  AND status != 'deleted'
  AND (reihenfolge > sqlc.arg(reihenfolge)
       OR (reihenfolge = sqlc.arg(reihenfolge) AND id > sqlc.arg(id)))
ORDER BY reihenfolge ASC, id ASC
LIMIT 1;

-- name: NormalisiereVarianteReihenfolge :exec
-- Siehe NormalisiereProduktReihenfolge.
UPDATE produkt_varianten v
SET reihenfolge = neu.rang
FROM (
    SELECT pv.id, (row_number() OVER (ORDER BY pv.reihenfolge, pv.id))::int AS rang
    FROM produkt_varianten pv
    WHERE pv.produkt_id = sqlc.arg(produkt_id) AND pv.status != 'deleted'
) neu
WHERE v.id = neu.id;

-- name: SetVarianteReihenfolge :execresult
UPDATE produkt_varianten SET reihenfolge = sqlc.arg(reihenfolge), updated_at = sqlc.arg(updated_at) WHERE id = sqlc.arg(id);

-- name: SortiereVariantenAlphabetisch :exec
-- COLLATE "de-DE-x-icu" sortiert deutsch, unabhängig von der Locale des Clusters: Unter der
-- C-Locale landeten Umlaute und Akzente hinter allen anderen Buchstaben.
UPDATE produkt_varianten v
SET reihenfolge = neu.rang, updated_at = sqlc.arg(updated_at)
FROM (
    SELECT id, (row_number() OVER (ORDER BY name COLLATE "de-DE-x-icu", id))::int AS rang
    FROM produkt_varianten pv
    WHERE pv.produkt_id = sqlc.arg(produkt_id) AND pv.status != 'deleted'
) neu
WHERE v.id = neu.id;
