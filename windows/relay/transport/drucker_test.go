package transport

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nicograef/jotti/windows/relay/transport/druckertest"
)

// kasse plays the backend: it offers open Aufträge until they are reported as printed.
type kasse struct {
	mu        sync.Mutex
	offen     []DruckAuftrag
	gedruckt  []int
	meldungen []ergebnisRequest
	beiErst   func() // runs before the first report is acknowledged
	fertig    context.CancelFunc
}

func (k *kasse) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if r.URL.Path == "/relay/poll" {
		antwort, err := json.Marshal(map[string][]DruckAuftrag{"auftraege": k.offen})
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		_, _ = w.Write(antwort)
		return
	}
	var meldung ergebnisRequest
	if err := json.NewDecoder(r.Body).Decode(&meldung); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	k.meldungen = append(k.meldungen, meldung)
	if len(k.meldungen) == 1 {
		k.beiErst()
	}
	k.gedruckt = append(k.gedruckt, meldung.GedruckteIDs...)
	k.offen = slices.DeleteFunc(k.offen, func(a DruckAuftrag) bool {
		return slices.Contains(meldung.GedruckteIDs, a.ID)
	})
	if len(k.offen) == 0 {
		k.fertig()
	}
}

// Two Bons go to a printer with one fault. After the first report the printer works again, and the
// relay runs until both Bons are reported as printed: by then each has been printed whole exactly once.
func TestDruckerflotte(t *testing.T) {
	altRead, altBestaetigung := readTimeout, bestaetigungsTimeout
	readTimeout, bestaetigungsTimeout = 500*time.Millisecond, 3*time.Second
	t.Cleanup(func() { readTimeout, bestaetigungsTimeout = altRead, altBestaetigung })

	// More than the kernel buffers hold, so a printer that stops reading holds up the relay.
	bon1 := strings.Repeat("Bon 1 ", 10000) + druckertest.Schnitt
	bon2 := strings.Repeat("Bon 2 ", 10000) + druckertest.Schnitt
	beide := []int{1, 2}
	keine := []int{}

	tests := []struct {
		name         string
		verhalten    druckertest.Verhalten
		verstummt    bool
		wantGedruckt []int  // first report
		wantFehler   string // first report, always for the first Bon not printed
		wantAnfang   string // cut-off Bon the paper shows before the repair
	}{
		{name: "bereit", wantGedruckt: beide},
		{name: "Papier fast leer", verhalten: druckertest.Verhalten{PapierFastLeer: true}, wantGedruckt: beide},
		{name: "Papier leer", verhalten: druckertest.Verhalten{PapierLeer: true}, wantGedruckt: keine, wantFehler: "drucker 127.0.0.1: papier leer (status=0x7E)"},
		{name: "Deckel offen", verhalten: druckertest.Verhalten{Offline: true}, wantGedruckt: keine, wantFehler: "drucker 127.0.0.1: offline (status=0x1A)"},
		{name: "offline", verhalten: druckertest.Verhalten{Offline: true, PapierFastLeer: true}, wantGedruckt: keine, wantFehler: "drucker 127.0.0.1: offline (status=0x1A)"},
		{name: "antwortet nie", verhalten: druckertest.Verhalten{Stumm: true}, wantGedruckt: beide},
		{name: "verstummt", verstummt: true, wantGedruckt: []int{1}, wantFehler: "drucker 127.0.0.1: antwortet nicht mehr"},
		{name: "haengt mitten im Bon", verhalten: druckertest.Verhalten{HaengtNach: 1000}, wantGedruckt: keine, wantFehler: "drucker 127.0.0.1: senden fehlgeschlagen: nicht bestaetigt", wantAnfang: "Bon 1 "},
		{name: "langsam", verhalten: druckertest.Verhalten{Pause: 5 * time.Millisecond}, wantGedruckt: beide},
		{name: "lehnt die Verbindung ab", verhalten: druckertest.Verhalten{LehntAb: true}, wantGedruckt: keine, wantFehler: "drucker 127.0.0.1: nicht erreichbar"},
		{name: "bricht die Verbindung ab", verhalten: druckertest.Verhalten{BrichtAbNach: 1000}, wantGedruckt: keine, wantFehler: "drucker 127.0.0.1: senden fehlgeschlagen", wantAnfang: "Bon 1 "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			drucker := druckertest.Neu(t, tt.verhalten)
			if tt.verstummt {
				drucker.VerstummeNachBon()
			}
			k := &kasse{
				offen: []DruckAuftrag{
					{ID: 1, ZielIP: "127.0.0.1", Payload: base64.StdEncoding.EncodeToString([]byte(bon1))},
					{ID: 2, ZielIP: "127.0.0.1", Payload: base64.StdEncoding.EncodeToString([]byte(bon2))},
				},
				beiErst: func() { drucker.Setze(druckertest.Verhalten{}) },
				fertig:  cancel,
			}
			srv := httptest.NewServer(k)
			defer srv.Close()

			if err := Run(ctx, Config{BackendURL: srv.URL, Token: "relay-secret", PollSeconds: 1, druckerPort: drucker.Port()}); err != nil {
				t.Fatalf("Run: %v", err)
			}

			k.mu.Lock()
			defer k.mu.Unlock()
			if len(k.meldungen) == 0 {
				t.Fatal("keine Meldung an die Kasse")
			}
			pruefeMeldung(t, k.meldungen[0], tt.wantGedruckt, tt.wantFehler)
			if !slices.Equal(k.gedruckt, beide) {
				t.Errorf("am Ende als gedruckt gemeldet: %v, want %v", k.gedruckt, beide)
			}

			pruefePapier(t, drucker.Bons(), tt.wantAnfang, bon1, bon2)
		})
	}
}

func pruefePapier(t *testing.T, papier []string, wantAnfang, bon1, bon2 string) {
	t.Helper()
	if wantAnfang != "" && len(papier) > 0 {
		if papier[0] == bon1 || !strings.HasPrefix(papier[0], wantAnfang) {
			t.Errorf("abgebrochener Bon: %d von %d Bytes", len(papier[0]), len(bon1))
		}
		papier = papier[1:]
	}
	if !slices.Equal(papier, []string{bon1, bon2}) {
		t.Errorf("%d Bons auf dem Papier, want beide ganz und je einmal", len(papier))
	}
}

func pruefeMeldung(t *testing.T, got ergebnisRequest, wantGedruckt []int, wantFehler string) {
	t.Helper()
	if !slices.Equal(got.GedruckteIDs, wantGedruckt) {
		t.Errorf("zuerst als gedruckt gemeldet: %v, want %v", got.GedruckteIDs, wantGedruckt)
	}
	fehler := ""
	for _, f := range got.Fehlversuche {
		fehler += f.Fehler
	}
	if !strings.HasPrefix(fehler, wantFehler) || (wantFehler == "") != (fehler == "") {
		t.Errorf("zuerst gemeldeter Fehler: %q, want %q", fehler, wantFehler)
	}
}
