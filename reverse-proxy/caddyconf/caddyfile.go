// Package caddyconf renders the Caddyfiles of the jotti proxy: LAN, public and HTTP-only.
// The container passes the Container* values; the Windows single file passes its own upstream and paths.
package caddyconf

import (
	"fmt"
	"strings"
)

const (
	ContainerUpstream = "backend:3000"
	ContainerAppRoot  = "/srv/app"
)

// contentSecurityPolicy applies to every generated site via proxySnippet and, verbatim,
// to the demo site in Caddyfile.rocks. TestRocksCaddyfileCarriesSameCSP keeps both copies equal.
const contentSecurityPolicy = "default-src 'none'; base-uri 'self'; frame-ancestors 'none'; form-action 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; font-src 'self'; connect-src 'self'; manifest-src 'self'; worker-src 'self' blob:; media-src 'self'; frame-src 'none'; object-src 'none'; upgrade-insecure-requests"

// hstsLAN carries max-age only, because clients also reach the fallback site by raw LAN IP.
// hstsPublic is the stronger value for a public domain, matching Caddyfile.rocks.
const (
	hstsLAN    = "max-age=31536000"
	hstsPublic = "max-age=63072000; includeSubDomains; preload"
)

// leStagingCA schont in Entwicklung und Tests die Rate-Limits der echten Zone.
const leStagingCA = "https://acme-staging-v02.api.letsencrypt.org/directory"

// challengeResolvers umgehen bei Caddys DNS-01-Prüfung den LAN-Resolver: Viele Heimrouter (empirisch Telekom
// Speedport) cachen das NXDOMAIN der kurzlebigen acme-dns-TXT-Records, und die Prüfung liefe in einen Timeout.
const challengeResolvers = "1.1.1.1 8.8.8.8"

// appHandler is verbatim also in the demo site of Caddyfile.rocks; TestRocksCaddyfileServesSameApp keeps both
// equal. Response headers are set only for files that exist, so a 404 carries none.
func appHandler(root string) string {
	return fmt.Sprintf(appHandlerTemplate, caddyPath(root))
}

const appHandlerTemplate = `	# App: statischer Vite-Build aus dem Image
	handle {
		root * %s
		encode zstd gzip

		# Jeder Dateiname unter /assets/ trägt einen Inhalts-Hash: für immer cachen.
		handle /assets/* {
			@asset_file file
			header @asset_file Cache-Control "public, max-age=31536000, immutable"
			file_server
		}

		# Caddy kennt den Medientyp des PWA-Manifests nicht.
		handle /manifest.webmanifest {
			@manifest_file file
			header @manifest_file {
				Cache-Control "public, max-age=3600"
				Content-Type application/manifest+json
			}
			file_server
		}

		# Ungehashte Dateien aus public/ (Favicons): kurz cachen.
		@public_static path_regexp (?i)\.(ico|png|svg|webp|woff2?)$
		handle @public_static {
			@public_file file
			header @public_file Cache-Control "public, max-age=3600"
			file_server
		}

		# SPA-Routing: jede andere Route bekommt index.html, nie gecacht, damit
		# Clients nach einem Update sofort die neuen Bundles laden.
		handle {
			header Cache-Control "no-cache"
			try_files {path} /index.html
			file_server {
				disable_canonical_uris
			}
		}
	}`

// LANInput: Username, Password und Subdomain sind die acme-dns-Zugangsdaten und zählen nur mit HasState.
type LANInput struct {
	HasState    bool
	Username    string
	Password    string
	Subdomain   string // zugleich die Install-ID
	Zone        string
	ACMEDNSURL  string
	LEStaging   bool
	Upstream    string // host:port des Backends
	AppRoot     string
	StorageRoot string // Caddys Speicherort für Zertifikate und CA; leer ⇒ Caddys Vorgabe
}

func RenderLAN(in LANInput) string {
	wildcard := ""
	if in.HasState {
		wildcard = wildcardSite(in) + "\n\n"
	}

	storage := ""
	if in.StorageRoot != "" {
		storage = "\n\tstorage file_system " + caddyPath(in.StorageRoot)
	}

	return fmt.Sprintf(`# Generiert vom jotti-reverse-proxy beim Start — nicht von Hand bearbeiten.
{
	admin off
	# Installing the local root into the container's trust store is pointless and fails on the read-only root filesystem.
	skip_install_trust%s
}

# Gemeinsame Proxy- und Security-Header-Konfiguration für beide Sites.
%s

%s# Fallback-Site: Clients verbinden über die LAN-IP des Hosts. on_demand stellt
# beim ersten TLS-Handshake ein internes Zertifikat aus; sign_with_root + 365d
# halten die Browserwarnung einmalig.
https:// {
	tls {
		issuer internal {
			sign_with_root
			lifetime 365d
		}
		on_demand
	}
	import jotti_proxy
}

http:// {
	redir https://{host}{uri} permanent
}
`, storage, proxySnippet(hstsLAN, false, in.Upstream, in.AppRoot), wildcard)
}

// The rate limit models 10 r/s with burst 20: caddy-ratelimit has a sliding window without a
// separate burst, so the peak served at once is `events 30` per `window 1s`.
func proxySnippet(hsts string, rateLimited bool, upstream, appRoot string) string {
	rateLimit := ""
	if rateLimited {
		rateLimit = `
		rate_limit {
			zone api {
				key {remote_host}
				events 30
				window 1s
			}
		}
`
	}

	return fmt.Sprintf(`(jotti_proxy) {
	header {
		Strict-Transport-Security %q
		X-Content-Type-Options "nosniff"
		X-Frame-Options "DENY"
		Referrer-Policy "strict-origin-when-cross-origin"
		Permissions-Policy "geolocation=(), microphone=()"
		Content-Security-Policy "%s"
	}

	# Backend-API unter /api/ (Prefix beim Proxyen entfernen)
	handle_path /api/* {%s
		reverse_proxy %s
	}

%s
}`, hsts, contentSecurityPolicy, rateLimit, upstream, appHandler(appRoot))
}

type PublicInput struct {
	Domain      string
	Email       string
	WWWRedirect bool
	LEStaging   bool
	ACMECA      string // Verzeichnis-URL einer eigenen ACME-CA, vor LEStaging; leer ⇒ Let's Encrypt (Tests)
	ACMECARoot  string // PEM-Datei, der Caddy beim Aufruf von ACMECA vertraut; zählt nur mit ACMECA
}

func RenderPublic(in PublicInput) string {
	acmeCA := ""
	switch {
	case in.ACMECA != "":
		acmeCA = "\n\tacme_ca " + in.ACMECA
		if in.ACMECARoot != "" {
			acmeCA += "\n\tacme_ca_root " + caddyPath(in.ACMECARoot)
		}
	case in.LEStaging:
		acmeCA = "\n\tacme_ca " + leStagingCA
	}

	www := ""
	if in.WWWRedirect {
		www = fmt.Sprintf("\n\nwww.%s {\n\tredir https://%s{uri} permanent\n}", in.Domain, in.Domain)
	}

	return fmt.Sprintf(`# Generiert vom jotti-reverse-proxy beim Start — nicht von Hand bearbeiten.
{
	admin off
	email %s%s
}

# Gemeinsame Proxy- und Security-Header-Konfiguration.
%s

%s {
	import jotti_proxy
}%s
`, in.Email, acmeCA, proxySnippet(hstsPublic, true, ContainerUpstream, ContainerAppRoot), in.Domain, www)
}

// RenderHTTPOnly rendert für die E2E-Testumgebung, ohne /api/-Rate-Limit, das die Test-Suiten drosseln würde.
func RenderHTTPOnly() string {
	return fmt.Sprintf(`# Generiert vom jotti-reverse-proxy beim Start — nicht von Hand bearbeiten.
{
	admin off
	auto_https off
}

# Gemeinsame Proxy- und Security-Header-Konfiguration.
%s

http:// {
	import jotti_proxy
}
`, proxySnippet(hstsLAN, false, ContainerUpstream, ContainerAppRoot))
}

// Bis Caddy das Wildcard-Zertifikat hat (oder offline), trägt die Fallback-Site.
func wildcardSite(in LANInput) string {
	caBlock := ""
	if in.LEStaging {
		caBlock = "\n\t\tca " + leStagingCA
	}

	return fmt.Sprintf(`# Vertrauenswürdige Wildcard-Site: echtes Let's-Encrypt-Zertifikat (grünes
# Schloss, keine Warnung) via DNS-01 über acme-dns.
*.%s.%s {
	tls {
		dns acmedns {
			username %q
			password %q
			subdomain %q
			server_url %q
		}
		resolvers %s%s
	}
	import jotti_proxy
}`, in.Subdomain, in.Zone, in.Username, in.Password, in.Subdomain, in.ACMEDNSURL, challengeResolvers, caBlock)
}

// caddyPath renders a filesystem path as one Caddyfile token: forward slashes, which Caddy
// accepts on Windows too, and quotes around a path with whitespace (C:/Program Files).
func caddyPath(p string) string {
	p = strings.ReplaceAll(p, `\`, "/")
	if strings.ContainsAny(p, " \t") {
		return `"` + p + `"`
	}
	return p
}
