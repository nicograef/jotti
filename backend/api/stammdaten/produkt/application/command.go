package application

import (
	"context"
	"slices"

	"github.com/nicograef/jotti/backend/domain/produkt"
	"github.com/nicograef/jotti/backend/domain/steuer"
	"github.com/nicograef/jotti/backend/internal/logging"
)

type produktRepo interface {
	GetProdukt(ctx context.Context, produktID int) (produkt.Produkt, error)
	GetAllProdukte(ctx context.Context) ([]produkt.Produkt, error)
	CreateProdukt(ctx context.Context, produkt produkt.Produkt) (int, error)
	UpdateProdukt(ctx context.Context, produkt produkt.Produkt) error
	GetVariante(ctx context.Context, varianteID int) (produkt.Variante, error)
	CreateVariante(ctx context.Context, produktID int, variante produkt.Variante) (int, error)
	UpdateVariante(ctx context.Context, variante produkt.Variante) error
	UpdateVarianten(ctx context.Context, varianten []produkt.Variante) error
	DeleteVariante(ctx context.Context, variante produkt.Variante) error
	DeleteProduktMitVarianten(ctx context.Context, produkt produkt.Produkt) error
	VerschiebeProdukt(ctx context.Context, produktID int, hoch bool) error
	VerschiebeVariante(ctx context.Context, varianteID int, hoch bool) error
	SortiereVariantenAlphabetisch(ctx context.Context, produktID int) error
}

type Command struct {
	ProduktRepo produktRepo
}

// ErsteVariante is the Variante a new Produkt starts with.
type ErsteVariante struct {
	Name       string
	PreisCents int
}

// CreateProdukt creates the Produkt and its first Variante together or not at all; ersteVariante nil
// creates a Produkt without Varianten.
func (c Command) CreateProdukt(ctx context.Context, name string, kategorie produkt.Kategorie, steuersatz steuer.Steuersatz, pfand bool, ersteVariante *ErsteVariante) (int, error) {
	log := logging.FromContext(ctx)

	p, err := produkt.NewProdukt(name, kategorie, steuersatz, pfand)
	if err != nil {
		log.Warn("Invalid produkt data", "error", err, "produkt_name", name)
		return 0, ErrInvalidProduktData
	}

	if ersteVariante != nil {
		variante, err := produkt.NewVariante(ersteVariante.Name, ersteVariante.PreisCents, nil)
		if err != nil {
			log.Warn("Invalid variante data", "error", err, "variante_name", ersteVariante.Name)
			return 0, ErrInvalidVarianteData
		}
		p.Varianten = append(p.Varianten, variante)
	}

	produktID, err := c.ProduktRepo.CreateProdukt(ctx, p)
	if err != nil {
		return 0, fromProduktError(err, log, "creation", "name", p.Name)
	}

	log.Info("Produkt created", "produkt_id", produktID)
	return produktID, nil
}

func (c Command) UpdateProdukt(ctx context.Context, produktID int, name string, kategorie produkt.Kategorie, steuersatz steuer.Steuersatz, pfand bool) error {
	log := logging.FromContext(ctx)

	produkt, err := c.ProduktRepo.GetProdukt(ctx, produktID)
	if err != nil {
		return fromProduktError(err, log, "update", "produkt_id", produktID)
	}

	err = produkt.UpdateDetails(name, kategorie, steuersatz, pfand)
	if err != nil {
		log.Warn("Invalid produkt data for update", "error", err, "produkt_id", produktID)
		return ErrInvalidProduktData
	}

	if err := c.pruefePfandVerknuepfungen(ctx, produkt); err != nil {
		return err
	}

	err = c.ProduktRepo.UpdateProdukt(ctx, produkt)
	if err != nil {
		return fromProduktError(err, log, "update", "produkt_id", produktID, "name", produkt.Name)
	}

	log.Info("Produkt updated", "produkt_id", produktID)
	return nil
}

// VerschiebeProdukt tauscht das Produkt mit seinem Nachbarn in derselben
// Kategorie. Am Rand der Kategorie bleibt die Reihenfolge unverändert.
func (c Command) VerschiebeProdukt(ctx context.Context, produktID int, richtung produkt.Richtung) error {
	log := logging.FromContext(ctx)

	err := c.ProduktRepo.VerschiebeProdukt(ctx, produktID, richtung == produkt.RichtungHoch)
	if err != nil {
		return fromProduktError(err, log, "move", "produkt_id", produktID)
	}

	log.Info("Produkt moved", "produkt_id", produktID, "richtung", string(richtung))
	return nil
}

// CreateVariante: pfandVarianteID nil means no Pfand.
func (c Command) CreateVariante(ctx context.Context, produktID int, name string, preisCents int, pfandVarianteID *int) (int, error) {
	log := logging.FromContext(ctx)

	_, err := c.ProduktRepo.GetProdukt(ctx, produktID)
	if err != nil {
		return 0, fromProduktError(err, log, "variante creation", "produkt_id", produktID)
	}

	variante, err := produkt.NewVariante(name, preisCents, pfandVarianteID)
	if err != nil {
		log.Warn("Invalid variante data", "error", err, "variante_name", name)
		return 0, ErrInvalidVarianteData
	}

	if pfandVarianteID != nil {
		istQuelle := func(p produkt.Produkt) bool { return p.ID == produktID }
		if err := c.pruefePfandVerknuepfung(ctx, istQuelle, ErrProduktNotFound, *pfandVarianteID); err != nil {
			return 0, err
		}
	}

	varianteID, err := c.ProduktRepo.CreateVariante(ctx, produktID, variante)
	if err != nil {
		log.Error("Failed to create variante", "error", err, "produkt_id", produktID, "name", variante.Name)
		return 0, ErrDatabase
	}

	log.Info("Variante created", "variante_id", varianteID, "produkt_id", produktID)
	return varianteID, nil
}

// UpdateVariante: pfandVarianteID nil removes the Pfand.
func (c Command) UpdateVariante(ctx context.Context, varianteID int, name string, preisCents int, pfandVarianteID *int) error {
	log := logging.FromContext(ctx)

	variante, err := c.ProduktRepo.GetVariante(ctx, varianteID)
	if err != nil {
		return fromVarianteError(err, log, "update", "variante_id", varianteID)
	}

	err = variante.UpdateDetails(name, preisCents, pfandVarianteID)
	if err != nil {
		log.Warn("Invalid variante data for update", "error", err, "variante_id", varianteID)
		return ErrInvalidVarianteData
	}

	if pfandVarianteID != nil {
		istQuelle := func(p produkt.Produkt) bool { return enthaeltVariante(p, varianteID) }
		if err := c.pruefePfandVerknuepfung(ctx, istQuelle, ErrVarianteNotFound, *pfandVarianteID); err != nil {
			return err
		}
	}

	err = c.ProduktRepo.UpdateVariante(ctx, variante)
	if err != nil {
		log.Error("Failed to update variante", "error", err, "variante_id", varianteID)
		return ErrDatabase
	}

	log.Info("Variante updated", "variante_id", varianteID)
	return nil
}

// pruefePfandVerknuepfung loads the whole Admin catalogue: a few dozen Varianten per club, and
// the rule needs the target's Produkt. Two Admins writing at once are not locked against each
// other. istQuelle picks the linking Produkt; quelleFehlt answers when none matches.
func (c Command) pruefePfandVerknuepfung(ctx context.Context, istQuelle func(produkt.Produkt) bool, quelleFehlt error, pfandVarianteID int) error {
	log := logging.FromContext(ctx)

	katalog, err := c.ProduktRepo.GetAllProdukte(ctx)
	if err != nil {
		log.Error("Failed to load produkt catalogue", "error", err)
		return ErrDatabase
	}
	quelle := slices.IndexFunc(katalog, istQuelle)
	if quelle < 0 {
		log.Warn("Linking produkt not in catalogue", "pfand_variante_id", pfandVarianteID)
		return quelleFehlt
	}
	// A missing target leaves the zero Produkt, which PruefePfandVerknuepfung rejects.
	var ziel produkt.Produkt
	if i := slices.IndexFunc(katalog, func(p produkt.Produkt) bool { return enthaeltVariante(p, pfandVarianteID) }); i >= 0 {
		ziel = katalog[i]
	}

	if err := produkt.PruefePfandVerknuepfung(katalog[quelle], ziel, pfandVarianteID); err != nil {
		log.Warn("Pfand-Verknüpfung rejected", "error", err, "produkt_id", katalog[quelle].ID, "pfand_variante_id", pfandVarianteID)
		return err
	}
	return nil
}

// pruefePfandVerknuepfungen checks the links of the changed Produkt p against the catalogue, in
// which p replaces its stored version: a new Steuersatz or Pfand flag must not break a link.
func (c Command) pruefePfandVerknuepfungen(ctx context.Context, p produkt.Produkt) error {
	log := logging.FromContext(ctx)

	katalog, err := c.ProduktRepo.GetAllProdukte(ctx)
	if err != nil {
		log.Error("Failed to load produkt catalogue", "error", err)
		return ErrDatabase
	}
	if i := slices.IndexFunc(katalog, func(k produkt.Produkt) bool { return k.ID == p.ID }); i >= 0 {
		katalog[i] = p
	}

	if err := produkt.PruefePfandVerknuepfungen(katalog, p.ID); err != nil {
		log.Warn("Produkt change breaks a Pfand-Verknüpfung", "error", err, "produkt_id", p.ID)
		return err
	}
	return nil
}

func enthaeltVariante(p produkt.Produkt, varianteID int) bool {
	return slices.ContainsFunc(p.Varianten, func(v produkt.Variante) bool { return v.ID == varianteID })
}

// VerschiebeVariante tauscht die Variante mit ihrem Nachbarn im selben Produkt.
// Am Rand der Variantenliste bleibt die Reihenfolge unverändert.
func (c Command) VerschiebeVariante(ctx context.Context, varianteID int, richtung produkt.Richtung) error {
	log := logging.FromContext(ctx)

	err := c.ProduktRepo.VerschiebeVariante(ctx, varianteID, richtung == produkt.RichtungHoch)
	if err != nil {
		return fromVarianteError(err, log, "move", "variante_id", varianteID)
	}

	log.Info("Variante moved", "variante_id", varianteID, "richtung", string(richtung))
	return nil
}

func (c Command) ActivateVariante(ctx context.Context, varianteID int) error {
	return c.applyVarianteStatusChange(ctx, varianteID, "Variante activated", func(v *produkt.Variante) { v.Activate() })
}

func (c Command) DeactivateVariante(ctx context.Context, varianteID int) error {
	return c.applyVarianteStatusChange(ctx, varianteID, "Variante deactivated", func(v *produkt.Variante) { v.Deactivate() })
}

// DeactivateAlleVarianten takes every active Variante of a Produkt off sale at once, so a failure
// never leaves the Produkt half deactivated during service.
func (c Command) DeactivateAlleVarianten(ctx context.Context, produktID int) error {
	log := logging.FromContext(ctx)

	p, err := c.ProduktRepo.GetProdukt(ctx, produktID)
	if err != nil {
		return fromProduktError(err, log, "varianten deactivation", "produkt_id", produktID)
	}

	aktive := []produkt.Variante{}
	for _, v := range p.Varianten {
		if v.Status == produkt.ActiveStatus {
			v.Deactivate()
			aktive = append(aktive, v)
		}
	}

	if err := c.ProduktRepo.UpdateVarianten(ctx, aktive); err != nil {
		log.Error("Failed to deactivate varianten", "error", err, "produkt_id", produktID)
		return ErrDatabase
	}

	log.Info("Varianten deactivated", "produkt_id", produktID, "count", len(aktive))
	return nil
}

func (c Command) applyVarianteStatusChange(ctx context.Context, varianteID int, successMsg string, action func(*produkt.Variante)) error {
	log := logging.FromContext(ctx)

	variante, err := c.ProduktRepo.GetVariante(ctx, varianteID)
	if err != nil {
		return fromVarianteError(err, log, "status change", "variante_id", varianteID)
	}

	action(&variante)

	if err := c.ProduktRepo.UpdateVariante(ctx, variante); err != nil {
		log.Error("Failed to update variante", "error", err, "variante_id", varianteID)
		return ErrDatabase
	}

	log.Info(successMsg, "variante_id", varianteID)
	return nil
}

func (c Command) DeleteProdukt(ctx context.Context, produktID int) error {
	log := logging.FromContext(ctx)

	produkt, err := c.ProduktRepo.GetProdukt(ctx, produktID)
	if err != nil {
		return fromProduktError(err, log, "deletion", "produkt_id", produktID)
	}

	for i := range produkt.Varianten {
		produkt.Varianten[i].Delete()
	}
	produkt.Delete()

	err = c.ProduktRepo.DeleteProduktMitVarianten(ctx, produkt)
	if err != nil {
		log.Error("Failed to delete produkt", "error", err, "produkt_id", produktID)
		return ErrDatabase
	}

	log.Info("Produkt deleted", "produkt_id", produktID)
	return nil
}

func (c Command) DeleteVariante(ctx context.Context, produktID int, varianteID int) error {
	log := logging.FromContext(ctx)

	eigenesProdukt, err := c.ProduktRepo.GetProdukt(ctx, produktID)
	if err != nil {
		return fromProduktError(err, log, "variante deletion", "produkt_id", produktID)
	}

	// Only a Variante of this Produkt is deleted; a foreign varianteId would delete another Produkt's.
	idx := slices.IndexFunc(eigenesProdukt.Varianten, func(v produkt.Variante) bool { return v.ID == varianteID })
	if idx < 0 {
		log.Warn("Variante does not belong to produkt", "produkt_id", produktID, "variante_id", varianteID)
		return ErrVarianteNotFound
	}
	variante := eigenesProdukt.Varianten[idx]
	variante.Delete()

	err = c.ProduktRepo.DeleteVariante(ctx, variante)
	if err != nil {
		log.Error("Failed to delete variante", "error", err, "variante_id", varianteID)
		return ErrDatabase
	}

	log.Info("Variante deleted", "variante_id", varianteID)
	return nil
}

// SortiereVariantenAlphabetisch ordnet die Varianten eines Produkts einmalig
// alphabetisch. Danach ist es eine gewöhnliche Reihenfolge, die sich mit den
// Pfeilen weiter anpassen lässt - bewusst kein dauerhafter Sortiermodus.
func (c Command) SortiereVariantenAlphabetisch(ctx context.Context, produktID int) error {
	log := logging.FromContext(ctx)

	if _, err := c.ProduktRepo.GetProdukt(ctx, produktID); err != nil {
		return fromProduktError(err, log, "sorting", "produkt_id", produktID)
	}

	if err := c.ProduktRepo.SortiereVariantenAlphabetisch(ctx, produktID); err != nil {
		log.Error("Failed to sort varianten", "error", err, "produkt_id", produktID)
		return ErrDatabase
	}

	log.Info("Varianten sorted alphabetically", "produkt_id", produktID)
	return nil
}
