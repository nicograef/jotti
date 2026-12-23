package transport

import (
	"cmp"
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

type flottenfall struct {
	name         string
	verhalten    druckertest.Verhalten
	verstummt    bool
	groesse      int      // bytes per Bon, 0 for more than the kernel buffers hold
	wantGedruckt []int    // first report
	wantFehler   string   // first report, always for the first Bon not printed
	wantStueck   string   // start of the cut-off Bon on the paper
	wantPapier   []string // starts of the whole Bons, nil for each exactly once
}

// Two Bons go to a printer with one fault. After the first report the printer works again, and the
// relay runs until both Bons are reported as printed: by then each has been printed whole exactly once.
func TestDruckerflotte(t *testing.T) {
	beide := []int{1, 2}
	keine := []int{}
	spieleFlotte(t, []flottenfall{
		{name: "bereit", wantGedruckt: beide},
		{name: "Papier fast leer", verhalten: druckertest.Verhalten{PapierFastLeer: true}, wantGedruckt: beide},
		{name: "Papier leer", verhalten: druckertest.Verhalten{PapierLeer: true}, wantGedruckt: keine, wantFehler: "drucker 127.0.0.1: papier leer (status=0x7E)"},
		{name: "Deckel offen", verhalten: druckertest.Verhalten{Offline: true}, wantGedruckt: keine, wantFehler: "drucker 127.0.0.1: offline (status=0x1A)"},
		{name: "offline", verhalten: druckertest.Verhalten{Offline: true, PapierFastLeer: true}, wantGedruckt: keine, wantFehler: "drucker 127.0.0.1: offline (status=0x1A)"},
		{name: "antwortet nie", verhalten: druckertest.Verhalten{Stumm: true}, wantGedruckt: beide},
		{name: "verstummt", verstummt: true, wantGedruckt: []int{1}, wantFehler: "drucker 127.0.0.1: antwortet nicht mehr"},
		{name: "haengt mitten im Bon", verhalten: druckertest.Verhalten{HaengtNach: 1000, HaengtAbBon: 1}, wantGedruckt: []int{1}, wantFehler: "drucker 127.0.0.1: senden fehlgeschlagen: nicht bestaetigt", wantStueck: "Bon 2 "},
		{name: "langsam", verhalten: druckertest.Verhalten{Pause: 5 * time.Millisecond}, wantGedruckt: beide},
		{name: "lehnt die Verbindung ab", verhalten: druckertest.Verhalten{LehntAb: true}, wantGedruckt: keine, wantFehler: "drucker 127.0.0.1: nicht erreichbar"},
		{name: "bricht die Verbindung ab", verhalten: druckertest.Verhalten{BrichtAbNach: 1000}, wantGedruckt: keine, wantFehler: "drucker 127.0.0.1: senden fehlgeschlagen", wantStueck: "Bon 1 "},
	})
}

// The answer behind a Bon: what it proves, and where the relay cannot know.
func TestDruckerflotte_Bestaetigung(t *testing.T) {
	const unbestaetigt = "drucker 127.0.0.1: senden fehlgeschlagen: nicht bestaetigt"
	beide := []int{1, 2}
	// The network stack of the printer already holds a Bon of this size, so no reset can recall it.
	doppelt := []string{"Bon 1 ", "Bon 2 ", "Bon 2 "}
	spieleFlotte(t, []flottenfall{
		{name: "antwortet nur vor dem Bon", verhalten: druckertest.Verhalten{StummNachDaten: true}, groesse: 1500, wantGedruckt: beide},
		{name: "haengt vor der ersten Bestaetigung", verhalten: druckertest.Verhalten{HaengtNach: 1000}, groesse: 1500, wantGedruckt: beide},
		{name: "haengt, 1500 Bytes", verhalten: druckertest.Verhalten{HaengtNach: 1000, HaengtAbBon: 1}, groesse: 1500, wantGedruckt: []int{1}, wantFehler: unbestaetigt, wantPapier: doppelt},
		{name: "haengt, 4000 Bytes", verhalten: druckertest.Verhalten{HaengtNach: 1000, HaengtAbBon: 1}, groesse: 4000, wantGedruckt: []int{1}, wantFehler: unbestaetigt, wantPapier: doppelt},
		{name: "automatischer Status, bereit", verhalten: druckertest.Verhalten{AutoStatus: true}, wantGedruckt: beide},
		{name: "automatischer Status, Papier leer", verhalten: druckertest.Verhalten{AutoStatus: true, PapierLeer: true}, wantGedruckt: []int{}, wantFehler: "drucker 127.0.0.1: papier leer (status=0x7E)"},
		{name: "automatischer Status, haengt", verhalten: druckertest.Verhalten{AutoStatus: true, HaengtNach: 1000, HaengtAbBon: 1}, wantGedruckt: []int{1}, wantFehler: unbestaetigt, wantStueck: "Bon 2 "},
	})
}

func spieleFlotte(t *testing.T, faelle []flottenfall) {
	t.Helper()
	altRead, altBestaetigung := readTimeout, bestaetigungsTimeout
	readTimeout, bestaetigungsTimeout = 500*time.Millisecond, 3*time.Second
	t.Cleanup(func() { readTimeout, bestaetigungsTimeout = altRead, altBestaetigung })
	for _, fall := range faelle {
		t.Run(fall.name, func(t *testing.T) {
			t.Parallel()
			spieleFall(t, fall)
		})
	}
}

func spieleFall(t *testing.T, fall flottenfall) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	drucker := druckertest.Neu(t, fall.verhalten)
	if fall.verstummt {
		drucker.VerstummeNachBon()
	}
	groesse := cmp.Or(fall.groesse, 60000)
	bon1 := strings.Repeat("Bon 1 ", groesse/6) + druckertest.Schnitt
	bon2 := strings.Repeat("Bon 2 ", groesse/6) + druckertest.Schnitt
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
	pruefeMeldung(t, k.meldungen[0], fall.wantGedruckt, fall.wantFehler)
	if !slices.Equal(k.gedruckt, []int{1, 2}) {
		t.Errorf("am Ende als gedruckt gemeldet: %v, want [1 2]", k.gedruckt)
	}

	var ganz, stuecke []string
	for _, bon := range drucker.Bons() {
		anfang := bon[:min(len(bon), len("Bon 1 "))]
		if bon == bon1 || bon == bon2 {
			ganz = append(ganz, anfang)
		} else {
			stuecke = append(stuecke, anfang)
		}
	}
	wantPapier := fall.wantPapier
	if wantPapier == nil {
		wantPapier = []string{"Bon 1 ", "Bon 2 "}
	}
	if !slices.Equal(ganz, wantPapier) {
		t.Errorf("ganze Bons auf dem Papier: %q, want %q", ganz, wantPapier)
	}
	if got := strings.Join(stuecke, ","); got != fall.wantStueck {
		t.Errorf("abgebrochene Bons auf dem Papier: %q, want %q", got, fall.wantStueck)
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
