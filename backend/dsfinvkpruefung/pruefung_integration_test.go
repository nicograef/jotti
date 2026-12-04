//go:build integration

package dsfinvkpruefung_test

import (
	"context"
	"testing"

	"github.com/nicograef/jotti/backend/repository/repotest/dbreset"

	_ "github.com/jackc/pgx/v5/stdlib"
	exportApp "github.com/nicograef/jotti/backend/api/fiskal/export/application"
	"github.com/nicograef/jotti/backend/db/dbtest"
	"github.com/nicograef/jotti/backend/dsfinvkpruefung"
	"github.com/nicograef/jotti/backend/repository/betreiber_repo"
	"github.com/nicograef/jotti/backend/repository/kassenjournal_repo"
	"github.com/nicograef/jotti/backend/repository/kassensitzungen_repo"
	"github.com/nicograef/jotti/backend/repository/tisch_repo"
	"github.com/nicograef/jotti/backend/repository/tse_repo"
	"github.com/nicograef/jotti/backend/seed"
)

// TestSeedExportBefundfrei runs seed, real DSFinV-K export and check: every seeded Kassensitzung's
// archive must be free of findings. The seeder's fake TSE supplies realistic signature data.
func TestSeedExportBefundfrei(t *testing.T) {
	db := dbtest.Open(t.Context())
	dbreset.ResetDB(t, db)
	t.Cleanup(func() { dbreset.ResetDB(t, db) })

	ctx := context.Background()
	if err := seed.Run(ctx, db); err != nil {
		t.Fatalf("seed.Run: %v", err)
	}

	export := exportApp.Export{
		KassenjournalRepo:   kassenjournal_repo.NewRepository(db),
		KassensitzungenRepo: kassensitzungen_repo.NewRepository(db),
		BetreiberRepo:       betreiber_repo.NewRepository(db),
		TSERepo:             tse_repo.NewRepository(db),
		TischRepo:           tisch_repo.NewRepository(db),
		Version:             "integration-test",
	}

	// The seeder creates three Kassensitzungen (two closed, one open).
	for _, znr := range []int{1, 2, 3} {
		archiv, err := export.Erstellen(ctx, znr)
		if err != nil {
			t.Fatalf("Export Kassensitzung %d: %v", znr, err)
		}

		befunde, err := dsfinvkpruefung.PruefenBytes(archiv.Inhalt)
		if err != nil {
			t.Fatalf("Prüfung Kassensitzung %d: %v", znr, err)
		}
		if len(befunde) != 0 {
			for _, b := range befunde {
				t.Errorf("Kassensitzung %d Befund: %s", znr, b.String())
			}
		}
	}
}
