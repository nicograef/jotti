package host

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/core"
)

const (
	latestReleaseAPI = "https://api.github.com/repos/nicograef/jotti/releases/latest"
	// updateCheckTimeout hält den Start auch offline schnell.
	updateCheckTimeout = 3 * time.Second
)

// NotifyIfUpdateAvailable meldet eine neuere Version nur: Eine laufende Kasse aktualisiert sich nie selbst. Fehler
// verschluckt es, weil der Check den Start nie stören darf; hinweis liefert "" ohne neuere Version.
func NotifyIfUpdateAvailable(ctx context.Context, version string, hinweis func(current, latest string) string) {
	latest, err := fetchLatestRelease(ctx, version)
	if err != nil {
		return
	}
	if text := hinweis(version, latest); text != "" {
		fmt.Println()
		fmt.Println(text)
	}
}

// fetchLatestRelease sendet einen User-Agent, weil GitHub Requests ohne ihn ablehnt.
func fetchLatestRelease(ctx context.Context, version string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestReleaseAPI, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "jotti/"+version)

	client := &http.Client{Timeout: updateCheckTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unerwarteter Status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	return core.ParseLatestRelease(body)
}
