package service

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const (
	healthURL = "https://127.0.0.1/api/health"
	// healthTimeout deckt den Start von Backend und Caddy samt erstem Zertifikat ab.
	healthTimeout = 3 * time.Minute
)

// WaitHealthy fragt /api/health über Caddy ab und vertraut dabei nur Caddys lokaler CA.
func WaitHealthy(ctx context.Context, caddyStorage string) error {
	ctx, cancel := context.WithTimeout(ctx, healthTimeout)
	defer cancel()
	rootCert := filepath.Join(caddyStorage, "pki", "authorities", "local", "root.crt")
	for {
		err := probeHealth(ctx, rootCert)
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

func probeHealth(ctx context.Context, rootCert string) error {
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
	defer resp.Body.Close() //nolint:errcheck // nur der Status zählt
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}
