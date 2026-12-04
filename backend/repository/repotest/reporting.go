package repotest

import (
	"context"

	"github.com/nicograef/jotti/backend/domain/reporting"
)

// ReportingRepo returns canned reads: the repository aggregates in SQL, which its integration
// tests cover, so a fake holds the aggregated results rather than computing them.
type ReportingRepo struct {
	Data             reporting.ReportingData
	Live             reporting.LiveReportingData
	EigeneUebersicht reporting.EigeneUebersicht
	ProduktStatistik []reporting.ProduktStatistikZeile
	Err              error
}

func (m *ReportingRepo) GetReporting(_ context.Context, _ int) (reporting.ReportingData, error) {
	return m.Data, m.Err
}

func (m *ReportingRepo) GetEigeneUebersicht(_ context.Context, _ int, _ int) (reporting.EigeneUebersicht, error) {
	return m.EigeneUebersicht, m.Err
}

func (m *ReportingRepo) GetLiveReporting(_ context.Context, _ int) (reporting.LiveReportingData, error) {
	return m.Live, m.Err
}

func (m *ReportingRepo) GetProduktStatistik(_ context.Context, _ int) ([]reporting.ProduktStatistikZeile, error) {
	return m.ProduktStatistik, m.Err
}
