# Plan: Website

> Source PRD: n/a — Befunde aus der Prüfung von jotti.rocks und `docs/feldfeedback.md`

## Goal

Ein Kassenwart findet auf jotti.rocks in wenigen Minuten vier Antworten: Was ist das? Was kostet es? Passt es zu uns? Wie fangen wir an?
Jede Aussage stimmt mit Leitfaden, `TERMS.md` und App überein.

Die Startseite behält ihr Gesicht. Sie wird aufgefrischt: ohne Wiederholungen, am Handy höchstens 17 Bildschirme statt 20, Kosten auf dem vierten statt dem vierzehnten.
Der Leitfaden zeigt an den Stellen, an denen Laien stocken, ein Bild.
Zu v1.0.0 führt ein Knopf direkt zu `jotti.exe`.

Reihenfolge: 1 → 2 → 3 → 6 → 4 → 5, ohne Parallelität.
Phasen 1 und 2 laufen sofort. Phasen 3 bis 6 gehören in Etappe 5 der Roadmap (`plan-release-v1.0.0.md`).

## Architectural decisions

- **Auffrischen, nicht neu gestalten.** Farben, Verlauf, Space Grotesk, Karten, Telefon im Hero, Geräterahmen, Animationen, Kopfzeile und der Schalter für Hell und Dunkel bleiben.
  Es ändert sich nur, was falsch, doppelt, zu klein oder zu weit hinten ist. Wer eine Phase baut, erfindet keinen neuen Stil dazu.
- **Das Fest steht vorn, nicht der Entwickler.** Über Nico steht nur ein kleiner, ruhiger Absatz am Ende der Startseite, direkt vor der Fußzeile.
- **Lesbarkeit.** Kein Text in Seiten und Komponenten liegt unter 15 px, außer dem Absatz über den Entwickler mit 14 px. Bons sind Abbilder und dürfen kleiner sein; sie nutzen die Festbreitenschrift des Systems.
- **Ton.** „ihr" wie im Leitfaden, „Helfer" und „Servicekräfte", kurze Sätze, keine Wortpaare als Slogan. Fachbegriffe folgen `docs/language.md`: Bondrucker, Kassenbeleg, Tagesabschluss, Kassentag.
  Technische Wörter wie „self-hosted", „BYOD" oder „append-only" werden zu ihrer Wirkung.
- **Ein Name für den Einstieg.** Jeder Knopf heißt „Mit jotti loslegen", in der Kopfzeile am Handy „Loslegen", und führt auf `/fuer-vereine/`. Die Adresse bleibt, weil Mails und Datenschutzerklärung sie nennen.
- **Seiten.** `/`, `/fuer-vereine/`, `/nutzungsbedingungen/` (neu), `/docs/…`, Impressum, Datenschutz.
  Kopfzeile und Handy-Menü: „Funktionen", „Kosten" (`/#preis`), „Ablauf", „Leitfaden", Knopf „Mit jotti loslegen". Die übrigen Anker bleiben gültig.
- **Installationsweg an einer Stelle.** Nur `website/src/components/Herunterladen.astro` (neu) sagt, was man unter Windows lädt, und das ist von Anfang an `jotti.exe`.
- **Der Bon bleibt wahr.** Die Startseite zeigt das Textraster, das `TestBons_Textraster` aus dem echten Formatierer schreibt. Ändert sich der Bon, ändert sich die Seite.
- **Bilder aus dem Skript.** Die Startseite zeigt App-Bilder hell und dunkel, der Leitfaden nur hell. App-Bilder erzeugt `e2e/website/screenshots.mjs`, Windows-Bilder `scripts/windows-vm.sh`. Keine Stockfotos, keine generierten Bilder.
- **Weiterleitungen** stehen als `redirects` in `website/astro.config.mjs`, nicht im Caddyfile. Ein Probebau erzeugt dafür Seiten, die die Produktiv-CSP zulässt.
- **JavaScript.** Es bleiben die vorhandenen Inseln; neue Komponenten kommen ohne aus.
- **Docker-Änderung.** `reverse-proxy/Dockerfile` und `Dockerfile.dockerignore` geben dem Bau der Website `TERMS.md` und die Textraster dazu. Dieser Plan ist dafür die Freigabe.
- **Tests.** Neu ist nur der Test zum Zeilenumbruch der Mail. Alles andere prüft der Bau oder ein Kriterium an der gebauten Seite.

Zwei Prüfbefehle kommen mehrfach vor:

- **Linkprüfung**, nach `make website-build` im Repo-Wurzelverzeichnis; jedes interne Ziel existiert:
  `(cd website/dist && ! grep -rhoE 'href="/[^"#?]*' --include='*.html' . | cut -c7- | sort -u | while read -r p; do test -e ".$p" || echo "tot: $p"; done | grep .)`
- **Längenmaß**, nach `make website-build`; ganze Seite höchstens 17 Handy-Bildschirme, Kosten nach höchstens 4, der Absatz über den Entwickler höchstens ein halber:
  `cd e2e && pnpm install --frozen-lockfile && pnpm exec playwright install chromium && node --input-type=module -e 'import{chromium,devices}from"@playwright/test";import{startStaticServer}from"./website/csp-server.mjs";const s=await startStaticServer("../website/dist"),b=await chromium.launch(),p=await b.newPage(devices["Pixel 7"]);await p.goto(s.url);const m=await p.evaluate(()=>[document.body.scrollHeight,document.querySelector("#preis").offsetTop,document.querySelector("#autor").offsetHeight].map(x=>x/innerHeight));console.log(m);await b.close();await s.close();process.exit(m[0]<=17&&m[1]<=4&&m[2]<=0.5?0:1)'`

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

1. **§ 8 der Nutzungsbedingungen.** Beide Seiten können jederzeit ohne Grund beenden. Empfehlung: § 8 bleibt, die Website verspricht kein „für immer".
2. **demo.jotti.rocks.** Empfehlung: nicht verlinken. Der Server ist laut `docs/jotti-rocks-infra.md` die Testumgebung des Autors.
3. **Ausrollen.** `git pull --ff-only && make rocks-up` läuft auf dem Server. Entschieden: Die Sitzung führt es per SSH aus.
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
- **Hero.** Die Überschrift bleibt. Darunter: „Eure Helfer nehmen am eigenen Handy Bestellungen auf und kassieren bar, am Tisch oder an der Theke. Das Programm läuft auf einem Windows-Rechner bei euch vor Ort."
  Die drei Häkchen beantworten die ersten Fragen:
  - „0 € für jotti. Dazu die TSE, rund 13 € im Monat, und ein Bondrucker ab 119 €"
  - „Für Vereine und andere Organisationen ohne Gewinnerzielungsabsicht"
  - „Ihr braucht Windows-Rechner, WLAN, Internet und Bondrucker"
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

- [x] Keine Beta, kein Versprechen, keine Funktion, die es nicht gibt: `! grep -rnE 'Beta|für immer|dauerhaft|Unbegrenzt|Preis auf Anfrage|[Zz]usammenlegen|Trinkgeld-Feld|30 bis 200|Hardware-Bindung' website/src README.md docs/leitfaden/betriebsarten.md`
- [x] Die Demo ist überall weg: `! grep -rniE 'live-?demo|Demo durchklicken' website/src docs/leitfaden docs/language.md assets/README.md`
- [x] Durchgehend „ihr": `! grep -rnE '\b([Dd]eine?[mnrs]?|[Dd]u|[Dd]ir)\b|:in(nen)?\b|eine:n|\b(Bitte (gib|prüfe|fülle)|sende ihn|Kopiere|Tippe|Schreib) ' website/src --include='*.astro' --include='*.tsx' --include='anfrage-mailto.ts'`
- [x] Keine Entwicklerwörter: `! grep -rnE 'Argon2id|JWT|[Aa]ppend-only|Event-Sourcing|BYOD|[Ss]elf-hosted|mPOS' website/src --include='*.astro' --include='*.tsx'`
- [x] Nichts wird „angefragt": `! grep -rn 'anfragen' website/src/components website/src/layouts`
- [x] Das Formular verlinkt die Bedingungen vor dem Absenden: `grep -q 'nutzungsbedingungenUrl' website/src/components/AnfrageFormular.tsx`
- [x] Die Mail kommt mit Absätzen an: `cd website && pnpm exec vitest run src/lib/anfrage-mailto.test.ts -t 'CRLF' --reporter=verbose | grep '✓.*trennt Zeilen mit CRLF'`
- [x] Gates sind grün: `make check-website check-repo check-format`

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

- [x] Die Bedingungen stehen auf der Website, mit lebenden Links: `make website-build && grep -q 'Gewährleistung, Haftung und Freistellung' website/dist/nutzungsbedingungen/index.html && grep -q 'blob/main/SERVICE.md' website/dist/nutzungsbedingungen/index.html`
- [x] Alte Adressen leiten weiter: `grep -q 'url=/docs/leitfaden/pflichten/' website/dist/docs/compliance/index.html && grep -q 'url=/nutzungsbedingungen/' website/dist/docs/lizenzmodell/index.html && grep -q 'url=/docs/leitfaden/was-ist-jotti/' website/dist/docs/produktbeschreibung/index.html`
- [x] `TERMS.md` führt auf die Seite, `compliance.md` auf GitHub: `cd website && pnpm exec vitest run src/lib/link-rewriter.test.ts && grep -q "'/nutzungsbedingungen/'" src/lib/link-rewriter.test.ts`
- [x] Keine Beschreibung über 155 Zeichen: `make website-build && ! grep -rhoP '<meta name="description" content="[^"]{156,}' website/dist --include=index.html`
- [x] Linkprüfung ohne Treffer
- [x] Der Bau im Container findet `TERMS.md`: `docker build -f reverse-proxy/Dockerfile --target website-builder .`
- [x] Gates sind grün: `make check-website check-repo check-format`

## Phase 3: Bilder aus der fertigen App

**Depends on**: 2, `plan-ui-ux` (alle Phasen)

**Files**: `e2e/website/screenshots.mjs`, `e2e/oxlintrc.ratchet.json`, `Makefile`, `website/src/assets/screenshots/`, `website/src/assets/og-startseite.png`, `website/public/og.png` (neu), `website/src/layouts/Landing.astro`, `website/astro.config.mjs`, `docs/leitfaden/bilder/` (neu)

### Context

- Die heutigen Admin-Bilder zeigen „jotti dev", rote Punkte an „Bondrucker" und „Finanzamt & TSE" und einen Freitag, der „Samstag" heißt.
- Ein Ausschnitt ohne Seitenleiste und Sitzungsnamen löst alle drei Fälle, ohne die Demo-Daten zu ändern.

### What to build

`make website-screenshots` erzeugt alle App-Bilder mit Faktor 2, für die Startseite hell und dunkel, für den Leitfaden nur hell.

Startseite, nach `website/src/assets/screenshots/`, wie heute je als `<Name>-light.png` und `<Name>-dark.png`:

| Name              | Motiv                                                                                            |
| ----------------- | ------------------------------------------------------------------------------------------------ |
| `tischuebersicht` | Tischübersicht mit „Deine offenen Tische" und offenen Beträgen                                   |
| `bestellansicht`  | Tisch 1 mit zwei Bratwürsten und zwei Pommes, dazu zwei Hugo in der Summe, wie auf den Bons      |
| `zahlung`         | Zahlung mit zurückgenommenem Pfand, erhaltenem Betrag und Rückgeld                               |
| `direktverkauf`   | Direktverkauf am Tablet, 1194 × 834                                                              |
| `auswertung`      | Bericht einer abgeschlossenen Sitzung, Ausschnitt ab „Umsatz nach Steuersatz", ohne Seitenleiste |

Leitfaden, nach `docs/leitfaden/bilder/`. Admin-Bilder als Aufnahme des Inhaltsbereichs, Fenster 1024 px breit.

| Datei                    | Motiv                                                          |
| ------------------------ | -------------------------------------------------------------- |
| `passwort-festlegen.png` | „Neues Passwort festlegen" mit Benutzername und Einmalpasswort |
| `helfer-code.png`        | Neuer Helfer mit angezeigtem Einmalpasswort                    |
| `bondrucker.png`         | Druckstationen mit Drucker-IP und Bonmodus                     |
| `tse-assistent.png`      | Erster Schritt der geführten TSE-Einrichtung                   |
| `kasse-abschliessen.png` | Gezählter Bestand und Differenz, alle Tische bezahlt           |
| `kasse-eroeffnen.png`    | Anfangsbestand vor dem ersten Verkauf                          |
| `modus-wechseln.png`     | Benutzermenü mit „Zu Direktverkauf wechseln"                   |

- `kasse-eroeffnen.png` entsteht zuletzt, weil die Demo-Sitzung dafür abgeschlossen sein muss; `settleAlleOffenenTische()` räumt die Tische vorher ab.
- Das Vorschaubild für geteilte Links liegt unter fester Adresse in `website/public/og.png`. `Landing.astro` und Starlights `head` in `astro.config.mjs` nennen es, `og-startseite.png` entfällt.
- Hilfetext und Kommentar des Make-Ziels nennen beide Zielordner.
- `stornierung`, `produkte`, `benutzer`, `geldtransit` und `produktverwaltung` nimmt das Skript nicht mehr auf. Ihre Dateien bleiben, bis Phase 4 sie nicht mehr einbindet.
- Sieh dir jedes Bild an: keine Entwicklerversion, kein Warnpunkt, kein Fokusrahmen, kein Wochentag neben einem falschen Datum.

### Acceptance criteria

- [x] Der Lauf erzeugt alle Bilder: `make website-screenshots && for f in website/src/assets/screenshots/{tischuebersicht,bestellansicht,zahlung,direktverkauf,auswertung}-{light,dark} docs/leitfaden/bilder/{passwort-festlegen,helfer-code,bondrucker,tse-assistent,kasse-abschliessen,kasse-eroeffnen,modus-wechseln}; do test -s "$f.png" || exit 1; done`
- [x] Jede Seite der Anleitung hat ein Vorschaubild: `make website-build && grep -q 'property="og:image" content="https://jotti.rocks/og.png"' website/dist/docs/leitfaden/installation/index.html && test -s website/dist/og.png`
- [x] Gates sind grün: `make check-e2e check-website check-repo`

## Phase 6: Leitfaden mit Bildern

**Depends on**: 3, `plan-windows-einzeldatei` Phase 13 (Texte für `jotti.exe`, `umzug.md`) und Phase 17 (Bilder aus der VM)

**Files**: `docs/leitfaden/`, `docs/verfahrensdokumentation.md`, `website/astro.config.mjs`, `website/src/lib/published-docs.ts`, `website/src/lib/remark-doc-links.ts`, `website/src/styles/starlight.css`, `website/src/components/DocsLinks.astro` (neu), `scripts/windows-vm.sh`

### Context

- Ein Probebau bestätigt: Relative Bilder aus `docs/leitfaden/bilder/` baut Astro ein, und ein fehlendes Bild bricht den Bau ab. Auf GitHub gelten dieselben Links.
- Starlight verarbeitet Markdown nur unter `src/content/docs`. Erst `markdown: { processedDirs: ['../docs/'] }` in der Starlight-Konfiguration schaltet Hinweiskästen für `docs/` frei.

### What to build

- **Umzug.** `published-docs.ts` nimmt `leitfaden/umzug.md` als „Von Docker umziehen" nach „Aktualisieren" auf. Die Seite liegt damit unter `/docs/leitfaden/umzug/`.
- **Bilder** an der Stelle, an der der Text die Handlung beschreibt, je mit Alt-Text, der sagt, was zu tun ist:
  - `installation.md`: `smartscreen.png`, `smartscreen-trotzdem.png`, `uac.png`, `status-seite.png` (neu, aus der VM), `passwort-festlegen.png`, `helfer-code.png`, `bondrucker.png`
  - `tse-einrichten.md`: `tse-assistent.png`
  - `veranstaltungstag.md`: `kasse-eroeffnen.png`, `kasse-abschliessen.png`
  - `betriebsarten.md`: `modus-wechseln.png`
  - `umzug.md`, Weg A: für die Hinweise von Windows `smartscreen.png`, `smartscreen-trotzdem.png` und `uac.png`. Aus dem Umzugslauf der VM kommen
    `umzug-4.png` (Frage nach den Daten), `umzug-5.png` (Paket von Microsoft), `umzug-6.png` (Daten übernommen) und `umzug-7.png` (Status-Seite).
  - Die Bilder der VM liefern `make windows-vm-test EXE=<Pfad>` und derselbe Aufruf mit `UMZUG=v0.20.0`; sie kommen unter diesen Namen nach `docs/leitfaden/bilder/`.
    Die Datei stammt aus dem Probelauf von `release.yml`, Artefakt `jotti-exe-release`.
  - `plan-windows-einzeldatei` Phase 17 legt die Bilder nach `dist/windows-vm/`. Fehlt dort das Bild eines Umzugsschritts, ergänzt diese Phase `scripts/windows-vm.sh`.
- **Hinweiskästen.** Die Zitate mit Emoji werden GitHub-Hinweise: ⚠️ `[!WARNING]`, ⛔ `[!CAUTION]`, 💡 `[!TIP]`, alle übrigen `[!NOTE]`.
  `remarkDocLinks()` macht daraus Starlights `caution`, `danger`, `tip` und `note` (Knoten `containerDirective`). Ein unbekannter Typ bricht den Bau ab.
- **Serverbefehle** wie `make prod-init` und Hinweise auf `.env` stehen nur auf den Seiten zum eigenen Server.
- **Kopf der Anleitung.** Logo über Starlights Option `logo`. `DocsLinks.astro` überschreibt `SocialIcons` und zeigt den Knopf „Mit jotti loslegen", auch im Handy-Menü.
- `starlight.css`: Fließtext 17 px wie auf der Startseite.

### Acceptance criteria

- [ ] Zehn Bilder stehen auf den vier Seiten, darunter die Status-Seite: `grep -q '](bilder/status-seite.png)' docs/leitfaden/installation.md && test "$(grep -ohE '\]\(bilder/[a-z-]+\.png\)' docs/leitfaden/{installation,tse-einrichten,veranstaltungstag,betriebsarten}.md | sort -u | wc -l)" -ge 10`
- [ ] Die Umzugsseite ist erreichbar und bebildert: `for n in 4 5 6 7; do grep -q "](bilder/umzug-$n.png)" docs/leitfaden/umzug.md || exit 1; done; make website-build && test -e website/dist/docs/leitfaden/umzug/index.html`
- [x] Hinweise erscheinen als Kästen: `grep -q 'starlight-aside--caution' website/dist/docs/leitfaden/tse-einrichten/index.html && ! grep -rlE '\[!(NOTE|TIP|WARNING|CAUTION)\]' website/dist --include=index.html`
- [x] Kein Emoji eröffnet mehr ein Zitat: `! grep -rnP '^> .*[\x{2139}\x{26A0}\x{26D4}\x{1F300}-\x{1FAFF}]' docs/leitfaden docs/verfahrensdokumentation.md`
- [x] Die Installation kommt ohne Serverbefehle aus: `! grep -nE 'make prod|\.env' docs/leitfaden/installation.md`
- [x] Aus Kopfzeile und Handy-Menü der Anleitung führt ein Knopf zum Start: `grep -o 'href="/fuer-vereine/"' website/dist/docs/leitfaden/installation/index.html | wc -l | grep -x 2`
- [x] Linkprüfung ohne Treffer
- [x] Gates sind grün: `make check-website check-scripts check-repo check-format`

## Phase 4: Startseite auffrischen

**Depends on**: 6, `plan-qa-automatisierung` Phase 8 (Textraster der Bons)

**Files**: `website/src/pages/index.astro`, `website/src/layouts/Landing.astro`, `website/src/components/`, `website/src/lib/links.ts`, `website/src/styles/landing.css`, `website/src/assets/`, `website/public/og.png`, `e2e/website/screenshots.mjs`, `backend/api/druck/bondruck/application/escpos/`, `reverse-proxy/Dockerfile`, `reverse-proxy/Dockerfile.dockerignore`, `scripts/areas`

### Context

- Am Handy (390 × 844) ist die Seite 20,5 Bildschirme lang; die Kosten beginnen nach 13,5. `Screenshots` füllt 3,1, `Betriebsarten` 2,8, `Sicherheit` 2,0, die Demo 1,6.
- `Screenshots` zeigt Bilder, die schon im Hero und bei den Betriebsarten stehen, dazu Vorschaubilder in unlesbarer Größe.
- Rund 115 Textstellen sind kleiner als 15 px.

### What to build

Neun Abschnitte unter dem Hero, mit den vorhandenen Ankern und im vorhandenen Stil. Neu sortiert wird nur der Preis; der Absatz `autor` kommt dazu. Helle und getönte Flächen wechseln sich weiter ab.

- **Hero.** Der erste Knopf heißt „Mit jotti loslegen", der zweite „Erst mal ansehen" und führt zu `/#features`.
- **`features`** bleibt.
- **`preis`** rückt direkt dahinter. Überschrift „Was kostet das?". Die große Karte mit 0 € bleibt; die zweite Karte nennt TSE, Bondrucker und Server mit den Beträgen aus Phase 1. Bei der TSE steht „gesetzlich vorgeschriebene Signatur".
- **`ablauf`** behält die vier Schritte. Darunter liegen zwei Bons derselben Bestellung nebeneinander, „Küche" und „Theke", mit dem Satz „Jede Station druckt nur, was sie ausgibt."
  - `Bon.astro` (neu) bindet ein Textraster mit `?raw` ein und zeigt es als `<pre>` auf weißem Papier mit Abrisskante, auch im Dunkelmodus.
  - `TestBons_Textraster` bekommt dafür zwei Fälle: Tisch 1, 18:12 Uhr, Bedienung maria. Küche: 2x Bratwurst Normal, 2x Pommes Groß. Theke: 2x Hugo 0,2l.
  - Der Bau im Container bekommt den Ordner `testdata/`, die Bereichszeile `website` in `scripts/areas` ebenso.
- **`betriebsarten`** behält beide Karten mit Bild und höchstens zwei Punkten je Karte. Der Kasten darunter wird ein Satz: Der Modus gilt je Gerät, beide laufen gleichzeitig. Dazu der Link „Welcher Modus passt?" in den Leitfaden.
- **`fuerwen`** heißt „Passt jotti zu euch?", darunter „jotti ist auf Vereinsfeste zugeschnitten." Der Abschnitt behält „Geeignet für" und „Nicht geeignet für"; „Feste ohne Internet" kommt zur zweiten Liste.
- **`sicherheit`** heißt „Was das Finanzamt verlangt" und hat zwei Karten statt sechs, daneben oder darunter das Bild `auswertung`:
  - „Das macht jotti": Vorgänge mit eurer TSE signieren; Kassenbelege mit TSE-Daten und QR-Code erstellen; jede Buchung unveränderbar festhalten; den Export fürs Finanzamt erstellen (DSFinV-K).
  - „Das macht ihr", je mit Link in den Leitfaden. Einmal: TSE-Vertrag schließen, Kasse innerhalb eines Monats melden, Verfahrensdokumentation ausfüllen. An jedem Festtag: nach jedem Verkauf den Kassenbeleg drucken und anbieten, Export sichern und 10 Jahre aufbewahren.
- **`faq`** verliert „Was kostet jotti?" und „Für welche Vereine ist jotti gedacht?", weil die Abschnitte es sagen. Eine Frage kommt dazu:
  - „Was, wenn das Internet ausfällt?" Ihr verkauft weiter, jotti signiert später nach. Lädt die gewohnte Adresse nicht, nehmt ihr die zweite Adresse auf der Status-Seite. Die Browserwarnung bestätigt ihr einmal.
- **`download`** behält die Karte. Den Inhalt liefert `Herunterladen.astro` (unten).
- **`autor`** (`Autor.astro`, neu) steht als Letztes vor der Fußzeile: klein, ohne Karte, ohne Verlauf, ohne große Überschrift.
  - Ein rundes Bild mit 40 px, daneben ein kurzer, gedämpfter Text in 14 px und der Link auf `https://nicograef.de`:
    „jotti entwickelt Nico Gräf, Softwareentwickler in Freiburg, neben seinem Beruf. 35 Vereine und Organisationen haben die Vereinbarung geschlossen. Ein Verein nahm an zwei Festtagen über 1.600 Tischbestellungen auf."
  - Die Zahlen kommen beim Bau frisch aus `docs/feldfeedback.md`. Kein Verein wird genannt.
  - Das Bild ist `public/assets/img/nico-small.webp` aus dem Repo `nicograef/website`, nur zugeschnitten, als `website/src/assets/nico.webp`.

**Installationsweg.** `Herunterladen.astro` (neu) steht in `Download.astro` und auf `/fuer-vereine/`:

- Knopf „jotti.exe herunterladen" auf `https://github.com/nicograef/jotti/releases/latest/download/jotti.exe`.
- Darunter die Größe aus dem Probelauf von `release.yml`, auf 10 MB gerundet, die Windows-Versionen und der Link „Was ist neu?" auf `releases/latest`.
  Keine Versionsnummer: Der Link liefert immer die neueste Datei, die Website wird seltener gebaut.
- „Doppelklicken, Hinweise von Windows bestätigen, fertig." Daneben `smartscreen.png` aus `docs/leitfaden/bilder/`.
  Zwei Sätze erklären den Hinweis: „Windows meldet einen unbekannten Herausgeber, weil die Datei keine Signatur trägt. Klickt auf ‚Weitere Informationen' und dann auf ‚Trotzdem ausführen'." Startet sie gar nicht, hilft der Link auf „Installation und Start".
- Unter 860 px steht über dem Knopf: „Ladet die Datei am Windows-Rechner. Öffnet dort jotti.rocks."
- „Ihr nutzt jotti schon mit Docker? So zieht ihr um." mit Link auf `/docs/leitfaden/umzug/`.

**Entfällt.** `Screenshots.astro`, seine Klassen `device-browser*` in `landing.css` und die fünf Bildpaare aus Phase 3, die niemand mehr einbindet.

**Text ab 15 px** in allen Komponenten der Startseite außer `Autor.astro`.

**Vorschaubild.** `node e2e/website/screenshots.mjs og` nimmt den Hero neu auf.

### Acceptance criteria

- [x] Neun Abschnitte in dieser Reihenfolge: `make website-build && test "$(grep -oE '<section id="[a-z]+"' website/dist/index.html | cut -d'"' -f2 | tr '\n' ' ')" = 'features preis ablauf betriebsarten fuerwen sicherheit faq download autor '`
- [x] Längenmaß besteht
- [x] Das Gesicht der Seite bleibt: `for k in spectral-text hero-phone device-tablet eyebrow; do grep -q "$k" website/dist/index.html || exit 1; done; test -e website/public/fonts/SpaceGrotesk-Variable.woff2`
- [x] Der Absatz am Ende führt zur Website des Entwicklers: `grep -o '<section id="autor".*' website/dist/index.html | grep -q 'href="https://nicograef.de'`
- [x] Die Bons sind Raster des Formatierers: `cd backend && go test -count=1 -run '^TestBons_Textraster$' -v ./api/druck/bondruck/application/escpos/ | grep -- '--- PASS: TestBons_Textraster ' && grep -q 'Bratwurst Normal' ../website/dist/index.html && grep -rqE 'testdata/.+\?raw' ../website/src/components`
- [x] Die Startseite lädt die Datei direkt und führt zum Umzug: `grep -q 'releases/latest/download/jotti.exe' website/dist/index.html && grep -q 'href="/docs/leitfaden/umzug/"' website/dist/index.html`
- [x] Der alte Weg ist weg: `! grep -rnE 'Docker Desktop|ZIP|jotti-(start|relay|stop)' website/src --include='*.astro' --include='*.tsx'`
- [x] Kein unbenutztes Bild bleibt: `! git ls-files website/src/assets/screenshots | grep -E '/(stornierung|produkte|benutzer|geldtransit|produktverwaltung)-'`
- [x] Linkprüfung ohne Treffer
- [x] Der Bau im Container findet die Raster: `docker build -f reverse-proxy/Dockerfile --target website-builder .`
- [x] Gates sind grün: `make check-website check-e2e check-backend check-scripts check-repo`

## Phase 5: „Mit jotti loslegen" führt durch drei Schritte

**Depends on**: 4

**Files**: `website/src/pages/fuer-vereine.astro`, `website/src/pages/`, `website/src/components/AnfrageFormular.tsx`, `website/oxlintrc.ratchet.json`, `website/src/layouts/Landing.astro`, `website/public/icons/`, `assets/README.md`

### What to build

- `/fuer-vereine/` heißt „Mit jotti loslegen". Oben stehen kompakt die vier Vorteile der bisherigen Seite, darunter drei nummerierte Schritte untereinander, im vorhandenen Stil:
  1. **Vereinbarung schließen.** Das Formular, darüber zwei Sätze: „Eine E-Mail genügt. Es gibt keine Freigabe und keine Zugangsdaten."
  2. **Herunterladen.** `Herunterladen.astro`, dieselbe Komponente wie auf der Startseite.
  3. **Einrichten.** Link auf „Installation und Start" und die Checkliste.
  - Darunter: Österreich und Schweiz, Spam-Ordner, direkte Mailadresse.
- Nach dem Absenden zeigt das Formular den Mailtext zum Kopieren und den Link zu Schritt 2. Formular, Prüfung und Kopier-Fallback arbeiten wie bisher.
- Text ab 15 px auf allen Seiten und im Layout, außer in `Autor.astro`.
- `website/public/icons/apple-touch-icon.png` (neu, 180 px, aus `assets/jotti-logo-icon-light.png`) ersetzt die 530 KB große Kopie. `assets/README.md` nennt die Datei.

### Acceptance criteria

- [x] Drei Schritte in der richtigen Reihenfolge: `make website-build && grep -oE 'Vereinbarung schließen|Herunterladen|Einrichten' website/dist/fuer-vereine/index.html | awk '!s[$0]++' | tr '\n' ' ' | grep -x 'Vereinbarung schließen Herunterladen Einrichten '`
- [x] Auch diese Seite lädt die Datei direkt: `grep -q 'releases/latest/download/jotti.exe' website/dist/fuer-vereine/index.html`
- [x] Kein Text unter 15 px, außer im Absatz über den Entwickler: `! grep -rnE 'text-(xs|sm)\b|text-\[(1[0-4](\.[0-9]+)?px|0\.[0-8][0-9]*rem)\]' website/src --include='*.astro' --include='*.tsx' --exclude=Autor.astro`
- [x] Das Touch-Icon ist klein: `test "$(stat -c %s website/public/icons/apple-touch-icon.png)" -lt 40000 && test ! -e website/public/icons/jotti-logo-icon-light.png`
- [x] Linkprüfung ohne Treffer
- [x] Gates sind grün: `make check-website check-repo`
