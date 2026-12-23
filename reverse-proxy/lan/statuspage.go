package lan

import (
	"context"
	"encoding/base64"
	"html/template"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"time"

	"rsc.io/qr"
)

const (
	caddyHTTPSAddr = "127.0.0.1:443"
	rebindGuideURL = "https://jotti.rocks/docs/leitfaden/fehlersuche/"
	// localURL öffnet jotti am Kassenrechner selbst, wenn keine LAN-IP bekannt ist.
	localURL = "https://localhost"
)

// statusConfig bündelt die Startwerte; lanIP liefert die aktuelle LAN-IP.
type statusConfig struct {
	zone      string
	state     InstallState
	hasState  bool
	lanIP     func(context.Context) string
	leStaging bool

	anmeldeCode func() (code string, gesperrt bool)
}

// statusServer serviert die lokale Status-Seite. LAN-IP, Zertifikat und Rebind werden
// pro Aufruf frisch geprüft, damit die Seite ohne Neustart die neue Adresse zeigt und von
// „Fallback" auf „grün" wechselt. probeCert und checkRebind sind Felder, damit Tests sie
// ohne echtes Netz ersetzen können.
type statusServer struct {
	cfg         statusConfig
	probeCert   func(ctx context.Context, hostname string) certState
	checkRebind func(ctx context.Context, hostname string, lanIP netip.Addr) bool
}

// adressen sind die Zugangsadressen einer LAN-IP; ohne LAN-IP sind alle Felder leer,
// ohne State fehlt der grüne Name.
type adressen struct {
	lanIP       netip.Addr
	hostname    string
	greenURL    string
	fallbackURL string
}

func newStatusServer(cfg statusConfig) *statusServer {
	return &statusServer{
		cfg: cfg,
		probeCert: func(ctx context.Context, hostname string) certState {
			return probeCert(ctx, caddyHTTPSAddr, hostname)
		},
		checkRebind: func(ctx context.Context, hostname string, lanIP netip.Addr) bool {
			return checkRebind(ctx, hostname, lanIP, systemLookupIP)
		},
	}
}

func (s *statusServer) httpServer(addr string) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handle)
	return &http.Server{
		Addr:              addr,
		Handler:           nurLokal(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}
}

// nurLokal weist jeden fremden Host-Header ab: Per DNS-Rebinding läse sonst eine fremde Webseite
// im Browser des Kassenrechners den Anmelde-Code.
func nurLokal(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		if host != "localhost" && host != "127.0.0.1" {
			http.Error(w, "Diese Seite gibt es nur am Kassenrechner unter http://localhost:8484", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *statusServer) adressen(ctx context.Context) adressen {
	lanIP, ok := resolveLANIP(s.cfg.lanIP(ctx))
	if !ok {
		return adressen{}
	}
	a := adressen{lanIP: lanIP, fallbackURL: "https://" + lanIP.String()}
	if s.cfg.hasState {
		a.hostname = deriveHostname(lanIP, s.cfg.state.Subdomain, s.cfg.zone)
		a.greenURL = "https://" + a.hostname
	}
	return a
}

func (s *statusServer) currentView(ctx context.Context, a adressen) statusView {
	in := statusInputs{greenURL: a.greenURL, fallbackURL: a.fallbackURL}
	if a.greenURL != "" {
		in.cert = s.probeCert(ctx, a.hostname)
		in.rebindOK = s.checkRebind(ctx, a.hostname, a.lanIP)
	}
	return decideStatus(in)
}

func (s *statusServer) handle(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	a := s.adressen(r.Context())
	data := s.pageData(a, s.currentView(r.Context(), a))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := statusTemplate.Execute(w, data); err != nil {
		log.Printf("Status-Seite rendern: %v", err)
	}
}

type pageData struct {
	Headline    string
	Body        string
	PrimaryURL  string
	GreenURL    string
	FallbackURL string
	GreenActive bool
	ShowRebind  bool
	QR          template.URL
	Refresh     bool
	LEStaging   bool
	RebindGuide string

	CodeInKonsole bool   // Container: Der Code steht in der Startkonsole
	AnmeldeCode   string // leer ⇒ kein Code
	EinrichtenURL string
	CodeGesperrt  bool
}

func (s *statusServer) pageData(a adressen, view statusView) pageData {
	headline, body := noticeText(view.notice)
	green := view.notice == noticeGreen
	d := pageData{
		Headline:    headline,
		Body:        body,
		PrimaryURL:  view.primaryURL,
		GreenURL:    a.greenURL,
		FallbackURL: a.fallbackURL,
		GreenActive: green,
		ShowRebind:  view.notice == noticeRebind,
		Refresh:     view.refresh,
		LEStaging:   s.cfg.leStaging,
		RebindGuide: rebindGuideURL,
	}
	if green {
		d.QR = qrDataURI(a.greenURL)
	}
	if s.cfg.anmeldeCode == nil {
		d.CodeInKonsole = true
		return d
	}
	d.AnmeldeCode, d.CodeGesperrt = s.cfg.anmeldeCode()
	if d.AnmeldeCode != "" {
		// Ein Neuladen nimmt den Code von der Seite, sobald der Admin sein Passwort gesetzt hat.
		d.Refresh = true
		d.EinrichtenURL = einrichtenURL(view.primaryURL, d.AnmeldeCode)
	}
	return d
}

// einrichtenURL trägt den Code im Fragment: Der Browser sendet es nicht, also steht es in keinem Log.
func einrichtenURL(adresse, code string) string {
	if adresse == "" {
		adresse = localURL
	}
	return adresse + "/set-password#benutzer=admin&code=" + url.QueryEscape(code)
}

func noticeText(n notice) (headline, body string) {
	switch n {
	case noticeGreen:
		return "Vertrauenswürdige Adresse aktiv ✓",
			"Öffnet die Adresse mit dem Smartphone oder scannt den QR-Code — grünes Schloss, keine Warnung."
	case noticeIssuing:
		return "Vertrauenswürdiges Zertifikat wird ausgestellt …",
			"Das dauert wenige Sekunden bis Minuten und braucht Internet. Nutzt bis dahin die Fallback-Adresse und bestätigt die einmalige Zertifikatswarnung im Browser. Diese Seite aktualisiert sich automatisch."
	case noticeRenewing:
		return "Zertifikat wird erneuert …",
			"Das Zertifikat ist abgelaufen (normal nach einer längeren Pause) und wird im Hintergrund erneuert. Nutzt solange die Fallback-Adresse. Diese Seite aktualisiert sich automatisch."
	case noticeRebind:
		return "DNS-Rebind-Schutz erkannt",
			"Der Router beantwortet den Namen nicht mit der lokalen IP, deshalb ist die vertrauenswürdige Adresse im WLAN nicht erreichbar. Tragt " + lanZone + " als Ausnahme im Rebind-Schutz des Routers ein oder nutzt die Fallback-Adresse:"
	case noticeNoGreen:
		fallthrough
	default:
		return "Vertrauenswürdige Adresse noch nicht verfügbar",
			"Die einmalige Registrierung oder die LAN-IP fehlt; beide ermittelt jotti nur beim Start. Verbindet den Kassenrechner mit Internet und Vereins-WLAN, dann jotti neu starten. Nutzt bis dahin die Fallback-Adresse."
	}
}

// qrDataURI liefert eine data:-URI zum Einbetten in <img>; ein Kodierfehler ⇒ leere
// URI, die Seite zeigt dann keinen Code.
func qrDataURI(text string) template.URL {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return ""
	}
	return template.URL("data:image/png;base64," + base64.StdEncoding.EncodeToString(code.PNG())) //nolint:gosec // base64 of a PNG the code encoded itself
}

var statusTemplate = template.Must(template.New("status").Parse(statusHTML))

const statusHTML = `<!doctype html>
<html lang="de">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
{{if .Refresh}}<meta http-equiv="refresh" content="5">{{end}}
<title>jotti — Status</title>
<style>
  /* Farben und Wortmarke wie frontend/src/index.css */
  :root {
    color-scheme: light dark;
    --background: oklch(0.988 0.003 106.5); --card: oklch(1 0 0); --foreground: oklch(0.153 0.006 107.1);
    --muted: oklch(0.53 0.031 107.3); --border: oklch(0.93 0.007 106.5);
    --primary: oklch(0.508 0.118 165.612); --primary-foreground: oklch(0.979 0.021 166.113);
    --spectral: linear-gradient(100deg, #d24a2a, #c8781e, #4f9636, #1f9b8a, #2f6fc4);
  }
  @media (prefers-color-scheme: dark) {
    :root {
      --background: oklch(0.153 0.006 107.1); --card: oklch(0.228 0.013 107.4); --foreground: oklch(0.988 0.003 106.5);
      --muted: oklch(0.737 0.021 106.9); --border: oklch(1 0 0 / 10%);
      --primary: oklch(0.696 0.17 162.48); --primary-foreground: oklch(0.262 0.051 172.552);
      --spectral: linear-gradient(100deg, #e2603f, #c8781e, #5fb045, #28b8a3, #4b86dd);
    }
  }
  body { font-family: 'Inter Variable', Inter, system-ui, -apple-system, sans-serif; margin: 0; padding: 2rem 1rem;
         line-height: 1.5; background: var(--background); color: var(--foreground); }
  main { max-width: 40rem; margin: 0 auto; }
  .card { background: var(--card); border: 1px solid var(--border); border-radius: .7rem; padding: 1.5rem;
          margin-bottom: 1.25rem; }
  .wortmarke { font-family: 'Space Grotesk Variable', 'Space Grotesk', 'Inter Variable', system-ui, sans-serif;
               font-size: 2.25rem; font-weight: 700; line-height: 1.2; margin: 0 0 1rem; width: fit-content;
               background: var(--spectral); background-clip: text; -webkit-background-clip: text; color: transparent; }
  .headline { font-size: 1.15rem; font-weight: 600; margin: 0 0 .5rem; }
  .green .headline { color: var(--primary); }
  .addr { display: block; font-size: 1.1rem; font-weight: 600; word-break: break-all; margin: .5rem 0; }
  .code { font-size: 2rem; font-weight: 700; letter-spacing: .15em; font-variant-numeric: tabular-nums; margin: .5rem 0 1rem; }
  .button { display: inline-block; padding: .75rem 1.25rem; border-radius: .45rem; font-weight: 600; text-decoration: none;
            background: var(--primary); color: var(--primary-foreground); }
  .qr { text-align: center; margin: 1rem 0; }
  .qr img { width: 240px; height: 240px; image-rendering: pixelated; background: #fff;
            padding: 8px; border-radius: 8px; }
  .label { text-transform: uppercase; letter-spacing: .04em; font-size: .72rem; color: var(--muted);
           margin: 0 0 .25rem; }
  .muted { color: var(--muted); font-size: .9rem; }
  a { color: var(--primary); }
</style>
</head>
<body>
<main>
  <h1 class="wortmarke">jotti</h1>

  {{if .AnmeldeCode}}
  <section class="card">
    <p class="headline">jotti einrichten</p>
    <p>Legt das Passwort für den Benutzer <strong>admin</strong> fest. Dieser Anmelde-Code gilt einmal:</p>
    <p class="code">{{.AnmeldeCode}}</p>
    <a class="button" href="{{.EinrichtenURL}}" target="_blank" rel="noopener noreferrer">jotti einrichten</a>
  </section>
  {{else if .CodeGesperrt}}
  <section class="card">
    <p class="headline">Neuer Anmelde-Code nötig</p>
    <p>Der Benutzer <strong>admin</strong> hat noch kein Passwort, und hier liegt kein gültiger Anmelde-Code vor.
       Startet jotti.exe am Kassenrechner und wählt im Menü <strong>2</strong>: Das zeigt einen neuen Code.</p>
  </section>
  {{end}}

  <section class="card{{if .GreenActive}} green{{end}}">
    <p class="headline">{{.Headline}}</p>
    <p>{{.Body}}{{if .ShowRebind}} <a href="{{.RebindGuide}}">Router-Anleitung öffnen</a>.{{end}}</p>
    {{if .QR}}
    <div class="qr">
      <img src="{{.QR}}" alt="QR-Code zur vertrauenswürdigen Adresse">
      <p class="muted">Mit der Smartphone-Kamera scannen</p>
    </div>
    {{end}}
    {{if .PrimaryURL}}
    <p class="label">Diese Adresse öffnen</p>
    <a class="addr" href="{{.PrimaryURL}}">{{.PrimaryURL}}</a>
    {{end}}
  </section>

  {{if and .GreenURL .FallbackURL}}
  <section class="card">
    <p class="label">Alle Adressen</p>
    <p><strong>Vertrauenswürdig (grünes Schloss):</strong><br>
       <a href="{{.GreenURL}}">{{.GreenURL}}</a></p>
    <p><strong>Fallback (einmalige Warnung):</strong><br>
       <a href="{{.FallbackURL}}">{{.FallbackURL}}</a></p>
  </section>
  {{end}}

  <section class="card">
    <p class="label">WLAN-Hinweis</p>
    <p class="muted">Das Smartphone muss im <strong>Vereins-WLAN</strong> sein — nicht im
       Mobilfunknetz und nicht im <strong>Gastnetz</strong> (Gastnetze blockieren den Zugriff
       auf das Kassengerät).</p>
  </section>

  {{if .CodeInKonsole}}
  <section class="card">
    <p class="label">Ersteinrichtung</p>
    <p class="muted">Falls ihr jotti gerade zum ersten Mal einrichtet: Der Anmelde-Code steht
       in der Startkonsole. Konsole schon geschlossen? Startet jotti neu, dann zeigt sie einen
       neuen Code.</p>
  </section>
  {{end}}

  {{if .LEStaging}}
  <section class="card">
    <p class="muted"><strong>Testmodus:</strong> Zertifikate stammen aus der
       Let's-Encrypt-Staging-CA und sind im Browser nicht vertrauenswürdig — die Anzeige bleibt
       deshalb beim Fallback.</p>
  </section>
  {{end}}
</main>
</body>
</html>
`
