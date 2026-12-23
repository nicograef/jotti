package lan

import (
	"context"
	"encoding/base64"
	"html/template"
	"log"
	"net/http"
	"net/netip"
	"time"

	"rsc.io/qr"
)

const (
	caddyHTTPSAddr = "127.0.0.1:443"
	rebindGuideURL = "https://jotti.rocks/docs/leitfaden/fehlersuche/"
)

// statusConfig bündelt die Startwerte; lanIP liefert die aktuelle LAN-IP.
type statusConfig struct {
	zone      string
	state     InstallState
	hasState  bool
	lanIP     func(context.Context) string
	leStaging bool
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
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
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
	return d
}

func noticeText(n notice) (headline, body string) {
	switch n {
	case noticeGreen:
		return "Vertrauenswürdige Adresse aktiv ✓",
			"Öffne die Adresse mit dem Smartphone oder scanne den QR-Code — grünes Schloss, keine Warnung."
	case noticeIssuing:
		return "Vertrauenswürdiges Zertifikat wird ausgestellt …",
			"Das dauert wenige Sekunden bis Minuten und braucht Internet. Bis dahin die Fallback-Adresse nutzen und die einmalige Zertifikatswarnung im Browser bestätigen. Diese Seite aktualisiert sich automatisch."
	case noticeRenewing:
		return "Zertifikat wird erneuert …",
			"Das Zertifikat ist abgelaufen (normal nach einer längeren Pause) und wird im Hintergrund erneuert. Solange die Fallback-Adresse nutzen. Diese Seite aktualisiert sich automatisch."
	case noticeRebind:
		return "DNS-Rebind-Schutz erkannt",
			"Der Router beantwortet den Namen nicht mit der lokalen IP, deshalb ist die vertrauenswürdige Adresse im WLAN nicht erreichbar. Trage " + lanZone + " als Ausnahme im Rebind-Schutz des Routers ein oder nutze die Fallback-Adresse:"
	case noticeNoGreen:
		fallthrough
	default:
		return "Vertrauenswürdige Adresse noch nicht verfügbar",
			"Die einmalige Registrierung oder die LAN-IP fehlt; beide ermittelt jotti nur beim Start. Mit Internet und im Vereins-WLAN jotti neu starten; bis dahin die Fallback-Adresse nutzen."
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
<title>jotti — lokaler Status</title>
<style>
  :root { color-scheme: light dark; }
  body { font-family: system-ui, -apple-system, sans-serif; margin: 0; padding: 2rem 1rem;
         line-height: 1.5; background: #f5f5f5; color: #1a1a1a; }
  main { max-width: 40rem; margin: 0 auto; }
  .card { background: #fff; border-radius: 12px; padding: 1.5rem; margin-bottom: 1.25rem;
          box-shadow: 0 1px 3px rgba(0,0,0,.1); }
  h1 { font-size: 1.4rem; margin: 0 0 1rem; }
  .headline { font-size: 1.15rem; font-weight: 600; margin: 0 0 .5rem; }
  .green .headline { color: #137333; }
  .addr { display: block; font-size: 1.1rem; font-weight: 600; word-break: break-all; margin: .5rem 0; }
  .qr { text-align: center; margin: 1rem 0; }
  .qr img { width: 240px; height: 240px; image-rendering: pixelated; background: #fff;
            padding: 8px; border-radius: 8px; }
  .label { text-transform: uppercase; letter-spacing: .04em; font-size: .72rem; color: #5f6368;
           margin-bottom: .25rem; }
  .muted { color: #5f6368; font-size: .9rem; }
  a { color: #1a73e8; }
  .staging { background: #fff4e5; border: 1px solid #f0c36d; }
</style>
</head>
<body>
<main>
  <h1>jotti — lokaler Status</h1>

  <section class="card{{if .GreenActive}} green{{end}}">
    <p class="headline">{{.Headline}}</p>
    <p>{{.Body}}{{if .ShowRebind}} <a href="{{.RebindGuide}}">Router-Anleitung öffnen</a>.{{end}}</p>
    {{if .QR}}
    <div class="qr">
      <img src="{{.QR}}" alt="QR-Code zur vertrauenswürdigen Adresse">
      <p class="muted">Mit der Smartphone-Kamera scannen</p>
    </div>
    {{end}}
    <p class="label">Diese Adresse öffnen</p>
    <a class="addr" href="{{.PrimaryURL}}">{{.PrimaryURL}}</a>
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

  <section class="card">
    <p class="label">Ersteinrichtung</p>
    <p class="muted">Falls Sie jotti gerade zum ersten Mal einrichten: Der Anmelde-Code steht
       in der Startkonsole. Konsole schon geschlossen? jotti neu starten, dann wird ein neuer
       Code angezeigt.</p>
  </section>

  {{if .LEStaging}}
  <section class="card staging">
    <p class="muted"><strong>Testmodus:</strong> Zertifikate stammen aus der
       Let's-Encrypt-Staging-CA und sind im Browser nicht vertrauenswürdig — die Anzeige bleibt
       deshalb beim Fallback.</p>
  </section>
  {{end}}
</main>
</body>
</html>
`
