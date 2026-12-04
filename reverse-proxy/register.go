package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// registerWithACMEDNS registriert eine Installation bei acme-dns
// (POST <baseURL>/register). Die vergebene UUID-Subdomain wird zur Install-ID; der
// Aufruf ist offen (kein Auth). Die Antwort prüft ensureState vor dem Speichern.
func registerWithACMEDNS(ctx context.Context, client *http.Client, baseURL string) (InstallState, error) {
	url := strings.TrimRight(strings.TrimSpace(baseURL), "/") + "/register"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return InstallState{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return InstallState{}, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return InstallState{}, fmt.Errorf("unerwarteter HTTP-Status bei /register: %d", resp.StatusCode)
	}

	var state InstallState
	if err := json.NewDecoder(resp.Body).Decode(&state); err != nil {
		return InstallState{}, fmt.Errorf("JSON-Decode der Registrierung: %w", err)
	}
	return state, nil
}
