package application

import (
	"context"
	"testing"
	"time"

	"github.com/nicograef/jotti/backend/domain/betreiber"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

// 2026-07-01T23:30:00Z ist in Europe/Berlin (Sommerzeit, UTC+2) bereits der
// 2. Juli. Das Meldedatum folgt dem Wandkalender, nicht der UTC-Uhr.
func TestSetzeElsterMeldung_MeldedatumInBerlinerZeit(t *testing.T) {
	repo := repotest.NewBetreiberRepo(&betreiber.Betreiber{Vereinsname: "Musterverein e.V."}, nil)
	command := Command{
		BetreiberRepo: repo,
		now:           func() time.Time { return time.Date(2026, 7, 1, 23, 30, 0, 0, time.UTC) },
	}

	if err := command.SetzeElsterMeldung(context.Background()); err != nil {
		t.Fatalf("SetzeElsterMeldung failed: %v", err)
	}

	want := time.Date(2026, 7, 2, 0, 0, 0, 0, time.UTC)
	b, err := repo.GetBetreiber(context.Background())
	if err != nil || b.ElsterGemeldetAm == nil || !b.ElsterGemeldetAm.Equal(want) {
		t.Errorf("ElsterGemeldetAm = %v (err %v), want %s", b.ElsterGemeldetAm, err, want.Format(time.RFC3339))
	}
}
