//go:build integration

// Command fiskaly-test builds and removes the TSS of a live run in a fiskaly TEST account.
// It reads FISKALY_TEST_API_KEY and FISKALY_TEST_API_SECRET and aborts on any other account.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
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
  fiskaly-test abbauen <TSS-ID> [-]     deaktiviert eine TSS, ohne "-" nur eine selbst angelegte;
                                        mit "-" stehen PIN und PUK in je einer Zeile auf stdin
  fiskaly-test auflisten <Unix-Sekunden>
                                        zeigt seitdem angelegte, nicht deaktivierte TSS ohne Metadaten und
                                        die Zahl aller aktiven; ändert nichts`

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
			return legeAn(ctx, client, args[1], args[2:])
		}
	case (len(args) == 2 || len(args) == 3) && args[0] == "abbauen":
		befehl = func(client *tse_repo.FiskalyTSESetupClient) error {
			return baueAb(ctx, client, args[1], args[2:])
		}
	case len(args) == 2 && args[0] == "auflisten":
		befehl = func(client *tse_repo.FiskalyTSESetupClient) error {
			return listeAuf(ctx, client, args[1])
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

func legeAn(ctx context.Context, client *tse_repo.FiskalyTSESetupClient, seriennummer string, datei []string) error {
	tssID := uuid.NewString()
	if len(datei) > 0 {
		if err := os.WriteFile(datei[0], []byte(tssID+"\n"), 0o600); err != nil { //nolint:gosec // the caller names the file
			return err
		}
	}
	tss, err := client.LegeTestTSSAn(ctx, tssID, seriennummer)
	if err == nil {
		fmt.Println(tss.ID, tss.ClientID)
	}
	return err
}

// baueAb reads PIN and PUK from stdin if quelle is "-", which keeps both out of the process list. The PUK
// may be missing.
func baueAb(ctx context.Context, client *tse_repo.FiskalyTSESetupClient, tssID string, quelle []string) error {
	if len(quelle) == 0 {
		return client.DeaktiviereTSS(ctx, tssID, "", "")
	}
	if quelle[0] != "-" {
		return errors.New("PIN und PUK kommen über stdin, nie als Argument\n" + aufruf)
	}
	inhalt, err := io.ReadAll(os.Stdin)
	if err != nil {
		return err
	}
	pin, puk, _ := strings.Cut(string(inhalt), "\n")
	pin, puk = strings.TrimSpace(pin), strings.TrimSpace(puk)
	if pin == "" {
		return errors.New("keine PIN auf stdin")
	}
	return client.DeaktiviereTSS(ctx, tssID, pin, puk)
}

// uhrenabweichung widens the period, because fiskaly's clock sets the creation time.
const uhrenabweichung = 2 * time.Minute

func listeAuf(ctx context.Context, client *tse_repo.FiskalyTSESetupClient, seit string) error {
	sekunden, err := strconv.ParseInt(seit, 10, 64)
	if err != nil {
		return fmt.Errorf("keine Unix-Sekunden: %w", err)
	}
	liste, err := client.ListeAktiveTSS(ctx)
	if err != nil {
		return err
	}
	grenze := time.Unix(sekunden, 0).Add(-uhrenabweichung)
	fremde := 0
	for _, tss := range liste {
		if tss.Testlauf || tss.Erstellt.Before(grenze) {
			continue
		}
		fremde++
		fmt.Printf("%s %s, angelegt %s\n", tss.ID, tss.State, tss.Erstellt.UTC().Format(time.RFC3339))
	}
	fmt.Printf("TSS ohne Metadaten seit %s: %d; aktive TSS im Konto: %d\n", grenze.UTC().Format(time.RFC3339), fremde, len(liste))
	return nil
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
