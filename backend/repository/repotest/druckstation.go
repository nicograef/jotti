package repotest

import (
	"context"
	"maps"

	"github.com/nicograef/jotti/backend/domain/druckstation"
)

// NewDruckstationRepo creates an in-memory Druckstation repository with the configured stations, keyed by
// Kategorie, and the Zusatzdrucker keyed by Variante-ID. A set err is returned by every method.
func NewDruckstationRepo(konfig map[string]druckstation.Druckstation, zusatzdrucker map[int]druckstation.Zusatzdrucker, err error) *DruckstationRepo {
	return &DruckstationRepo{konfig: maps.Clone(konfig), zusatzdrucker: maps.Clone(zusatzdrucker), err: err}
}

type DruckstationRepo struct {
	konfig        map[string]druckstation.Druckstation
	zusatzdrucker map[int]druckstation.Zusatzdrucker
	err           error
}

func (m *DruckstationRepo) GetKonfigurierteDruckstationen(_ context.Context) (map[string]druckstation.Druckstation, error) {
	if m.err != nil {
		return nil, m.err
	}
	return maps.Clone(m.konfig), nil
}

// GetZusatzdruckerJeVariante answers only the requested Varianten, like the repository.
func (m *DruckstationRepo) GetZusatzdruckerJeVariante(_ context.Context, varianteIDs []int) (map[int]druckstation.Zusatzdrucker, error) {
	if m.err != nil {
		return nil, m.err
	}
	result := make(map[int]druckstation.Zusatzdrucker)
	for _, id := range varianteIDs {
		if z, ok := m.zusatzdrucker[id]; ok {
			result[id] = z
		}
	}
	return result, nil
}
