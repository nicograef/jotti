//go:build integration

package tse_repo

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/nicograef/jotti/backend/domain/tse"
)

// DSFINVK DE builds a DSFinV-K export of its own from submitted Kassenabschlüsse. Only the live suite uses
// it, to cross-check jotti's export; the integration tag keeps it out of the program.

const (
	dsfinvkBaseURL     = "https://dsfinvk.fiskaly.com"
	dsfinvkPfad        = "/api/v1"
	dsfinvkAbfrageTakt = time.Second
)

// FiskalyDSFinVKClient speaks DSFINVK DE with the credentials of the SIGN DE account.
type FiskalyDSFinVKClient struct {
	*fiskalyClient
}

// DSFinVKMeldung is one entry of a closing's report.
type DSFinVKMeldung struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

func (m DSFinVKMeldung) IstWarnung() bool { return m.Severity == "WARNING" }

type dsfinvkZustand struct {
	State string `json:"state"`
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// NewFiskalyDSFinVKClient logs in and refuses any account but TEST.
func NewFiskalyDSFinVKClient(ctx context.Context, credentials tse.SetupCredentials) (*FiskalyDSFinVKClient, error) {
	base, err := newFiskalyClient(dsfinvkBaseURL, credentials.ApiKey, credentials.ApiSecret, nil)
	if err != nil {
		return nil, err
	}
	// The API has an auth path of its own, so the token goes straight into the cache. It lives five
	// minutes and is not renewed.
	antwort := authResponse{}
	body := map[string]string{"api_key": credentials.ApiKey, "api_secret": credentials.ApiSecret}
	if err := base.doJSONRequest(ctx, http.MethodPost, dsfinvkPfad+"/auth", nil, body, ohneAuth, &antwort); err != nil {
		return nil, fmt.Errorf("an DSFINVK DE anmelden: %w", err)
	}
	if umgebung := tse.Umgebung(strings.ToUpper(antwort.AccessTokenClaims.Env)); umgebung != tse.UmgebungTest {
		return nil, fmt.Errorf("nur im TEST-Konto erlaubt, die Zugangsdaten gehören zu %q", umgebung)
	}
	base.accessToken = antwort.AccessToken
	base.accessTokenEnv = tse.UmgebungTest
	base.expiresAt = time.Unix(antwort.AccessTokenExpiresAt, 0)
	return &FiskalyDSFinVKClient{fiskalyClient: base}, nil
}

// MeldeKasseAn registers the SIGN DE client as the cash register the closing belongs to.
func (c *FiskalyDSFinVKClient) MeldeKasseAn(ctx context.Context, clientID, tssID string) error {
	body := map[string]any{
		"cash_register_type": map[string]string{"type": "MASTER", "tss_id": tssID},
		"brand":              "jotti",
		"model":              "jotti mPOS",
		"software":           map[string]string{"brand": "jotti", "version": "live-test"},
		"base_currency_code": "EUR",
		"metadata":           map[string]string{testTSSMetadatenSchluessel: testTSSMetadatenWert},
	}
	if err := c.doJSONRequest(ctx, http.MethodPut, dsfinvkPfad+"/cash_registers/"+clientID, nil, body, mitAuth, nil); err != nil {
		return fmt.Errorf("kasse anmelden: %w", err)
	}
	return nil
}

// ReicheAbschlussEin submits a Kassenabschluss, waits until fiskaly has processed it and returns its report.
func (c *FiskalyDSFinVKClient) ReicheAbschlussEin(ctx context.Context, abschluss map[string]any) ([]DSFinVKMeldung, error) {
	pfad := dsfinvkPfad + "/cash_point_closings/" + uuid.NewString()
	if err := c.fuehreAus(ctx, pfad, abschluss); err != nil {
		return nil, fmt.Errorf("kassenabschluss: %w", err)
	}
	bericht := struct {
		Data []DSFinVKMeldung `json:"data"`
	}{}
	if err := c.doJSONRequest(ctx, http.MethodGet, pfad+"/reports", nil, nil, mitAuth, &bericht); err != nil {
		return nil, fmt.Errorf("bericht zum Kassenabschluss: %w", err)
	}
	return bericht.Data, nil
}

// LadeExport returns the ZIP fiskaly builds from the closings of the cash register created in the period.
func (c *FiskalyDSFinVKClient) LadeExport(ctx context.Context, clientID string, von, bis time.Time) ([]byte, error) {
	pfad := dsfinvkPfad + "/exports/" + uuid.NewString()
	body := map[string]any{"format": "zip", "client_id": clientID, "start_date": von.Unix(), "end_date": bis.Unix()}
	if err := c.fuehreAus(ctx, pfad, body); err != nil {
		return nil, fmt.Errorf("export: %w", err)
	}
	return c.ladeDatei(ctx, pfad+"/download")
}

// fuehreAus creates a resource and polls it until COMPLETED; ctx bounds the wait.
func (c *FiskalyDSFinVKClient) fuehreAus(ctx context.Context, pfad string, body map[string]any) error {
	zustand := dsfinvkZustand{}
	if err := c.doJSONRequest(ctx, http.MethodPut, pfad, nil, body, mitAuth, &zustand); err != nil {
		return err
	}
	for {
		switch zustand.State {
		case "COMPLETED":
			return nil
		case "PENDING", "WORKING":
		default:
			return fmt.Errorf("endete als %s: %s %s", zustand.State, zustand.Error.Code, zustand.Error.Message)
		}
		if err := c.sleep(ctx, dsfinvkAbfrageTakt); err != nil {
			return fmt.Errorf("steht auf %s: %w", zustand.State, err)
		}
		zustand = dsfinvkZustand{}
		if err := c.doJSONRequest(ctx, http.MethodGet, pfad, nil, nil, mitAuth, &zustand); err != nil {
			return err
		}
	}
}
