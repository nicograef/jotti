//go:build integration

// Command fiskaly-test builds and removes the TSS of a live run in a fiskaly TEST account.
// It reads FISKALY_TEST_API_KEY and FISKALY_TEST_API_SECRET and aborts on any other account.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/nicograef/jotti/backend/domain/tse"
	"github.com/nicograef/jotti/backend/repository/tse_repo"
)

const aufruf = `Aufruf:
  fiskaly-test aufraeumen               deaktiviert vergessene TSS älterer Läufe
  fiskaly-test anlegen <Seriennummer> [Datei]
                                        legt eine TSS mit Client an, gibt "<TSS-ID> <Client-ID>" aus;
                                        schreibt die TSS-ID vorher in die Datei, für den Abbau nach einem Abbruch
  fiskaly-test abbauen <TSS-ID> [PIN]   deaktiviert eine TSS; ohne PIN nur eine selbst angelegte`

// mindestalter spares the TSS of runs still in progress.
const mindestalter = 2 * time.Hour

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:])
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, "fiskaly-test:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	var befehl func(client *tse_repo.FiskalyTSESetupClient) error
	switch {
	case len(args) == 1 && args[0] == "aufraeumen":
		befehl = func(client *tse_repo.FiskalyTSESetupClient) error {
			return client.DeaktiviereAlteTestTSS(ctx, mindestalter)
		}
	case (len(args) == 2 || len(args) == 3) && args[0] == "anlegen":
		befehl = func(client *tse_repo.FiskalyTSESetupClient) error {
			tssID := uuid.NewString()
			if len(args) == 3 {
				if err := os.WriteFile(args[2], []byte(tssID+"\n"), 0o600); err != nil { //nolint:gosec // the caller names the file
					return err
				}
			}
			tss, err := client.LegeTestTSSAn(ctx, tssID, args[1])
			if err == nil {
				fmt.Println(tss.ID, tss.ClientID)
			}
			return err
		}
	case (len(args) == 2 || len(args) == 3) && args[0] == "abbauen":
		pin := strings.Join(args[2:], "")
		befehl = func(client *tse_repo.FiskalyTSESetupClient) error {
			return client.DeaktiviereTSS(ctx, args[1], pin)
		}
	default:
		return errors.New("falscher Aufruf\n" + aufruf)
	}

	client, err := testkonto(ctx)
	if err != nil {
		return err
	}
	return befehl(client)
}

// testkonto returns a client that is proven to act on a TEST account.
func testkonto(ctx context.Context) (*tse_repo.FiskalyTSESetupClient, error) {
	baseURL := os.Getenv("FISKALY_BASE_URL")
	if baseURL == "" {
		baseURL = "https://kassensichv-middleware.fiskaly.com"
	}
	client, err := tse_repo.NewFiskalyTSESetupClient(baseURL, tse.SetupCredentials{
		ApiKey:    os.Getenv("FISKALY_TEST_API_KEY"),
		ApiSecret: os.Getenv("FISKALY_TEST_API_SECRET"),
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("FISKALY_TEST_API_KEY und FISKALY_TEST_API_SECRET: %w", err)
	}
	if err := client.PruefeTestkonto(ctx); err != nil {
		return nil, err
	}
	return client, nil
}
