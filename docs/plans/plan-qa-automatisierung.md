# Plan: DSFinV-K und fiskaly ohne Handprüfung

> Source PRD: n/a — Goal und Belege stehen in diesem Plan

## Goal

Vor einem Release prüft kein Mensch mehr DSFinV-K-Export, fiskaly-Anbindung oder Bondruck.
Jeder Push prüft Format, Inhalt und Signaturverfahren ohne Konto.
Ein eigener Workflow signiert wöchentlich und vor jedem Release gegen fiskaly TEST, exportiert und vergleicht mit dem TAR-Export der TSE.

Phasen 1 bis 3, 8 bis 10, 13 und 14 brauchen kein Konto. Phasen 4 bis 7 und 15 brauchen den TEST-Schlüssel, Phase 12 einen Prüfdienst. Phase 11 läuft in einer VM auf dem Entwicklungsrechner.

## Architectural decisions

- **Fünf Schichten.** Eigener Prüfer, kryptografische Signaturprüfung, Vergleich mit dem TAR-Export, Gegenprobe mit dem Export von fiskaly, externer Prüfer. Jede findet Fehler, die die vorige nicht sehen kann.
- **Prüfer als Unterbefehl.** `jotti dsfinvk-pruefen` steckt im Backend-Binary wie `jotti seed`. So läuft er auf jedem Server und im E2E-Stack, ohne Go.
- **Signaturprüfung getrennt.** `backend/seed/faketse.go` erfindet Signaturen und Schlüssel. Die Prüfung ist deshalb eine eigene Funktion mit eigenem Schalter und nie Teil von `PruefenBytes()`.
- **Kurven.** Die Go-Standardbibliothek kennt keine Brainpool-Kurven. Eine Verifikation mit `math/big` ersetzt eine Abhängigkeit; sie verarbeitet nur öffentliche Werte.
- **`BON_STORNO`.** `1`, wenn ein Storno einen ganzen Beleg aufhebt (DSFinV-K 2.4 Tz. 4.2.2, Anhang E), sonst `0` (Tz. 4.2.5). Der Export leitet den Wert ab, kein Event ändert sich.
- **Eigene TSS je Lauf.** Jeder Lauf legt eine TEST-TSS an und deaktiviert sie, auch nach einem Fehlschlag. Sie trägt die Metadaten `jotti: testlauf` und die feste PIN `1234567890`.
  Die PIN ist kein Geheimnis: Ohne API-Key ist sie wertlos, und eine TEST-TSS sichert keine echten Umsätze.
- **Fremde TSS bleiben unberührt.** Aufgeräumt wird nur, was die Metadaten trägt. Fünf falsche PIN-Versuche sperren sonst eine fremde TSS.
- **Testcode bleibt aus dem Programm.** Aufbau, Abbau und TAR-Export der Test-TSS tragen das Build-Tag `integration`, das der Linter mitprüft.
- **Zwei Secrets.** Die GitHub-Umgebung `fiskaly-test` hält nur `FISKALY_TEST_API_KEY` und `FISKALY_TEST_API_SECRET`. Kein Pull-Request-Lauf nutzt sie.
- **Regressionsschutz.** Vor jedem Commit läuft `make check`, bei Backend-Änderungen auch `TEST_PG_CONTAINER=jotti-pg-qa TEST_PG_PORT=5461 make check-integration`.
- **Lauf grün.** Kriterien mit GitHub-Lauf nutzen diese Funktion. Vorher startet `gh workflow run <Workflow> --ref <Branch>` den Lauf.
  GitHub startet einen neuen Workflow erst von Hand, wenn seine Datei auf `main` liegt. Bis dahin prüft ihn der Probelauf von `release.yml`, der ihn aufruft.

  ```sh
  lauf_gruen() { # <Workflow-Datei> <Job-Name>
    local id
    id="$(gh run list -w "$1" -e workflow_dispatch -c "$(git rev-parse HEAD)" -L 1 --json databaseId -q '.[0].databaseId')" &&
      gh run watch "$id" --exit-status >/dev/null &&
      gh run view "$id" --json jobs -q ".jobs[] | select(.name==\"$2\") | .conclusion" | grep -x success
  }
  ```

### Was Nico einrichtet

fiskaly, für Phasen 4 bis 7 und 15, ist eingerichtet:

- Die Umgebung `fiskaly-test` hält beide Secrets, ohne Branch-Regel, damit auch der Probelauf eines Branches prüft.
- Lokal liegen dieselben Werte in `.env.fiskaly-test`. Die Datei ist gitignored; ein Agent liest sie nie, nur das Skript.

Prüfdienst, für Phase 12: `gh api -X PUT repos/nicograef/jotti/environments/dsfinvk-pruefer`, dann `gh secret set AMADEUSVERIFY_API_KEY --env dsfinvk-pruefer`.

### Was ohne Automatik bleibt

Kein Rest hält v1.0.0 auf. Meldet ein Verein einen Fehler, behebt ihn die nächste Version.

| Rest                                                      | Umgang                                                                                                    |
| --------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| Amtliches Urteil „konform"                                | gibt es vorab nicht; Caseware nennt kostenlos die Zahl kritischer Fehler, der IDEA-Import kostet          |
| Steuerliche Richtigkeit: Steuersatz und Geschäftsvorfall  | Referenztests nach den amtlichen Beispielen; im Zweifel ein Steuerberater                                 |
| LIVE-TSS und ihre Zertifikatskette                        | API und URL sind dieselben wie in TEST                                                                    |
| Echtes Papier: Schnitt, Vorschub, Druckbild               | Emulatoren mit mehreren Geräteprofilen (Phase 13) und Abgleich mit der Herstellerdoku                     |
| Echtes WLAN mit vielen Handys, Bedienung durch Erstnutzer | Rückmeldung nach dem Release                                                                              |
| Zweite Meinung zu einem gedruckten Beleg                  | freiwillig: Die kostenlose App fiskalcheck von fiskaly prüft Signatur, Zertifikat und Felder des QR-Codes |
| Konten, Schlüssel und Verträge                            | Nico, je einmal                                                                                           |

## Inventory

- `backend/dsfinvkpruefung/pruefung.go — PruefenBytes()`, `Befund` — Einstieg des Prüfers; ein Befehl fehlt.
- `backend/dsfinvkpruefung/indexxml.go — indexSpalte`, `xmlColumn`, `pruefeTabelleDeklaration()` — liest `index.xml`, übergeht `MaxLength`.
- `backend/dsfinvkpruefung/csv.go — pruefeCSV()` — prüft je Feld nur das Dezimalkomma.
- `backend/dsfinvkpruefung/inhalt.go — pruefeStornoReferenzen()`, `pruefeTSEStammdaten()` — verlangt `BON_STORNO` `0`; meldet eine Kasse ohne TSE als `tse-stammdaten-unvollstaendig`.
- `backend/dsfinvkpruefung/pruefung_integration_test.go — TestSeedExportBefundfrei` — Seed, echter Export, Prüfer; Vorbild für den Export im Live-Lauf.
- `backend/api/fiskal/dsfinvk/belege.go — belegAbleitung`, `warenruecknahme()`, `direktverkaufStorno()`, `pfandrueckgabeStorno()` — leitet Belege aus Events ab.
- `backend/api/fiskal/dsfinvk/einzelaufzeichnung.go — buildTransactions()` — schreibt `stornoNein` fest.
- `backend/domain/kasse/tse_processdata.go — BuildKassenbelegProcessData()`, `BuildBestellungProcessData()` — signierter Text je Vorgang.
- `backend/repository/tse_repo/fiskaly_setup.go — FiskalyTSESetupClient`, `patchTSSState()` — Lebenszyklus einer TSS; `fiskaly_transport.go — defaultHTTPTimeout` 10 s, `doJSONRequest()`.
- `backend/api/deps.go` — baut den Einrichtungs-Client mit `nil` und damit mit 10 s Frist.
- `backend/api/fiskal/tse_live/tse_live_suite_integration_test.go — TestTSELiveSuite_GeschaeftsvorfaelleUndStammdaten` — signiert zwölf Vorfälle, exportiert aber nichts.
- `scripts/test-tse-live.sh`, `.env.fiskaly-test.example`, `Makefile — test-tse-live`, `test-tse-live-setup` — Live-Lauf mit von Hand angelegter TSS.
- `frontend/src/admin/tse/TSEEinrichtungWizard.tsx`, `ErgebnisSchritt.tsx` — geführte Einrichtung auf `/admin/tse-einrichtung`; zeigt PUK und PIN einmal.
- `scripts/e2e-stack.sh`, `docker-compose.e2e.yml` — Wegwerf-Stack ohne `FISKALY_BASE_URL`, spricht also mit fiskaly.
- `e2e/support/anmelden.ts — anmelden()`, `seed.ts — resetAndSeed()`, `servicekraft.ts — settleAlleOffenenTische()`, `oeffneTisch()`, `bestellePosition()`, `kassierePosition()`, `zeigeAlleAn()`, `zeileMit()`, `tischSaldo()` — Helfer der Specs.
- `backend/api/druck/bondruck/application/escpos/formatter.go — FormatKassenbeleg()`, `FormatSammelBon()`, `FormatPositionBon()`, `FormatDirektverkaufAbholbon()`, `FormatTestbon()`, `appendNativeQRCode()`, `qrVersionForLengthM()`, `qrModuleSizeByte()` — Bons als ESC/POS.
- `.github/workflows/ci.yml — upgrade-path`, `changes`; `scripts/prod-restore.sh`, `scripts/prod-harden.sh`, `scripts/ops-smoke.sh — step_receipt_export()`, `scripts/lib.sh — wait_for_healthy()` — Serverbetrieb; Restore und Härtung führt kein Workflow aus.
- `docs/rechtsquellen/technik-spezifikationen/DSFinV-K-2.4/` — Spezifikation, `index.xml`, amtliche Beispiele; `docs/rechtsquellen/fiskaly/fiskaly-SIGN-DE-API-v2-openapi.json` — fiskaly-API.

## Open questions / Risks

Entschieden:

- **Neue Abhängigkeit.** `github.com/makiuchi-d/gozxing` v0.1.1 kommt als Test-Abhängigkeit nach `backend/go.mod` (Phase 8). Sie erzeugt und liest QR-Codes und zieht `golang.org/x/xerrors` nach.
  Ein Probelauf dekodiert Belegtexte bis 600 Byte in allen vier Modulgrößen von jotti. `rsc.io/qr` erzeugt nur und kann nichts lesen.
- **Signaturprüfung ohne Konto.** Ein Probelauf bestätigt beide öffentlichen Beispiele: das der fiskaly-API (`955002-00`, SHA-256, brainpoolP256r1, Signatur DER-kodiert) und das der DSFinV-K Anhang I (`AMA-2642`, SHA-384, brainpoolP384r1, Signatur als r‖s).
- **Ganzer Beleg.** Dass die Rücknahme aller Positionen als Aufhebung nach Tz. 4.2.2 zählt und nicht als Warenrücknahme nach Tz. 4.2.5, ist Auslegung.
  Ein neuer Export alter Kassensitzungen trägt bei solchen Stornos ebenfalls `1` und weicht von einem früher gezogenen ab.

Offen, die Empfehlung gilt bis zu Nicos Einspruch:

1. **Server-Test (Phase 11).** Entschieden: Er läuft lokal in einer Ubuntu-VM, von Hand vor jedem Release. Ein eigener Testserver bei netcup steht im Backlog.
   Die VM prüft weder öffentliches DNS noch das echte Let's Encrypt.
2. **Externer Prüfer (Phase 12).** Die Anfrage bei LINA / Gastro-MIS läuft seit 23. Dezember 2026: Preis, Testschlüssel, aktuelle API, DSFinV-K-Version.
   AmadeusVerify ist der einzige gefundene Dienst, der einen fremden Export per API mit Schlüssel prüft.
   fiskaly bietet das nicht: Seine DSFinV-K-API nimmt keinen fertigen Export an und prüft laut Leistungsbeschreibung keine steuerliche Richtigkeit.
   Sie erzeugt aber aus denselben Daten einen eigenen Export; den nutzt Phase 15.
   Passt der Preis nicht, bleiben einmalige Prüfungen im Browser: Caseware nennt kostenlos die Zahl kritischer Fehler, Fiskal-Check (Kassensysteme Nord-Ost) zusätzlich Details für 50 € netto.
   Ohne Schlüssel entfällt Phase 12, und kein Release wartet darauf.
3. **Release hängt an fremden Diensten.** Empfehlung: Fällt fiskaly TEST aus, wartet der Release. Steht Phase 12, gilt dasselbe für den Prüfdienst.
   Ein Schalter zum Überspringen ist nicht geplant.

Risiken:

- fiskaly erlaubt fünf aktive TEST-TSS. Die TSS des Wizard-Laufs trägt keine Metadaten. Stirbt dort der Runner, ist die PIN verloren und ein Platz bis zu 14 Tage belegt; danach räumt fiskaly auf.
- Echte TAR-Dateien von fiskaly hat noch niemand im Projekt gelesen. Aufbau nach `BSI-TR-03153-1.pdf` Kap. 5.2, gegen den ersten Lauf prüfen.
- Gemeinsame Engstellen mit `plan-windows-einzeldatei`: `.github/workflows/ci.yml`, `release.yml`, `Makefile`, `scripts/lib.sh`, `scripts/areas`, `e2e/package.json`, `windows/einzeldatei/go.mod`. Je Welle gehört jede Datei einer Spur.
- Mit `plan-ui-ux` Phase 2 teilt sich der Live-Lauf `tse_live_suite_integration_test.go`: Sie ändert den Aufruf von `KasseAbschliessen()`. Wer später landet, passt ihn an.

## Phase 1: Prüfer kennt Feldlängen und läuft als Befehl

**Depends on**: none

**Files**: `backend/dsfinvkpruefung/indexxml.go`, `backend/dsfinvkpruefung/csv.go`, `backend/dsfinvkpruefung/befehl.go` (neu), `backend/dsfinvkpruefung/pruefung_test.go`, `backend/dsfinvkpruefung/befehl_test.go` (neu), `backend/main.go`, `scripts/ops-smoke.sh`, `docs/compliance.md`, `docs/backlog.md`

### Context

- `index.xml` deklariert 156 von 219 Spalten mit `<MaxLength>`; die Länge zählt in Zeichen, nicht in Bytes.
- `backend/main.go — main()` lädt Konfiguration und Datenbank, bevor es den Unterbefehl liest.
- `ops-smoke.sh — step_receipt_export()` prüft nur den HTTP-Status des Exports. Der Rauchtest-Server hat keine TSE.

### What to build

- `indexSpalte` trägt `MaxLength`, `pruefeCSV()` meldet längere Felder mit der neuen Regel `csv-feldlaenge` samt Zeile, Spalte, Ist und Soll.
- `befehl.go — Befehl(args, stdin, stdout, stderr) int` (neu): `jotti dsfinvk-pruefen [-ohne-tse] <Datei|->`.
  - Ausgabe eine Zeile je Befund, am Ende die Zahl der Befunde.
  - Ende mit 0 ohne Befund, 1 mit Befund, 2 bei falschem Aufruf oder unlesbarem ZIP.
  - `-ohne-tse` lässt die Regel `tse-stammdaten-unvollstaendig` aus, für Kassen ohne eingerichtete TSE.
- `main()` verzweigt dorthin vor `config.Load()`: Der Befehl braucht weder Datenbank noch Umgebungsvariablen.
- `step_receipt_export()` schickt das ZIP per `docker compose exec -T backend jotti dsfinvk-pruefen -ohne-tse -` durch den Prüfer und bricht bei Befunden ab.
- `docs/compliance.md` §6.1 nennt Paket, Befehl und Feldlängen. Der Backlog-Eintrag zu `MaxLength` entfällt.
- `plan-windows-einzeldatei Phase 17` prüft seinen Export mit demselben Befehl: `go run . dsfinvk-pruefen -ohne-tse <Datei>` aus `backend/`.

### Acceptance criteria

- [x] Ein zu langes Feld ist ein Befund, ein genau volles mit Umlauten nicht: `cd backend && go test -count=1 -run '^TestPruefen_CSVFeldlaenge$' -v ./dsfinvkpruefung/ | grep -- '--- PASS: TestPruefen_CSVFeldlaenge '`
- [x] Der Befehl trennt befundfrei, Befund und unlesbar, mit und ohne `-ohne-tse`: `cd backend && go test -count=1 -run '^TestBefehl$' -v ./dsfinvkpruefung/ | grep -- '--- PASS: TestBefehl '`
- [x] Er läuft ohne Datenbank und Umgebung: `cd backend && go build -o /tmp/jotti-pruefer . && { env -i /tmp/jotti-pruefer dsfinvk-pruefen - </dev/null; test $? -eq 2; }`
- [x] Der Server-Rauchtest prüft den Export: `grep -q 'dsfinvk-pruefen -ohne-tse' scripts/ops-smoke.sh && make check-scripts`

## Phase 2: `BON_STORNO` und die amtlichen Beispiele

**Depends on**: 1

**Files**: `backend/api/fiskal/dsfinvk/belege.go`, `backend/api/fiskal/dsfinvk/einzelaufzeichnung.go`, `backend/api/fiskal/dsfinvk/dsfinvk.go`, `backend/api/fiskal/dsfinvk/mapper_test.go`, `backend/dsfinvkpruefung/inhalt.go`, `backend/dsfinvkpruefung/inhalt_test.go`, `docs/compliance.md`

### Context

- Ein Storno-Event nennt genau einen Ursprungsbeleg: `ZahlungID`, `VerkaufID` oder `RueckgabeID`. Ein Storno über mehrere Zahlungen erzeugt je Zahlung ein Event.
- `V_2_3_06` Beispiel 6.1 und 6.2: Einlage 250 € und Entnahme 4.200 €. `V_2_3_07` Beispiel 7: Fehlbetrag 87 €.
  Alle drei haben BON_TYP „Beleg", Steuerschlüssel 5, Brutto gleich Netto, Steuer 0, Zahlart „Bar" und die Vorgangsart `Kassenbeleg-V1`; GV_TYP ist `Geldtransit` oder `DifferenzSollIst`.
- `V_2_3_01` bis `V_2_3_05` behandeln Forderungen, Gutscheine, Anzahlungen und Privatvorgänge. Die gibt es in jotti nicht.

### What to build

- `belegAbleitung` merkt sich je Ursprungsbeleg die Mengen je `PositionID`, für Zahlung, Direktverkauf und Pfandrückgabe.
- Deckt ein Storno genau alle Mengen seines Ursprungs, trägt sein Beleg `BON_STORNO` `1`. Das gilt für `warenruecknahme()`, `direktverkaufStorno()` und `pfandrueckgabeStorno()`.
  - Teilrücknahmen bleiben `0`, auch wenn mehrere zusammen den Beleg leeren.
  - `korrektur()` und `umbuchung()` bleiben `0`: Bestellungen sind keine Belege (Tz. 4.2.3).
  - Vorzeichen, Referenz und `P_STORNO` ändern sich nicht.
- Der Prüfer leitet die Erwartung selbst ab, nur aus `lines.csv` und `references.csv`: Heben sich die Mengen je `ARTIKELTEXT` und `STK_BR` von Storno und Ursprung auf, verlangt er `1`, sonst `0`.
  Die Regel gilt nur für BON_TYP „Beleg": Korrektur und Umbuchung heben ihren Ursprung oft ganz auf und bleiben trotzdem `0`.
  Er prüft auch den positiven Storno einer Pfandrückgabe. `TestInhalt_StornoMitBonStornoKennzeichen` weicht dem neuen Tabellentest.
- Die Kommentare „BON_STORNO stays 0" und `docs/compliance.md` §6.6 beschreiben die neue Regel.
- `TestMapAmtlicheBeispiele` bildet die drei Beispiele als Events nach und vergleicht die Zeilen in `transactions.csv`, `transactions_vat.csv`, `datapayment.csv`, `lines.csv` und `transactions_tse.csv` mit den amtlichen Werten.
  Die Beispiele sind Auszüge. Verglichen wird nur, was dort gefüllt ist; Kennungen, Zeiten und TSE-Werte gibt der Test vor.

### Acceptance criteria

- [x] Ganzer Beleg `1`, Teil, Folge-Teil, Korrektur und Umbuchung `0`, je für Zahlung, Direktverkauf und Pfand: `cd backend && go test -count=1 -run '^TestMapBonStorno$' -v ./api/fiskal/dsfinvk/ | grep -- '--- PASS: TestMapBonStorno '`
- [x] Der Export trifft die amtlichen Beispiele: `cd backend && go test -count=1 -run '^TestMapAmtlicheBeispiele$' -v ./api/fiskal/dsfinvk/ | grep -- '--- PASS: TestMapAmtlicheBeispiele '`
- [x] Der Prüfer meldet ein falsches Kennzeichen in beide Richtungen: `cd backend && go test -count=1 -run '^TestInhalt_BonStorno$' -v ./dsfinvkpruefung/ | grep -- '--- PASS: TestInhalt_BonStorno '`
- [x] Die Doku nennt die Regel: `! grep -n 'bleibt in allen Fällen' docs/compliance.md && make check-repo`

## Phase 3: Signaturen kryptografisch prüfen

**Depends on**: 1

**Files**: `backend/dsfinvkpruefung/signatur.go` (neu), `backend/dsfinvkpruefung/kurven.go` (neu), `backend/dsfinvkpruefung/signatur_test.go` (neu), `backend/dsfinvkpruefung/befehl.go`, `backend/dsfinvkpruefung/befehl_test.go`

### Context

- Signiert ist die Verkettung dieser TLV-Felder, ohne äußere SEQUENCE:
  - `02` Version 2; `06` OID 0.4.0.127.0.7.3.7.1.1; `80` Text `FinishTransaction`
  - `81` Seriennummer des Clients; `82` processData; `83` processType; `85` Transaktionsnummer
  - `04` Seriennummer der TSE, also SHA-256 über den öffentlichen Schlüssel
  - `30` mit `06` OID 0.4.0.127.0.7.1.1.4.1.3 für SHA-256 oder …4.1.4 für SHA-384
  - `02` Signaturzähler; `02` Ende der Transaktion in Unix-Sekunden
- Beide öffentlichen Beispiele stehen als QR-Text in den Rechtsquellen, siehe „Open questions / Risks".

### What to build

- `PruefeSignaturQR(text string) error` (neu) prüft den QR-Text eines Vorgangs.
  - Er zerlegt drei Felder von links und acht von rechts. Der Rest ist processData, denn `Bestellung-V1` enthält selbst `;`.
  - Kurven: P-256, P-384, brainpoolP256r1 und brainpoolP384r1. Es zählt die Kurve, auf der der Schlüssel liegt.
  - Signatur DER-kodiert oder als r‖s.
- `PruefeSignaturen(archiv []byte)` (neu) prüft jede signierte Zeile in `transactions_tse.csv` nur aus dem ZIP:
  - Client-Seriennummer aus `cashregister.csv`, Schlüssel aus `tse.csv`; `TSE_SERIAL` muss der Hash des Schlüssels sein.
  - `Kassenbeleg-V1` aus `transactions_vat.csv` und `datapayment.csv`: Schlüssel 1 bis 4 in Feld 1 bis 4, Schlüssel 5 und 6 in Feld 5; eine Zahlung von 0 entfällt.
  - `Bestellung-V1` aus `lines.csv`: Zeilen `<Menge>;"<Text>";<Preis>`, getrennt mit `\r`, innere Anführungszeichen verdoppelt.
  - `SonstigerVorgang` ist aus dem ZIP nicht nachbildbar. Das Ergebnis zählt ihn als „nicht prüfbar" und nie als gültig.
- Schalter `-signaturen` am Befehl; ohne ihn bleibt das Verhalten gleich.

### Acceptance criteria

- [x] Beide amtlichen Texte sind gültig, je ein geänderter Betrag, Zähler und Schlüssel nicht; ein selbst signierter Text mit `;` in processData ist gültig: `cd backend && go test -count=1 -run '^TestPruefeSignaturQR$' -v ./dsfinvkpruefung/ | grep -- '--- PASS: TestPruefeSignaturQR '`
- [x] Ein ZIP mit den Werten des Beispiels `AMA-2642` ist gültig, mit geändertem Umsatz ein Befund: `cd backend && go test -count=1 -run '^TestPruefeSignaturen$' -v ./dsfinvkpruefung/ | grep -- '--- PASS: TestPruefeSignaturen '`
- [x] Der Befehl endet mit `-signaturen` bei einer ungültigen Signatur mit 1: `cd backend && go test -count=1 -run '^TestBefehl_Signaturen$' -v ./dsfinvkpruefung/ | grep -- '--- PASS: TestBefehl_Signaturen '`

## Phase 4: Jeder Live-Lauf baut seine TSS auf und ab

**Depends on**: none, für den Live-Lauf `.env.fiskaly-test` mit Key und Secret

**Files**: `backend/repository/tse_repo/fiskaly_setup.go`, `backend/repository/tse_repo/fiskaly_setup_test.go`, `backend/api/fiskal/setup/http/command_handler.go`, `backend/repository/tse_repo/fiskaly_testbetrieb.go` (neu), `backend/repository/tse_repo/fiskaly_testbetrieb_test.go` (neu), `backend/repository/tse_repo/fiskaly_setup_live_integration_test.go` (entfällt), `backend/repository/tse_repo/fiskaly_client_live_integration_test.go`, `backend/cmd/fiskaly-test/main.go` (neu), `backend/api/fiskal/tse_live/tse_live_suite_integration_test.go`, `scripts/test-tse-live.sh`, `.env.fiskaly-test.example`, `Makefile`, `.golangci.yml`

### Context

- fiskaly verlangt für den Schritt nach `UNINITIALIZED` mindestens 30 s Frist. Der Einrichtungs-Client läuft in Produktion mit 10 s; ein langsamer Tag bricht die Einrichtung eines Vereins ab.
- `command_handler.go — tseSetupLebenszyklusTimeout` begrenzt die ganze Einrichtung auf 15 Minuten: bis zu elf Aufrufe, je vier Versuche und 15 s Pausen.
  60 s für jeden Aufruf ergäben 47 Minuten.
- Eine TSS geht nur aus `UNINITIALIZED` oder `INITIALIZED` nach `DISABLED`, nach Anmeldung mit der Admin-PIN und mit demselben Token.
- `PUT /tss/{id}` nimmt `metadata` an, `GET /tss` liefert `metadata` und `time_creation` in Unix-Sekunden.
- Die Seriennummer der Wegwerf-Datenbank steht in `kassenidentitaet`; `dbreset — ResetDB()` lässt sie stehen.

### What to build

- Eigener Commit zuerst: Nur `PersonalisiereTSS()` wartet 60 s je Versuch, alle anderen Aufrufe bleiben bei 10 s.
  Der schlimmste Fall sind dann rund 13,5 Minuten; der Kommentar an `tseSetupLebenszyklusTimeout` nennt diese Rechnung.
- `fiskaly_testbetrieb.go` (neu, wie sein Test mit Build-Tag `integration`) ergänzt `FiskalyTSESetupClient` um:
  - Test-TSS mit Metadaten anlegen, bis `INITIALIZED` führen und einen Client mit gegebener Seriennummer registrieren; scheitert ein Schritt, deaktiviert sie sich selbst;
  - `DeaktiviereTSS(ctx, tssID, pin)`;
  - `DeaktiviereAlteTestTSS(ctx, mindestalter)`: nur mit Metadaten und älter als zwei Stunden, damit parallele Läufe überleben. `CREATED` führt es über den erneut lesbaren PUK zu Ende. Gelingt es nicht, warnt es nur.
- `backend/cmd/fiskaly-test/main.go` (neu, Build-Tag `integration`): `aufraeumen`, `anlegen <Seriennummer>`, `abbauen <TSS-ID> [PIN]`. Jeder Befehl bricht ab, wenn das Konto nicht TEST ist.
- `scripts/test-tse-live.sh`:
  - nutzt gesetzte `FISKALY_TEST_API_KEY` und `FISKALY_TEST_API_SECRET`, liest sonst `.env.fiskaly-test`;
  - räumt auf, liest die Seriennummer aus der Wegwerf-Datenbank, legt die TSS an und reicht `FISKALY_TEST_TSS_ID` und `FISKALY_TEST_CLIENT_ID` an die Tests weiter;
  - baut die TSS in der `EXIT`-Falle ab und endet mit Fehler, wenn sie danach nicht `DISABLED` ist.
- Die Beispieldatei enthält nur noch Key und Secret. `TestFiskalySetup_LiveVollerDurchlauf` entfällt samt Datei und Ausnahme in `.golangci.yml`, ebenso das Ziel `test-tse-live-setup`; Aufbau und Suite decken beide ab.
- Unter `JOTTI_TSE_LIVE=1` sind fehlende Zugangsdaten ein Fehler statt eines Skips.

### Acceptance criteria

- [x] Nur der Schritt nach `UNINITIALIZED` wartet 60 s, die übrigen 10 s: `cd backend && go test -count=1 -run '^TestFiskalySetupClient_FristReichtFuerPersonalisierung$' -v ./repository/tse_repo/ | grep -- '--- PASS: TestFiskalySetupClient_FristReichtFuerPersonalisierung '`
- [x] Aufräumen trifft nur alte TSS mit Metadaten, gegen einen lokalen HTTP-Server: `cd backend && go test -tags=integration -count=1 -run '^TestDeaktiviereAlteTestTSS$' -v ./repository/tse_repo/ | grep -- '--- PASS: TestDeaktiviereAlteTestTSS '`
- [x] Ein Lauf nur mit Key und Secret signiert und hinterlässt keine aktive TSS: `! grep -q TSS_ID .env.fiskaly-test.example && make test-tse-live`
- [x] Kein Text spricht von unlöschbaren TSS: `! git grep -n -e 'unlöschbar' -e 'undeletable' -e 'test-tse-live-setup' -- ':!docs/plans/'`

## Phase 5: Workflow `tse-live.yml` als Bedingung des Release

**Depends on**: 4, Umgebung `fiskaly-test` mit beiden Secrets

**Files**: `.github/workflows/tse-live.yml` (neu), `.github/workflows/release.yml`

### What to build

- `tse-live.yml` (neu) startet wöchentlich, von Hand und per `workflow_call`, nie bei Push oder Pull Request.
- `concurrency`-Gruppe `fiskaly-test` für den ganzen Workflow, ohne Abbruch. Job `suite`: `environment: fiskaly-test`, Zeitlimit 20 Minuten.
  Schritte wie `ci.yml — backend-integration-tests` (Checkout, Go, golang-migrate), dann `make test-tse-live`.
- Der erste Schritt bricht mit klarer Meldung ab, wenn ein Secret leer ist.
  Kommen die Secrets der Umgebung im aufgerufenen Workflow leer an, stehen beide Namen unter `on.workflow_call.secrets` mit `required: false`. `secrets: inherit` meldet zizmor.
- `release.yml` ruft ihn als Job `tse-live` auf, `release` verlangt `ci` und `tse-live`. Die zizmor-Ausnahme folgt dem Muster des Jobs `ci`.

### Acceptance criteria

- [x] Der Workflow besteht die Prüfungen und kennt keinen Pull Request: `test -f .github/workflows/tse-live.yml && ! grep -n 'pull_request' .github/workflows/tse-live.yml && make check-ci && pipx run zizmor==1.33.1 .github/workflows`
- [x] Der Probelauf des Release signiert gegen fiskaly: `lauf_gruen release.yml 'tse-live / suite'`

## Phase 6: Live-Lauf exportiert, prüft Signaturen und vergleicht mit dem TAR

**Depends on**: 2, 3, 5

**Files**: `backend/api/fiskal/tse_live/tse_live_suite_integration_test.go`, `backend/api/fiskal/tse_live/tse_live_export_integration_test.go` (neu), `backend/repository/tse_repo/fiskaly_testbetrieb.go`, `scripts/test-tse-live.sh`, `.github/workflows/tse-live.yml`, `docs/compliance.md`

### Context

- Die Suite storniert eine Zahlung ganz und einen Direktverkauf zur Hälfte. Beide Werte von `BON_STORNO` kommen also vor.
- Nach `pruefeStammdatenVollstaendigkeit()` liegen die TSS-Stammdaten in der Datenbank, die der Export braucht.
- TAR-Export: `PUT /tss/{id}/export/{export_id}`, abfragen bis `COMPLETED`, dann `GET …/file`. Abbruch bei `ERROR` und `CANCELLED`.

### What to build

Die Suite endet mit drei Untertests auf der abgeschlossenen Kassensitzung:

- **Export.** `exportApp.Export{…}.Erstellen()` wie in `TestSeedExportBefundfrei`; `PruefenBytes()` meldet nichts.
- **Signaturen.** `PruefeSignaturen()` meldet nichts und nur den Tagesabschluss als nicht prüfbar. `PruefeSignaturQR()` bestätigt jede Zeile in `tse_signaturauftraege`, auch den Tagesabschluss.
  Transaktionsnummer, Zähler, Signatur und processData stimmen zwischen Datenbank, QR-Text und CSV überein.
- **TAR.** `ExportiereTAR()` in `fiskaly_testbetrieb.go` lädt den Export der TSS. Der Test liest die Finish-Nachrichten im Nummernbereich der Kassensitzung.
  - Jede steht im ZIP, und jede signierte ZIP-Zeile steht im TAR, mit gleicher Nummer, gleichem Zähler und gleicher Signatur. Verglichen werden r und s, nicht die Kodierung.
- Ist `JOTTI_TSE_LIVE_ABLAGE` gesetzt, legt die Suite dort `export.zip`, `export.tar` und `qr.txt` ab. Der Workflow lädt genau diese drei Dateien als Artefakt `tse-live-export` hoch, 30 Tage. Sie enthalten nur Testdaten und öffentliche Schlüssel.
- `docs/compliance.md` §6.1 nennt Signaturprüfung und TAR-Vergleich als Teil des Live-Laufs.

### Acceptance criteria

- [x] Export befundfrei, jede Signatur gültig, ZIP und TAR gleich: `make test-tse-live >/tmp/tse-live.log 2>&1 && test "$(grep -cE -- '--- PASS: TestTSELiveSuite_GeschaeftsvorfaelleUndStammdaten/(Export|Signaturen|TAR) ' /tmp/tse-live.log)" -eq 3`
- [x] Der Lauf in Actions legt das Artefakt ab: `lauf_gruen release.yml 'tse-live / suite' && gh run download "$(gh run list -w release.yml -e workflow_dispatch -c "$(git rev-parse HEAD)" -L 1 --json databaseId -q '.[0].databaseId')" -n tse-live-export -D "$(mktemp -d)"`

## Phase 7: Geführte Einrichtung im Browser gegen fiskaly TEST

**Depends on**: 6

**Files**: `e2e/playwright.live.config.ts` (neu), `e2e/live/tse-einrichtung.spec.ts` (neu), `e2e/tsconfig.json`, `e2e/package.json`, `scripts/test-tse-live.sh`, `scripts/lib.sh`, `scripts/test-lib.sh`, `Makefile`, `.github/workflows/tse-live.yml`

### Context

- PUK und PIN stehen im DOM und in der Antwort von `/api/admin/tse-einrichten` (`tssId`, `puk`, `adminPin`). Der Fehler `tse_einrichtung_unvollstaendig` trägt dieselben Felder in `details`. GitHub maskiert nur hinterlegte Secrets, nicht diese beiden.
- Playwright schreibt Eingabewerte in Traces, Aufrufprotokolle und die Seitenbeschreibung einer Fehlermeldung.
- Der Seed lässt eine Kassensitzung offen, und die sperrt die Einrichtung.

### What to build

- Eigene Konfiguration `playwright.live.config.ts` (neu): `testDir: './live'`, Reporter `line`, `trace`, `screenshot` und `video` auf `'off'`, ein Worker, keine Wiederholung, `timeout` 10 Minuten. Knip kennt sie und `live/` über `e2e/package.json`.
- Die Spec geht den Weg eines Admins:
  1. `resetAndSeed()`, Tische ausgleichen und Kasse abschließen wie `kassenabschluss.mobile.spec.ts`.
  2. `/admin/tse-einrichtung`: Schlüssel eingeben, „fiskaly-Konto prüfen", „TSE einrichten". Gibt es schon eine aktive TSS im Konto, vorher „Stattdessen neue TSE anlegen".
     Auf die Antwort wartet die Spec bis zu fünf Minuten.
  3. Haken bei „Ich habe Admin-PUK und Admin-PIN sicher verwahrt.", „Verbindung testen & abschließen", dann „Fertig". Erst danach folgt der nächste Schritt, damit kein Fehlerbild die Ergebnisseite trifft.
  4. Kassensitzung eröffnen, bestellen, kassieren, auf die Signaturen warten, Kasse abschließen, Export herunterladen.
  5. Das ZIP im E2E-Stack prüfen, Ende mit 0: `docker compose -p <E2E_STACK_PROJECT> -f docker-compose.e2e.yml exec -T backend jotti dsfinvk-pruefen -signaturen -`.
- Schutz der Geheimnisse:
  - Ein Listener schreibt `tssId`, PUK und PIN aus der Antwort, auch aus `details`, in die Datei aus `JOTTI_TSE_GEHEIMNISSE`, Rechte 0600, noch vor jeder Prüfung.
  - Die Spec vergleicht Geheimnisse nur als Wahrheitswert, nie mit `toHaveText()`.
  - `scripts/test-tse-live.sh wizard` startet den Stack über `e2e-stack.sh` mit eigenem Port und Projektnamen. Ausgabe und Playwright-Ordner landen in einem `mktemp -d`, das die `EXIT`-Falle löscht.
  - Das Skript gibt die Ausgabe erst nach dem Lauf aus, durch `lib.sh — schwaerze()` (neu). Sie ersetzt API-Key, Secret, PUK und PIN durch `***`. Hat sie etwas ersetzt, endet der Lauf mit Fehler.
  - Der Workflow lädt aus diesem Job nichts hoch.
- Die `EXIT`-Falle deaktiviert die TSS mit der PIN aus der Datei, auch nach einem Fehlschlag.
- `make test-tse-wizard`, eingetragen in `CLASS_developer`, und der Job `wizard` in `tse-live.yml`, nach `suite` und in derselben Umgebung.

### Acceptance criteria

- [ ] Einrichtung, Verkauf und Export laufen gegen fiskaly TEST: `make test-tse-wizard`
- [ ] Die Schwärzung ersetzt jeden Wert, auch mitten in der Zeile und mit Sonderzeichen: `grep -q schwaerze scripts/test-lib.sh && make check-scripts`
- [ ] Die Konfiguration zeichnet nichts auf: `test "$(grep -cE "(trace|screenshot|video): 'off'" e2e/playwright.live.config.ts)" -eq 3 && make check-e2e`
- [ ] Der Lauf in Actions ist grün: `lauf_gruen release.yml 'tse-live / wizard'`

## Phase 8: Bons als Bild prüfen, QR-Code lesen

**Depends on**: none

**Files**: `backend/api/druck/bondruck/application/escpos/escpostest/` (neu), `backend/api/druck/bondruck/application/escpos/testdata/` (neu), `backend/api/druck/bondruck/application/escpos/formatter.go`, `docs/compliance.md`, `backend/api/druck/bondruck/application/escpos/formatter_test.go`, `backend/api/druck/bondruck/application/escpos/formatter_kassenbeleg_test.go`, `backend/api/druck/bondruck/application/escpos/formatter_internal_test.go`, `backend/go.mod`, `backend/go.sum`, `go.work.sum`, `windows/einzeldatei/go.mod`, `windows/einzeldatei/go.sum`

### Context

- jotti sendet den Text des QR-Codes; der Drucker zeichnet ihn. `qrVersionForLengthM()` und `qrModuleSizeByte()` schätzen die Größe selbst, 576 Punkte sind die Druckbreite.
- Zwei Angaben des Kassenbelegs sind breiter als 48 Zeichen, der Drucker trennt sie mitten im Wort: die Zeilen der Steueraufteilung (60 bis 72) und die TSE-Seriennummer (84).
- `escpos/constants.go` zählt alle Befehle auf, die jotti sendet. `backend/domain/tse/tsetest` ist das Vorbild für ein Testpaket.

### What to build

- Paket `escpostest` (neu), nur von Tests importiert. Es liest einen Bon Befehl für Befehl und scheitert bei jedem Befehl, den es nicht kennt.
  - Text wird ein Raster mit 48 Spalten: Ausrichtung, doppelte Breite und CP437 aufgelöst, Fett und doppelte Höhe als Marke am Zeilenanfang.
  - Der QR-Befehl wird ein Schwarzweißbild in der gesendeten Modulgröße, zentriert auf 576 Punkten, mit vier Modulen Rand. Passt es nicht, scheitert der Test.
  - Eine Zeile über 48 Spalten lässt den Test scheitern.
- `writeSteuermatrix()` druckt je Steuersatz zwei Zeilen: „A (19 %): Brutto 7,00 EUR", darunter eingerückt „Netto 5,88 EUR, Steuer 1,12 EUR". Die Seriennummer bricht um wie die Signatur. Der Musterbeleg in `docs/compliance.md` zieht mit.
- Raster je Bon als Textdatei in `testdata/`, neu geschrieben mit `-update`: Kassenbeleg, Stornobeleg, Beleg mit Ausfallvermerk, Sammelbon, Positionsbon, Abholbon, Testbon.
  Ein Bild mit gerendertem Text entfällt: Es bräuchte eine Schrift und wäre im Diff nicht lesbar.
- Der QR-Code des Kassenbelegs wird aus dem Bild gelesen und mit dem gesendeten Text verglichen: amtliches Beispiel, 505 und 600 Byte.
- `qrVersionForLengthM()` stimmt für jede Länge bis 600 Byte mit dem Encoder von gozxing überein; der Test ersetzt `TestQRVersionForLengthM_KnownCapacities`.
- Tests, die nur ein Vorkommen im Bon prüfen und die ein Raster abdeckt, entfallen. Fuzz-Test und Zeichensatz-Tests bleiben.

### Acceptance criteria

- [x] Jede Bonart entspricht ihrem Raster: `cd backend && go test -count=1 -run '^TestBons_Textraster$' -v ./api/druck/bondruck/application/escpos/ | grep -- '--- PASS: TestBons_Textraster '`
- [x] Der gelesene QR-Code ist der gesendete Text: `cd backend && go test -count=1 -run '^TestKassenbeleg_QRCodeLesbar$' -v ./api/druck/bondruck/application/escpos/ | grep -- '--- PASS: TestKassenbeleg_QRCodeLesbar '`
- [x] Ein unbekannter Befehl fällt auf: `cd backend && go test -count=1 -run '^TestLies_UnbekannterBefehl$' -v ./api/druck/bondruck/application/escpos/escpostest/ | grep -- '--- PASS: TestLies_UnbekannterBefehl '`
- [x] Eine zu breite Zeile fällt auf: `cd backend && go test -count=1 -run '^TestLies_ZuBreiteZeile$' -v ./api/druck/bondruck/application/escpos/escpostest/ | grep -- '--- PASS: TestLies_ZuBreiteZeile '`
- [x] Die Abhängigkeit steckt nicht im Programm: `cd backend && grep -q makiuchi-d/gozxing go.mod && ! go list -deps . | grep gozxing`

## Phase 9: Zwei Handys am selben Tisch

**Depends on**: none

**Files**: `e2e/tests/tischservice-zwei-geraete.mobile.spec.ts` (neu)

### Context

- `parallelzugriff_integration_test.go` deckt das Rennen im Backend ab. Ungeprüft ist, was ein Handy mit veraltetem Tischstand zeigt.
- `frontend/src/lib/errorMessages.ts — position_nicht_bezahlbar` ist die Meldung dafür. Ändert `plan-ui-ux.md` sie, folgt die Spec.

### What to build

Zwei Browser-Kontexte im Viewport des Projekts, einer als `service`, einer als `serviceleitung`, beide an „Tisch 13":

- Beide bestellen nacheinander, ohne neu zu laden. Nach dem Neuladen zeigen beide dieselbe Summe.
- Beide wählen dieselbe Position; das Handy, das sie nicht bestellt hat, klappt vorher mit `zeigeAlleAn()` „Von anderen" auf. Das erste Handy kassiert, das zweite bestätigt danach seinen offenen Drawer.
  Es zeigt „Mindestens eine Position ist nicht mehr bezahlbar", der Saldo ist nach dem Neuladen 0,00 €, und die Historie enthält genau eine Zahlung.

### Acceptance criteria

- [x] Beide Abläufe sind grün: `./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test tischservice-zwei-geraete`

## Phase 10: Restore und Härtung laufen in der CI

**Depends on**: none

**Files**: `.github/workflows/ci.yml`, `scripts/areas`, `scripts/test-prod-harden.sh` (neu), `database/migrations/README.md`

### Context

- `upgrade-path` spielt den Dump mit einer eigenen psql-Zeile zurück. `prod-restore.sh` braucht Postgres aus `docker-compose.prod.yml` und eine `.env`; die Rückfrage liest es von stdin.
- `docker-compose.prod.yml` baut keine Images, sondern zieht `ghcr.io/nicograef/jotti-*:${JOTTI_VERSION}`. Lokal so getaggte Images nutzt es ohne Abruf.
- Der GitHub-Runner ist ein Ubuntu mit systemd und sudo.

### What to build

- `upgrade-path` läuft vollständig auf `docker-compose.prod.yml` statt auf einem Service-Container:
  1. `make init`, `JOTTI_DOMAIN` und `JOTTI_VERSION` der Vorversion in `.env`; Postgres starten, migrieren, seeden.
  2. `prod-backup.sh`; Schema-Version und Event-Zahl merken.
  3. Migrate- und Backend-Image des Checkouts bauen und mit einem Kandidaten-Tag versehen, `JOTTI_VERSION` umstellen, `up -d backend`, `wait_for_healthy jotti-backend`.
  4. `echo yes | ./scripts/prod-restore.sh --no-start` mit dem Dump der Vorversion; Schema-Version und Event-Zahl stimmen wieder.
  5. `JOTTI_VERSION` zurück auf die Vorversion: Deren Backend wird auf den alten Daten gesund, danach gelingt das Update erneut.
  6. `prod-backup.sh` und `prod-backup-verify.sh` auf den aktualisierten Daten.
- Job `prod-harden` (neu) führt `scripts/test-prod-harden.sh` (neu) aus. Das Skript verweigert den Lauf außerhalb von `CI=true`, denn es ändert den Rechner.
  - Es legt einen Benutzer in der Gruppe `sudo` mit SSH-Schlüssel an und startet `prod-harden.sh` zweimal mit `yes`.
  - Danach gelingt die Anmeldung mit Schlüssel, `root` und Passwort scheitern, und `ufw status` zeigt nur SSH, 80 und 443.
  - Ohne einen solchen Benutzer bricht `prod-harden.sh` ab und ändert nichts.
- `changes` gibt den Bereich `scripts` aus; `prod-harden` hängt daran. Die Zeile `database` in `scripts/areas` nennt auch `prod-backup.sh` und `prod-restore.sh`.
- `database/migrations/README.md`, Abschnitt „Vorversion und Restore-Drill", beschreibt den Ablauf mit den Skripten.

### Acceptance criteria

- [x] Update, Rückweg und Wiederholung laufen über die Betreiber-Skripte: `grep -q 'prod-restore.sh --no-start' .github/workflows/ci.yml && lauf_gruen ci.yml upgrade-path`
- [x] Die Härtung hält auf einem echten Ubuntu: `lauf_gruen ci.yml prod-harden`
- [x] Eine Änderung am Restore-Skript startet den Job: `grep -E '^database ' scripts/areas | grep -q 'scripts/prod-restore.sh' && make check-ci check-scripts`

## Phase 11: Rauchtest auf einem frischen Server in der VM

**Depends on**: 1

**Files**: `scripts/server-vm.sh` (neu), `Makefile`, `reverse-proxy/main.go`, `reverse-proxy/main_test.go`, `reverse-proxy/caddyconf/caddyfile.go`, `reverse-proxy/caddyconf/caddyfile_test.go`, `docker-compose.prod.yml`, `.env.example`

### Context

- Der Linux-Rechner hat KVM. `prod-init.sh` braucht eine Domain und ein Zertifikat; Let's Encrypt erreicht die VM nicht.
- Pebble ist der ACME-Testserver von Let's Encrypt. Der Proxy kennt bisher nur die echte CA und mit `PROXY_LE_STAGING` deren Testumgebung.
- `<IP mit Bindestrichen>.sslip.io` löst ohne eigenes DNS auf die IP auf, auch auf eine private.
- `ops-smoke.sh` ruft curl ohne `-k` auf. `CURL_CA_BUNDLE` mit System-CAs plus Pebble-Root lässt es der Test-CA trauen.
- `ops-smoke.sh release` setzt `JOTTI_VERSION` nur für seinen Lauf und stellt den alten Wert wieder her. Ist er leer, bricht `ops` danach ab.
- Die veröffentlichten Images gibt es nur für x86-64.

### What to build

- Der Proxy liest `PROXY_ACME_CA` (Verzeichnis-URL) und `PROXY_ACME_CA_ROOT` (PEM-Datei) und schreibt sie als `acme_ca` und `acme_ca_root` in den Public-Mode.
  Beide leer heißt wie heute Let's Encrypt. `docker-compose.prod.yml` reicht sie durch, `.env.example` nennt sie als reine Testwerte. Neuer Test `TestPublicMode_EigeneCA`.
- `scripts/server-vm.sh <Version|lokal>` (neu) und `make server-vm-test VERSION=<Version|lokal>`:
  1. Eine Ubuntu-LTS-VM aus dem Cloud-Image starten, über den Container `qemux/qemu` (MIT, per Digest gepinnt), mit Einweg-Schlüssel und einem Benutzer mit sudo.
     Das Cloud-Image liegt mit geprüfter SHA-256 in `~/.cache/jotti-server-vm`; jeder Lauf nutzt eine frische Kopie. Ports lauschen nur auf `127.0.0.1`.
  2. Docker nach `docs/leitfaden/self-hosting.md` installieren, dazu `make` und `bind9-dnsutils`. Pebble als Container in der VM starten.
  3. Projektdateien des Tags übertragen, auch `ops-smoke.sh`. `lokal` baut die Images aus dem Arbeitsstand und lädt sie in die VM. Dann `make init`.
     In `.env` stehen `JOTTI_DOMAIN`, `LETSENCRYPT_EMAIL`, `JOTTI_VERSION`, `PROXY_ACME_CA` und `PROXY_ACME_CA_ROOT`.
  4. `ops-smoke.sh release <Version>`, dann `ops-smoke.sh ops`, jeweils mit demselben `ADMIN_PASSWORD`.
  5. `prod-restore.sh` mit dem neuesten Dump, danach antwortet `/api/health`.
  6. `prod-harden.sh`; von außen gelingt die Anmeldung mit Schlüssel, `root` scheitert, HTTPS antwortet noch.
  7. Die `EXIT`-Falle entfernt Container und Kopie, auch nach einem Fehlschlag. Die letzte Zeile nennt `server-vm: ok <Version>`.
- Versionen vor v0.20.0 kennen `PROXY_ACME_CA` nicht; das Skript weist sie mit einem Satz ab.

### Acceptance criteria

- [x] Der Proxy nutzt die eigene CA nur, wenn sie gesetzt ist: `cd reverse-proxy && go test -count=1 -run '^TestPublicMode_EigeneCA$' -v ./caddyconf/ | grep -- '--- PASS: TestPublicMode_EigeneCA '`
- [x] Der Arbeitsstand besteht auf einem frischen Server: `make server-vm-test VERSION=lokal`
- [x] Skripte, Proxy und Compose-Dateien bestehen ihre Prüfungen: `make check-scripts check-ci check-repo`

## Phase 12: Externer Prüfer

**Depends on**: 6, 7, Umgebung `dsfinvk-pruefer` mit `AMADEUSVERIFY_API_KEY`

**Files**: `scripts/dsfinvk-extern-pruefen.sh` (neu), `.github/workflows/tse-live.yml`, `docs/compliance.md`

### Context

- `POST https://amadeusverify.de/verify/api/dsfinvk` und `/tar` nehmen die Datei im Feld `archive`, `/qrcode` nimmt den QR-Text. Kopfzeile `authorization: bearer <Key>`; ein TAR darf 5 MB groß sein.
- `/addtse` meldet eine neue TSS an, und jeder Lauf hat eine neue. Die Dokumentation stammt von 2022; Felder und Antworten vor dem Bau gegen einen echten Aufruf prüfen.
- Für eine TEST-TSS sind zwei Meldungen normal: 203 (keine PKI kennt die Seriennummer) und 204 (falsches Root-Zertifikat).

### What to build

- `scripts/dsfinvk-extern-pruefen.sh <Ordner>` (neu) schickt `export.zip`, `export.tar` und die Zeilen aus `qr.txt` an den Dienst.
  - Bestanden ist nur „Signatur gültig" ohne andere Meldung als 203 und 204. Jede unbekannte Antwort ist ein Fehler.
  - Ende mit 0 bei bestanden, 1 bei abgelehnt, 2 bei fehlender Datei, fehlendem oder falschem Schlüssel und unerreichbarem Dienst.
  - Der Schlüssel geht über eine Datei an curl, nie über die Befehlszeile. Es gehen nur Testdaten hinaus.
- Job `extern` in `tse-live.yml` läuft nach `suite`, lädt das Artefakt `tse-live-export` und nutzt nur die Umgebung `dsfinvk-pruefer`. So sieht er die fiskaly-Secrets nicht.
- `docs/compliance.md` §6.1 nennt den Dienst.

### Acceptance criteria

- [ ] Der Dienst bestätigt Export, TAR und QR-Texte: `lauf_gruen release.yml 'tse-live / extern'`
- [ ] Der Dienst lehnt verfälschte Dateien ab, mit dem Schlüssel in der Umgebung: `d="$(mktemp -d)" && for f in export.zip export.tar qr.txt; do printf 'kein Export' >"$d/$f"; done && { ./scripts/dsfinvk-extern-pruefen.sh "$d"; test $? -eq 1; }`

## Phase 13: Druckerflotte im Emulator

**Depends on**: 8, `plan-windows-einzeldatei` Phase 9

**Files**: `windows/relay/transport/druckertest/` (neu), `windows/relay/transport/drucker_test.go` (neu), `backend/api/druck/bondruck/application/escpos/profile_test.go` (neu), `backend/api/druck/bondruck/application/escpos/testdata/profile/` (neu), `backend/api/druck/bondruck/application/escpos/formatter.go`, `scripts/druck-emulator.sh` (neu), `.github/workflows/ci.yml`, `docs/leitfaden/installation.md`

### Context

- `windows/relay/main_test.go — TestDruckeUeber` spielt den Drucker über `net.Pipe`. Kein Test druckt über TCP, vom Auftrag bis zur Rückmeldung.
- `escpos/formatter.go — lineWidth` ist fest 48 Zeichen. Drucker mit 42 oder 32 Zeichen je Zeile brechen den Bon um.
- PC437 kennt kein Eurozeichen; `printable()` schreibt „EUR". Die Umlaute liegen in PC437 und PC858 auf denselben Bytes.
- Herstellerdoku: Epson „ESC/POS Command Reference" (`DLE EOT`, `ESC t`, `GS ( k`, `GS V`). Epson verbietet das Speichern, deshalb nur verlinken.

### What to build

Störungen, in Go und bei jedem Push:

- Paket `druckertest` (neu): ein Drucker auf `127.0.0.1:0` mit einstellbarem Verhalten und kleinem Lesepuffer.
  Fälle: bereit, Papier fast leer, Papier leer, Deckel offen, offline, antwortet nie, verstummt, hängt mitten im Bon, langsam, lehnt die Verbindung ab, bricht sie ab.
  Statusbytes prüft und erzeugt es bitweise nach der Epson-Doku.
- `TestDruckerflotte` (neu) lässt `transport.Run()` gegen ein nachgestelltes Backend und diesen Drucker laufen.
  Je Fall steht fest, was die Kasse gemeldet bekommt und dass kein Bon doppelt oder halb als gedruckt gilt.

Geräteprofile, in Go und bei jedem Push:

- `testdata/profile/` hält gekürzte Profile aus `receipt-print-hq/escpos-printer-db`, gepinnt auf einen Commit, mit Quellenangabe (CC BY 4.0):
  Epson TM-T20II mit 48 und 42 Zeichen, TM-T20III, TM-T88V, TM-m30III, Munbyn ITPP047, Netum 80-V-UL, Xprinter XP-Q80K, Star TSP600.
  TM-T20IV und Sam4s Hcube fehlen dort. Ihre Werte kommen aus der Herstellerdoku, mit Link je Wert.
- `TestBons_Geraeteprofile` (neu) druckt jede Bonart gegen jedes Profil und prüft:
  - Seite 0 ist in jedem Profil PC437, und jeder gesendete Text liest sich mit der Tabelle des Profils richtig.
  - Keine Zeile ist breiter als das Papier, auch nicht in doppelter Breite; der QR-Code passt in die Druckbreite.
  - Das Profil kennt jeden gesendeten Befehl, auch Schnitt und QR-Code.
- Bricht der Bon bei 42 Zeichen um, bekommt der Bondrucker keine neue Einstellung: `lineWidth` sinkt auf 42, wenn alle Bonarten damit lesbar bleiben.
  58-mm-Drucker bleiben ausgeschlossen; der Leitfaden nennt 80 mm als Voraussetzung.

Zweite Meinung, als eigener CI-Job:

- `scripts/druck-emulator.sh` (neu) startet `yoandryrf/escpos-printer-simulator` (MIT, auf Commit gepinnt) in einem Container ohne Netzzugang und ohne Secrets.
  Das echte Relay druckt jede Bonart hinein; der Job liest den QR-Code aus dem PNG, vergleicht ihn mit dem Beleg und hebt alle PNGs als Artefakt auf.
- Der Simulator ist jung. Fällt er aus, ersetzt ihn `macchie/escpos-virtual-printer`. Der Job blockiert keinen Release; die Go-Tests tun es.
- `escpresso` eignet sich nur zum Ansehen am eigenen Rechner: Es braucht ein Fenster und meldet immer „bereit".

Abgleich mit den Vorgaben:

- `TestKassenbeleg_Pflichtangaben` (neu) führt jede Angabe aus § 6 KassenSichV als eigene Zeile mit Nummer und Text der Norm und sucht sie im Textraster aus Phase 8.
  Er ersetzt `TestFormatKassenbeleg_ContainsPflichtfelder` und `TestFormatKassenbeleg_WithTSE_ContainsTSEPflichtfelder`.

### Acceptance criteria

- [x] Jede Störung kommt richtig in der Kasse an, elf Fälle: `cd windows/relay && go test -count=1 -run '^TestDruckerflotte$' -v ./transport/ | grep -c -- '--- PASS: TestDruckerflotte/' | grep -x 11`
- [x] Jede Bonart passt auf jedes Profil, auch mit 42 Zeichen: `cd backend && go test -count=1 -run '^TestBons_Geraeteprofile$' -v ./api/druck/bondruck/application/escpos/ | grep -- '--- PASS: TestBons_Geraeteprofile '`
- [x] Der Kassenbeleg trägt jede Pflichtangabe: `cd backend && go test -count=1 -run '^TestKassenbeleg_Pflichtangaben$' -v ./api/druck/bondruck/application/escpos/ | grep -- '--- PASS: TestKassenbeleg_Pflichtangaben '`
- [x] Der fremde Emulator druckt alle Bonarten mit lesbarem QR-Code: `./scripts/druck-emulator.sh`
- [x] Relay, Skripte und Workflows bestehen ihre Gates: `make check-relay check-scripts check-ci`

## Phase 14: TSE-Tabellen gegen Löschen sichern

**Depends on**: none

**Files**: `database/migrations/20_tse_tabellen_schutz.up.sql` (neu), `backend/repository/repotest/dbreset/dbreset.go`, `backend/repository/tse_repo/`, `docs/handbuch.md`, `docs/language.md`

### Context

- `tse_signaturauftraege` und `tse_stoerungen` unterliegen der Aufbewahrungspflicht. Kein Code löscht dort, aber kein Trigger verhindert es.
- `15_tse_stammdaten_je_tss.up.sql` schützt seine Tabelle mit `no_delete` und `no_truncate` über `prevent_table_mutation()`.
- `backend/repository/repotest/dbreset/dbreset.go` leert beide Tabellen in Tests mit `DELETE`.

### What to build

- Additive Migration mit der nächsten freien Nummer: je Tabelle ein `no_delete`- und ein `no_truncate`-Trigger wie in Migration 15. `UPDATE` bleibt erlaubt, der Worker braucht es.
- `dbreset` schaltet die Trigger beim Leeren so ab wie für die schon geschützten Tabellen.
- Handbuch und `docs/language.md` nennen den Schutz statt „kein Trigger".

### Acceptance criteria

- [x] Löschen und Leeren scheitern auf beiden Tabellen: `TEST_PG_CONTAINER=jotti-pg-qa TEST_PG_PORT=5461 TEST_RUN='^TestTSETabellen_KeinLoeschen$' make check-integration | grep -- '--- PASS: TestTSETabellen_KeinLoeschen '`
- [x] Alle Integrationstests bleiben grün: `TEST_PG_CONTAINER=jotti-pg-qa TEST_PG_PORT=5461 make check-integration`

## Phase 15: Gegenprobe mit dem Export von fiskaly

**Depends on**: 6

**Files**: `backend/api/fiskal/tse_live/tse_live_gegenprobe_integration_test.go` (neu), `backend/repository/tse_repo/fiskaly_dsfinvk_testbetrieb.go` (neu), `scripts/test-tse-live.sh`, `docs/compliance.md`

### Context

- DSFINVK DE erzeugt aus eingereichten Kassenabschlüssen einen eigenen DSFinV-K-Export. In der TEST-Umgebung ist das kostenlos. Spezifikation: `https://workspace.fiskaly.com/specs/spec-dsfinvk.json`, Basis-URL `https://dsfinvk.fiskaly.com/api/v1`.
- Ablauf: `PUT /cash_registers/{client_id}`, `PUT /cash_point_closings/{closing_id}` bis `COMPLETED`, `GET …/reports`, `PUT /exports/{export_id}` bis `COMPLETED`, dann `GET …/download`.
- Beim Einreichen prüft fiskaly Schema und Stammdaten, danach im Hintergrund. Eine Prüfung von Summen ist nicht dokumentiert.
- Die Gegenprobe findet Fehler in Spaltenformat, Feldnamen, Schlüsseln und Summen des eigenen Exports. Eine falsche Zuordnung von Geschäftsvorfall oder Steuersatz findet sie nicht, denn beide Wege bekommen sie von jotti.
- Vor dem Bau mit einem Aufruf prüfen: Der Schlüssel aus Phase 4 meldet sich auch an `POST /auth` dieser API an.

### What to build

- `fiskaly_dsfinvk_testbetrieb.go` mit Build-Tag `integration`: Anmelden, Kasse und Abschluss einreichen, Export laden. Das Programm selbst nutzt die API nie.
- Die Live-Suite bekommt den Untertest `Gegenprobe`. Er baut den Abschluss aus der Kassensitzung in der Datenbank, nicht aus dem eigenen ZIP; sonst vergliche er den Export mit sich selbst.
- `ERROR` bricht mit dem Grund ab. Jeder Eintrag vom Typ `WARNING` aus `/reports` ist ein Fehler, bis ihn eine begründete Liste im Test ausnimmt.
- Verglichen werden je Beleg Zeilen und Werte aus `transactions.csv`, `transactions_vat.csv`, `datapayment.csv` und `lines.csv`, dazu die Summen aus `businesscases.csv` und `payment.csv`.
  Zahlen vergleicht der Test als Cent-Beträge. Kennungen, die jedes System selbst vergibt, nimmt er aus.
- `docs/compliance.md` §6.1 nennt die Gegenprobe und ihre Grenze.

### Acceptance criteria

- [ ] fiskaly nimmt den Abschluss an, und beide Exporte stimmen überein: `make test-tse-live >/tmp/tse-live.log 2>&1 && grep -qE -- '--- PASS: TestTSELiveSuite_GeschaeftsvorfaelleUndStammdaten/Gegenprobe ' /tmp/tse-live.log`
- [ ] Die API kommt im Programm nicht vor: `! grep -rln 'dsfinvk.fiskaly.com' backend --include='*.go' | xargs -r grep -L '^//go:build integration' | grep .`
- [ ] Der Lauf in Actions ist grün: `lauf_gruen release.yml 'tse-live / suite'`
