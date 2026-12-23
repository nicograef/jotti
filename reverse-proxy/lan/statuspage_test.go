package lan

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func newTestStatusServer(t *testing.T) *statusServer {
	t.Helper()
	return newStatusServer(statusConfig{
		zone:     "lokal.jotti.rocks",
		state:    InstallState{Username: "u", Password: "p", Subdomain: "sub-1"},
		hasState: true,
		lanIP:    func(context.Context) string { return "192.168.1.50" },
	})
}

func render(t *testing.T, s *statusServer) string {
	t.Helper()
	rec := httptest.NewRecorder()
	s.handle(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("Status-Code = %d, want 200", rec.Code)
	}
	return rec.Body.String()
}

func TestStatusPageGreen(t *testing.T) {
	s := newTestStatusServer(t)
	s.probeCert = func(context.Context, string) certState { return certValid }
	s.checkRebind = func(context.Context, string, netip.Addr) bool { return true }

	body := render(t, s)

	if !strings.Contains(body, "https://192-168-1-50.sub-1.lokal.jotti.rocks") {
		t.Error("grüne Adresse fehlt auf der Seite")
	}
	if !strings.Contains(body, "data:image/png;base64,") {
		t.Error("QR-Code fehlt im grünen Zustand")
	}
	if strings.Contains(body, "http-equiv=\"refresh\"") {
		t.Error("grüner Zustand soll sich nicht selbst aktualisieren")
	}
	if !strings.Contains(body, "Vereins-WLAN") {
		t.Error("WLAN-Hinweis fehlt")
	}
}

// Wechselt der Kassenrechner das WLAN, zeigt die Seite nach dem Neuladen die neue Adresse.
func TestStatusSeite_NeueLANIP(t *testing.T) {
	lanIP := "192.168.1.50"
	s := newTestStatusServer(t)
	s.cfg.lanIP = func(context.Context) string { return lanIP }
	var hostname string
	var rebindIP netip.Addr
	s.probeCert = func(_ context.Context, name string) certState { hostname = name; return certValid }
	s.checkRebind = func(_ context.Context, _ string, ip netip.Addr) bool { rebindIP = ip; return true }
	render(t, s)

	lanIP = "10.0.0.7"
	body := render(t, s)

	for _, want := range []string{"https://10-0-0-7.sub-1.lokal.jotti.rocks", "https://10.0.0.7"} {
		if !strings.Contains(body, want) {
			t.Errorf("Seite ohne neue Adresse %s", want)
		}
	}
	for _, alt := range []string{"192-168-1-50", "192.168.1.50"} {
		if strings.Contains(body, alt) {
			t.Errorf("Seite zeigt noch die alte Adresse %s", alt)
		}
	}
	if hostname != "10-0-0-7.sub-1.lokal.jotti.rocks" || rebindIP.String() != "10.0.0.7" {
		t.Errorf("geprüft wurden %s und %s statt der neuen Adresse", hostname, rebindIP)
	}
}

func TestStatusPageShowsSetupHint(t *testing.T) {
	s := newTestStatusServer(t)
	s.probeCert = func(context.Context, string) certState { return certValid }
	s.checkRebind = func(context.Context, string, netip.Addr) bool { return true }

	body := render(t, s)

	if !strings.Contains(body, "Startkonsole") {
		t.Error("Ersteinrichtungs-Hinweis (Startkonsole) fehlt auf der Status-Seite")
	}
}

func TestStatusPageFallbackWhileIssuing(t *testing.T) {
	s := newTestStatusServer(t)
	s.probeCert = func(context.Context, string) certState { return certNone }
	s.checkRebind = func(context.Context, string, netip.Addr) bool { return true }

	body := render(t, s)

	if !strings.Contains(body, "https://192.168.1.50") {
		t.Error("Fallback-Adresse fehlt")
	}
	if strings.Contains(body, "data:image/png;base64,") {
		t.Error("ohne gültiges Zertifikat darf kein QR-Code erscheinen")
	}
	if !strings.Contains(body, "http-equiv=\"refresh\"") {
		t.Error("Ausstellungs-Zustand soll sich selbst aktualisieren")
	}
}

func TestStatusPageRebindShowsGuideLink(t *testing.T) {
	s := newTestStatusServer(t)
	s.probeCert = func(context.Context, string) certState { return certValid }
	s.checkRebind = func(context.Context, string, netip.Addr) bool { return false }

	body := render(t, s)

	if !strings.Contains(body, rebindGuideURL) {
		t.Error("Rebind-Anleitung-Link fehlt")
	}
	if !strings.Contains(body, "https://192.168.1.50") {
		t.Error("Fallback-Adresse fehlt bei Rebind-Blockade")
	}
}

func TestQRDataURI(t *testing.T) {
	uri := string(qrDataURI("https://192-168-1-50.sub-1.lokal.jotti.rocks"))
	if !strings.HasPrefix(uri, "data:image/png;base64,") {
		t.Fatalf("unerwartetes Präfix: %.40q", uri)
	}
	if len(uri) < 100 {
		t.Errorf("QR-Daten-URI verdächtig kurz: %d Zeichen", len(uri))
	}
}

func TestStatusPageWithoutGreenNameAsksForRestart(t *testing.T) {
	s := newStatusServer(statusConfig{
		zone:     "lokal.jotti.rocks",
		hasState: false,
		lanIP:    func(context.Context) string { return "192.168.1.50" },
	})

	page := render(t, s)
	headline, notice := noticeText(noticeNoGreen)

	// Die Zusage am Hinweistext selbst prüfen, nicht an der Seite: „jotti neu
	// starten" steht auch in der Ersteinrichtungs-Karte, die immer mitgerendert
	// wird — eine Suche auf der Seite ginge deshalb nie rot.
	if !strings.Contains(notice, "jotti neu starten") {
		t.Errorf("der noGreen-Hinweis nennt den Neustart nicht: %q", notice)
	}
	if strings.Contains(notice, "aktualisiert sich automatisch") {
		t.Errorf("der noGreen-Hinweis verspricht eine Selbstaktualisierung: %q", notice)
	}
	if !strings.Contains(page, headline) || !strings.Contains(page, notice) {
		t.Errorf("die Seite zeigt den noGreen-Hinweis nicht:\n%s", page)
	}
	if strings.Contains(page, "http-equiv=\"refresh\"") {
		t.Error("ohne grünen Namen darf sich die Seite nicht selbst aktualisieren")
	}
	if !strings.Contains(page, "https://192.168.1.50") {
		t.Error("Fallback-Adresse fehlt")
	}
}
