package service

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/layout"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/proxy"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/sicherung"
	"github.com/nicograef/jotti/windows/einzeldatei/internal/uebernahme"
)

const (
	healthURL = "https://127.0.0.1/api/health"
	// healthTimeout deckt den Start von Backend und Caddy samt erstem Zertifikat ab.
	healthTimeout = 3 * time.Minute
	startDatei    = "start.json"
)

// lauf kennzeichnet einen Start des Dienstes. Nach einer Übernahme gilt die CA auch für den Proxy in
// Docker; erst der zufällige Wert in der Antwort beweist, dass jotti.exe selbst antwortet.
type lauf struct {
	Wert    string `json:"wert"`
	Version string `json:"version"`
}

// neuerLauf legt die Kennung ab, bevor Caddy sie ausliefert; die Konsole liest sie dort.
func neuerLauf(ctx context.Context, p layout.Paths, version string) (lauf, error) {
	l := lauf{Wert: rand.Text(), Version: version}
	return l, sicherung.SchreibeZettel(ctx, p, startDatei, l)
}

// WaitReady wartet, bis der Dienst antwortet und seinen Start abgeschlossen hat: Ein Halt vor dem
// letzten Merkzettel führte zum vorigen Stand zurück.
func WaitReady(ctx context.Context, p layout.Paths) error {
	if err := WaitHealthy(ctx, p); err != nil {
		return err
	}
	for !abgeschlossen(p) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
	return nil
}

// abgeschlossen zählt eine unlesbare Datei als offen: Windows verweigert sie, während der Dienst sie löscht.
func abgeschlossen(p layout.Paths) bool {
	l, errLauf := sicherung.LiesZettel[lauf](p, startDatei)
	update, errUpdate := sicherung.LiesUpdate(p)
	auftrag, errAuftrag := sicherung.LiesAuftrag(p)
	zettel, errZettel := uebernahme.LiesZettel(p)
	letzte, errLetzte := sicherung.LetzteVersion(p)
	return errors.Join(errLauf, errUpdate, errAuftrag, errZettel, errLetzte) == nil &&
		l != nil && letzte == l.Version && update == nil && auftrag == nil && zettel == nil
}

// WaitHealthy fragt /api/health über Caddy ab und vertraut dabei nur Caddys lokaler CA und dem
// laufenden Dienst.
func WaitHealthy(ctx context.Context, p layout.Paths) error {
	ctx, cancel := context.WithTimeout(ctx, healthTimeout)
	defer cancel()
	for {
		err := probeHealth(ctx, p)
		if err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("%s nach %s: %w", healthURL, healthTimeout, err)
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func probeHealth(ctx context.Context, p layout.Paths) error {
	l, err := sicherung.LiesZettel[lauf](p, startDatei)
	if err != nil {
		return err
	}
	if l == nil {
		return errors.New("der Dienst ist noch nicht so weit")
	}
	rootCert := filepath.Join(p.Caddy, "pki", "authorities", "local", "root.crt")
	pem, err := os.ReadFile(rootCert)
	if err != nil {
		return err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pem) {
		return fmt.Errorf("%s enthaelt kein Zertifikat", rootCert)
	}
	client := &http.Client{
		Timeout:   5 * time.Second,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}},
	}
	defer client.CloseIdleConnections()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, healthURL, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close() //nolint:errcheck // nur Status und Kennung zählen
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	if resp.Header.Get(proxy.LaufHeader) != l.Wert {
		return errors.New("auf Port 443 antwortet ein anderes Programm")
	}
	return nil
}
