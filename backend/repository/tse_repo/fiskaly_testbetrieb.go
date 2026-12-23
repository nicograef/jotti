//go:build integration

package tse_repo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/nicograef/jotti/backend/domain/tse"
)

// Setup and teardown of the TSS a live run signs against. The integration tag keeps it out of the program.

// TestTSSPIN is the admin PIN of every test TSS. It is no secret: it works only together with the API key,
// and a TEST TSS secures no real revenue.
const TestTSSPIN = "1234567890"

// The metadata marks a TSS as ours. A TSS without it belongs to someone else, and five wrong PINs block it.
const (
	testTSSMetadatenSchluessel = "jotti"
	testTSSMetadatenWert       = "testlauf"
)

// testTSSAbbauFrist bounds the teardown after a failed or cancelled setup.
const testTSSAbbauFrist = 5 * time.Minute

type TestTSS struct {
	ID       string
	ClientID string
}

type testTSSRequest struct {
	Metadata map[string]string `json:"metadata"`
}

type testTSSResponse struct {
	ID           string            `json:"_id"`
	State        string            `json:"state"`
	AdminPUK     string            `json:"admin_puk"`
	Metadata     map[string]string `json:"metadata"`
	TimeCreation int64             `json:"time_creation"` // Unix seconds
}

func (r testTSSResponse) zustand() tse.TSSZustand {
	return tse.TSSZustand(fiskalyZustand(r.State))
}

func (r testTSSResponse) istTestlauf() bool {
	return r.Metadata[testTSSMetadatenSchluessel] == testTSSMetadatenWert
}

// PruefeTestkonto fails unless the credentials belong to a fiskaly TEST account.
func (c *FiskalyTSESetupClient) PruefeTestkonto(ctx context.Context) error {
	umgebung, _, err := c.ListTSS(ctx)
	if err != nil {
		return err
	}
	if umgebung != tse.UmgebungTest {
		return fmt.Errorf("nur im TEST-Konto erlaubt, die Zugangsdaten gehören zu %q", umgebung)
	}
	return nil
}

// LegeTestTSSAn creates a marked TSS under tssID, brings it to INITIALIZED and registers a client with the
// serial number. If a step fails, the TSS disables itself, also when ctx was cancelled.
func (c *FiskalyTSESetupClient) LegeTestTSSAn(ctx context.Context, tssID, seriennummer string) (TestTSS, error) {
	tss := TestTSS{ID: tssID, ClientID: uuid.NewString()}
	erstellt := testTSSResponse{}
	body := testTSSRequest{Metadata: map[string]string{testTSSMetadatenSchluessel: testTSSMetadatenWert}}
	err := c.doJSONRequest(ctx, http.MethodPut, testTSSPfad(tss.ID), nil, body, mitAuth, &erstellt)
	if err != nil {
		// fiskaly may have created the TSS although the answer never arrived.
		err = fmt.Errorf("anlegen: %w", err)
	} else {
		err = c.richteTestTSSEin(ctx, tss, strings.TrimSpace(erstellt.AdminPUK), seriennummer)
	}
	if err == nil {
		return tss, nil
	}

	abbau, cancel := context.WithTimeout(context.WithoutCancel(ctx), testTSSAbbauFrist)
	defer cancel()
	if abbauErr := c.fuehreNachDisabled(abbau, tss.ID, strings.TrimSpace(erstellt.AdminPUK), TestTSSPIN); abbauErr != nil {
		return TestTSS{}, errors.Join(err, fmt.Errorf("TEST-TSS %s bleibt aktiv: %w", tss.ID, abbauErr))
	}
	return TestTSS{}, fmt.Errorf("TEST-TSS %s ist nicht aktiv, Einrichtung gescheitert: %w", tss.ID, err)
}

func (c *FiskalyTSESetupClient) richteTestTSSEin(ctx context.Context, tss TestTSS, puk, seriennummer string) error {
	if err := c.PersonalisiereTSS(ctx, tss.ID); err != nil {
		return fmt.Errorf("personalisieren: %w", err)
	}
	if err := c.SetAdminPIN(ctx, tss.ID, puk, TestTSSPIN); err != nil {
		return fmt.Errorf("Admin-PIN setzen: %w", err)
	}
	if err := c.AuthentifiziereAdmin(ctx, tss.ID, TestTSSPIN); err != nil {
		return fmt.Errorf("als Admin anmelden: %w", err)
	}
	if err := c.InitialisiereTSS(ctx, tss.ID); err != nil {
		return fmt.Errorf("initialisieren: %w", err)
	}
	if err := c.RegistriereClient(ctx, tss.ID, tss.ClientID, seriennummer); err != nil {
		return fmt.Errorf("client registrieren: %w", err)
	}
	return nil
}

// DeaktiviereTSS disables the TSS and confirms that it is DISABLED; one that does not exist is done.
// An empty pin stands for TestTSSPIN and is refused for a TSS without our metadata. The puk, if known,
// sets the pin on a TSS whose setup stopped before it had one.
func (c *FiskalyTSESetupClient) DeaktiviereTSS(ctx context.Context, tssID, pin, puk string) error {
	if pin == "" {
		tss, err := c.leseTestTSS(ctx, tssID)
		if istNichtGefunden(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if !tss.istTestlauf() {
			return fmt.Errorf("TSS %s trägt keine Metadaten %s: %s, ohne PIN bleibt sie unberührt", tssID, testTSSMetadatenSchluessel, testTSSMetadatenWert)
		}
		pin = TestTSSPIN
	}
	return c.fuehreNachDisabled(ctx, tssID, puk, pin)
}

// DeaktiviereAlteTestTSS disables marked TSS older than mindestalter, so parallel runs survive.
// A TSS it cannot disable only yields a warning.
func (c *FiskalyTSESetupClient) DeaktiviereAlteTestTSS(ctx context.Context, mindestalter time.Duration) error {
	liste, err := c.nichtDeaktivierteTSS(ctx)
	if err != nil {
		return err
	}
	for _, tss := range liste {
		alt := c.now().Sub(time.Unix(tss.TimeCreation, 0)) > mindestalter
		if !tss.istTestlauf() || !alt {
			continue
		}
		if err := c.fuehreNachDisabled(ctx, tss.ID, "", TestTSSPIN); err != nil {
			slog.Warn("Alte TEST-TSS bleibt aktiv", "tss_id", tss.ID, "error", err)
			continue
		}
		slog.Info("Alte TEST-TSS deaktiviert", "tss_id", tss.ID)
	}
	return nil
}

const tarAbfrageAbstand = time.Second

type tarExportResponse struct {
	State     string `json:"state"`
	Exception string `json:"exception"`
}

// ExportiereTAR returns the TAR archive with every log message of the TSS. ctx bounds the wait.
func (c *FiskalyTSESetupClient) ExportiereTAR(ctx context.Context, tssID string) ([]byte, error) {
	pfad := testTSSPfad(tssID) + "/export/" + uuid.NewString()
	export := tarExportResponse{}
	if err := c.doJSONRequest(ctx, http.MethodPut, pfad, nil, struct{}{}, mitAuth, &export); err != nil {
		return nil, fmt.Errorf("TAR-Export auslösen: %w", err)
	}
	for export.State != "COMPLETED" {
		if export.State == "ERROR" || export.State == "CANCELLED" {
			return nil, fmt.Errorf("TAR-Export endete als %s %s", export.State, export.Exception)
		}
		if err := c.sleep(ctx, tarAbfrageAbstand); err != nil {
			return nil, fmt.Errorf("TAR-Export steht auf %q: %w", export.State, err)
		}
		if err := c.doJSONRequest(ctx, http.MethodGet, pfad, nil, nil, mitAuth, &export); err != nil {
			return nil, fmt.Errorf("TAR-Export abfragen: %w", err)
		}
	}

	return c.ladeDatei(ctx, pfad+"/file")
}

// ladeDatei returns a binary answer, which doJSONRequest would try to decode.
func (c *fiskalyClient) ladeDatei(ctx context.Context, pfad string) ([]byte, error) {
	datei, err := c.sendOnce(ctx, c.httpClient, http.MethodGet, c.baseURL+pfad, nil, true)
	if err != nil {
		return nil, fmt.Errorf("datei laden: %w", err)
	}
	if datei.status != http.StatusOK {
		return nil, fmt.Errorf("datei laden: %w", mapAPIError(datei.status, datei.body))
	}
	return datei.body, nil
}

// TSSUebersicht describes one TSS that is not disabled.
type TSSUebersicht struct {
	ID       string
	State    string
	Erstellt time.Time
	Testlauf bool // carries our metadata
}

// ListeAktiveTSS returns every TSS that is not disabled. It changes none.
func (c *FiskalyTSESetupClient) ListeAktiveTSS(ctx context.Context) ([]TSSUebersicht, error) {
	liste, err := c.nichtDeaktivierteTSS(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]TSSUebersicht, 0, len(liste))
	for _, tss := range liste {
		out = append(out, TSSUebersicht{ID: tss.ID, State: tss.State, Erstellt: time.Unix(tss.TimeCreation, 0), Testlauf: tss.istTestlauf()})
	}
	return out, nil
}

func (c *FiskalyTSESetupClient) nichtDeaktivierteTSS(ctx context.Context) ([]testTSSResponse, error) {
	// Disabled TSS stay listed forever, so without the filter the page of 100 would fill up.
	query := url.Values{
		"states[0]": {string(tse.TSSCreated)},
		"states[1]": {string(tse.TSSUninitialized)},
		"states[2]": {string(tse.TSSInitialized)},
	}
	liste := struct {
		Data []testTSSResponse `json:"data"`
	}{}
	if err := c.doJSONRequest(ctx, http.MethodGet, "/api/v2/tss", query, nil, mitAuth, &liste); err != nil {
		return nil, fmt.Errorf("TSS auflisten: %w", mapSetupError(err))
	}
	return liste.Data, nil
}

// fuehreNachDisabled takes a TSS from any living state to DISABLED. CREATED has no direct way there:
// it goes through UNINITIALIZED with the PUK, which fiskaly shows only in CREATED.
func (c *FiskalyTSESetupClient) fuehreNachDisabled(ctx context.Context, tssID, puk, pin string) error {
	tss, err := c.leseTestTSS(ctx, tssID)
	if istNichtGefunden(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if tss.zustand() == tse.TSSDisabled {
		return nil
	}
	if err := c.setzeAbbauPIN(ctx, tssID, tss, puk, pin); err != nil {
		return err
	}
	if err := c.AuthentifiziereAdmin(ctx, tssID, pin); err != nil {
		return fmt.Errorf("als Admin anmelden: %w", err)
	}
	if err := c.patchTSSState(ctx, tssID, tse.TSSDisabled); err != nil {
		return fmt.Errorf("deaktivieren: %w", err)
	}

	tss, err = c.leseTestTSS(ctx, tssID)
	if err != nil {
		return err
	}
	if tss.zustand() != tse.TSSDisabled {
		return fmt.Errorf("TSS %s ist nach dem Deaktivieren %q", tssID, tss.State)
	}
	return nil
}

// setzeAbbauPIN gives a TSS that is not yet INITIALIZED the PIN its teardown logs in with.
func (c *FiskalyTSESetupClient) setzeAbbauPIN(ctx context.Context, tssID string, tss testTSSResponse, puk, pin string) error {
	switch tss.zustand() {
	case tse.TSSInitialized:
		return nil
	case tse.TSSCreated:
		if puk == "" {
			puk = strings.TrimSpace(tss.AdminPUK)
		}
		if err := c.PersonalisiereTSS(ctx, tssID); err != nil {
			return fmt.Errorf("personalisieren: %w", err)
		}
	case tse.TSSUninitialized:
	case tse.TSSDisabled, tse.TSSDeleted, tse.TSSDefective, tse.TSSEvicted:
		return fmt.Errorf("TSS %s ist im Zustand %q", tssID, tss.State)
	}
	if puk == "" {
		return nil
	}
	if err := c.SetAdminPIN(ctx, tssID, puk, pin); err != nil {
		return fmt.Errorf("Admin-PIN setzen: %w", err)
	}
	return nil
}

func (c *FiskalyTSESetupClient) leseTestTSS(ctx context.Context, tssID string) (testTSSResponse, error) {
	resp := testTSSResponse{}
	if err := c.doJSONRequest(ctx, http.MethodGet, testTSSPfad(tssID), nil, nil, mitAuth, &resp); err != nil {
		return testTSSResponse{}, fmt.Errorf("TSS %s lesen: %w", tssID, mapSetupError(err))
	}
	return resp, nil
}

func istNichtGefunden(err error) bool {
	var apiErr apiError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}

func testTSSPfad(tssID string) string {
	return "/api/v2/tss/" + url.PathEscape(tssID)
}
