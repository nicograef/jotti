package escpos_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nicograef/jotti/backend/api/druck/bondruck/application/escpos/escpostest"
)

const (
	kasseAdresse  = "127.0.0.1:3000"
	markerspalten = 3 // of a raster line
	emulatorAPI   = "http://127.0.0.1:8080/api"
)

type emulatorBon struct {
	ID             string   `json:"id"`
	Status         string   `json:"status"`
	Text           string   `json:"text"`
	Warnings       []string `json:"warnings"`
	RenderWarnings []string `json:"render_warnings"`
}

// scripts/druck-emulator.sh runs this test beside the real relay and a third-party printer
// simulator. The test plays the Kasse and writes the printed Bons as PNG to JOTTI_DRUCK_EMULATOR.
func TestBons_FremderEmulator(t *testing.T) {
	verzeichnis := os.Getenv("JOTTI_DRUCK_EMULATOR")
	if verzeichnis == "" {
		t.Skip("JOTTI_DRUCK_EMULATOR nicht gesetzt (scripts/druck-emulator.sh)")
	}
	ausgabe, err := os.OpenRoot(verzeichnis)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ausgabe.Close() })
	bons := alleBons()
	namen := slices.Sorted(maps.Keys(bons))
	druckeMitRelay(t, namen, bons)

	var gedruckt struct {
		Jobs []emulatorBon `json:"jobs"`
	}
	if err := json.Unmarshal(hole(t, "/printers/default/jobs"), &gedruckt.Jobs); err != nil {
		t.Fatalf("Bonliste des Emulators: %v", err)
	}
	if len(gedruckt.Jobs) != len(namen) {
		t.Fatalf("%d Bons im Emulator, want %d", len(gedruckt.Jobs), len(namen))
	}
	slices.Reverse(gedruckt.Jobs) // the emulator lists the newest first
	for i, name := range namen {
		t.Run(name, func(t *testing.T) {
			pruefeEmulatorBon(t, gedruckt.Jobs[i].ID, bons[name], ausgabe, name+".png")
		})
	}
}

// druckeMitRelay offers every Bon once and returns when the relay has reported all as printed.
func druckeMitRelay(t *testing.T, namen []string, bons map[string][]byte) {
	t.Helper()
	type auftrag struct {
		ID      int    `json:"id"`
		ZielIP  string `json:"zielIp"`
		Payload string `json:"payload"`
	}
	auftraege := make([]auftrag, len(namen))
	for i, name := range namen {
		auftraege[i] = auftrag{ID: i + 1, ZielIP: "127.0.0.1", Payload: base64.StdEncoding.EncodeToString(bons[name])}
	}
	poll, err := json.Marshal(map[string][]auftrag{"auftraege": auftraege})
	if err != nil {
		t.Fatal(err)
	}

	meldung := make(chan string, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/relay/poll", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(poll)
		poll = []byte(`{"auftraege":[]}`)
	})
	mux.HandleFunc("/relay/ergebnis", func(_ http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		meldung <- string(body)
	})
	kasse := httptest.NewUnstartedServer(mux)
	_ = kasse.Listener.Close()
	kasse.Listener, err = (&net.ListenConfig{}).Listen(t.Context(), "tcp", kasseAdresse)
	if err != nil {
		t.Fatal(err)
	}
	kasse.Start()
	t.Cleanup(kasse.Close)

	select {
	case got := <-meldung:
		var ergebnis struct {
			GedruckteIDs []int `json:"gedruckteIds"`
		}
		if err := json.Unmarshal([]byte(got), &ergebnis); err != nil || len(ergebnis.GedruckteIDs) != len(namen) {
			t.Fatalf("Meldung des Relays: %s, want %d gedruckte Bons (%v)", got, len(namen), err)
		}
	case <-time.After(time.Minute):
		t.Fatal("keine Meldung des Relays")
	}
}

func pruefeEmulatorBon(t *testing.T, id string, payload []byte, ausgabe *os.Root, datei string) {
	t.Helper()
	bild := hole(t, "/jobs/"+id+"/png")
	if err := ausgabe.WriteFile(datei, bild, 0o600); err != nil {
		t.Fatal(err)
	}
	var got emulatorBon
	if err := json.Unmarshal(hole(t, "/jobs/"+id), &got); err != nil {
		t.Fatal(err)
	}
	if got.Status != "printed" || len(got.Warnings)+len(got.RenderWarnings) > 0 {
		t.Errorf("Status %q, Warnungen %q %q", got.Status, got.Warnings, got.RenderWarnings)
	}

	want, err := escpostest.Lies(payload)
	if err != nil {
		t.Fatal(err)
	}
	if len(want.QRCodes) > 0 {
		img, err := png.Decode(bytes.NewReader(bild))
		if err != nil {
			t.Fatal(err)
		}
		if gelesen := liesQRCode(t, img); gelesen != amtlicherQRText {
			t.Errorf("QR-Code im Bild: %q, want %q", gelesen, amtlicherQRText)
		}
	}
	var raster strings.Builder
	for zeile := range strings.Lines(want.Raster) {
		if runen := []rune(zeile); len(runen) > markerspalten {
			raster.WriteString(string(runen[markerspalten:]))
		}
	}
	if gelesen, text := nurText(got.Text), nurText(raster.String()); gelesen != text {
		t.Errorf("Text des Emulators: %q, want %q", gelesen, text)
	}
}

// nurText drops blanks and the lines that stand for the QR code and the cut.
func nurText(s string) string {
	var text strings.Builder
	for zeile := range strings.Lines(s) {
		zeile = strings.TrimSpace(zeile)
		if strings.HasPrefix(zeile, "[QR") || zeile == "[Schnitt]" || zeile == "---- PARTIAL CUT ----" {
			continue
		}
		text.WriteString(strings.Join(strings.Fields(zeile), ""))
	}
	return text.String()
}

func hole(t *testing.T, pfad string) []byte {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, emulatorAPI+pfad, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: %s %s (%v)", pfad, resp.Status, strings.TrimSpace(string(body)), err)
	}
	return body
}
