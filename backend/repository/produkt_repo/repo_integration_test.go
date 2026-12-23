//go:build integration

package produkt_repo

import (
	"context"
	"errors"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	dbpkg "github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/db/dbtest"
	"github.com/nicograef/jotti/backend/domain/produkt"
	"github.com/nicograef/jotti/backend/domain/steuer"
)

func setup(t *testing.T) (Repository, func(t *testing.T)) {
	db := dbtest.Open(t.Context())

	// Clean up in correct order due to foreign key constraints
	_, err := db.Exec("DELETE FROM produkt_varianten")
	if err != nil {
		t.Fatalf("Failed to clean produkt_varianten table: %v", err)
	}
	_, err = db.Exec("DELETE FROM produkte")
	if err != nil {
		t.Fatalf("Failed to clean produkte table: %v", err)
	}

	return NewRepository(db), func(t *testing.T) {
		_, err = db.Exec("DELETE FROM produkt_varianten")
		if err != nil {
			t.Fatalf("Failed to clean produkt_varianten table: %v", err)
		}
		_, err = db.Exec("DELETE FROM produkte")
		if err != nil {
			t.Fatalf("Failed to clean produkte table: %v", err)
		}

		_ = db.Close()
	}
}

func newProdukt(name string, kategorie produkt.Kategorie) produkt.Produkt {
	now := time.Now().UTC()
	steuersatz := steuer.RegelSteuersatz
	if kategorie == produkt.EssenKategorie {
		steuersatz = steuer.ErmaessigtSteuersatz
	}
	if kategorie == produkt.SonstigesKategorie {
		steuersatz = steuer.BefreitSteuersatz
	}

	return produkt.Produkt{
		Name:       name,
		Kategorie:  kategorie,
		Steuersatz: steuersatz,
		Status:     produkt.ActiveStatus,
		Varianten:  []produkt.Variante{},
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}

func newVariante(name string, preisCents int, status produkt.Status) produkt.Variante {
	now := time.Now().UTC()
	return produkt.Variante{
		Name:       name,
		PreisCents: preisCents,
		Status:     status,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}

func TestGetAllProdukte(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	_, _ = repo.CreateProdukt(ctx, newProdukt("Produkt 1", produkt.EssenKategorie))
	_, _ = repo.CreateProdukt(ctx, newProdukt("Produkt 2", produkt.GetraenkKategorie))

	produkte, err := repo.GetAllProdukte(ctx)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(produkte) != 2 {
		t.Errorf("Expected 2 produkte, got %d", len(produkte))
	}
}

func TestGetAllProdukte_WithVarianten(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	produktID, _ := repo.CreateProdukt(ctx, newProdukt("Pizza", produkt.EssenKategorie))
	_, _ = repo.CreateVariante(ctx, produktID, newVariante("Small", 899, produkt.ActiveStatus))
	_, _ = repo.CreateVariante(ctx, produktID, newVariante("Large", 1299, produkt.ActiveStatus))

	produkte, err := repo.GetAllProdukte(ctx)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(produkte) != 1 {
		t.Fatalf("Expected 1 produkt, got %d", len(produkte))
	}
	if len(produkte[0].Varianten) != 2 {
		t.Errorf("Expected 2 varianten, got %d", len(produkte[0].Varianten))
	}
}

func TestGetActiveProdukte(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()

	// Produkt with active variante
	produkt1ID, _ := repo.CreateProdukt(ctx, newProdukt("Produkt 1", produkt.EssenKategorie))
	_, _ = repo.CreateVariante(ctx, produkt1ID, newVariante("Regular", 999, produkt.ActiveStatus))

	// Produkt with only inactive variante
	produkt2ID, _ := repo.CreateProdukt(ctx, newProdukt("Produkt 2", produkt.EssenKategorie))
	_, _ = repo.CreateVariante(ctx, produkt2ID, newVariante("Regular", 999, produkt.InactiveStatus))

	// Produkt with no varianten
	_, _ = repo.CreateProdukt(ctx, newProdukt("Produkt 3", produkt.EssenKategorie))

	produkte, err := repo.GetActiveProdukte(ctx)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(produkte) != 1 {
		t.Fatalf("Expected 1 produkt with active varianten, got %d", len(produkte))
	}
	if produkte[0].Name != "Produkt 1" {
		t.Errorf("Expected 'Produkt 1', got %s", produkte[0].Name)
	}
}

func TestGetProdukt(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	produktID, _ := repo.CreateProdukt(ctx, newProdukt("Burger", produkt.EssenKategorie))
	_, _ = repo.CreateVariante(ctx, produktID, newVariante("Single", 599, produkt.ActiveStatus))
	_, _ = repo.CreateVariante(ctx, produktID, newVariante("Double", 899, produkt.ActiveStatus))

	p, err := repo.GetProdukt(ctx, produktID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if p.Name != "Burger" {
		t.Errorf("Expected 'Burger', got %s", p.Name)
	}
	if len(p.Varianten) != 2 {
		t.Errorf("Expected 2 varianten, got %d", len(p.Varianten))
	}
}

func TestGetProdukt_NotFound(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	_, err := repo.GetProdukt(ctx, 999999)

	if !errors.Is(err, dbpkg.ErrNotFound) {
		t.Errorf("Expected ErrNotFound, got %v", err)
	}
}

func TestCreateProdukt_MitVariante(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()

	// The CHECK on preis_cents refuses the Variante after the Produkt row is written.
	kaputt := newProdukt("Eistee", produkt.GetraenkKategorie)
	kaputt.Varianten = []produkt.Variante{newVariante("Normal", -1, produkt.ActiveStatus)}
	if _, err := repo.CreateProdukt(ctx, kaputt); err == nil {
		t.Fatal("expected an error for a negative price")
	}
	alle, err := repo.GetAllProdukte(ctx)
	if err != nil {
		t.Fatalf("GetAllProdukte: %v", err)
	}
	if len(alle) != 0 {
		t.Fatalf("expected no produkt after the failed variante, got %+v", alle)
	}

	p := newProdukt("Eistee", produkt.GetraenkKategorie)
	p.Varianten = []produkt.Variante{newVariante("Normal", 280, produkt.ActiveStatus)}
	id, err := repo.CreateProdukt(ctx, p)
	if err != nil {
		t.Fatalf("CreateProdukt: %v", err)
	}
	got, err := repo.GetProdukt(ctx, id)
	if err != nil {
		t.Fatalf("GetProdukt: %v", err)
	}
	if len(got.Varianten) != 1 || got.Varianten[0].Name != "Normal" || got.Varianten[0].PreisCents != 280 {
		t.Errorf("expected one Variante Normal for 280, got %+v", got.Varianten)
	}
}

// Every read path carries the flag: the admin list, the service list, the single
// read and the batch read that enrichment uses.
func TestCreateProdukt_StoresPfand(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	p := newProdukt("Pfand", produkt.GetraenkKategorie)
	p.Pfand = true
	produktID, err := repo.CreateProdukt(ctx, p)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	_, _ = repo.CreateVariante(ctx, produktID, newVariante("Glas", 200, produkt.ActiveStatus))
	_, _ = repo.CreateProdukt(ctx, newProdukt("Bier", produkt.GetraenkKategorie))

	einzeln, err := repo.GetProdukt(ctx, produktID)
	if err != nil {
		t.Fatalf("GetProdukt: %v", err)
	}
	if !einzeln.Pfand {
		t.Error("GetProdukt: expected Pfand true")
	}

	alle, err := repo.GetAllProdukte(ctx)
	if err != nil {
		t.Fatalf("GetAllProdukte: %v", err)
	}
	pfandProNamen := map[string]bool{}
	for i := range alle {
		pfandProNamen[alle[i].Name] = alle[i].Pfand
	}
	if !pfandProNamen["Pfand"] || pfandProNamen["Bier"] {
		t.Errorf("GetAllProdukte: expected Pfand only on \"Pfand\", got %v", pfandProNamen)
	}

	aktive, err := repo.GetActiveProdukte(ctx)
	if err != nil {
		t.Fatalf("GetActiveProdukte: %v", err)
	}
	if len(aktive) != 1 || !aktive[0].Pfand {
		t.Errorf("GetActiveProdukte: expected one Pfand-Produkt, got %+v", aktive)
	}

	batch, err := repo.GetProdukteByIDs(ctx, []int{produktID})
	if err != nil {
		t.Fatalf("GetProdukteByIDs: %v", err)
	}
	if !batch[produktID].Pfand {
		t.Error("GetProdukteByIDs: expected Pfand true")
	}
}

// Setting and clearing both persist, so the update writes the flag instead of
// keeping the stored value.
func TestUpdateProdukt_StoresPfand(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	p := newProdukt("Pfand", produkt.GetraenkKategorie)
	produktID, err := repo.CreateProdukt(ctx, p)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	p.ID = produktID

	for _, want := range []bool{true, false} {
		p.Pfand = want
		if err := repo.UpdateProdukt(ctx, p); err != nil {
			t.Fatalf("UpdateProdukt(Pfand=%v): %v", want, err)
		}
		updated, err := repo.GetProdukt(ctx, produktID)
		if err != nil {
			t.Fatalf("GetProdukt: %v", err)
		}
		if updated.Pfand != want {
			t.Errorf("Expected Pfand %v, got %v", want, updated.Pfand)
		}
	}
}

func TestUpdateProdukt(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	p := newProdukt("Original Produkt", produkt.EssenKategorie)
	produktID, _ := repo.CreateProdukt(ctx, p)

	p.ID = produktID
	p.Name = "Updated Name"
	p.Kategorie = produkt.GetraenkKategorie
	err := repo.UpdateProdukt(ctx, p)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	updated, err := repo.GetProdukt(ctx, produktID)
	if err != nil {
		t.Fatalf("Expected no error retrieving produkt, got %v", err)
	}
	if updated.Name != "Updated Name" {
		t.Errorf("Expected produkt name 'Updated Name', got %s", updated.Name)
	}
	if updated.Kategorie != produkt.GetraenkKategorie {
		t.Errorf("Expected produkt category 'getraenk', got %s", updated.Kategorie)
	}
}

func TestUpdateProdukt_NotFound(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	err := repo.UpdateProdukt(ctx, produkt.Produkt{ID: 999999, Name: "Updated Name", Kategorie: produkt.GetraenkKategorie, Steuersatz: steuer.RegelSteuersatz, Status: produkt.ActiveStatus, UpdatedAt: time.Now().UTC()})

	if !errors.Is(err, dbpkg.ErrNotFound) {
		t.Errorf("Expected ErrNotFound, got %v", err)
	}
}

func TestGetVariante(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	produktID, _ := repo.CreateProdukt(ctx, newProdukt("Cola", produkt.GetraenkKategorie))
	varianteID, _ := repo.CreateVariante(ctx, produktID, newVariante("0.5L", 299, produkt.ActiveStatus))

	v, err := repo.GetVariante(ctx, varianteID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if v.Name != "0.5L" {
		t.Errorf("Expected '0.5L', got %s", v.Name)
	}
	if v.PreisCents != 299 {
		t.Errorf("Expected price 299, got %d", v.PreisCents)
	}
	if v.Status != produkt.ActiveStatus {
		t.Errorf("Expected status 'active', got %s", v.Status)
	}
}

func TestGetVariante_NotFound(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	_, err := repo.GetVariante(ctx, 999999)

	if !errors.Is(err, dbpkg.ErrNotFound) {
		t.Errorf("Expected ErrNotFound, got %v", err)
	}
}

func TestUpdateVariante(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	produktID, _ := repo.CreateProdukt(ctx, newProdukt("Cola", produkt.GetraenkKategorie))
	varianteID, _ := repo.CreateVariante(ctx, produktID, newVariante("0.5L", 299, produkt.ActiveStatus))

	v := produkt.Variante{
		ID:         varianteID,
		Name:       "1.0L",
		PreisCents: 499,
		Status:     produkt.InactiveStatus,
	}
	err := repo.UpdateVariante(ctx, v)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	updated, _ := repo.GetVariante(ctx, varianteID)
	if updated.Name != "1.0L" {
		t.Errorf("Expected '1.0L', got %s", updated.Name)
	}
	if updated.PreisCents != 499 {
		t.Errorf("Expected price 499, got %d", updated.PreisCents)
	}
	if updated.Status != produkt.InactiveStatus {
		t.Errorf("Expected status 'inactive', got %s", updated.Status)
	}
}

func TestUpdateVariante_NotFound(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	err := repo.UpdateVariante(ctx, produkt.Variante{ID: 999999, Name: "Test", PreisCents: 100, Status: produkt.ActiveStatus})

	if !errors.Is(err, dbpkg.ErrNotFound) {
		t.Errorf("Expected ErrNotFound, got %v", err)
	}
}

func TestDeletedVariantenNotReturned(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	produktID, _ := repo.CreateProdukt(ctx, newProdukt("Pizza", produkt.EssenKategorie))
	_, _ = repo.CreateVariante(ctx, produktID, newVariante("Small", 899, produkt.ActiveStatus))
	deletedVarianteID, _ := repo.CreateVariante(ctx, produktID, newVariante("Large", 1299, produkt.ActiveStatus))

	// Simulate soft delete by updating status to 'deleted'
	_, _ = repo.db.ExecContext(ctx, "UPDATE produkt_varianten SET status = 'deleted' WHERE id = $1", deletedVarianteID)

	p, err := repo.GetProdukt(ctx, produktID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(p.Varianten) != 1 {
		t.Fatalf("Expected 1 variante (deleted should be excluded), got %d", len(p.Varianten))
	}
	if p.Varianten[0].Name != "Small" {
		t.Errorf("Expected 'Small' variante, got %s", p.Varianten[0].Name)
	}
}

func TestVarianteOrderStableAfterUpdate(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	produktID, _ := repo.CreateProdukt(ctx, newProdukt("Pizza", produkt.EssenKategorie))

	firstID, _ := repo.CreateVariante(ctx, produktID, newVariante("Klein", 899, produkt.ActiveStatus))
	middleID, _ := repo.CreateVariante(ctx, produktID, newVariante("Mittel", 1099, produkt.ActiveStatus))
	lastID, _ := repo.CreateVariante(ctx, produktID, newVariante("Groß", 1299, produkt.ActiveStatus))

	// Updating the middle variante must not change its position in the aggregated
	// variante list — without ORDER BY in the json_agg, Postgres may reorder rows.
	err := repo.UpdateVariante(ctx, produkt.Variante{
		ID:         middleID,
		Name:       "Mittel neu",
		PreisCents: 1150,
		Status:     produkt.ActiveStatus,
	})
	if err != nil {
		t.Fatalf("Expected no error updating variante, got %v", err)
	}

	wantOrder := []int{firstID, middleID, lastID}

	p, err := repo.GetProdukt(ctx, produktID)
	if err != nil {
		t.Fatalf("Expected no error from GetProdukt, got %v", err)
	}
	assertVarianteOrder(t, "GetProdukt", p.Varianten, wantOrder)

	all, err := repo.GetAllProdukte(ctx)
	if err != nil {
		t.Fatalf("Expected no error from GetAllProdukte, got %v", err)
	}
	assertVarianteOrder(t, "GetAllProdukte", all[0].Varianten, wantOrder)

	active, err := repo.GetActiveProdukte(ctx)
	if err != nil {
		t.Fatalf("Expected no error from GetActiveProdukte, got %v", err)
	}
	assertVarianteOrder(t, "GetActiveProdukte", active[0].Varianten, wantOrder)
}

func assertVarianteOrder(t *testing.T, query string, varianten []produkt.Variante, wantIDs []int) {
	t.Helper()
	if len(varianten) != len(wantIDs) {
		t.Fatalf("%s: expected %d varianten, got %d", query, len(wantIDs), len(varianten))
	}
	for i, wantID := range wantIDs {
		if varianten[i].ID != wantID {
			t.Errorf("%s: expected variante ID %d at position %d, got %d", query, wantID, i, varianten[i].ID)
		}
	}
}

// The link travels through the view (GetProdukt, GetAllProdukte) and the plain row (GetVariante),
// and a status change written back through UpdateVariante keeps it.
func TestPfandVerknuepfung_Roundtrip(t *testing.T) {
	repo, teardown := setup(t)
	defer teardown(t)

	ctx := context.Background()
	pfand := newProdukt("Glaspfand", produkt.GetraenkKategorie)
	pfand.Pfand = true
	pfandID, _ := repo.CreateProdukt(ctx, pfand)
	glasID, _ := repo.CreateVariante(ctx, pfandID, newVariante("Glas", 200, produkt.ActiveStatus))
	bierID, _ := repo.CreateProdukt(ctx, newProdukt("Bier", produkt.GetraenkKategorie))
	bier := newVariante("0,5 l", 400, produkt.ActiveStatus)
	bier.PfandVarianteID = &glasID
	bierVarianteID, err := repo.CreateVariante(ctx, bierID, bier)
	if err != nil {
		t.Fatalf("Expected no error creating variante, got %v", err)
	}

	pruefe := func(t *testing.T, schritt string) {
		t.Helper()
		v, err := repo.GetVariante(ctx, bierVarianteID)
		if err != nil {
			t.Fatalf("%s: GetVariante: %v", schritt, err)
		}
		assertPfandVerweis(t, schritt+" GetVariante", v.PfandVarianteID, glasID)

		p, err := repo.GetProdukt(ctx, bierID)
		if err != nil {
			t.Fatalf("%s: GetProdukt: %v", schritt, err)
		}
		assertPfandVerweis(t, schritt+" GetProdukt", p.Varianten[0].PfandVarianteID, glasID)

		alle, err := repo.GetAllProdukte(ctx)
		if err != nil {
			t.Fatalf("%s: GetAllProdukte: %v", schritt, err)
		}
		for _, p := range alle {
			for _, v := range p.Varianten {
				switch v.ID {
				case bierVarianteID:
					assertPfandVerweis(t, schritt+" GetAllProdukte", v.PfandVarianteID, glasID)
				case glasID:
					if v.PfandVarianteID != nil {
						t.Errorf("%s GetAllProdukte: expected no Pfand on Glas, got %d", schritt, *v.PfandVarianteID)
					}
				}
			}
		}
	}

	pruefe(t, "angelegt")

	for _, schritt := range []struct {
		name   string
		action func(*produkt.Variante)
	}{
		{"deaktiviert", (*produkt.Variante).Deactivate},
		{"aktiviert", (*produkt.Variante).Activate},
	} {
		v, err := repo.GetVariante(ctx, bierVarianteID)
		if err != nil {
			t.Fatalf("%s: GetVariante: %v", schritt.name, err)
		}
		schritt.action(&v)
		if err := repo.UpdateVariante(ctx, v); err != nil {
			t.Fatalf("%s: UpdateVariante: %v", schritt.name, err)
		}
		pruefe(t, schritt.name)
	}
}

func assertPfandVerweis(t *testing.T, wo string, got *int, want int) {
	t.Helper()
	if got == nil || *got != want {
		t.Errorf("%s: expected PfandVarianteID %d, got %v", wo, want, got)
	}
}
