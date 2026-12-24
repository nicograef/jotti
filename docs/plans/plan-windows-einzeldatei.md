# Plan: Windows-Einzeldatei

> Source PRD: docs/prds/prd-windows-einzeldatei.md

## Goal

Ein Verein lädt `jotti.exe`, doppelklickt sie und kassiert ohne Docker Desktop.
Postgres 17, Migrationen, Backend, Caddy mit App, Status-Seite und Relay laufen in dieser einen Datei.
Bestehende Docker-Installationen ziehen per Übernahme verlustfrei um; der Linux-Betrieb bleibt bei Compose.

v1.0.0 liefert für Windows nur noch diese Datei. v0.20.0 ist die letzte Version mit dem Docker-ZIP (`plan-release-v1.0.0` Phase 1), danach entfällt es.

Stufe 1, der Durchstich in der Konsole, steht auf `main` und hält ihre Schwellen auf dem Windows-Runner.
Gemessen am 22. Dezember 2026: 113 MB, erster Start 15 s, weiterer Start 2 s, keine Defender-Funde.
Bis zur Schwelle von 120 MB bleiben knapp 7 MB.

Phasennummern sind feste Kennungen, keine Reihenfolge. Es gilt `Depends on`:

15, 7, 9 und 18 parallel → 8 → 10 → 11 → 12 → 16 → 17 → 14 → 13. v0.20.0 erscheint nach Etappe 1 der Roadmap, spätestens vor 14.

9 und 18 kommen auch den Docker-Vereinen zugute und stecken in v0.20.0.

## Architectural decisions

- **Modul.** Go-Modul `windows/einzeldatei` (`github.com/nicograef/jotti/windows/einzeldatei`), Programmdatei `jotti.exe`.
  Es steht in `go.work`. `replace` auf `../../backend`, `../../reverse-proxy`, `../starter` und `../relay` hält `go mod tidy` und govulncheck mit `GOWORK=off` lauffähig.
  Jede `replace`-Zeile kommt mit dem ersten Import ihres Moduls.
- **Eigenes Prüfziel.** Das Modul hat ein eigenes Ziel `check-einzeldatei`, einen eigenen CI-Job `einzeldatei-ci` und die Bereichszeile `einzeldatei` in `scripts/areas`.
  `go-modules-ci` prüft es nicht mit, weil sein Bereich auch Backend, Proxy, Frontend und Migrationen umfasst.
- **Keine Migration, keine Event- oder API-Änderung.** Schema, sqlc, Abfragen, Trigger und REVOKE bleiben unverändert.
  Der Plan belegt keine Nummer in `database/migrations`.
- **Wiederverwendung statt Kopie.** Das Backend startet über `backend/app — Serve()`, das Container-Binary ruft dieselbe Funktion.
  Die Caddyfile-Erzeugung kommt aus `reverse-proxy/caddyconf`, der LAN-Modus aus `reverse-proxy/lan`.
  Das Relay kommt aus `windows/relay/transport`, die Hostfunktionen aus `windows/starter/host`, die reine Logik weiter aus `windows/starter/core`.
- **Assets.** `scripts/einzeldatei-assets.sh` füllt das gitignorierte `windows/einzeldatei/assets/files/`.
  Hinein kommen die gekürzten Postgres-Binaries als `postgres.zip`, der App-Build als `app/` und die Migrationen als `migrations/`.
  `windows/einzeldatei/assets — FS` bettet `all:files` ein; das eingecheckte `files/.gitkeep` hält `make check-einzeldatei` ohne Assets lauffähig.
- **Pins.** `scripts/einzeldatei-assets.sh` pinnt `POSTGRES_WINDOWS_VERSION` (17.12) mit SHA-256; `scripts/check-pins.sh` gleicht sie mit dem `postgres:`-Tag ab.
  golang-migrate v4.20.1 wie `database/migrate/Dockerfile`; Caddy v2.11.9, `caddy-dns/acmedns` v0.7.0 und `mholt/caddy-ratelimit` v0.1.0 wie `reverse-proxy/Dockerfile`.
  Ab Phase 8 gleicht `check-pins.sh` auch Caddy, seine beiden Plugins und golang-migrate ab.
- **Ablage.** Der Programmordner `%ProgramFiles%\jotti\<version>\` hält `jotti.exe`, `postgres\` und `app\`, behalten werden die aktuelle und die vorige Version.
  Das Datenverzeichnis kommt aus `core.StateDir()` (`%PROGRAMDATA%\jotti`).
  Die Zugangsdaten liegen in `zugang\zugangsdaten.env`, weil `jotti-start.exe` die `.env` und die Rechte dieses Ordners neu setzt.
  Es hält `last-version`, `pgdata\`, `caddy\`, `install.json`, `logs\`, `backups\` und `auftraege\`.
- **Dateiname.** Das Release-Asset heißt immer `jotti.exe`. So verlinkt die Website `releases/latest/download/jotti.exe` direkt.
  Die Version steht in den Dateieigenschaften und in der ersten Konsolenzeile.
- **Ports.** Postgres lauscht auf `127.0.0.1:15432`, das Backend auf `127.0.0.1:13000`, die Status-Seite auf `127.0.0.1:8484`, Caddy auf 80 und 443.
  Die festen Loopback-Ports liegen unter dem dynamischen Portbereich von Windows (ab 49152); die Port-Prüfung meldet Konflikte.
- **Postgres.** Gestartet und gestoppt wird über `pg_ctl`, das unter Administratorrechten einen eingeschränkten Token setzt.
  initdb läuft mit `-E UTF8 --locale=C --locale-provider=icu --icu-locale=en-US --auth=scram-sha-256` und dem Benutzer und Passwort aus `.env`.
- **Migrationen.** golang-migrate als Bibliothek mit `source/iofs` und `database/pgx/v5` nutzt dieselbe Tabelle `schema_migrations` wie das Migrate-Image.
- **Caddy im Prozess.** `windows/einzeldatei/internal/proxy — Run()` adaptiert die erzeugte Caddyfile und lädt sie mit `caddy.Load`.
  Wie im Container terminiert Caddy TLS, leitet `/api/` weiter und liefert die App aus; nur Upstream, App-Wurzel und Speicherort unterscheiden sich vom Container.
  Die Einzeldatei nutzt nur die LAN-Konfiguration; Stufe 1 rendert sie ohne Install-State, also nur mit der Fallback-Site und interner CA.
- **Dienst.** Der Windows-Dienst `jotti` startet manuell und läuft unter dem virtuellen Konto `NT SERVICE\jotti`.
  Sein Binary ist `<Programmordner>\jotti.exe dienst`. `golang.org/x/sys/windows/svc` und `svc/mgr` liefern Dienst und Registrierung.
  Caddys `service_windows.go` meldet in jedem Dienstprozess Caddy selbst als Dienst an; der Handler von jotti käme dann nie zum Zug.
  `scripts/einzeldatei-build.sh` baut deshalb jede `jotti.exe` mit einer Kopie des Moduls ohne diese Datei und bricht ab, wenn die Datei fehlt oder Caddys Anmeldung noch im Programm steckt.
- **Konsole.** Der Doppelklick ohne Argument startet die Konsole: Einrichten, Update, Menü.
  Das Manifest bleibt bei `requireAdministrator`. Windows 11 mit aktiver UAC startet dieselbe Datei auch als Dienst unter `NT SERVICE\…`, in der VM geprüft.
  Konsolentexte sind ASCII (`scripts/check-patterns.sh`).
- **Testumgebung.** Die Konsole reicht `ACMEDNS_BASE_URL` und `PROXY_LE_STAGING` aus ihrer Umgebung an Prozess und Dienst weiter.
  Die CI zeigt `ACMEDNS_BASE_URL` auf `http://127.0.0.1:9`, damit kein Lauf sich bei `auth.jotti.rocks` registriert oder Let's-Encrypt-Limits verbraucht.
- **Dateirechte.** Jeder private Ordner trägt eine eigene DACL ohne Vererbung (`core.PrivateDirSDDL()`).
  Schreiben dürfen in der Einzeldatei nur Dienst, SYSTEM und Administratoren, nicht der angemeldete Benutzer.
- **Kein Windows-PC beim Owner.** Drei Stufen ersetzen ihn: der Windows-Runner je Push, `windows-11-arm` als Client-Windows,
  vor dem Release eine Windows-11-VM auf dem Linux-Rechner (Phase 17). Nur die VM hat UAC und keine vorinstallierte Visual-C++-Laufzeit.
- **Relay im Prozess.** Das Relay spricht das Backend direkt auf `http://127.0.0.1:13000` an, mit `RELAY_AUTH_TOKEN` aus `.env`.
- **Aufbewahrung.** Kein Pfad löscht `pgdata`.
  Zurückspielen und eine abgebrochene Übernahme benennen den Cluster in `pgdata-verworfen-<zeit>` um; „Entfernen" lässt das Datenverzeichnis stehen.
- **CI-Messung.** `einzeldatei-build` (ubuntu) baut per Cross-Compile wie der Release, `einzeldatei-windows` (`windows-2025`) führt `scripts/einzeldatei-smoke.sh` in Git Bash aus.
  Die Schwellen aus Stufe 1 sind ein dauerhaftes Gate im Job.
  Jeder Modus ist im Job ein eigener Schritt mit dem Namen `smoke: <modus>`. „Runner grün mit X" heißt unten: Der volle Lauf ist grün, und jeder genannte Modus steht als erfolgreicher Schritt darin.
  Ein Push prüft nur geänderte Bereiche, deshalb startet der Bau den Lauf nach dem Push selbst, hier für `messung` und `lan`:

  ```sh
  sha="$(git rev-parse HEAD)" && gh workflow run ci.yml --ref "$(git branch --show-current)" && sleep 20 &&
    id="$(gh run list -w ci.yml -e workflow_dispatch -c "$sha" -L 1 --json databaseId -q '.[0].databaseId')" &&
    gh run watch "$id" --exit-status >/dev/null &&
    gh run view "$id" --json jobs -q '.jobs[] | select(.name=="einzeldatei-windows") | .steps[] | select(.conclusion=="success") | .name' |
    grep -cx -e 'smoke: messung' -e 'smoke: lan' | grep -x 2
  ```

## Inventory

- `backend/app/serve.go — Serve()` — Backend-Start samt Projektionen und Initial-Admin; `Config.ListenHost` begrenzt ihn auf Loopback.
- `backend/config/config.go — Load()`, `ValidateSecrets()`, `postgresConfig` — liest nur Umgebungsvariablen; die Einzeldatei setzt die Felder von `Config.Postgres` einzeln, der Typ bleibt unexportiert.
- `backend/bootstrap — EnsureInitialAdmin()`, `Result.Log()` — Anmelde-Code im Log, den `core.ParseAdminOTP()` liest.
- `backend/seed — Run()` — Demo-Daten für den Übernahme-Integrationstest.
- `backend/sqlc/queries/relay.sql — GetOffeneDruckauftraege` — liest offene Aufträge ohne Sperre; zwei Relays drucken jeden Bon doppelt.
- `reverse-proxy/caddyconf — RenderLAN()` — LAN-Konfiguration für Container und Einzeldatei.
- `reverse-proxy/main.go — runLANMode()`, `runCaddy()`, `statePath` — LAN-Modus als `package main`, Caddy als Kindprozess.
- `reverse-proxy/statuspage.go — statusListenAddr`, `newStatusServer()` — lauscht auf `:8484`; im Container begrenzt erst Compose auf Loopback.
- `reverse-proxy/state.go — ensureState()`, `register.go — registerWithACMEDNS()`, `hostname.go — deriveHostname()` — Install-State und grüne Adresse.
- `reverse-proxy/Dockerfile` — Caddy- und Plugin-Versionen, die die Einzeldatei übernimmt.
- `database/migrate/Dockerfile — MIGRATE_VERSION` — golang-migrate-Version.
- `windows/starter/core — StateDir()`, `MaterializeEnv()`, `IsDowngrade()`, `ShouldBackup()`, `DumpsToDelete()`, `ParseAdminOTP()`, `SelectLANIP()`, `StateDirSDDL()`, `PortBelegtDiagnose()` — reine Logik, die die Einzeldatei nutzt.
- `windows/starter/host — PrepareStateDir()`, `PreparePrivateDir()`, `DetectLANIP()`, `CheckPorts()`, `EnsureFirewallRule()`, `NotifyIfUpdateAvailable()` — Hostfunktionen, die Starter und Einzeldatei teilen.
- `windows/starter/stack.go` — Container- und Volume-Namen, die die Übernahme liest.
- `windows/starter/backup.go — dumpDatabase()`, `configvolume.go — readConfigVolume()` — Vorbild für Dump und Geheimnis-Lesen per `docker exec`.
- `windows/relay/main.go — main()`, `loadConfigFromEnv()`, `fuehreZyklusAus()` — Relay als `package main`.
- `windows/einzeldatei/main.go — run()` — Ablauf der Stufe 1; `internal/layout`, `internal/postgres`, `internal/schema` und `internal/proxy` tragen ihn.
- `docker-compose.release.yml` — Volumes `postgres-data`, `caddy-data`, `proxy-state`, `jotti-config`, die die Übernahme liest.
- `Makefile — go-module-check`, `check-windows`, `GO_MODULES`, `release-windows`, `starter-syso` — Gate- und Build-Ziele.
- `.github/workflows/ci.yml — go-modules-ci`, `windows-native`, `einzeldatei-ci`, `einzeldatei-build`, `einzeldatei-windows`, `vuln-scan-go`; `release.yml` — Windows-Release-ZIP und Smoke-Test.
- `scripts/areas` — Bereiche, nach denen `make check` und CI prüfen.
- `scripts/check-pins.sh — collect_pins()`, `scripts/check-patterns.sh`, `scripts/check-compose-twins.sh`, `scripts/lib.sh — start_throwaway_postgres()`, `scripts/test-integration.sh`, `scripts/einzeldatei-smoke.sh`, `scripts/ops-smoke.sh — step_sale()`.

## Open questions / Risks

Entschieden:

- Caddy liefert die App auch in der Einzeldatei aus; neu bewertet wird das nur, wenn die Datei wegen Caddy über 120 MB kommt.
- Postgres sortiert in der Einzeldatei nach ICU `en-US`, im Docker-Cluster nach glibc `en_US.utf8`.
  Textsortierung kann sich nach der Übernahme in Randfällen ändern; Gleichheit und Eindeutigkeit bleiben byteweise gleich.
- `golang.org/x/sys` ist eine direkte Abhängigkeit für Dienst, Registrierung und Job-Steuerung.
- Die Kurzanleitung entfällt mit dem ZIP; die Konsole verlinkt den Leitfaden auf jotti.rocks.
- `release.yml` testet die Images nach dem ZIP mit `docker-compose.local.yml` und `--no-build` nach Umtaggen.
  Keine Compose-Datei eines Vereins ändert sich dafür.

- `jotti.exe` erscheint in v1.0.0 ohne Code-Signatur. Windows zeigt „Unbekannter Herausgeber"; auf manchen Windows-11-Rechnern sperrt Smart App Control die Datei ganz.
  Der Leitfaden erklärt beides. Eine Signatur kann jede spätere Version bekommen.
- Das eigenständige Relay erscheint als `jotti-relay.exe` neben `jotti.exe`, nur für Vereine mit eigenem Server.

Offen, die Empfehlung gilt bis zu Nicos Einspruch:

1. **Visual-C++-Laufzeit.** Entschieden: v1.0.0 liefert keine Dateien von Microsoft mit, `jotti.exe` installiert sie beim ersten Start (Phase 15).
   Mitliefern verlangt eine Visual-Studio-Lizenz und einen Zusatz in den Nutzungsbedingungen. Die Fassung 2026 verlangt auch, Microsoft bei Klagen freizustellen.
   Eine Lösung ohne Internet steht im Backlog.
2. **Doppeldruck.** `GetOffeneDruckauftraege` sperrt nicht. Läuft nach dem Umstieg noch `jotti-relay.exe`, druckt jeder Bon doppelt.
   Die Konsole warnt; Leitfaden und Übernahme sagen es ausdrücklich.
3. **Übernahme.** Windows-Runner fahren keine Linux-Container.
   Den Weg über Docker Desktop prüft nur die VM aus Phase 17, einmal mit laufendem Stack und einmal nach `jotti-stop.cmd`.

## Phase 15: Postgres startet auf einem frischen Windows

**Depends on**: none

**Files**: `windows/einzeldatei/internal/laufzeit/` (neu), `windows/einzeldatei/main.go`, `scripts/einzeldatei-assets.sh`, `scripts/einzeldatei-smoke.sh`, `.github/workflows/ci.yml`, `windows/einzeldatei/internal/layout/`

### Context

- `scripts/einzeldatei-assets.sh — POSTGRES_ALLOWLIST`: `postgres.exe`, `initdb.exe` und `libpq.dll` importieren `VCRUNTIME140.dll`, `icuuc67.dll` auch `MSVCP140.dll`.
  Keine der beiden liegt in der Datei. Der Windows-Runner hat sie vorinstalliert, deshalb fällt der Fehler dort nicht auf.
- In einer frischen Windows-11-VM endet `initdb.exe` mit `0xC0000135`, und `jotti.exe` legt keine Datenbank an.
  Nötig sind `vcruntime140.dll`, `vcruntime140_1.dll` und `msvcp140.dll`. Zwei der drei genügen nicht.
- In derselben VM gemessen: Das Paket von Microsoft (18,9 MB) lädt in 2 s und installiert still in 2,3 s mit Code 0, ohne Neustart. Danach antwortet `/api/health` nach 11 s.
  Ein zweiter Lauf endet mit 0, eine ältere Version über einer neueren mit 1638. `jotti.exe` läuft schon mit Administratorrechten, es kommt keine zweite UAC-Abfrage.
- `.github/workflows/ci.yml — einzeldatei-windows`, Schritt „Switch on Defender realtime protection" mit `continue-on-error`.

### What to build

- Neues Paket `windows/einzeldatei/internal/laufzeit`. Es läuft vor dem ersten Aufruf von `initdb.exe`:
  - Liegen `vcruntime140.dll`, `vcruntime140_1.dll` und `msvcp140.dll` in `System32`, tut es nichts.
  - Sonst nimmt es `VC_redist.x64.exe` neben `jotti.exe`, etwa vom USB-Stick, oder lädt es von `https://aka.ms/vc14/vc_redist.x64.exe`.
  - Die Konsole nennt vorher Microsoft als Quelle, den Zweck und den Link zu den Lizenzbedingungen und wartet auf Enter.
  - Es startet die Datei nur mit gültiger Authenticode-Signatur von `Microsoft Corporation`, geprüft mit `WinVerifyTrust`.
  - Aufruf `/install /quiet /norestart`. Die Codes 0, 1638 (neuere Version vorhanden) und 3010 (Neustart empfohlen) gelten als Erfolg, wenn danach alle drei DLLs da sind.
  - Bei jedem Fehler nennt die Konsole den Grund, den Download-Link und den Weg per USB-Stick. Der nächste Doppelklick versucht es erneut.
- `scripts/einzeldatei-assets.sh` prüft mit `objdump -p` jede ausgelieferte EXE und DLL.
  Jede importierte DLL liegt im Archiv, ist eine der drei Laufzeit-DLLs oder steht auf einer kurzen Liste von Windows-System-DLLs; sonst bricht der Bau ab.
- Neuer Test `TestLaufzeit` mit den Fällen `vorhanden`, `datei_daneben`, `download`, `signatur_falsch`, `neuere_version`, `neustart`, `kein_internet`.
- Die Lizenztexte aus dem EDB-ZIP (`server_license.txt`, `commandlinetools_3rd_party_licenses.txt`) und die der Go-Module und npm-Pakete kommen als `lizenzen\` in den Programmordner.
- Der Defender-Schritt versucht `Update-MpSignature` bis zu dreimal.
  `messung.tsv` bekommt `defender_signatur_alter_tage` aus `Get-MpComputerStatus`; `auswerten` scheitert über 7 Tagen.

### Acceptance criteria

- [x] Alle Fälle der Laufzeit-Installation bestehen: `cd windows/einzeldatei && go test -count=1 -run '^TestLaufzeit$' -v ./internal/laufzeit/ | grep -cE -- '--- PASS: TestLaufzeit/(vorhanden|datei_daneben|download|signatur_falsch|neuere_version|neustart|kein_internet) ' | grep -x 7`
- [x] Der Bau liefert keine Laufzeit-DLL mit: `make build-einzeldatei-windows VERSION=v0.0.1-ci && ! unzip -l windows/einzeldatei/assets/files/postgres.zip | grep -iE 'bin/(vcruntime140|vcruntime140_1|msvcp140)\.dll'`
- [x] Die Importprüfung besteht und nennt eine fehlende DLL: `d="$(mktemp -d)" && unzip -q windows/einzeldatei/assets/files/postgres.zip -d "$d" && bash scripts/einzeldatei-assets.sh pruefe-importe "$d" && find "$d/bin" -iname libpq.dll -delete && ! bash scripts/einzeldatei-assets.sh pruefe-importe "$d" 2>"$d/fehler" && grep -qi libpq.dll "$d/fehler"`
- [x] Shell-Skripte und Workflows bestehen ihre Prüfungen: `make check-scripts check-ci check-einzeldatei`
- [x] Runner grün mit `messung`, und die Messung nennt das Alter der Signaturen: `d="$(mktemp -d)" && gh run download "$id" -n einzeldatei-messung -D "$d" && grep -P '^defender_signatur_alter_tage\t[0-7]\r?$' "$d/messung.tsv"`

## Phase 7: LAN-Modus als importierbares Paket

**Depends on**: none

**Files**: `reverse-proxy/lan/`, `reverse-proxy/main.go`, `reverse-proxy/main_test.go`, `reverse-proxy/state.go`, `reverse-proxy/state_test.go`, `reverse-proxy/register.go`, `reverse-proxy/register_test.go`, `reverse-proxy/hostname.go`, `reverse-proxy/hostname_test.go`, `reverse-proxy/probe.go`, `reverse-proxy/probe_test.go`, `reverse-proxy/status.go`, `reverse-proxy/status_test.go`, `reverse-proxy/statuspage.go`, `reverse-proxy/statuspage_test.go`

### Context

- `reverse-proxy/main.go — runLANMode()`, `runCaddy()`, `statePath`.
- `reverse-proxy/state.go — ensureState()`, `register.go — registerWithACMEDNS()`, `hostname.go — deriveHostname()`, `resolveLANIP()`, `probe.go — probeCert()`, `checkRebind()`.
- `reverse-proxy/status.go — decideStatus()`, `statuspage.go — statusListenAddr`, `newStatusServer()`.
- `reverse-proxy/caddyconf — RenderLAN()`.

### What to build

- Neues Paket `reverse-proxy/lan` mit den Dateien aus dem Kontext samt Tests.
- Einstieg ist `lan.Run(ctx context.Context, opts Options, startCaddy func(ctx context.Context, caddyfile string) error) error`.
- `Options` trägt `StatePath`, `StatusAddr`, `LANIP func(ctx context.Context) string`, `ACMEDNSURL`, `LEStaging`, `Upstream`, `AppRoot`, `StorageRoot` und `AnmeldeCode func() string`.
  Die Status-Seite fragt `LANIP` bei jedem Aufruf. Der Container liefert den festen Wert aus `LAN_IP`, die Einzeldatei die aktuelle Adresse des Rechners.
  Wechselt der Kassenrechner das WLAN, zeigt die Seite nach dem Neuladen die neue Adresse, ohne Neustart. Neuer Test `TestStatusSeite_NeueLANIP`.
- `reverse-proxy/main.go — runLANMode()` ruft `lan.Run()` mit den Container-Werten (`/state/install.json`, `:8484`), ohne `AnmeldeCode`, und dem Kindprozess-Start über `runCaddy()`.
- Die Status-Seite lauscht auf `opts.StatusAddr`; Logik und QR-Code bleiben gleich.

### Acceptance criteria

- [x] Das Proxy-Modul besteht sein Gate: `make check-proxy`
- [x] Status-Seite, Install-State und Hostname verhalten sich unverändert: `cd reverse-proxy && go test -count=1 ./lan/`
- [x] Eine neue LAN-IP erscheint ohne Neustart: `cd reverse-proxy && go test -count=1 -run '^TestStatusSeite_NeueLANIP$' -v ./lan/ | grep -- '--- PASS: TestStatusSeite_NeueLANIP '`
- [x] Der Container startet weiter im LAN-Modus und zeigt die Status-Seite: `docker build -q -t proxy-lan-test -f reverse-proxy/Dockerfile . && docker run -d --rm --name proxy-lan-test --tmpfs /state -e LAN_IP=192.0.2.10 -e ACMEDNS_BASE_URL=http://127.0.0.1:9 -p 127.0.0.1:18484:8484 proxy-lan-test && sleep 5; curl -fsS http://127.0.0.1:18484/ | grep -q 'https://192.0.2.10'; rc=$?; docker rm -f proxy-lan-test; test "$rc" -eq 0`

## Phase 9: Relay als importierbares Paket, stiller Drucker fällt auf

**Depends on**: none

**Files**: `windows/relay/transport/`, `windows/relay/main.go`, `windows/relay/main_test.go`, `Makefile`

### Context

- `windows/relay/main.go — main()`, `loadConfigFromEnv()`, `poll()`, `meldeErgebnis()`, `fuehreZyklusAus()`, `druckeAuftrag()`, `checkPrinter()`.
- `windows/relay/env.go — envWithFileFallback()` — bleibt für das eigenständige Relay.
- Im Einsatz druckte ein WLAN-Bondrucker zweimal nichts mehr, ohne dass Relay oder Kasse es meldeten.

### What to build

- Neues Paket `windows/relay/transport` mit `LoadConfig(getenv func(string) string) (Config, error)` und `Run(ctx context.Context, cfg Config) error`.
- Poll-Zyklus, Druck und Rückmeldung ziehen samt Tests ins Paket; `Run()` endet mit dem Kontext, belegt durch den neuen Test `TestRun_EndetMitKontext`.
- `windows/relay/main.go` bleibt das eigenständige Relay: Env-Datei, Konsole, Enter zum Schließen.
- `make build-relay` baut mit `go build -o relay .`, denn `go build ./...` schreibt bei zwei Paketen keine Datei.
  Der Ordnername `relay` ist vergeben: `.gitignore` schließt das Binary `/windows/relay/relay` aus.
- `checkPrinter()` fragt vor dem Druck zuerst den Offline-Status ab (`DLE EOT 1`, Bit 3), dann das Papier.
  Bleibt die erste Antwort aus, entfällt die zweite Abfrage, sonst verdoppelt sich die Wartezeit je Bon.
- Das Relay merkt sich je Drucker, ob er je auf `DLE EOT` geantwortet hat.
  Schweigt ein solcher Drucker, gilt der Druck als gescheitert und die Kasse meldet ihn. Ein Drucker, der nie antwortet, druckt weiter wie bisher.
  Neue Fälle in `TestDruckeUeber`: `verstummt`, `offline`, `antwortet nie`.

### Acceptance criteria

- [x] Das Relay-Modul besteht sein Gate: `make check-relay`
- [x] Der Windows-Zweig kompiliert und besteht vet: `cd windows/relay && GOOS=windows go vet ./...`
- [x] `Run()` endet, wenn der Kontext endet: `cd windows/relay && go test -count=1 -run '^TestRun_EndetMitKontext$' -v ./transport/ | grep -- '--- PASS: TestRun_EndetMitKontext '`
- [x] Offline-Status und verstummter Drucker ergeben einen Fehler, ein nie antwortender keinen: `cd windows/relay && go test -count=1 -run '^TestDruckeUeber$' -v ./transport/ | grep -cE -- '--- PASS: TestDruckeUeber/(verstummt|offline|antwortet_nie) ' | grep -x 3`
- [x] Das Paket ist eingecheckt und `make build-relay` liefert das Binary aus dem README: `git ls-files --error-unmatch windows/relay/transport >/dev/null && rm -f windows/relay/relay && make build-relay && test -x windows/relay/relay`

## Phase 18: Letzter Admin kommt wieder hinein, auf jedem Betriebsweg

**Depends on**: none

**Files**: `backend/main.go`, `backend/bootstrap/`, `packaging/windows/jotti-passwort.cmd`, `windows/starter/stack_contract_test.go`, `Makefile`, `docs/leitfaden/fehlersuche.md`, `docs/leitfaden/self-hosting.md`

### Context

- `backend/bootstrap — EnsureInitialAdmin()` erneuert das Einmalpasswort nur, solange der einzige Admin noch keines gesetzt hat.
- `backend/main.go — main()` kennt den Unterbefehl `seed`; `backend/domain/user — ResetPassword()` setzt zurück und beendet Sitzungen.

### What to build

- `backend/bootstrap — ResetAdmin(ctx, repo, username string) (code string, err error)` setzt einen aktiven Admin auf ein neues Einmalpasswort.
  Ohne Namen nimmt es den einzigen aktiven Admin; bei mehreren nennt der Fehler die Namen.
- Unterbefehl `jotti admin-zuruecksetzen [Benutzername]` ruft es auf und schreibt Name und Code auf die Konsole, nie ins Log.
- Server: `make prod-admin-zuruecksetzen` ruft den Unterbefehl im Backend-Container auf.
- Docker-ZIP: `jotti-passwort.cmd` zum Doppelklicken, neben den drei vorhandenen Skripten. Es entfällt mit dem ZIP in Phase 14.

### Acceptance criteria

- [x] Ein Admin mit Passwort bekommt ein Einmalpasswort, bei zwei Admins ohne Namen nennt der Fehler beide: `cd backend && go test -count=1 -run '^TestResetAdmin$' -v ./bootstrap/ | grep -- '--- PASS: TestResetAdmin '`
- [x] Backend und Starter bestehen ihre Gates: `make check-backend check-starter`

## Phase 8: Grüne Adresse, Status-Seite und Firewall in der Einzeldatei

**Depends on**: 7, 15

**Files**: `windows/einzeldatei/main.go`, `windows/einzeldatei/go.mod`, `windows/einzeldatei/go.sum`, `windows/einzeldatei/internal/postgres/cluster.go`, `windows/starter/host/ports.go`, `windows/starter/host/statedir_windows.go`, `windows/starter/ports.go`, `windows/starter/core/diagnose.go`, `windows/starter/core/diagnose_test.go`, `scripts/check-pins.sh`, `scripts/einzeldatei-smoke.sh`, `.github/workflows/ci.yml`

### Context

- `reverse-proxy/lan — Run()`, `Options` aus Phase 7.
- `windows/starter/host — DetectLANIP()`, `CheckPorts()`, `EnsureFirewallRule()`; `windows/starter/core/diagnose.go` — Texte nennen `jotti-start.exe`.
- `windows/einzeldatei/main.go — run()`, `windows/einzeldatei/internal/proxy — Run()`, `internal/postgres — Cluster.Start()` räumt einen verwaisten Postmaster selbst auf.
- `scripts/einzeldatei-smoke.sh`, `scripts/check-pins.sh`, `.github/workflows/ci.yml — einzeldatei-windows`.

### What to build

- `windows/einzeldatei/main.go — run()` ersetzt den direkten `RenderLAN()`-Aufruf durch `lan.Run()` mit `proxy.Run()` als Caddy-Start.
  Die Optionen: `StatePath <Daten>\install.json`, `StorageRoot <Daten>\caddy`, `StatusAddr 127.0.0.1:8484`, Upstream `127.0.0.1:13000` und `LANIP` aus `host.DetectLANIP()`.
  `ACMEDNS_BASE_URL` und `PROXY_LE_STAGING` kommen aus der Umgebung.
- `host.CheckPorts()` nimmt Adressen statt Ports: 80 und 443 auf allen Adressen, 8484 und 13000 auf `127.0.0.1`.
  15432 prüft `run()` erst, nachdem `Cluster` einen verwaisten Postmaster gestoppt hat.
- `host.EnsureFirewallRule()` setzt die Regel `jotti-einzeldatei` für TCP 80/443 ohne Programmbindung.
- Die Texte in `core/diagnose.go` nehmen den Programmnamen als Parameter; die Einzeldatei nennt `jotti.exe`.
- Die Konsole verweist auf `http://localhost:8484` wie der Starter.
- `scripts/check-pins.sh` gleicht Caddy, `acmedns` und `caddy-ratelimit` mit `reverse-proxy/Dockerfile` ab, golang-migrate mit `database/migrate/Dockerfile`.
  Je Abgleich schreibt es eine Zeile wie heute für Postgres: `Caddy: …`, `acmedns: …`, `caddy-ratelimit: …`, `golang-migrate: …`.
- `scripts/einzeldatei-smoke.sh lan <exe>` läuft mit `ACMEDNS_BASE_URL=http://127.0.0.1:9`, also nur mit der Fallback-Adresse.
  - Die Status-Seite antwortet auf `127.0.0.1:8484`, nicht auf `<LAN-IP>:8484`.
  - `https://<LAN-IP>/api/health` antwortet mit der internen CA.
  - Port 13000 ist von der LAN-IP aus nicht erreichbar.
  - Die Firewall-Regel existiert.
- `einzeldatei-windows` ruft nach `start` und `messung` zusätzlich `lan` auf.

### Acceptance criteria

- [x] Einzeldatei und Starter bestehen ihre Gates: `make check-einzeldatei check-starter`
- [x] Alle Pins stimmen überein, auch Caddy, seine Plugins und golang-migrate: `bash scripts/check-pins.sh && bash scripts/check-pins.sh 2>&1 | grep -cE '(Caddy|acmedns|caddy-ratelimit|golang-migrate): v?[0-9]' | grep -x 4`
- [x] Shell-Skripte und Workflows bestehen ihre Prüfungen: `make check-scripts check-ci`
- [x] Runner grün mit `start`, `messung` und `lan`

## Phase 10: Windows-Dienst mit eingebautem Relay und geführtem Erststart

**Depends on**: 8, 9, 18

**Files**: `windows/einzeldatei/main.go`, `windows/einzeldatei/go.mod`, `windows/einzeldatei/go.sum`, `windows/einzeldatei/internal/service/`, `windows/einzeldatei/internal/logfile/`, `windows/einzeldatei/internal/postgres/`, `windows/starter/core/statedir.go`, `windows/starter/core/statedir_test.go`, `windows/starter/host/statedir_windows.go`, `windows/starter/host/statedir_other.go`, `windows/starter/host/statedir_windows_test.go`, `windows/starter/host/firewall.go`, `windows/starter/main.go`, `reverse-proxy/lan/statuspage.go`, `reverse-proxy/lan/statuspage_test.go`, `backend/app/serve.go`, `backend/config/config.go`, `scripts/einzeldatei-smoke.sh`, `.github/workflows/ci.yml`

### Context

- `windows/einzeldatei/main.go — run()` — Stufe-2-Ablauf, der in den Dienst wandert.
- `windows/einzeldatei/internal/postgres — Cluster`, `internal/schema — Migrate()`, `internal/proxy — Run()`.
- `windows/relay/transport — LoadConfig()`, `Run()` aus Phase 9; `reverse-proxy/lan — Options.AnmeldeCode` aus Phase 7.
- `windows/starter/core — StateDirSDDL()`, `PrivateDirSDDL()`, `ParseAdminOTP()`, `AdminCodeHinweis()`; `windows/starter/host — PrepareStateDir()`, `PreparePrivateDir()`.
- `backend/bootstrap — EnsureInitialAdmin()`, `Result.Log()`, `ResetAdmin()` aus Phase 18; `backend/app/serve.go — Serve()`.

### What to build

Dienst:

- `windows/einzeldatei/go.mod` bekommt `replace` auf `../relay` und `golang.org/x/sys`.
- `windows/einzeldatei/internal/service — Install(exePath string, env []string) error`, `Start()`, `Stop()`, `Status()`, `Remove()` über `svc/mgr`.
  Der Dienst `jotti` startet manuell, läuft unter `NT SERVICE\jotti` und erbt nur die weitergereichten Testvariablen im Registry-Wert `Environment`.
- `windows/einzeldatei/internal/service — Run()` ist der Handler unter `svc.Run`.
  Beim Start fährt er Postgres hoch, migriert und startet Backend, LAN-Modus und Relay mit `BackendURL http://127.0.0.1:13000`.
  Beim Stopp hält er Relay, Backend und Caddy an und fährt danach Postgres mit `pg_ctl stop -m fast` herunter.
- Der Handler nimmt `SERVICE_ACCEPT_PRESHUTDOWN` an und meldet `StopPending` mit Fortschritt.
  `Install()` setzt die Wartezeit per `windows.ChangeServiceConfig2` mit `SERVICE_CONFIG_PRESHUTDOWN_INFO` auf 180 Sekunden. Die Vorgabe sind 10 Sekunden, `pg_ctl stop` darf länger brauchen.
- Die Aufsicht beobachtet den Postmaster über die PID aus `postmaster.pid` und startet ihn nach einem Absturz neu.
  Nach fünf Neustarts in zehn Minuten stoppt der Dienst mit Fehler im Log.
- `windows/einzeldatei/internal/logfile — New(dir string, maxBytes int64, keep int) io.WriteCloser` rotiert `logs\jotti.log` mit 5 MB und drei Dateien.
  Der Dienst setzt `slog` auf JSON in diese Datei und schreibt bei jedem Start eine Startmarke. Neuer Test `TestLogfile_Rotation`.
- `StateDirSDDL()` und `PrivateDirSDDL()` bekommen das Dienstkonto als Parameter. In der Einzeldatei steht es an der Stelle des angemeldeten Benutzers und des Prozessbenutzers.
  Der Starter ruft beide bis Phase 14 wie heute auf.
- `StateDirOwnerAllowed()` lässt das Dienstkonto als Besitzer zu. Legt der Dienst `pgdata` neu an, nutzt er `PreparePrivateDir()`.
- `backups\` wird ein privater Ordner, denn die Dumps enthalten Passwort-Hashes. Die Marken `zurueckspielen` und `uebernahme` liegen im privaten Ordner `auftraege\`.
  Der Programmordner gibt dem Dienstkonto Lesen und Ausführen.
  Neuer Test `TestStateDirSDDL` prüft beide Funktionen mit und ohne Dienstkonto; `TestStateDirOwnerAllowed` bekommt den Fall Dienstkonto.

Erststart:

- Der erste Doppelklick kopiert die Datei in den Programmordner, entpackt die Assets, registriert den Dienst, setzt Rechte und Firewall-Regel.
  Danach startet er den Dienst, wartet auf `https://127.0.0.1/api/health` und öffnet die Status-Seite im Browser.
- Der Browser startet über `explorer.exe http://localhost:8484`, damit er nicht mit Administratorrechten läuft.
- Solange der Admin kein Passwort hat, zeigt die Status-Seite über `Options.AnmeldeCode` den Code und den Knopf „jotti einrichten".
  Er öffnet `<Adresse>/set-password#benutzer=admin&code=<Code>`; der Code steht im Fragment und damit in keinem Log.
  Das Vorausfüllen in der App baut `plan-ui-ux`; bis dahin zeigt die Seite den Code zum Abtippen.
- Den Code liefert das Backend, nicht das Log: `config.Config` bekommt `OnInitialAdmin func(code string)`. `app.Serve()` ruft es statt `Result.Log()` auf, wenn es gesetzt ist.
  Das Container-Binary setzt es nicht und loggt den Code weiter. Der Dienst hält ihn nur im Speicher.
  `AnmeldeCode()` fragt vor jeder Anzeige die Datenbank: Nur solange `admin` kein Passwort, aber einen Einmalpasswort-Hash hat, liefert es den Code.
  Nach fünf Fehlversuchen ist der Hash leer; die Seite verweist dann auf den Menüpunkt `2`.
- Die Status-Seite lauscht nur auf Loopback und beantwortet nur Anfragen, deren Host `localhost` oder `127.0.0.1` ist, jede andere mit 403.
  Sonst liest eine fremde Webseite im Browser des Kassenrechners den Code per DNS-Rebinding.
  Antworten tragen `Cache-Control: no-store` und `X-Frame-Options: DENY`. Neuer Test `TestStatusSeite_FremderHost`.
- Hingenommen: Wer am Kassenrechner angemeldet ist, kann den Code lesen, bis der Admin sein Passwort gesetzt hat.
- Texte der Status-Seite sagen „ihr" und tragen Wortmarke und Farben der App.

Menü und Rechte:

- Konsole bei eingerichtetem jotti: Status mit Version, dann `1` Beenden oder Starten, `2` Admin-Passwort zurücksetzen; Enter schließt nur das Fenster.
  Das Menü erscheint auch bei gestopptem Dienst. Läuft der Dienst, öffnet die Konsole vorher die Status-Seite.
- `2` ruft `backend/bootstrap — ResetAdmin()` mit den Zugangsdaten aus `.env` auf und zeigt ein neues Einmalpasswort.
  Bei mehreren Admins fragt die Konsole, welcher gemeint ist. Alle Sitzungen der Person enden wie beim Zurücksetzen in der App.
- Läuft ein Prozess `jotti-relay.exe`, warnt die Konsole vor doppeltem Druck.
- `host.EnsureFirewallRule()` bindet die Regel jetzt an das Programm im Programmordner.
  Eine gleichnamige Regel mit anderem Programm löscht es und legt sie neu an.

Prüfung:

- `scripts/einzeldatei-smoke.sh dienst <exe>` prüft auf dem Runner:
  - Der Dienst läuft (`sc query jotti`) und `/api/health` antwortet, nachdem das Konsolenfenster zu ist.
  - Die Status-Seite zeigt den Code; nach dem Setzen des Passworts zeigt sie ihn nicht mehr.
  - Anmelden, Passwort setzen und einen Direktverkauf buchen wie `ops-smoke.sh — step_sale()`.
  - Menüpunkt `2` liefert ein Einmalpasswort, mit dem sich der Admin neu anmeldet.
  - Nach `taskkill //F //IM postgres.exe` ist `/api/health` binnen 30 s wieder grün.
  - Die Firewall-Regel nennt das Programm der laufenden Version.
  - `PreshutdownTimeout` im Dienstschlüssel der Registry nennt 180000 Millisekunden.
  - Menüpunkt `1` stoppt den Dienst; danach läuft kein `postgres.exe` mehr.
- Die Modi `messung` und `lan` laufen gegen den Dienst weiter. Der Modus `start` entfällt mit dem Konsolenbetrieb.

### Acceptance criteria

- [x] Einzeldatei, Starter, Proxy und Backend bestehen ihre Gates: `make check-einzeldatei check-starter check-proxy check-backend`
- [x] Beide SDDL enthalten das Dienstkonto und schützen die Ordner: `cd windows/starter && go test -count=1 -run '^TestStateDirSDDL$' -v ./core/ | grep -- '--- PASS: TestStateDirSDDL '`
- [x] Die Rotation hält höchstens drei Dateien und schneidet bei 5 MB: `cd windows/einzeldatei && go test -count=1 -run '^TestLogfile_Rotation$' -v ./internal/logfile/ | grep -- '--- PASS: TestLogfile_Rotation '`
- [x] Ein fremder Host bekommt die Status-Seite nicht: `cd reverse-proxy && go test -count=1 -run '^TestStatusSeite_FremderHost$' -v ./lan/ | grep -- '--- PASS: TestStatusSeite_FremderHost '`
- [x] Ohne `AnmeldeCode` zeigt die Status-Seite keinen Code, mit ihm Code und Einrichtungslink: `cd reverse-proxy && go test -count=1 -run '^TestStatusSeite_AnmeldeCode$' -v ./lan/ | grep -- '--- PASS: TestStatusSeite_AnmeldeCode '`
- [x] Shell-Skripte und Workflows bestehen ihre Prüfungen: `make check-scripts check-ci`
- [x] Runner grün mit `messung`, `lan` und `dienst`

## Phase 11: Update, Backup, Zurückspielen und Entfernen

**Depends on**: 10

**Files**: `windows/einzeldatei/main.go`, `windows/einzeldatei/internal/layout/`, `windows/einzeldatei/internal/postgres/`, `windows/einzeldatei/internal/service/`, `windows/starter/core/backup.go`, `windows/starter/core/backup_test.go`, `windows/starter/core/update.go`, `windows/starter/core/update_test.go`, `windows/starter/host/update.go`, `scripts/einzeldatei-smoke.sh`, `.github/workflows/ci.yml`

### Context

- `windows/starter/core — ShouldBackup()`, `DumpsToDelete()`, `IsDowngrade()`, `IsNewerVersion()`.
- `windows/starter/host/update.go — NotifyIfUpdateAvailable()` — der Text kommt aus `core.UpdateHinweis()` (`plan-release-v1.0.0` Phase 1): für 0.x das ZIP, ab 1.0 der Umzug.
- `windows/einzeldatei/internal/service`, `internal/postgres — Cluster` aus Phase 10.

### What to build

- `windows/einzeldatei/internal/layout — PlanUpdate(installed, own string) UpdateAction` entscheidet zwischen Einrichten, Menü, Update und Ablehnung (Downgrade); neuer Test `TestPlanUpdate`.
- Update:
  - Eine neuere Datei erkennt die installierte Version und fragt einmal nach.
  - Sie stoppt den Dienst und richtet `<Programmordner>\<neu>\` ein.
  - `aktiviereVersion(<version>)` biegt Dienst-Binary und Firewall-Regel gemeinsam um. Update, Rückweg und Zurückspielen rufen nur diese Funktion auf; danach startet der Dienst.
  - Ältere Versionen als die vorige löscht sie.
- Der Dienst zieht beim Start mit `core.ShouldBackup()` per `pg_dump -Fc` ein Backup `backups\jotti-<zeit>-<alte-version>.dump` und behält fünf.
  Die Rotation fasst nur `jotti-*.dump` an. Die Zeit steht vorn, weil `DumpsToDelete()` lexikografisch sortiert; der neue Test `TestDumpsToDelete_Versionswechsel` deckt v1.9.0 und v1.10.0 ab.
- Rückweg bei jedem Fehlschlag:
  - Scheitert das Backup, aktiviert die Konsole die vorige Version wieder und startet sie.
  - Scheitert die Migration oder wird die neue Version binnen 120 s nicht gesund, spielt sie vorher den eben gezogenen Dump ein.
- `postgres.Cluster — Dump()`, `Restore()` über `pg_dump`, `pg_restore` und `psql` aus dem Programmordner; `psql.exe` kommt dafür in die Allowlist der Assets.
- Menü `3` Backup zurückspielen:
  - Die Konsole zeigt die Dateien aus `backups\`, die jüngste zuerst, und nimmt auch den Pfad einer eigenen Datei, etwa vom USB-Stick.
    So kommt ein Verein auf einem neuen Rechner wieder an seine Daten.
  - Sie nimmt `.dump` und auch die `.sql`-Dateien aus der Docker-Zeit. Damit zieht ein Verein auch von einem alten Laptop mit Docker auf einen neuen um.
    Eine `.sql` ohne die Schlusszeile `-- PostgreSQL database dump complete` lehnt sie als unvollständig ab.
  - Ob ein Dump passt, entscheidet sein Inhalt: Die Konsole liest die Schema-Version aus `schema_migrations` im Dump.
    Ist sie höher als die höchste eingebettete Migration, verweigert sie mit Download-Hinweis.
  - Nennt der Dateiname eine Version, die noch im Programmordner liegt, aktiviert die Konsole diese. Sonst spielt die installierte Version den Dump ein und migriert.
  - Sie fragt nach, stoppt den Dienst und schreibt die Marke `zurueckspielen` mit Dump und Version.
  - Der Dienst benennt `pgdata` in `pgdata-verworfen-<zeit>` um, legt einen leeren Cluster an, spielt den Dump ein und setzt `last-version` auf die aktivierte Version.
- Menü `5` Daten sichern: Die Konsole zieht bei laufendem Dienst einen Dump, fragt nach dem Zielordner, etwa dem USB-Stick, und nennt Pfad und Größe.
  Das ersetzt den Abschnitt „Daten nach dem Fest sichern" der Kurzanleitung.
- Menü `4` Entfernen löscht Dienst, Firewall-Regel und Programmordner, nie das Datenverzeichnis, und sagt das ausdrücklich.
- Der Update-Hinweis erscheint nach dem Start, nennt `jotti.exe` und den Link zur Datei; aktualisiert wird nie selbst.
  `NotifyIfUpdateAvailable()` bekommt den Text vom Aufrufer. Der Starter behält `core.UpdateHinweis()`; die Funktion entfällt mit ihm in Phase 14.
- `einzeldatei-build` baut zusätzlich `VERSION=v0.0.2-ci` und `v0.0.3-ci` mit einer absichtlich scheiternden Migration, nur für den Test.
  `scripts/einzeldatei-smoke.sh betrieb <alt.exe> <neu.exe> <kaputt.exe>` prüft auf dem Runner:
  - Installation der alten Version und eine Buchung.
  - Update auf die neue Version: Backup im Ordner, `/api/health` meldet die neue Version.
  - Die alte Datei verweigert danach den Start.
  - Update auf die kaputte Version: Die neue Version läuft danach weiter, die Buchung ist da, und die Firewall-Regel nennt deren Programm.
  - Zurückspielen: Die alte Version läuft, die Buchung ist da, die Firewall-Regel nennt deren Programm, `pgdata-verworfen-*` existiert.
    Ein weiterer Doppelklick zeigt das Menü statt einer Rechte-Meldung.
  - Daten sichern in einen eigenen Ordner, Entfernen, Datenverzeichnis umbenennen, neu installieren, den umbenannten Dump per Pfad einspielen: Die Buchung ist da.
  - Eine `.sql` aus v0.19.1 per Pfad einspielen: Ihre Buchungen sind da.

### Acceptance criteria

- [x] Einzeldatei und Starter bestehen ihre Gates: `make check-einzeldatei check-starter`
- [x] Die Update-Entscheidung stimmt für Einrichten, Menü, Update und Ablehnung: `cd windows/einzeldatei && go test -count=1 -run '^TestPlanUpdate$' -v ./internal/layout/ | grep -- '--- PASS: TestPlanUpdate '`
- [x] Die Rotation löscht die ältesten Dumps, auch über v1.9.0 und v1.10.0 hinweg: `cd windows/starter && go test -count=1 -run '^TestDumpsToDelete_Versionswechsel$' -v ./core/ | grep -- '--- PASS: TestDumpsToDelete_Versionswechsel '`
- [x] Workflows und Shell-Skripte bestehen ihre Prüfungen: `make check-ci check-scripts`
- [x] Runner grün mit `messung`, `lan`, `dienst` und `betrieb`

## Phase 12: Übernahme einer Docker-Installation

**Depends on**: 11

**Files**: `windows/einzeldatei/main.go`, `windows/einzeldatei/internal/uebernahme/`, `windows/einzeldatei/internal/service/`, `scripts/test-integration.sh`, `scripts/uebernahme-quelle.sh`, `scripts/einzeldatei-smoke.sh`, `.github/workflows/ci.yml`

### Context

- `windows/starter/stack.go` — `postgresContainer`, `reverseProxyContainer`, `postgresDataVolume`, `configVolume`.
- `windows/starter/backup.go — dumpDatabase()`, `configvolume.go — readConfigVolume()` — liest ein Volume über einen Wegwerf-Container, Vorbild für alle Quellen.
- `packaging/windows/jotti-stop.cmd` beendet mit `docker compose down`: Die Container sind danach weg, nur die Volumes bleiben.
- `windows/einzeldatei/internal/layout — DockerInstallation()` — wird vom Abbruch zum Angebot.
- `database/migrations/01_initial.up.sql` — `kassensitzungen.status`, `kassenidentitaet.seriennummer`, `kassenjournal`.
- `scripts/test-integration.sh`, `scripts/lib.sh — start_throwaway_postgres()`, `backend/seed — Run()`.

### What to build

- `windows/einzeldatei/internal/uebernahme`:
  - `Erkenne()` findet `jotti-local_postgres-data` per `docker volume inspect`; ohne laufenden Daemon bittet es, Docker Desktop zu starten.
  - `PruefeOffeneSitzung()` liest per `psql` die Kassensitzungen mit `status <> 'abgeschlossen'` und verweigert bei einer offenen.
  - `Kennzahlen(db) (Kennzahlen, error)` liest Schema-Version aus `schema_migrations`, Zeilenzahl je Tabelle im Schema `public`, höchste `kassenjournal`-ID und `kassenidentitaet.seriennummer`.
  - `Abgleich(quelle, ziel Kennzahlen) []Abweichung` ist eine reine Funktion; neuer Test `TestAbgleich`.
- Ablauf in der Konsole, wenn die Erkennung anschlägt:
  - Sie sagt in einem Satz, was geschieht, und fragt einmal: „Daten aus der Docker-Installation übernehmen? (j/n)".
  - Sie stoppt alle noch laufenden Container des Stacks und merkt sich, welche es waren. Danach schreibt nichts mehr in die Quelle.
  - Sie liest nur die Volumes, über eigene Wegwerf-Container mit dem Postgres-Image der Installation.
  - Aus `jotti-local_postgres-data` kommen offene Sitzung, Quell-Kennzahlen und `pg_dump -Fc` nach `backups\uebernahme-<zeit>-<version>.dump`.
  - Aus `jotti-local_caddy-data` kommt der Inhalt von `caddy\`, aus `jotti-local_proxy-state` die `install.json`. Die `.env` bleibt dort: `jotti.exe` legt eigene Zugangsdaten an.
  - Sie warnt vor einem laufenden `jotti-relay.exe` und richtet den Dienst mit der Marke `uebernahme` ein.
  - Am Ende steht: Daten übernommen, Adresse unverändert, Docker Desktop kann nach dem nächsten Fest weg.
- Der Dienst legt bei dieser Marke den Cluster an, spielt den Dump ein, liest die Ziel-Kennzahlen und gleicht ab, bevor er migriert.
  Bei einer Abweichung benennt er den eingebetteten Cluster in `pgdata-verworfen-<zeit>` um und stoppt; die Konsole startet genau die Container wieder, die vorher liefen, und nennt die Abweichung.
  Docker-Volumes bleiben in jedem Fall stehen; der nächste Start bietet die Übernahme erneut an.
- `scripts/test-integration.sh` führt danach die Integrationstests von `windows/einzeldatei` aus, mit denselben Variablen, `TEST_RUN` und `TEST_PG_CONTAINER`.
  Der CI-Job `backend-integration-tests` läuft dafür auch beim Bereich `einzeldatei`.
- `windows/einzeldatei/internal/uebernahme/uebernahme_integration_test.go` (`//go:build integration`), Test `TestUebernahme_DemoSzenario`:
  - spielt `seed.Run()` in die Datenbank `jotti` ein, dumpt per `docker exec`, spielt nach `jotti_ziel` ein;
  - erwartet einen leeren Abgleich und dieselbe Seriennummer.
- Neuer CI-Job `uebernahme-quelle` (ubuntu) ruft `scripts/uebernahme-quelle.sh <Version> <Ordner>` nacheinander für v0.19.1 und die neueste 0.x-Version auf. Solange v0.20.0 fehlt, läuft nur v0.19.1.
  Das Skript lädt das ZIP der Version, startet dessen Compose-Datei mit den veröffentlichten Images, spielt den Seed ein und exportiert Dump, Kennzahlen, `install.json` und Caddy-Daten als Artefakt.
- `scripts/einzeldatei-smoke.sh uebernahme <exe> <ordner>` legt sie auf dem Windows-Runner ab, setzt die Marke `uebernahme` und startet den Dienst.
  Der Modus prüft Abgleich, Seriennummer und eine neue Buchung.

### Acceptance criteria

- [x] Das Modul besteht sein Gate: `make check-einzeldatei`
- [x] Abweichende Zeilenzahl, Journal-ID, Seriennummer oder Schema-Version ergeben je eine Abweichung, gleiche Werte keine: `cd windows/einzeldatei && go test -count=1 -run '^TestAbgleich$' -v ./internal/uebernahme/ | grep -- '--- PASS: TestAbgleich '`
- [x] Demo-Szenario dumpen, einspielen, Abgleich leer: `TEST_PG_CONTAINER=jotti-pg-einzeldatei TEST_PG_PORT=5447 TEST_RUN='^TestUebernahme_DemoSzenario$' make check-integration | grep -- '--- PASS: TestUebernahme_DemoSzenario '`
- [x] Die übrigen Integrationstests bleiben grün: `TEST_PG_CONTAINER=jotti-pg-einzeldatei TEST_PG_PORT=5447 make check-integration`
- [x] Shell-Skripte und Workflows bestehen ihre Prüfungen: `make check-scripts check-ci`
- [x] Runner grün mit `uebernahme` gegen jeden Bestand

## Phase 16: Release-Weg für `jotti.exe`

**Depends on**: 11, 12

**Files**: `.github/workflows/release.yml`, `Makefile`, `scripts/einzeldatei-smoke.sh`, `windows/einzeldatei/rsrc_windows_amd64.syso`

### Context

- `.github/workflows/release.yml` — baut heute Images und ZIP, kennt weder pnpm noch `jotti.exe`.
- `Makefile — build-einzeldatei-windows`, `einzeldatei-syso`, `build-relay`.

### What to build

- Job `einzeldatei` (ubuntu) baut `jotti.exe` mit pnpm und Node, auch im Probelauf, und lädt sie als Artefakt `jotti-exe-release` hoch.
  Der Name `jotti-exe` ist vergeben: `release.yml` ruft `ci.yml` auf, und dort liegt unter ihm die Datei mit `v0.0.1-ci`.
- Job `einzeldatei-pruefen` (windows-2025) lässt `messung`, `dienst` und `betrieb` gegen genau diese Datei laufen.
  Er listet entpackte EXE und DLL ohne gültige Signatur in der Job-Summary; Smart App Control kann auch sie sperren.
- Erst danach hängt der Job `release` `jotti.exe`, `jotti-relay.exe` und je eine `.sha256` an.
  Bis Phase 14 läuft das nur im Probelauf: v0.20.0 erscheint mit dem ZIP allein.
- Die Dateieigenschaften tragen Produktname, Version und Copyright.

### Acceptance criteria

- [ ] Workflows bestehen ihre Prüfung: `make check-ci`
- [ ] Der Probelauf baut und prüft die Datei: `sha="$(git rev-parse HEAD)" && gh workflow run release.yml --ref "$(git branch --show-current)" && sleep 20 && gh run watch "$(gh run list -w release.yml -e workflow_dispatch -c "$sha" -L 1 --json databaseId -q '.[0].databaseId')" --exit-status`

## Phase 17: Playwright gegen die Datei und Windows 11 in der VM

**Depends on**: 11, 12, `plan-qa-automatisierung` Phase 1 (Befehl `dsfinvk-pruefen`), `plan-ui-ux` Phase 17 (die Spec folgt den fertigen Dialogen)

**Files**: `e2e/einzeldatei/`, `e2e/playwright.einzeldatei.config.ts` (neu), `e2e/tsconfig.json`, `e2e/package.json`, `scripts/windows-vm.sh`, `Makefile`, `.github/workflows/ci.yml`

### Context

- `e2e/playwright.config.ts` — jede Spec setzt über `/api/test/reset-and-seed` zurück. Diese Test-API bleibt in `jotti.exe` aus, denn sie leert die Datenbank ohne Anmeldung.
- `e2e/support/anmelden.ts`, `e2e/support/kasse.ts` — Helfer für Anmeldung und Kasse.
- Der Linux-Rechner hat KVM. `dockurr/windows` richtet eine Windows-11-VM aus der 90-Tage-Testversion von Microsoft ein.

### What to build

- Eigene Konfiguration `e2e/playwright.einzeldatei.config.ts` (neu) mit `testDir: './einzeldatei'` und `ignoreHTTPSErrors`, ohne Test-API.
  Ein Projekt in `playwright.config.ts` liefe bei `make test-e2e` und im CI-Job `e2e` mit; dort fehlt der Einrichtungslink.
  Eine Spec geht den Weg eines Vereins:
  - Einrichtungslink öffnen, Passwort setzen, Vereinsdaten eintragen, Produkt, Tisch und Helfer anlegen, Kasse öffnen;
  - als Helfer in Handygröße bestellen, geteilt kassieren und stornieren;
  - als Admin die Kasse abschließen und den DSFinV-K-Export laden. `go run . dsfinvk-pruefen -ohne-tse <Datei>` aus `backend/` meldet nichts; die Testkasse hat keine TSE.
- Ein eigener Job `einzeldatei-e2e` lädt dieselbe `jotti.exe` auf einen frischen Runner, richtet sie mit `scripts/einzeldatei-smoke.sh einrichten <exe>` ein und führt die Spec aus.
  Nach `dienst` ginge das nicht: Dort ist das Admin-Passwort gesetzt und eine Kassensitzung offen.
  Der Job läuft als Matrix auf `windows-2025` und `windows-11-arm`, ohne Zeitschwellen. `einrichten` ist neu und endet, sobald `/api/health` antwortet und die Status-Seite den Code zeigt.
- `scripts/windows-vm.sh` und `make windows-vm-test EXE=<Pfad>`:
  - starten die VM, warten auf den Desktop, geben ihr `jotti.exe` und starten sie;
  - lassen dieselbe Spec vom Linux-Rechner gegen die VM laufen, also durch die echte Firewall-Regel.
    Die Regel lässt nur das lokale Subnetz zu, der Container reicht aber die Adresse des Docker-Netzes durch. Das Skript setzt deshalb im Container eine `MASQUERADE`-Regel auf die Bridge zur VM.
    Ein Aufruf ohne diese Regel muss scheitern; so ist auch die Sperre belegt.
    Den Einrichtungslink liest ein Skript in der VM von `http://127.0.0.1:8484`; die Spec bekommt ihn über `E2E_EINRICHTUNGSLINK`;
  - lesen das Ereignisprotokoll von Smart App Control (IDs 3076 und 3077) und melden jeden Treffer;
  - legen Bildschirmfotos von SmartScreen, UAC, Konsole und Status-Seite nach `dist/windows-vm/`, mit `UMZUG` eines je Schritt des Umzugs.
- Die UAC-Abfrage bestätigt das Skript selbst, über die Tastatur von QEMU: `sendkey alt-j` am Monitor `/run/shm/monitor.sock` im Container. `screendump` am selben Monitor liefert die Bilder.
  `dockurr/windows` richtet Windows mit abgeschalteter UAC ein. Das Skript setzt `EnableLUA` auf 1 und startet die VM neu, bevor es etwas prüft.
- Über SSH ist kein Benutzer angemeldet, und `jotti.exe` bricht dort ab. Das Skript startet sie als geplante Aufgabe in der Desktop-Sitzung.
- `make windows-vm-test EXE=<Pfad> UMZUG=<Version>` richtet vorher Docker Desktop und das ZIP der Version ein, bucht einen Verkauf, schließt die Kasse ab und prüft die Übernahme.
  Ab v0.20.0 verlangt `/admin/kasse-abschliessen` auch `sollBestandCents`; v0.19.1 weist das Feld ab.
  Es läuft zweimal: einmal mit laufendem Stack, einmal nach `jotti-stop.cmd`. Dafür braucht die VM verschachtelte Virtualisierung.
- Die VM nutzt die 90-Tage-Testversion `11e` auf Deutsch, nicht das voreingestellte Windows 11 Pro. Sie lauscht nur auf `127.0.0.1`.
- `dockurr/windows` (MIT) ist als Entwicklungswerkzeug freigegeben; das Image ist per Digest gepinnt.

### Acceptance criteria

- [ ] Suite und Skripte bestehen ihre Gates: `make check-e2e check-scripts check-ci`
- [ ] Die Spec besteht auf beiden Runnern, `id` wie bei „Runner grün": `gh run view "$id" --json jobs -q '.jobs[] | select(.name | startswith("einzeldatei-e2e")) | .conclusion' | grep -cx success | grep -x 2`
- [ ] Der volle Weg läuft auf Windows 11 ohne Visual-C++-Laufzeit, `jotti.exe` installiert sie selbst: `make windows-vm-test EXE=windows/einzeldatei/jotti.exe`
- [ ] Die Übernahme aus der neuesten 0.x-Version läuft auf Windows 11: `make windows-vm-test EXE=windows/einzeldatei/jotti.exe UMZUG="$(gh release view --json tagName -q .tagName)"`

## Phase 14: Docker-ZIP entfernen

**Depends on**: 12, 16, 17, `plan-release-v1.0.0` Phase 1 (v0.20.0 ist veröffentlicht)

**Files**: `docker-compose.release.yml`, `packaging/windows/`, `windows/starter/`, `windows/einzeldatei/`, `go.work`, `go.work.sum`, `Makefile`, `.golangci.yml`, `.github/dependabot.yml`, `.github/workflows/ci.yml`, `.github/workflows/release.yml`, `backend/bootstrap/bootstrap.go`, `scripts/areas`, `scripts/lib.sh`, `scripts/prod-backup.sh`, `scripts/prod-update.sh`, `scripts/check-compose-twins.sh`, `scripts/check-patterns.sh`, `scripts/check-pins.sh`, `scripts/check-ui-labels.allow`, `AGENTS.md`, `docs/anforderungen.md`, `docs/compliance.md`, `docs/handbuch.md`, `database/migrations/README.md`, `docker-compose.local.yml`, `windows/relay/env.go`

### Context

- `docker-compose.release.yml`, `packaging/windows/jotti-stop.cmd`, `jotti-restore.cmd`, `jotti-repair.cmd`, `KURZANLEITUNG.md`.
- `windows/starter` — ganzes Modul; `core` und `host` nutzt die Einzeldatei.
- `Makefile — release-windows`, `build-starter-windows`, `starter-syso`, `check-starter`, `check-windows`, `GO_MODULES`.
- `.github/workflows/ci.yml — go-modules-ci`, `windows-native`; `release.yml` — ZIP und Smoke-Test auf der Release-Compose.

### What to build

- `windows/starter/core` und `windows/starter/host` ziehen samt Tests nach `windows/einzeldatei/internal/core` und `internal/host`; das Modul `windows/starter` entfällt samt `go.work`-Eintrag und `replace`.
- `docker-compose.release.yml`, die vier `.cmd`-Skripte, die Kurzanleitung, `scripts/check-compose-twins.sh` und die `.cmd`-Regel in `scripts/check-patterns.sh` entfallen.
- Makefile: `release-windows`, `build-starter-windows`, `starter-syso` und `check-starter` entfallen; `GO_MODULES` und `check-windows` verlieren den Starter, `vuln-scan-go` folgt `GO_MODULES`.
- CI: `go-modules-ci` prüft über `check-windows` nur noch das Relay, die Zeile `windows` in `scripts/areas` verliert Compose- und Packaging-Pfade.
  `windows-native` führt `go vet` und `go test` in `windows/einzeldatei` aus; `einzeldatei` ersetzt `windows` als seinen Bereich.
- `release.yml` hängt `jotti.exe`, `jotti-relay.exe` und je eine Prüfsumme an und testet die Images mit `docker-compose.local.yml` und `--no-build`.
  `jotti-relay.exe` ist nur für Vereine mit eigenem Server. Neben `jotti.exe` druckt es jeden Bon doppelt; Leitfaden und Relay-Konsole sagen das.
- `docs/anforderungen.md`: Der Nicht-Ziel-Eintrag zum Windows-Dienst nennt nur noch den Autostart beim Hochfahren.

### Acceptance criteria

- [ ] Kein Verweis auf entfernte Dateien bleibt außerhalb von Leitfaden, Website, den Skripten, die eine 0.x-Installation als Quelle aufbauen, und der Übernahme, deren Meldungen `jotti-start.exe` nennen müssen: `! git grep -n -e 'docker-compose.release.yml' -e 'jotti-start' -e 'jotti-repair' -e 'jotti-restore.cmd' -e 'jotti-stop.cmd' -e 'windows/starter' -- ':!CHANGELOG.md' ':!docs/plans/' ':!docs/prds/' ':!docs/leitfaden/' ':!docs/verfahrensdokumentation.md' ':!website/' ':!scripts/windows-vm.sh' ':!scripts/uebernahme-quelle.sh' ':!scripts/einzeldatei-smoke.sh' ':!windows/einzeldatei/'`
- [x] Die Einzeldatei besteht ihr Gate mit den übernommenen Paketen: `make check-einzeldatei check-relay`
- [ ] Repo-Gates und Workflows sind grün: `make check-repo check-format check-ci`
- [ ] Der Release-Probelauf ist grün: `sha="$(git rev-parse HEAD)" && gh workflow run release.yml --ref "$(git branch --show-current)" && sleep 20 && gh run watch "$(gh run list -w release.yml -e workflow_dispatch -c "$sha" -L 1 --json databaseId -q '.[0].databaseId')" --exit-status`
- [ ] Runner grün mit `messung`, `lan`, `dienst`, `betrieb` und `uebernahme`

## Phase 13: Umzugsanleitung, Leitfaden, Handbuch und Verfahrensdokumentation

**Depends on**: 14

**Files**: `docs/leitfaden/`, `docs/verfahrensdokumentation.md`, `docs/handbuch.md`, `docs/language.md`, `docs/compliance.md`, `README.md`, `AGENTS.md`, `.github/dependabot.yml`, `scripts/check-pins.sh`

### Context

- `docs/leitfaden/installation.md`, `aktualisieren.md`, `aktualisieren-backups.md`, `datenaufbewahrung.md`, `fehlersuche.md`, `haeufige-fragen.md`, `veranstaltungstag.md`, `self-hosting.md` — nennen `jotti-start.exe`, Docker Desktop, das ZIP oder die `.cmd`-Skripte.
- Bildschirmfotos aus Phase 17. Bilder und Seitengestaltung baut `plan-website`; diese Phase liefert den Text.

### What to build

- Neue Seite `docs/leitfaden/umzug.md`, „Umzug von Docker zu jotti.exe". Sie richtet sich an Laien: ein Schritt je Nummer, ein Bild je Schritt, kein Fachwort ohne Erklärung.
  - Vorher: Kassenabschluss machen, Docker Desktop laufen lassen, 10 Minuten Zeit, nicht am Festtag.
  - Weg A, derselbe Laptop: `jotti.exe` laden, doppelklicken, Hinweise von Windows bestätigen, „j" für die Übernahme, warten, am Handy die alte Adresse öffnen.
  - Weg B, ein neuer Laptop: auf dem alten sichern, Datei per USB-Stick mitnehmen, auf dem neuen `jotti.exe` starten, Menü „Backup zurückspielen".
    Die Adresse ist dort neu; die Handys scannen den neuen QR-Code.
  - Prüfen: Produkte, Tische und letzter Kassenbericht sind da; der Testbon druckt einmal, nicht doppelt.
  - Wenn etwas nicht klappt: Die alte Installation startet weiter mit `jotti-start.exe`. Jede Meldung der Konsole steht mit ihrer Lösung auf der Seite.
  - Danach: `jotti-relay.exe` nicht mehr starten, Docker Desktop erst nach dem nächsten Fest entfernen.
  - Wer nicht umziehen kann, bleibt bei v0.20.0; der Link führt auf diese Version.
- Der Leitfaden kennt für Windows sonst nur `jotti.exe`:
  - Installation: laden, doppelklicken, SmartScreen und UAC bestätigen, „jotti einrichten" anklicken.
    Ein Bild je Windows-Hinweis, mit dem Satz, warum dort „Unbekannter Herausgeber" steht. Die Prüfsumme steht daneben.
  - Beim ersten Start holt `jotti.exe` eine Programmbibliothek von Microsoft; dafür braucht der Rechner einmal Internet.
    Ohne Internet oder bei gesperrtem Download: `VC_redist.x64.exe` auf einem anderen Rechner laden, per USB-Stick neben `jotti.exe` legen, wieder doppelklicken.
    Die Seite zeigt den Link zu Microsoft und die Meldung bei einem Fehler.
  - Startet die Datei gar nicht: nachsehen, ob Smart App Control an ist, was das Ausschalten bedeutet und wie es wieder angeht.
  - Der Anmelde-Code steht auf der Status-Seite; einen verlorenen Admin-Zugang stellt das Menü wieder her.
  - Update: neue Datei doppelklicken. Weg zurück: Menü „Backup zurückspielen", auch auf einem neuen Rechner vom USB-Stick.
  - `datenaufbewahrung.md` beschreibt den Menüpunkt „Daten sichern" statt des Befehls aus der Kurzanleitung.
  - Fehlersuche: Visual-C++-Laufzeit, Ports, Firewall, Defender, Smart App Control, Protokolle unter `C:\ProgramData\jotti\logs`.
- Die Verfahrensdokumentation beschreibt im Systemüberblick beide Wege: `jotti.exe` auf dem Kassenrechner, Docker Compose auf einem Server.
- Das Handbuch beschreibt im Betriebsteil Dienst, Datenverzeichnis, Rechte und Backups.
- `docs/language.md` bekommt Einzeldatei und Übernahme mit Definition und zu vermeidenden Wörtern aus dem PRD.
- Die Postgres-Kommentare in `.github/dependabot.yml` und `scripts/check-pins.sh` sagen: Die Pins gelten auch für die eingebettete Postgres-Version, und weder Linux noch Windows hat einen Major-Upgrade-Pfad.

### Acceptance criteria

- [ ] Den alten Windows-Weg nennt nur noch die Umzugsseite: `! git grep -n -e 'jotti-start' -e 'jotti-stop' -e 'jotti-restore' -e 'jotti-repair' -e 'KURZANLEITUNG' -- docs/leitfaden ':!docs/leitfaden/umzug.md' docs/verfahrensdokumentation.md docs/handbuch.md README.md`
- [ ] Die Umzugsseite existiert und nennt beide Wege: `grep -c -e 'derselbe Laptop' -e 'neuer Laptop' docs/leitfaden/umzug.md | grep -vx 0`
- [ ] Doku-Gates, Links, Sprache und Format sind grün: `make check-repo check-format`
- [ ] Die Website baut mit den geänderten Seiten: `make check-website`
