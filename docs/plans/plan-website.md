# Plan: Website

> Source PRD: n/a — Befunde aus der Prüfung von jotti.rocks und `docs/feldfeedback.md`

## Goal

Ein Kassenwart findet auf jotti.rocks in wenigen Minuten vier Antworten: Was ist das? Was kostet es? Passt es zu uns? Wie fangen wir an?
Jede Aussage stimmt mit Leitfaden, `TERMS.md` und App überein.

Die Startseite hat sieben Abschnitte statt elf und am Handy höchstens 10 Bildschirme statt 20.
Der Leitfaden zeigt an den Stellen, an denen Laien stocken, ein Bild.
Zu v1.0.0 führt ein Knopf direkt zu `jotti.exe`.

Reihenfolge: 1 → 2 → 3 → 6 → 4 → 5, ohne Parallelität.
Phasen 1 und 2 laufen sofort. Phasen 3 bis 6 gehören in Etappe 5 der Roadmap (`plan-release-v1.0.0.md`).

## Architectural decisions

- **Richtung „Der Kassenzettel".** Die Seite sieht aus wie ein klarer Aushang am Vereinsbrett. Ihr einziges Schmuckstück ist ein echter Bon von jotti.
  - Es entfallen Farbverläufe, Leuchtkugeln, schwebendes Telefon, Geräterahmen, Kachelraster mit Icons, Kleinüberschriften in Großbuchstaben und jede Animation.
  - Den Regenbogen trägt nur noch das Logo-Symbol.
- **Schrift.** Inter für alles, Space Grotesk entfällt. Fließtext 18 px, H1 höchstens 48 px, H2 höchstens 32 px, nichts unter 15 px. Linksbündig, Zeilen höchstens 36em.
  Der Bon nutzt die Festbreitenschrift des Systems (`ui-monospace, Menlo, Consolas, monospace`); als Abbild eines Bons darf er kleiner sein.
- **Farbe und Fläche.** Es bleiben die Tokens `--bg`, `--fg`, `--card2`, `--muted-fg`, `--border` und `--primary` aus `brand.css`. Grün steht nur für Knöpfe und Links.
  Abschnitte trennt Weißraum und eine Haarlinie. Schatten hat nur die Papierkante des Bons, der auch im Dunkelmodus weiß bleibt.
- **Hell und dunkel** folgen dem System, ohne Schalter auf der Startseite. Der Schalter der Anleitung und `website/public/theme-init.js` bleiben. Bilder gibt es nur hell.
- **Ton.** „ihr" wie im Leitfaden, „Helfer" und „Servicekräfte", kurze Sätze, keine Wortpaare als Slogan. Fachbegriffe folgen `docs/language.md`: Bondrucker, Kassenbeleg, Tagesabschluss, Kassensitzung.
  Technische Wörter wie „self-hosted", „BYOD" oder „append-only" werden zu ihrer Wirkung.
- **Ein Name für den Einstieg.** Jeder Knopf heißt „jotti starten" und führt auf `/fuer-vereine/`. Die Adresse bleibt, weil Mails und Datenschutzerklärung sie nennen.
- **Seiten.** `/`, `/fuer-vereine/`, `/nutzungsbedingungen/` (neu), `/docs/…`, Impressum, Datenschutz.
  Kopfzeile: „So läuft's" (`/#ablauf`), „Kosten" (`/#kosten`), „Anleitung", Knopf „jotti starten".
- **Installationsweg an einer Stelle.** Nur `website/src/components/Herunterladen.astro` (neu) sagt, was man unter Windows lädt, und das ist von Anfang an `jotti.exe`.
- **Der Bon bleibt wahr.** Die Startseite zeigt das Textraster, das `TestBons_Textraster` aus dem echten Formatierer schreibt. Ändert sich der Bon, ändert sich die Seite.
- **Bilder aus dem Skript.** App-Bilder erzeugt `e2e/website/screenshots.mjs`, Windows-Bilder `scripts/windows-vm.sh`. Keine Stockfotos, keine generierten Bilder.
- **Weiterleitungen** stehen als `redirects` in `website/astro.config.mjs`, nicht im Caddyfile. Ein Probebau erzeugt dafür Seiten, die die Produktiv-CSP zulässt.
- **JavaScript** braucht nur das Formular auf `/fuer-vereine/`. Fragen sind `<details>`, die Kopfzeile kommt ohne Menüknopf aus.
- **Docker-Änderung.** `reverse-proxy/Dockerfile` und `Dockerfile.dockerignore` geben dem Bau der Website `TERMS.md` und die Textraster dazu. Dieser Plan ist dafür die Freigabe.
- **Tests.** Neu ist nur der Test zum Zeilenumbruch der Mail. Alles andere prüft der Bau oder ein Kriterium an der gebauten Seite.

Zwei Prüfbefehle kommen mehrfach vor:

- **Linkprüfung**, nach `make website-build` im Repo-Wurzelverzeichnis; jedes interne Ziel existiert:
  `(cd website/dist && ! grep -rhoE 'href="/[^"#?]*' --include='*.html' . | cut -c7- | sort -u | while read -r p; do test -e ".$p" || echo "tot: $p"; done | grep .)`
- **Längenmaß**, nach `make website-build`; ganze Seite höchstens 10 Handy-Bildschirme, Kosten spätestens auf dem fünften:
  `cd e2e && pnpm install --frozen-lockfile && pnpm exec playwright install chromium && node --input-type=module -e 'import{chromium,devices}from"@playwright/test";import{startStaticServer}from"./website/csp-server.mjs";const s=await startStaticServer("../website/dist"),b=await chromium.launch(),p=await b.newPage(devices["Pixel 7"]);await p.goto(s.url);const m=await p.evaluate(()=>[document.body.scrollHeight,document.querySelector("#kosten").offsetTop].map(x=>x/innerHeight));console.log(m);await b.close();await s.close();process.exit(m[0]<=10&&m[1]<=5?0:1)'`

## Inventory

- `website/src/pages/index.astro` — elf Abschnitte; Titel und Beschreibung der Startseite.
- `website/src/layouts/Landing.astro` — Kopf, Fuß, Meta-Tags; auch für `/fuer-vereine/`, Impressum und Datenschutz.
- `website/src/components/AnfrageFormular.tsx`, `website/src/lib/anfrage-mailto.ts — buildAnfrageMail()`, `buildMailtoUrl()` — Formular und Annahme-Mail.
- `website/src/lib/anfrage-mailto.test.ts` — hält die Fassung im Annahmesatz an `TERMS.md` fest.
- `website/src/lib/published-docs.ts — docGroups`, `docSlug()` — eine Liste für Seitenleiste, Loader und Links.
- `website/src/lib/link-rewriter.ts — rewriteDocLink()`, `remark-doc-links.ts — remarkDocLinks()` — schreibt Markdown-Links um; Unveröffentlichtes zeigt auf GitHub.
- `website/src/styles/brand.css`, `landing.css`, `starlight.css` — Tokens, Startseite, Anleitung.
- `e2e/website/screenshots.mjs — captureApp()`, `captureOg()`; `csp-server.mjs — startStaticServer()` — Bilder und Server mit der Produktiv-CSP.
- `e2e/support/servicekraft.ts — oeffneTisch()`, `waehleVariante()`, `bestellePosition()`, `settleAlleOffenenTische()` — Helfer für die Motive.
- `backend/seed/szenario.go — demoSzenario()` — Demo-Daten. Hugo und Aperol sind mit Glaspfand verknüpft; die Sitzungsnamen tragen Wochentage, die nicht zum Datum passen.
- `reverse-proxy/Dockerfile — website-builder` — baut die Website aus `website/` und `docs/`; `make rocks-up` rollt sie auf dem Server aus.
- `docs/leitfaden/haeufige-fragen.md`, `installation.md` — Quelle der Preise: TSE rund 13 €/Monat, Bondrucker 119–225 €, Server ca. 10 €/Monat.

## Open questions / Risks

Offen, die Empfehlung gilt bis zu Nicos Einspruch:

1. **Foto und Zahlen.** „Wer steckt dahinter?" ist ohne beides vollständig. Empfehlung: ein Foto und einen Satz nachreichen: „27 Vereine haben die Vereinbarung geschlossen, einer lief zwei Festtage mit über 1.600 Tischbestellungen."
   Die Zahlen stehen anonym in `docs/feldfeedback.md`. Den Text in Ich-Form liest Nico einmal gegen.
2. **§ 8 der Nutzungsbedingungen.** Beide Seiten können jederzeit ohne Grund beenden. Empfehlung: § 8 bleibt, die Website verspricht kein „für immer".
3. **demo.jotti.rocks.** Empfehlung: nicht verlinken. Der Server ist laut `docs/jotti-rocks-infra.md` die Testumgebung des Autors.
4. **Ausrollen.** `git pull --ff-only && make rocks-up` läuft auf dem Server und gehört Nico oder der Sitzung mit Zugang. Empfehlung:
   - nach Phase 2, damit die falschen Aussagen verschwinden;
   - direkt nach v0.20.0, damit der Leitfaden zu dieser Version passt;
   - nicht mehr, sobald `plan-windows-einzeldatei` Phase 13 auf `main` steht. Leitfaden und Startseite beschreiben dann `jotti.exe`, die es noch nicht zu laden gibt;
   - wieder direkt nach dem Tag v1.0.0. `plan-release-v1.0.0` Phase 3 braucht dafür einen Schritt und dieses Kriterium:
     `curl -fsS https://jotti.rocks/ | grep -q 'releases/latest/download/jotti.exe'`

Der Eintrag „Website ‚Für Vereine'" heißt danach „jotti starten": Die Phase ändert ihn im Register `.crm/`, `make crm` schreibt `docs/feldfeedback.md` neu.

Risiken:

- Bilder veralten mit jeder UI-Änderung, und kein Gate merkt es. Deshalb steht Phase 3 hinter dem ganzen UI-Plan.
- Das Format der Textraster legt `plan-qa-automatisierung` Phase 8 fest. `Bon.astro` richtet sich danach.
- Engstellen mit den anderen Plänen: `docs/leitfaden/`, `docs/language.md`, `docs/backlog.md`, `Makefile`, `scripts/areas` und `reverse-proxy/Dockerfile`. Je Welle gehört jede Datei einer Spur.

## Phase 1: Falsche Aussagen verschwinden

**Depends on**: none

**Files**: `website/src/pages/index.astro`, `website/src/pages/fuer-vereine.astro`, `website/src/layouts/Landing.astro`, `website/src/components/`, `website/src/lib/live-demo.ts`, `website/src/lib/live-demo.test.ts`, `website/src/lib/anfrage-mailto.ts`, `website/src/lib/anfrage-mailto.test.ts`, `website/src/lib/links.ts`, `website/src/styles/landing.css`, `README.md`, `assets/README.md`, `docs/leitfaden/betriebsarten.md`, `docs/leitfaden/haeufige-fragen.md`, `docs/language.md`, `docs/backlog.md`

### What to build

Nur Text und Entfernen; Aufbau und Gestaltung bleiben.

- **Beta.** Die drei Schilder „Beta 1.0" (`Hero.astro`, `Download.astro`, `fuer-vereine.astro`) und der Hinweis in `README.md` entfallen.
- **Kosten** in `Preis.astro` und `FaqAccordion.tsx`:
  - jotti 0 €, ohne „für immer", „dauerhaft" und „Unbegrenzt".
  - TSE rund 13 € im Monat, als Orientierung: Nettopreis eines Wiederverkäufers je Kasse, Stand 7. September 2026. fiskaly veröffentlicht keinen Preis; vor dem Vertrag nach Mindestlaufzeit und Mindestabnahme fragen.
  - Bondrucker 119–225 €, einmalig. Eigener Server ca. 10 € im Monat, nur ohne Windows-Rechner.
  - „Brauchen wir spezielle Hardware?" beginnt mit „Ja, einen Bondrucker." Der unbelegte Vergleich „30 bis 200 € im Monat" entfällt.
  - „Keine Hardware-Bindung" entfällt in `Hero.astro`, `Preis.astro` und `README.md`: Ohne Bondrucker geht es nicht.
- **Knöpfe.** In Kopfzeile, Hero und Preis steht „jotti starten". Der Download-Knopf zeigt auf `${githubUrl}/releases/latest`.
- **Nutzungsbedingungen** stehen im Formular direkt über dem Absende-Knopf, mit Link (`nutzungsbedingungenUrl` neu in `links.ts`, vorerst `TERMS.md` auf GitHub):
  - jotti ist für euren Verein kostenlos, für eure eigenen Veranstaltungen.
  - Ihr betreibt jotti selbst und verantwortet TSE, Meldung und Aufbewahrung.
  - Es gibt keine Gewähr und keinen Anspruch auf Support.
  - Beide Seiten können die Vereinbarung jederzeit beenden.
- **Demo.** `Demo.astro`, `LiveDemo.tsx`, `live-demo.ts`, ihr Test und `.demo-phone` in `landing.css` entfallen, weil die Demo einen anderen Ablauf zeigt als die App. Der zweite Knopf im Hero heißt „Was kostet das?" und führt zu `/#preis`.
  `haeufige-fragen.md` sagt: Eine Demo zum Durchklicken gibt es nicht; probiert jotti zuhause auf einem anderen Rechner aus.
  In `docs/language.md` verliert die „Ausnahme Website" ihr Beispiel aus `live-demo.ts`.
- **Funktionen.** Pfand kommt in `FeatureExplorer.tsx` unter „Zahlung & Storno" dazu. „Zusammenlegen" entfällt in `Betriebsarten.astro` und `docs/leitfaden/betriebsarten.md`, der Alt-Text in `Screenshots.astro` verliert das Trinkgeld-Feld.
- **Ton.** „ihr" statt „du", „Helfer" statt „Helfer:innen", „Ansprechperson" im Formular, „Der Entwurf ist geöffnet" statt „Wir haben". Die Entwicklerwörter aus dem Kriterium unten werden zu ihrer Wirkung.
  Die Beschreibung der Startseite: „Kostenlose Kasse für Vereinsfeste: Eure Helfer bestellen und kassieren am eigenen Handy. Mit TSE, Bondruck und Export fürs Finanzamt."
- **Mail.** `buildMailtoUrl()` trennt die Zeilen mit `\r\n`, wie RFC 6068 es verlangt; die Anzeige zum Kopieren behält `\n`.
  Neuer Testfall „trennt Zeilen mit CRLF nach RFC 6068" in `anfrage-mailto.test.ts`; die vorhandenen Fälle mit `\n` im Body ziehen mit. Die Zeile „Anfrage-Mail ohne Zeilenumbrüche" entfällt in `docs/backlog.md`.

### Acceptance criteria

- [ ] Keine Beta, kein Versprechen, keine Funktion, die es nicht gibt: `! grep -rnE 'Beta|für immer|dauerhaft|Unbegrenzt|Preis auf Anfrage|[Zz]usammenlegen|Trinkgeld-Feld|30 bis 200|Hardware-Bindung' website/src README.md docs/leitfaden/betriebsarten.md`
- [ ] Die Demo ist überall weg: `! grep -rniE 'live-?demo|Demo durchklicken' website/src docs/leitfaden docs/language.md assets/README.md`
- [ ] Durchgehend „ihr": `! grep -rnE '\b([Dd]eine?[mnrs]?|[Dd]u|[Dd]ir)\b|:in(nen)?\b|eine:n|\b(Bitte (gib|prüfe|fülle)|sende ihn|Kopiere|Tippe|Schreib) ' website/src --include='*.astro' --include='*.tsx' --include='anfrage-mailto.ts'`
- [ ] Keine Entwicklerwörter: `! grep -rnE 'Argon2id|JWT|[Aa]ppend-only|Event-Sourcing|BYOD|[Ss]elf-hosted|mPOS' website/src --include='*.astro' --include='*.tsx'`
- [ ] Nichts wird „angefragt": `! grep -rn 'anfragen' website/src/components website/src/layouts`
- [ ] Das Formular verlinkt die Bedingungen vor dem Absenden: `grep -q 'nutzungsbedingungenUrl' website/src/components/AnfrageFormular.tsx`
- [ ] Die Mail kommt mit Absätzen an: `cd website && pnpm exec vitest run src/lib/anfrage-mailto.test.ts -t 'CRLF' --reporter=verbose | grep '✓.*trennt Zeilen mit CRLF'`
- [ ] Gates sind grün: `make check-website check-repo check-format`

## Phase 2: Nur Seiten, die ein Verein braucht

**Depends on**: 1

**Files**: `website/astro.config.mjs`, `website/src/lib/published-docs.ts`, `website/src/lib/link-rewriter.ts`, `website/src/lib/link-rewriter.test.ts`, `website/src/lib/remark-doc-links.ts`, `website/src/lib/links.ts`, `website/src/pages/nutzungsbedingungen.astro` (neu), `website/src/pages/impressum.astro`, `website/src/pages/fuer-vereine.astro`, `website/src/layouts/Landing.astro`, `website/src/styles/landing.css`, `reverse-proxy/Dockerfile`, `reverse-proxy/Dockerfile.dockerignore`, `docs/leitfaden/`, `docs/steuerrecht.md`

### Context

- `compliance.md`, `lizenzmodell.md` und `produktbeschreibung.md` richten sich an Entwickler und stehen trotzdem in der Seitenleiste der Vereine.
- Ein Probebau bestätigt: `import { Content } from '../../../TERMS.md'` rendert, und `redirects` erzeugt Seiten mit `meta refresh` und `noindex`.
- `remarkDocLinks()` überspringt Dateien außerhalb von `docs/`; ohne Änderung blieben die Links auf `LICENSE` und `SERVICE.md` tot.

### What to build

- **Nutzungsbedingungen.** `/nutzungsbedingungen/` rendert `TERMS.md` im Layout der Website, mit einer Klasse `.prosa` in `landing.css` für Überschriften, Listen und Absätze.
  - `rewriteDocLink()` führt `TERMS.md` auf `/nutzungsbedingungen/`. `remarkDocLinks()` verarbeitet auch Markdown im Repo-Wurzelverzeichnis.
  - `nutzungsbedingungenUrl`, Fußzeile und Impressum zeigen auf die Seite. Die Annahme-Mail behält den GitHub-Link, weil dort jede Fassung nachlesbar bleibt.
  - `Dockerfile.dockerignore` lässt `TERMS.md` durch, der Schritt `website-builder` kopiert sie nach `/TERMS.md`.
- **Weniger Seiten.** Die drei Dokumente entfallen aus `docGroups`, die Gruppe „Über jotti" mit ihnen. Die Dateien bleiben im Repo. Alte Adressen leiten weiter:
  - `/docs/compliance` → `/docs/leitfaden/pflichten/`
  - `/docs/lizenzmodell` → `/nutzungsbedingungen/`
  - `/docs/produktbeschreibung` → `/docs/leitfaden/was-ist-jotti/`
- **Links im Leitfaden.** `was-ist-jotti.md`, `checkliste.md` und `haeufige-fragen.md` verweisen für die Vereinbarung auf `../../TERMS.md` statt auf das Lizenzmodell. `pflichten.md` verliert den Verweis auf die Compliance-Anforderungen.
- **Titel nach der Frage, die Vereine suchen.** Die Slugs bleiben, App und Status-Seite verlinken sie.
  - `pflichten.md`: „Kassenpflichten beim Vereinsfest: TSE, Beleg, Finanzamt"
  - `checkliste.md`: „Checkliste: Kasse fürs Vereinsfest"
  - `belege-steuersaetze.md`: „Belege und Steuersätze beim Vereinsfest"
  - `datenaufbewahrung.md`: „Kassendaten 10 Jahre aufbewahren"
  - `veranstaltungstag.md`: „Kasse am Festtag: öffnen, zählen, abschließen"
  - `steuerrecht.md`: „Umsatzsteuer auf Speisen und Getränke ab 2026"
  - `/fuer-vereine/`: „jotti starten: kostenlose Kasse für Vereine"
- **Beschreibungen** aller Seiten haben höchstens 155 Zeichen und nennen den Nutzen, nicht den Inhalt.
- `link-rewriter.test.ts`: Die Fälle mit `compliance.md` nutzen ein veröffentlichtes Dokument, `compliance.md` erwartet GitHub, `TERMS.md` erwartet `/nutzungsbedingungen/`.

### Acceptance criteria

- [ ] Die Bedingungen stehen auf der Website, mit lebenden Links: `make website-build && grep -q 'Gewährleistung, Haftung und Freistellung' website/dist/nutzungsbedingungen/index.html && grep -q 'blob/main/SERVICE.md' website/dist/nutzungsbedingungen/index.html`
- [ ] Alte Adressen leiten weiter: `grep -q 'url=/docs/leitfaden/pflichten/' website/dist/docs/compliance/index.html && grep -q 'url=/nutzungsbedingungen/' website/dist/docs/lizenzmodell/index.html && grep -q 'url=/docs/leitfaden/was-ist-jotti/' website/dist/docs/produktbeschreibung/index.html`
- [ ] `TERMS.md` führt auf die Seite, `compliance.md` auf GitHub: `cd website && pnpm exec vitest run src/lib/link-rewriter.test.ts && grep -q "'/nutzungsbedingungen/'" src/lib/link-rewriter.test.ts`
- [ ] Keine Beschreibung über 155 Zeichen: `make website-build && ! grep -rhoP '<meta name="description" content="[^"]{156,}' website/dist --include=index.html`
- [ ] Linkprüfung ohne Treffer
- [ ] Der Bau im Container findet `TERMS.md`: `docker build -f reverse-proxy/Dockerfile --target website-builder .`
- [ ] Gates sind grün: `make check-website check-repo check-format`

## Phase 3: Bilder aus der fertigen App

**Depends on**: 2, `plan-ui-ux` (alle Phasen)

**Files**: `e2e/website/screenshots.mjs`, `e2e/oxlintrc.ratchet.json`, `Makefile`, `website/src/assets/screenshots/`, `website/src/assets/og-startseite.png`, `website/public/og.png` (neu), `website/src/layouts/Landing.astro`, `website/astro.config.mjs`, `docs/leitfaden/bilder/` (neu)

### Context

- Die heutigen Admin-Bilder zeigen „jotti dev", rote Punkte an „Bondrucker" und „Finanzamt & TSE" und einen Freitag, der „Samstag" heißt.
- Ein Ausschnitt ohne Seitenleiste und Sitzungsnamen löst alle drei Fälle, ohne die Demo-Daten zu ändern.

### What to build

`make website-screenshots` erzeugt alle App-Bilder, nur hell, mit Faktor 2. Das Skript bekommt je Ziel eine Liste mit Name und Motiv.

Startseite, nach `website/src/assets/screenshots/`. Handy-Bilder im Fenster 390 × 560: kurz genug für die Startseite, ohne Beschnitt.

| Datei              | Motiv                                                                             |
| ------------------ | --------------------------------------------------------------------------------- |
| `meine-tische.png` | Tischübersicht mit „Deine offenen Tische" und offenen Beträgen                     |
| `bestellen.png`    | Bestellung an einem Tisch mit zwei Gerichten und einem Hugo, Leiste mit Summe     |
| `kassieren.png`    | Zahlung mit zurückgenommenem Pfand, erhaltenem Betrag und Rückgeld                |
| `tagesbericht.png` | Bericht einer abgeschlossenen Sitzung, Ausschnitt ab „Umsatz nach Steuersatz"     |
| `direktverkauf.png`| Direktverkauf am Tablet, 1194 × 834                                               |

Leitfaden, nach `docs/leitfaden/bilder/`. Admin-Bilder als Aufnahme des Inhaltsbereichs, Fenster 1024 px breit.

| Datei                     | Motiv                                                          |
| ------------------------- | -------------------------------------------------------------- |
| `passwort-festlegen.png`  | „Neues Passwort festlegen" mit Benutzername und Einmalpasswort |
| `helfer-code.png`         | Neuer Helfer mit angezeigtem Einmalpasswort                    |
| `bondrucker.png`          | Druckstationen mit Drucker-IP und Bonmodus                     |
| `tse-assistent.png`       | Erster Schritt der geführten TSE-Einrichtung                   |
| `kasse-abschliessen.png`  | Gezählter Bestand und Differenz, alle Tische bezahlt           |
| `kasse-eroeffnen.png`     | Anfangsbestand vor dem ersten Verkauf                          |
| `modus-wechseln.png`      | Benutzermenü mit „Zu Direktverkauf wechseln"                   |

- `kasse-eroeffnen.png` entsteht zuletzt, weil die Demo-Sitzung dafür abgeschlossen sein muss; `settleAlleOffenenTische()` räumt die Tische vorher ab.
- Das Vorschaubild für geteilte Links liegt unter fester Adresse in `website/public/og.png`. `Landing.astro` und Starlights `head` in `astro.config.mjs` nennen es, `og-startseite.png` entfällt.
- Hilfetext und Kommentar des Make-Ziels beschreiben beide Zielordner statt „hell+dunkel".
- Die alten Bildpaare bleiben, bis Phase 4 sie nicht mehr einbindet.
- Sieh dir jedes Bild an: keine Entwicklerversion, kein Warnpunkt, kein Fokusrahmen, kein Wochentag neben einem falschen Datum.

### Acceptance criteria

- [ ] Der Lauf erzeugt alle Bilder: `make website-screenshots && for f in website/src/assets/screenshots/{meine-tische,bestellen,kassieren,tagesbericht,direktverkauf} docs/leitfaden/bilder/{passwort-festlegen,helfer-code,bondrucker,tse-assistent,kasse-abschliessen,kasse-eroeffnen,modus-wechseln}; do test -s "$f.png" || exit 1; done`
- [ ] Jede Seite der Anleitung hat ein Vorschaubild: `make website-build && grep -q 'property="og:image" content="https://jotti.rocks/og.png"' website/dist/docs/leitfaden/installation/index.html && test -s website/dist/og.png`
- [ ] Gates sind grün: `make check-e2e check-website check-repo`

## Phase 6: Leitfaden mit Bildern

**Depends on**: 3, `plan-windows-einzeldatei` Phase 13 (Texte für `jotti.exe`, `umzug.md`) und Phase 17 (Bilder aus der VM)

**Files**: `docs/leitfaden/`, `docs/verfahrensdokumentation.md`, `website/astro.config.mjs`, `website/src/lib/published-docs.ts`, `website/src/lib/remark-doc-links.ts`, `website/src/styles/starlight.css`, `website/src/components/DocsLinks.astro` (neu), `scripts/windows-vm.sh`

### Context

- Ein Probebau bestätigt: Relative Bilder aus `docs/leitfaden/bilder/` baut Astro ein, und ein fehlendes Bild bricht den Bau ab. Auf GitHub gelten dieselben Links.
- Starlight verarbeitet Markdown nur unter `src/content/docs`. Erst `markdown: { processedDirs: ['../docs/'] }` in der Starlight-Konfiguration schaltet Hinweiskästen für `docs/` frei.

### What to build

- **Umzug.** `published-docs.ts` nimmt `leitfaden/umzug.md` als „Von Docker umziehen" nach „Aktualisieren" auf. Die Seite liegt damit unter `/docs/leitfaden/umzug/`.
- **Bilder** an der Stelle, an der der Text die Handlung beschreibt, je mit Alt-Text, der sagt, was zu tun ist:
  - `installation.md`: `smartscreen.png`, `uac.png`, `status-seite.png` (neu, aus der VM), `passwort-festlegen.png`, `helfer-code.png`, `bondrucker.png`
  - `tse-einrichten.md`: `tse-assistent.png`
  - `veranstaltungstag.md`: `kasse-eroeffnen.png`, `kasse-abschliessen.png`
  - `betriebsarten.md`: `modus-wechseln.png`
  - `umzug.md`: je Schritt ein Bild aus dem Umzugslauf der VM, abgelegt als `umzug-1.png` und folgende
  - Die Bilder der VM liefern `make windows-vm-test EXE=<Pfad>` und derselbe Aufruf mit `UMZUG=v0.20.0`; sie kommen unter diesen Namen nach `docs/leitfaden/bilder/`.
    Die Datei stammt aus dem Probelauf von `release.yml`, Artefakt `jotti-exe-release`.
  - `plan-windows-einzeldatei` Phase 17 legt die Bilder nach `dist/windows-vm/`. Fehlt dort das Bild eines Umzugsschritts, ergänzt diese Phase `scripts/windows-vm.sh`.
- **Hinweiskästen.** Die Zitate mit Emoji werden GitHub-Hinweise: ⚠️ `[!WARNING]`, ⛔ `[!CAUTION]`, 💡 `[!TIP]`, alle übrigen `[!NOTE]`.
  `remarkDocLinks()` macht daraus Starlights `caution`, `danger`, `tip` und `note` (Knoten `containerDirective`). Ein unbekannter Typ bricht den Bau ab.
- **Serverbefehle** wie `make prod-init` und Hinweise auf `.env` stehen nur auf den Seiten zum eigenen Server.
- **Kopf der Anleitung.** Logo über Starlights Option `logo`. `DocsLinks.astro` überschreibt `SocialIcons` und zeigt den Knopf „jotti starten", auch im Handy-Menü.
- `starlight.css`: Fließtext 18 px wie auf der Startseite; der Kommentar zu Space Grotesk entfällt.

### Acceptance criteria

- [ ] Zehn Bilder stehen auf den vier Seiten: `test "$(grep -ohE '\]\(bilder/[a-z-]+\.png\)' docs/leitfaden/{installation,tse-einrichten,veranstaltungstag,betriebsarten}.md | sort -u | wc -l)" -ge 10`
- [ ] Die Umzugsseite ist erreichbar und bebildert: `test "$(grep -oE '\]\(bilder/umzug-[0-9]+\.png\)' docs/leitfaden/umzug.md | sort -u | wc -l)" -ge 3 && make website-build && test -e website/dist/docs/leitfaden/umzug/index.html`
- [ ] Hinweise erscheinen als Kästen: `grep -q 'starlight-aside--caution' website/dist/docs/leitfaden/tse-einrichten/index.html && ! grep -rlE '\[!(NOTE|TIP|WARNING|CAUTION)\]' website/dist --include=index.html`
- [ ] Kein Emoji eröffnet mehr ein Zitat: `! grep -rnP '^> .*[\x{2139}\x{26A0}\x{26D4}\x{1F300}-\x{1FAFF}]' docs/leitfaden docs/verfahrensdokumentation.md`
- [ ] Die Installation kommt ohne Serverbefehle aus: `! grep -nE 'make prod|\.env' docs/leitfaden/installation.md`
- [ ] Aus Kopfzeile und Handy-Menü der Anleitung führt ein Knopf zum Start: `grep -o 'href="/fuer-vereine/"' website/dist/docs/leitfaden/installation/index.html | wc -l | grep -x 2`
- [ ] Linkprüfung ohne Treffer
- [ ] Gates sind grün: `make check-website check-scripts check-repo check-format`

## Phase 4: Neue Startseite

**Depends on**: 6, `plan-qa-automatisierung` Phase 8 (Textraster der Bons)

**Files**: `website/src/pages/index.astro`, `website/src/layouts/Landing.astro`, `website/src/components/`, `website/src/lib/links.ts`, `website/src/styles/landing.css`, `website/src/assets/screenshots/`, `website/package.json`, `website/pnpm-lock.yaml`, `website/public/og.png`, `backend/api/druck/bondruck/application/escpos/`, `reverse-proxy/Dockerfile`, `reverse-proxy/Dockerfile.dockerignore`, `scripts/areas`

### What to build

**Bon.** `TestBons_Textraster` bekommt zwei Fälle mit Festdaten des TSV Musterstadt: einen Kassenbeleg mit Bratwurst, Hugo und Pfand und einen Arbeitsbon für die Küche.
`Bon.astro` (neu) bindet ein Raster mit `?raw` ein und zeigt es als `<pre>` auf Papier mit Abrisskante. Die Marken für Fett und doppelte Größe setzt es in Schrift um.
Der Kassenbeleg endet vor „TSE-Daten:"; darunter steht „Danach folgen TSE-Daten und QR-Code." Eine Bildunterschrift sagt Vorlesegeräten, was zu sehen ist.
Der Bau im Container bekommt den Ordner `testdata/`, die Bereichszeile `website` in `scripts/areas` ebenso.

**Sieben Abschnitte**, in dieser Reihenfolge, jeder als `<section id="…">`:

1. `Hero.astro`, `id="start"`. H1 „Die Kasse für euer Vereinsfest."
   Text: „Eure Helfer nehmen am eigenen Handy Bestellungen auf und kassieren bar. Das Programm läuft auf einem Windows-Rechner im Vereinsheim."
   Knopf „jotti starten", daneben Link „Was kostet das?". Ab 860 px `meine-tische.png` neben dem Kassenbeleg, am Handy nur der Kassenbeleg.
2. `Ablauf.astro`, `id="ablauf"`. „So läuft der Abend". Vier Schritte mit je einem Bild und einem Satz:
   - „Bestellen am Tisch": `bestellen.png`. Die Helfer tippen die Bestellung ins Handy.
   - „Der Bon kommt in der Küche heraus": Arbeitsbon. Jede Station druckt nur, was sie ausgibt.
   - „Kassieren, wenn die Gäste zahlen": `kassieren.png`. jotti rechnet Pfand und Rückgeld aus, auch wenn jeder einzeln zahlt.
   - „Abends zählen und abschließen": `tagesbericht.png`. jotti vergleicht das gezählte Geld mit dem erwarteten Bestand und erstellt den Tagesabschluss.
   - Darunter ein Absatz zur Theke mit `direktverkauf.png`: ein Tablet, ein Schritt, der Gast nimmt gleich mit. Link „Welcher Modus passt?".
3. `Kosten.astro` (neu, ersetzt `Preis.astro`), `id="kosten"`. „Was kostet das?" als Tabelle im Papier-Stil des Bons, Zahlen und Fußnote wie in Phase 1.
4. `FuerWen.astro`, `id="passt"`. „Passt jotti zu euch?" mit drei Listen:
   - Ja: eingetragene Vereine und andere Organisationen ohne Gewinnerzielungsabsicht; Feste, Märkte und Konzerte; Teams bis 30 Helfer; Barzahlung.
   - Nein: täglicher Betrieb wie Restaurant oder Vereinsheim; Kartenzahlung; gewerbliche Betriebe; Feste ohne Internet.
   - Das braucht ihr: Rechner mit Windows 10 (22H2) oder 11, 64 Bit, und Administratorrechten; WLAN vom Rechner bis zum letzten Tisch; Internet für die TSE; Bondrucker mit 80-mm-Papier und Netzwerkanschluss.
5. `Finanzamt.astro` (neu, ersetzt `Sicherheit.astro`), `id="finanzamt"`. „Was das Finanzamt verlangt", zwei Spalten:
   - Das macht jotti: jeden Vorgang mit der TSE signieren; Kassenbelege mit QR-Code drucken; jede Buchung unveränderbar festhalten; den Export nach DSFinV-K erstellen.
   - Das macht ihr, je mit Link in den Leitfaden: TSE-Vertrag mit fiskaly schließen; Kasse innerhalb eines Monats melden; Belege anbieten; Export sichern und 10 Jahre aufbewahren; Verfahrensdokumentation ausfüllen.
   - Darunter: „Eine geprüfte Konformität sichere ich nicht zu. Verantwortlich für den Betrieb ist euer Verein."
6. `Autor.astro` (neu), `id="autor"`. „Wer steckt dahinter?" in Ich-Form, vollständig ohne Foto:
   „Ich bin Nico Gräf aus Freiburg. jotti ist mein persönliches Projekt. Einen Anspruch auf Support gibt es nicht, aber schreibt mir, wenn etwas klemmt. Einrichtung und Schulung biete ich auf Anfrage gegen Bezahlung an.
   Programm und Daten liegen auf eurem Rechner und laufen auch ohne mich. An mir hängen nur neue Versionen und die Adresse ohne Browserwarnung." „Einrichtung und Schulung" verlinkt `SERVICE.md` auf GitHub.
7. `Starten.astro` (neu), `id="starten"`. „jotti starten" in drei Schritten: Vereinbarung per E-Mail schließen, herunterladen (`Herunterladen.astro`), Handys mit dem QR-Code verbinden. Knopf „jotti starten".
   Darunter `Faq.astro` mit fünf `<details>` und dem Link „Alle Fragen" in den Leitfaden:
   Braucht jotti am Fest Internet? · Was, wenn das Internet ausfällt? · Brauchen die Helfer eine App? · Dürfen Vereine aus Österreich oder der Schweiz jotti nutzen? · Ist der Quellcode offen?

**Installationsweg.** `Herunterladen.astro` (neu, ersetzt `Download.astro`):

- Knopf „jotti.exe herunterladen" auf `https://github.com/nicograef/jotti/releases/latest/download/jotti.exe`.
- Darunter die Größe aus dem Probelauf von `release.yml`, auf 10 MB gerundet, die Windows-Versionen und der Link „Was ist neu?" auf `releases/latest`.
  Keine Versionsnummer: Der Link liefert immer die neueste Datei, die Website wird seltener gebaut.
- „Doppelklicken, Hinweise von Windows bestätigen, fertig." Daneben `smartscreen.png` aus `docs/leitfaden/bilder/`.
  Ein Satz erklärt „Unbekannter Herausgeber": Die Datei trägt keine Signatur. Startet sie gar nicht, hilft der Link auf „Installation und Start".
- Unter 860 px steht über dem Knopf: „Ladet die Datei am Windows-Rechner. Öffnet dort jotti.rocks."
- „Ihr nutzt jotti schon mit Docker? So zieht ihr um." mit Link auf `/docs/leitfaden/umzug/`.

**Kopf und Fuß.** Kopfzeile mit Logo, drei Links und Knopf; unter 860 px stehen die Links in einer zweiten Zeile. Fußzeile: Leitfaden, Versionen, GitHub, Nutzungsbedingungen, Lizenz, Impressum, Datenschutz, je mindestens 24 px hoch.

**Entfällt.** `Features`, `FeatureExplorer`, `Betriebsarten`, `Screenshots`, `Preis`, `Sicherheit`, `Download`, `FaqAccordion`, `ThemeImage`, `ThemeToggle`, `MobileNav`, die alten Bildpaare und ihre Klassen in `landing.css`.
Klassen, die noch `/fuer-vereine/` oder das Formular nutzen, räumt Phase 5 ab. Abhängigkeiten, die `knip` als ungenutzt meldet, entfallen.

**Vorschaubild.** `node e2e/website/screenshots.mjs og` nimmt den neuen Hero auf.

### Acceptance criteria

- [ ] Sieben Abschnitte in dieser Reihenfolge: `make website-build && test "$(grep -oE '<section id="[a-z]+"' website/dist/index.html | cut -d'"' -f2 | tr '\n' ' ')" = 'start ablauf kosten passt finanzamt autor starten '`
- [ ] Längenmaß besteht
- [ ] Die Startseite lädt kein React und zeigt keine alte Gestaltung: `! grep -oE 'astro-island|spectral|eyebrow|hero-(orb|glow|phone)|device-(phone|tablet|browser)|reveal' website/dist/index.html`
- [ ] Der Bon ist das Raster des Formatierers: `cd backend && go test -count=1 -run '^TestBons_Textraster$' -v ./api/druck/bondruck/application/escpos/ | grep -- '--- PASS: TestBons_Textraster ' && grep -q 'KASSENBELEG' ../website/dist/index.html && grep -rqE 'testdata/.+\?raw' ../website/src/components`
- [ ] Die Startseite lädt die Datei direkt und führt zum Umzug: `grep -q 'releases/latest/download/jotti.exe' website/dist/index.html && grep -q 'href="/docs/leitfaden/umzug/"' website/dist/index.html`
- [ ] Der alte Weg ist weg: `! grep -rnE 'Docker Desktop|ZIP|jotti-(start|relay|stop)' website/src --include='*.astro' --include='*.tsx'`
- [ ] Kein altes Bildpaar bleibt: `! git ls-files website/src/assets/screenshots | grep -E -- '-(dark|light)\.png$'`
- [ ] Linkprüfung ohne Treffer
- [ ] Der Bau im Container findet die Raster: `docker build -f reverse-proxy/Dockerfile --target website-builder .`
- [ ] Gates sind grün: `make check-website check-backend check-scripts check-repo`

## Phase 5: „jotti starten" und die übrigen Seiten im neuen Bild

**Depends on**: 4

**Files**: `website/src/pages/fuer-vereine.astro`, `website/src/pages/nutzungsbedingungen.astro`, `website/src/pages/impressum.astro`, `website/src/pages/datenschutz.astro`, `website/src/components/AnfrageFormular.tsx`, `website/oxlintrc.ratchet.json`, `website/src/layouts/Landing.astro`, `website/src/styles/landing.css`, `website/src/styles/brand.css`, `website/public/fonts/`, `website/public/icons/`, `frontend/src/index.css`, `assets/README.md`, `website/package.json`, `website/pnpm-lock.yaml`

### What to build

- `/fuer-vereine/` heißt „jotti starten" und führt durch drei nummerierte Schritte untereinander:
  1. **Vereinbarung schließen.** Das Formular, darüber zwei Sätze: „Eine E-Mail genügt. Es gibt keine Freigabe und keine Zugangsdaten."
  2. **Herunterladen.** `Herunterladen.astro`, dieselbe Komponente wie auf der Startseite.
  3. **Einrichten.** Link auf „Installation und Start" und die Checkliste.
  - Darunter klein: Österreich und Schweiz, Spam-Ordner, direkte Mailadresse. Die Liste „Das ist drin" entfällt, die Startseite sagt es.
- Nach dem Absenden zeigt das Formular den Mailtext zum Kopieren und den Link zu Schritt 2. Formular, Prüfung und Kopier-Fallback arbeiten wie bisher.
- Impressum und Datenschutz nutzen `.prosa` statt eigener Klassen; ihr Wortlaut bleibt. Die Datenschutzerklärung stimmt weiter: Der Schalter für das Design steht in der Anleitung.
- Aufräumen: Space Grotesk mit Lizenzdatei, `--font-heading` samt `--font-brand`, `--shadow`, `--spectral` und alle `--sp-*` entfallen aus `brand.css`; Fehlertexte bekommen `--fehler: #c03f1c`, im Dunkelmodus `#e2603f`.
  In `landing.css` entfallen Keyframes, `.reveal`, `.eyebrow` und `.demo-pop`.
- Die Kommentare zur Spektral-Marke in `frontend/src/index.css` verweisen auf `brand.css`; sie nennen danach die App selbst als Quelle.
- `website/public/icons/apple-touch-icon.png` (neu, 180 px, aus `assets/jotti-logo-icon-light.png`) ersetzt die 530 KB große Kopie. `assets/README.md` nennt die Datei.

### Acceptance criteria

- [ ] Drei Schritte in der richtigen Reihenfolge: `make website-build && grep -oE 'Vereinbarung schließen|Herunterladen|Einrichten' website/dist/fuer-vereine/index.html | awk '!s[$0]++' | tr '\n' ' ' | grep -x 'Vereinbarung schließen Herunterladen Einrichten '`
- [ ] Auch diese Seite lädt die Datei direkt: `grep -q 'releases/latest/download/jotti.exe' website/dist/fuer-vereine/index.html`
- [ ] Die alte Gestaltung ist überall weg: `! grep -rnE 'spectral|--sp-|eyebrow|reveal|demo-pop|Space ?Grotesk|@keyframes' website/src website/public --include='*.astro' --include='*.tsx' --include='*.css' --include='*.txt' && test ! -e website/public/fonts/SpaceGrotesk-Variable.woff2`
- [ ] Kein Text unter 15 px: `! grep -rnE 'text-(xs|sm)\b|text-\[(1[0-4](\.[0-9]+)?px|0\.[0-8][0-9]*rem)\]' website/src`
- [ ] Das Touch-Icon ist klein: `test "$(stat -c %s website/public/icons/apple-touch-icon.png)" -lt 40000 && test ! -e website/public/icons/jotti-logo-icon-light.png`
- [ ] Kein Kommentar der App verweist auf entfernte Tokens: `! grep -n 'website/src/styles/brand.css' frontend/src/index.css`
- [ ] Linkprüfung ohne Treffer
- [ ] Gates sind grün: `make check-website check-frontend check-repo`
