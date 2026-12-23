//go:build integration

package kassenjournal_repo

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/nicograef/jotti/backend/sqlc/dbgen"
)

// planDB runs each query and records the plan a cached statement gets for it, which must not
// depend on the parameter values.
type planDB struct {
	dbgen.DBTX
	t    *testing.T
	conn *sql.Conn
	plan string
}

func (p *planDB) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	p.t.Helper()
	for _, stmt := range []string{"SET plan_cache_mode = force_generic_plan", "PREPARE vorpruefung (text) AS " + query} {
		if _, err := p.conn.ExecContext(ctx, stmt); err != nil {
			p.t.Fatalf("%s: %v", stmt, err)
		}
	}
	rows, err := p.conn.QueryContext(ctx, "EXPLAIN EXECUTE vorpruefung ('x')")
	if err != nil {
		p.t.Fatalf("explain: %v", err)
	}
	defer func() { _ = rows.Close() }()
	var zeilen []string
	for rows.Next() {
		var zeile string
		if err := rows.Scan(&zeile); err != nil {
			p.t.Fatalf("scan plan: %v", err)
		}
		zeilen = append(zeilen, zeile)
	}
	if err := rows.Err(); err != nil {
		p.t.Fatalf("read plan: %v", err)
	}
	p.plan = strings.Join(zeilen, "\n")
	return p.DBTX.QueryRowContext(ctx, query, args...)
}

// These lookups run before every booking; without their index each would read all events of the type.
func TestVorpruefung_NutztIndexImGenerischenPlan(t *testing.T) {
	userID, ksNr, repo, teardown := setup(t)
	defer teardown(t)
	ctx := context.Background()

	if _, err := repo.db.ExecContext(ctx, `
		INSERT INTO kassenjournal (user_id, user_name, type, subject, version, data, timestamp, kassensitzung_nr)
		SELECT $1, 'Test', typ.name, 'plan-' || typ.name || n, 1, jsonb_build_object(typ.id, 'id-' || typ.name || n), now(), $2
		FROM generate_series(1, 5000) n, (VALUES
			('bestellung-aufgenommen:v1', 'bestellungId'),
			('direktverkauf-getaetigt:v2', 'verkaufId'),
			('pfand-zurueckgegeben:v1', 'rueckgabeId')) typ (name, id)`, userID, ksNr); err != nil {
		t.Fatalf("insert events: %v", err)
	}
	if _, err := repo.db.ExecContext(ctx, "ANALYZE kassenjournal"); err != nil {
		t.Fatalf("analyze: %v", err)
	}

	for _, tc := range []struct {
		index  string
		suchen func(Repository) (bool, error)
	}{
		{"idx_kassenjournal_bestellung_id", func(r Repository) (bool, error) {
			return r.IstBestellungGebucht(ctx, "id-bestellung-aufgenommen:v17")
		}},
		{"idx_kassenjournal_verkauf_id_v2", func(r Repository) (bool, error) {
			_, found, err := r.GetDirektverkauf(ctx, "id-direktverkauf-getaetigt:v27")
			return found, err
		}},
		{"idx_kassenjournal_rueckgabe_id", func(r Repository) (bool, error) {
			_, found, err := r.GetPfandrueckgabe(ctx, "id-pfand-zurueckgegeben:v17")
			return found, err
		}},
	} {
		t.Run(tc.index, func(t *testing.T) {
			conn, err := repo.db.Conn(ctx)
			if err != nil {
				t.Fatalf("conn: %v", err)
			}
			defer func() {
				_, _ = conn.ExecContext(ctx, "DEALLOCATE vorpruefung; RESET plan_cache_mode")
				_ = conn.Close()
			}()
			plan := &planDB{DBTX: repo.db, t: t, conn: conn}

			found, err := tc.suchen(Repository{db: repo.db, q: dbgen.New(plan)})
			if err != nil || !found {
				t.Fatalf("found = %v, err = %v", found, err)
			}
			t.Log(plan.plan)
			if !strings.Contains(plan.plan, "using "+tc.index+" ") || !strings.Contains(plan.plan, "= $1") {
				t.Errorf("plan without %s:\n%s", tc.index, plan.plan)
			}
		})
	}
}
