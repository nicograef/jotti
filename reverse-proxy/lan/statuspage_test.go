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

	if !strings.Contains(body, "docker logs jotti-backend-local") {
		t.Error("Ersteinrichtungs-Hinweis (Backend-Log) fehlt auf der Status-Seite")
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

func TestStatusSeite_FremderHost(t *testing.T) {
	s := newTestStatusServer(t)
	s.probeCert = func(context.Context, string) certState { return certNone }
	s.checkRebind = func(context.Context, string, netip.Addr) bool { return true }
	s.cfg.anmeldeCode = func() (string, bool) { return "482913", false }
	handler := s.httpServer("127.0.0.1:8484").Handler

	cases := []struct {
		host string
		want int
	}{
		{"localhost:8484", http.StatusOK},
		{"127.0.0.1:8484", http.StatusOK},
		{"localhost", http.StatusOK},
		{"boese.example:8484", http.StatusForbidden},
		{"localhost.boese.example:8484", http.StatusForbidden},
		{"192.168.1.50:8484", http.StatusForbidden},
		{"", http.StatusForbidden},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Host = tc.host
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("Host %q: Status-Code = %d, want %d", tc.host, rec.Code, tc.want)
		}
		if got := strings.Contains(rec.Body.String(), "482913"); got != (tc.want == http.StatusOK) {
			t.Errorf("Host %q: Code auf der Seite = %v", tc.host, got)
		}
		if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("X-Frame-Options") != "DENY" {
			t.Errorf("Host %q: Header = %v", tc.host, rec.Header())
		}
	}
}

func TestStatusSeite_AnmeldeCode(t *testing.T) {
	const (
		link       = `href="https://192-168-1-50.sub-1.lokal.jotti.rocks/set-password#benutzer=admin&amp;code=482913"`
		refresh    = `http-equiv="refresh"`
		backendLog = "docker logs jotti-backend-local"
		menue      = "wählt im Menü <strong>2</strong>"
		knopf      = "jotti einrichten"
		codeText   = "482913"
	)
	cases := []struct {
		name        string
		anmeldeCode func() (string, bool)
		want        []string
		wantNot     []string
	}{
		{"Container ohne AnmeldeCode", nil, []string{backendLog}, []string{codeText, knopf, menue, refresh}},
		{"Admin ohne Passwort", func() (string, bool) { return "482913", false }, []string{codeText, link, knopf, refresh}, []string{backendLog, menue}},
		{"Code gesperrt", func() (string, bool) { return "", true }, []string{menue}, []string{codeText, knopf, backendLog, refresh}},
		{"eingerichtet", func() (string, bool) { return "", false }, nil, []string{codeText, knopf, backendLog, menue, refresh}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := newTestStatusServer(t)
			s.probeCert = func(context.Context, string) certState { return certValid }
			s.checkRebind = func(context.Context, string, netip.Addr) bool { return true }
			s.cfg.anmeldeCode = tc.anmeldeCode

			body := render(t, s)

			for _, want := range tc.want {
				if !strings.Contains(body, want) {
					t.Errorf("Seite ohne %q", want)
				}
			}
			for _, wantNot := range tc.wantNot {
				if strings.Contains(body, wantNot) {
					t.Errorf("Seite enthält %q", wantNot)
				}
			}
		})
	}
}

func TestStatusSeite_AnmeldeCodeOhneLANIP(t *testing.T) {
	s := newTestStatusServer(t)
	s.cfg.lanIP = func(context.Context) string { return "" }
	s.cfg.anmeldeCode = func() (string, bool) { return "482913", false }

	if body := render(t, s); !strings.Contains(body, `href="https://localhost/set-password#benutzer=admin&amp;code=482913"`) {
		t.Errorf("Einrichtungslink für den Kassenrechner fehlt:\n%s", body)
	}
}
