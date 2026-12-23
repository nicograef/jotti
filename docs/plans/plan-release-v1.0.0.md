# Plan: Release v1.0.0

> Source PRD: n/a — dieser Plan ordnet alle Pläne bis v1.0.0

## Goal

jotti 1.0.0 erscheint als eine Windows-Datei `jotti.exe`: herunterladen, doppelklicken, kassieren.
Vorher erscheint v0.20.0 als letzte Version mit dem Docker-ZIP, mit denselben Funktionen und Korrekturen.
Kein Mensch prüft vor dem Tag etwas von Hand; das erledigen Workflows, Emulatoren, Prüfdienste und Skripte.

## Architectural decisions

- **Reihenfolge.** Erst alle Funktionen, dann v0.20.0 mit ZIP, dann entfällt das ZIP, dann der Repo-Durchgang, dann Doku und Website, dann v1.0.0.
  So bekommt ein Verein, der bei Docker bleibt, den vollen Stand. Der Durchgang räumt keinen Code auf, der danach verschwindet.
- **v0.20.0 ist ein Endpunkt.** Danach bekommt der Docker-Weg unter Windows keine Korrekturen mehr. Der Server-Weg mit Docker Compose bleibt.
- **Der Umzug ist ein Doppelklick.** `jotti.exe` findet die Docker-Installation und übernimmt Daten, Zugänge und Adresse.
  Scheitert etwas, läuft die alte Installation weiter. Eine Anleitung führt Laien Schritt für Schritt.
- **Automatik statt Abnahme.** Ein Release-Kriterium ist ein grüner Lauf. Es gibt keinen Release-Kandidaten und keine Probezeit bei einem Verein.
- **Fehler nach dem Release.** Meldet ein Verein einen Fehler, behebt ihn die nächste Version.
- **Freeze-Regeln gelten weiter.** Keine bestehende Migration und kein Event-Format ändert sich auf dem Weg zu 1.0.
- **Nicht in 1.0.** DSFinV-K 3.0 (Pflicht für Aufzeichnungen nach dem 31.12.2028), Microsoft Store, winget und IPv6 im Public-Stack bleiben im Backlog.

## Roadmap

| Etappe                | Inhalt                                                                                                                                                                                                                                                    | Fertig, wenn                                                                                                    |
| --------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| 1. Netz und Bedienung | [QA](plan-qa-automatisierung.md) Phasen 1 bis 10 und 13 bis 15, dazu 11, wenn ein Server-Token da ist; [UI und UX](plan-ui-ux.md) Phasen 1 bis 17; [Website](plan-website.md) Phasen 1 und 2; [Einzeldatei](plan-windows-einzeldatei.md) Phasen 15, 7, 9, 18 | Export, Signaturen und Bons prüft die CI; die Bedienung ist überarbeitet; die Website behauptet nichts Falsches |
| 2. Letzte ZIP-Version | Phase 1 dieses Plans                                                                                                                                                                                                                                      | v0.20.0 ist veröffentlicht                                                                                      |
| 3. Einzeldatei        | Einzeldatei Phasen 8, 10, 11, 12, 16, 17                                                                                                                                                                                                                  | Ein Verein zieht mit einem Doppelklick um; der Probelauf baut und prüft die Datei                               |
| 4. Aufräumen          | Einzeldatei Phase 14; Phase 2 dieses Plans                                                                                                                                                                                                                | Das ZIP ist weg, alle Bereiche sind durch Architektur, Simplify und Cleanup gegangen                            |
| 5. Doku und Website   | Einzeldatei Phase 13; Website Phasen 3, 6, 4, 5                                                                                                                                                                                                           | Leitfaden und Website kennen für Windows nur `jotti.exe` und den Umzug                                          |
| 6. Release            | Phase 3 dieses Plans                                                                                                                                                                                                                                      | v1.0.0 ist „Latest"                                                                                             |

Etappe 3 beginnt parallel zu Etappe 1, sobald Einzeldatei Phasen 15 und 7 stehen; ihre Phase 17 wartet auf UI und UX Phase 17. Beide laufen mit `/nico:implement-plan <Pläne>` als Programm paralleler Spuren.
QA Phase 12 läuft, sobald ein Prüfdienst gebucht ist, und hält nichts auf.
Gemeinsame Engstellen sind `.github/workflows/ci.yml`, `Makefile` und `scripts/areas`; sie gehören je Welle einer Spur.

## Was Nico beisteuert

| Was                                                                                                                             | Wohin                                                                                                        | Schaltet frei                 | Ohne das                                                           |
| ------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------ | ----------------------------- | ------------------------------------------------------------------ |
| API-Key und Secret eines kostenlosen fiskaly-TEST-Kontos                                                                        | `gh secret set FISKALY_TEST_API_KEY --env fiskaly-test`, dann `FISKALY_TEST_API_SECRET` ebenso               | QA Phasen 4 bis 7 und 15             | fiskaly bleibt ungeprüft, v0.20.0 und 1.0 warten                   |
| Lizenz von Visual Studio Community annehmen, Abschnitt „Distributable Code" lesen                                               | einmal, vor v1.0.0                                                                                           | Laufzeit-DLLs in `jotti.exe`  | die Datei startet auf einem frischen Windows nicht                 |
| Hetzner-Token eines eigenen Projekts                                                                                            | die drei Befehle „Server, für Phase 11" in [QA](plan-qa-automatisierung.md), Abschnitt „Was Nico einrichtet" | QA Phase 11                   | der Rauchtest für Server braucht einen Testrechner von Nico        |
| Preisanfrage „Verify as a Service" bei LINA / Gastro-MIS                                                                        | API-Key in die Umgebung `dsfinvk-pruefer`                                                                    | QA Phase 12                   | eigene Prüfungen, einmal die kostenlose Prüfung von Caseware       |
| `git pull --ff-only && make rocks-up` auf dem Server von jotti.rocks: jetzt, nach Website Phase 2, direkt nach v0.20.0 und direkt nach dem Tag v1.0.0 | Server                                                                                                       | jeden neuen Stand der Website | die Website nennt alte Bedingungen, der Umzugslink führt ins Leere |
| Gegenlesen des Abschnitts „Wer steckt dahinter?"                                                                                | Antwort im Chat                                                                                              | Website Phase 4               | der Text in Ich-Form geht ungelesen online                         |

## Was keine Automatik prüft

| Rest                                                         | Umgang                                                                                   |
| ------------------------------------------------------------ | ---------------------------------------------------------------------------------------- |
| Echtes Papier: Schnitt, Vorschub, Eigenheiten eines Druckers | Emulatoren mit mehreren Geräteprofilen und Abgleich mit der Herstellerdoku; Rest per Fix |
| WLAN mit echten Handys, Reaktion von Erstnutzern             | Rückmeldung nach dem Release                                                             |
| LIVE-TSS und ihre Zertifikatskette                           | API und URL sind dieselben wie in TEST                                                   |
| Steuerliche Richtigkeit der Zuordnung                        | Referenztests nach den amtlichen Beispielen; im Zweifel ein Steuerberater                |

## Open questions / Risks

1. **Größe.** Die Datei liegt 7 MB unter ihrer Schwelle von 120 MB; Laufzeit-DLLs, Relay und Lizenztexte kommen noch hinein.
2. **Vereine auf v0.19.x.** Ihr Update-Hinweis spricht nach v1.0.0 noch vom ZIP. Der Release-Text beginnt deshalb mit dem Umzug.

## Phase 1: v0.20.0, die letzte Version mit Docker-ZIP

**Depends on**: Etappe 1

**Files**: `windows/starter/core/update.go`, `windows/starter/core/update_test.go`, `windows/starter/host/update.go`, `packaging/windows/KURZANLEITUNG.md`, `CHANGELOG.md`, `docs/leitfaden/`

### What to build

- Der Update-Hinweis des Starters nennt ab Version 1.0 den Umzug statt des ZIP:
  „jotti 1.0 läuft ohne Docker. Eure Daten ziehen mit um. Anleitung: …" mit dem Link auf die Umzugsseite.
  `core.UpdateHinweis(current, latest string) string` wählt den Text; neuer Test `TestUpdateHinweis`.
- `CHANGELOG.md` bekommt einen Abschnitt `[0.20.0]` mit allem, was ein Verein aus Etappe 1 bemerkt. Er sagt, dass es die letzte Version mit Docker unter Windows ist.
  Im Abschnitt `[1.0.0]` entfallen die Zeilen zu Favoriten und zum abgebrochenen Kassenabschluss.
- Die Leitfaden-Seiten zum Docker-Weg und `packaging/windows/KURZANLEITUNG.md` passen zu v0.20.0, auch `jotti-passwort.cmd` und der erste Login.
  `haeufige-fragen.md` nennt für 1.0 den Umzug statt „wie bei jedem Update". Vereine finden die Seiten danach über den Tag `v0.20.0`.
- `make prod-release VERSION=0.20.0`.

### Acceptance criteria

- [ ] Der Hinweis nennt für 1.x den Umzug und für 0.x das ZIP: `cd windows/starter && go test -count=1 -run '^TestUpdateHinweis$' -v ./core/ | grep -- '--- PASS: TestUpdateHinweis '`
- [ ] v0.20.0 ist veröffentlicht und trägt das ZIP: `gh release view v0.20.0 --json assets -q '.assets[].name' | grep -x 'jotti-windows-v0.20.0.zip'`
- [ ] Die Images bestehen den Rauchtest mit Verkauf, Beleg und Export: `gh workflow run server-smoke.yml -f version=v0.20.0 && sleep 20 && gh run watch "$(gh run list -w server-smoke.yml -e workflow_dispatch -L 1 --json databaseId -q '.[0].databaseId')" --exit-status`; ohne Server-Token `bash scripts/ops-smoke.sh release v0.20.0` auf einem frischen Testrechner

## Phase 2: Repo-Durchgang

**Depends on**: 1 und `plan-windows-einzeldatei` Phase 14

**Files**: `backend/`, `frontend/`, `windows/`, `reverse-proxy/`, `resolver/`, `e2e/`, `scripts/`, `.github/`, `Makefile`, `docs/`, `AGENTS.md`

### What to build

Vorher und nachher sind `make verify`, `make test-e2e` und `tse-live` grün; dazwischen ändert sich kein Verhalten.

1. `/nico:architecture` über das Repo ohne `website/`, Bereiche nach `scripts/areas`. Die Website bauen ihre Phasen 3 bis 5 danach neu.
2. `/simplify` über alles, was seit v0.19.0 dazugekommen ist.
3. `/nico:cleanup` je Bereich, mit den Punkten „Folgekandidaten" aus dem Backlog als Startliste.
   Dazu gehört die Umbenennung der englischen Domänennamen im Frontend als eigener Commit.
4. `/nico:distill` über Doku und Kommentare, danach `/nico:distill verify` in einer frischen Sitzung.

Der Durchgang nimmt keine Funktion hinzu. Was ein Verein bemerken würde, wird ein Backlog-Eintrag.

### Acceptance criteria

- [ ] Alle Bereiche, Scans und Integrationstests sind grün: `make verify`
- [ ] Die Abläufe sind unverändert: `make test-e2e`
- [ ] Keine bestehende Migration hat sich geändert: `test -z "$(git diff --name-status v0.19.0 -- database/migrations | grep '\.sql$' | grep -v '^A')"`
- [ ] Der Event-Vertrag hat keine Zeile verloren: `test -z "$(git diff v0.19.0 -- backend/domain/kasse/event_json_contract_test.go | grep '^-[^-]')"`
- [ ] Domänenverzeichnisse im Frontend sind deutsch: `! git ls-files frontend/src | grep -E '/(table|tables|product|products)/'`

## Phase 3: v1.0.0

**Depends on**: 2, `plan-windows-einzeldatei` Phase 13, `plan-website`

**Files**: `CHANGELOG.md`, `docs/leitfaden/self-hosting.md`, `docs/leitfaden/haeufige-fragen.md`, `docs/plans/`, `docs/prds/`

### What to build

- `CHANGELOG.md`, Abschnitt `[1.0.0]`, beschreibt den Stand von 1.0 statt des Docker-ZIP:
  - Windows: eine Datei `jotti.exe`, ohne Docker Desktop; Umzug einer Docker-Installation mit allen Daten und derselben Adresse; bei einem gescheiterten Update startet die vorige Version.
  - Hinweise für 0.x stehen unter der Überschrift „Umzug von 0.x". Formulierungen wie „nicht mehr" und „nur noch" entfallen im übrigen Abschnitt.
- `docs/leitfaden/self-hosting.md` nennt `JOTTI_VERSION=v1.0.0`; die Frage „Warten wir auf 1.0?" entfällt.
- Der Probelauf von `release.yml` baut die Datei aus dem Release-Commit. `make windows-vm-test` prüft genau sie: einmal frisch, einmal als Umzug von v0.20.0.
- Danach `make prod-release VERSION=1.0.0`. Der Release-Text unten steht vor den git-cliff-Notes.
- Direkt nach dem Tag rollt `git pull --ff-only && make rocks-up` die Website auf dem Server aus. Zwischen Einzeldatei Phase 13 und dem Tag läuft es nicht, weil der Leitfaden dann schon `jotti.exe` beschreibt.
- Der Rauchtest prüft die Server-Images. Dieser Plan, die erledigten Pläne und das PRD der Einzeldatei entfallen samt Verweisen.

### Acceptance criteria

- [ ] Die Datei des Probelaufs besteht auf Windows 11, frisch und als Umzug: `gh run download "$(gh run list -w release.yml -e workflow_dispatch -c "$(git rev-parse HEAD)" -L 1 --json databaseId -q '.[0].databaseId')" -n jotti-exe-release -D dist/probelauf && make windows-vm-test EXE=dist/probelauf/jotti.exe && make windows-vm-test EXE=dist/probelauf/jotti.exe UMZUG=v0.20.0`
- [ ] Der Changelog nennt keinen Weg über das ZIP: `! sed -n '/^## \[1.0.0\]/,/^## \[0/p' CHANGELOG.md | grep -n -e 'jotti-start' -e 'jotti-restore' -e 'jotti-repair'`
- [ ] v1.0.0 ist die neueste Version und trägt die Windows-Datei, das Relay für Server und beide Prüfsummen: `gh release view --json tagName,assets -q '.tagName, (.assets[].name)' | LC_ALL=C sort | tr '\n' ' ' | grep -x 'jotti-relay.exe jotti-relay.exe.sha256 jotti.exe jotti.exe.sha256 v1.0.0 '`
- [ ] Der direkte Link der Website liefert die Datei: `curl -fsIL -o /dev/null https://github.com/nicograef/jotti/releases/latest/download/jotti.exe`
- [ ] Die Website ist ausgerollt: `curl -fsS https://jotti.rocks/ | grep -q 'releases/latest/download/jotti.exe' && curl -fsSo /dev/null https://jotti.rocks/docs/leitfaden/umzug/`
- [ ] Die Server-Images bestehen den Rauchtest: `gh workflow run server-smoke.yml -f version=v1.0.0 && sleep 20 && gh run watch "$(gh run list -w server-smoke.yml -e workflow_dispatch -L 1 --json databaseId -q '.[0].databaseId')" --exit-status`; ohne Server-Token `bash scripts/ops-smoke.sh release v1.0.0` auf einem frischen Testrechner

## Release-Text

jotti 1.0.0 ist die erste stabile Version des kostenlosen Kassensystems für Vereinsfeste.
Eure Helfer nehmen am eigenen Handy Bestellungen auf und kassieren. Das Programm läuft auf einem Windows-Rechner im Verein.

- **Ihr nutzt jotti schon mit Docker?** Macht den Kassenabschluss, ladet `jotti.exe` und doppelklickt sie. Eure Daten und die Adresse bleiben. Schritt für Schritt: https://jotti.rocks/docs/leitfaden/umzug/
- **Neu einrichten:** `jotti.exe` herunterladen und doppelklicken. Mehr braucht ihr nicht.
- **Eigener Server:** Projektdateien von v1.0.0 holen, `JOTTI_VERSION=v1.0.0` in `.env` setzen, `make prod-update` ausführen.
- **Ihr wollt bei Docker unter Windows bleiben?** v0.20.0 ist die letzte Version dafür und bleibt verfügbar. Korrekturen gibt es nur noch für `jotti.exe`.

Anleitung: https://jotti.rocks. Alle Änderungen: Abschnitt `[1.0.0]` in `CHANGELOG.md`.
