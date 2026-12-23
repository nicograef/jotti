# Plan: UI und UX

> Source PRD: n/a

## Goal

Ehrenamtliche bedienen jotti am Festtag ohne Einweisung und verlieren dabei weder Geld noch eine Eingabe.

- Der Kassenabschluss verlangt eine Zählung und lässt sich nach jeder Geldbewegung zu Ende führen.
- Ein schlechtes WLAN kostet keinen Bestellkorb und bucht nichts doppelt.
- Tische, Bestellen und Kassieren brauchen weniger und größere Tipps.
- Ein neuer Admin sieht nach dem ersten Login, was bis zum ersten Verkauf fehlt.

Phasen 1 bis 4 sichern Geld und Zugang und kommen zuerst. Alle Phasen gehören in v0.20.0.

Reihenfolge nach `Depends on`, drei Spuren nach Phase 2:

- Verwaltung: 3 → 14, danach frei für 9.
- Service: 4 → 5 → 6 → 7 → 8 → 9 → 11 → 12 → 16 → 17. Phase 10 läuft nach 7 neben 8 und 9.
- Einzeln: 13 nach 3 und 4, 15 jederzeit vor 17.

## Architectural decisions

- **Gestaltung bleibt.** Farbtoken, Dock, Stepper und Farbbedeutung ändern sich nicht. Grün ist umkehrbar, Gelb endgültige Routine, Rot löscht.
- **Keine Migration, keine Event-Änderung.** Schema und Event-JSON bleiben, wie sie sind. Die Tabelle `tisch_favoriten` bleibt ungenutzt stehen.
- **Zweiter Kassensturz statt Sackgasse.** Eine Kassensitzung darf mehrere `kassensturz-durchgefuehrt:v1` tragen, der letzte gilt.
  Jede Differenz bekommt ihr eigenes `differenz-soll-ist-gebucht:v1`. `GetKassenbestand`, der DSFinV-K-Export und `ComputeAbschlussSummen()` rechnen damit schon heute richtig.
- **Der Vorgang geht vor.** Kein Service-Bildschirm entfernt, woran der Helfer arbeitet. Meldungen nennen Ursache und nächsten Schritt.
- **„Es wird nicht doppelt gebucht" steht nur an Service-Buchungen.** Sie tragen Idempotenz-Schlüssel, Admin-Aktionen nicht.
- **Zeitlimit nur im Service.** Anfragen an `service/` und `serviceleitung/` enden nach 10 s. Admin-Aufrufe wie TSE-Einrichtung und Export haben kein Limit.
- **Offener Vorgang im `sessionStorage`.** Er ist Client-Zustand eines Vorgangs, keine zweite Quelle für Serverdaten. Der Schlüssel trägt die Benutzer-ID.
- **Bestehende Zeilen behalten ihren Status.** Nur neue Helfer, Tische und Varianten starten aktiv.
- **Eine Schrift.** App-Texte und Überschriften nutzen Inter; Space Grotesk entfällt. Eine neue Abhängigkeit braucht der Plan nicht.
- **Wortwahl.** Die Oberfläche sagt „Kassentag" und „Einmalpasswort". Code, API und Rechtstexte behalten „Kassensitzung".
- **Regressionsschutz.** Vor jedem Commit läuft `make check`, bei Backend-Änderungen auch `TEST_PG_CONTAINER=jotti-pg-uiux TEST_PG_PORT=5462 make check-integration`.
  Ändert eine Phase sichtbaren Text, laufen alle E2E-Specs aus ihrer Files-Zeile; `scripts/check-ui-labels.sh` prüft die Zitate im Leitfaden.
  Laufen zwei Spuren zugleich, setzt jede eigene Werte für `E2E_STACK_PORT`, `E2E_STACK_PROJECT`, `TEST_PG_CONTAINER` und `TEST_PG_PORT`.
  Bei gleichen Namen baut die eine Spur der anderen den Stack ab.
- **Kriterien mit Vitest.** Vitest endet auch ohne Treffer mit 0. Deshalb sucht `grep` den grünen Testtitel, den die Phase neu anlegt.

## Inventory

- `backend/api/kasse/kassenfuehrung/application/command.go — KasseAbschliessen(), ermittleAbschlussBestand(), findeVorhandenenKassensturz()` — Ablauf und Wiederanlauf des Abschlusses.
- `backend/api/kasse/kassenfuehrung/application/kassenabschluss_gate.go — checkSignaturGate()` — zählt offene und gescheiterte Signaturen.
- `backend/sqlc/queries/reporting.sql — GetKassensitzungMetadaten` — Kassensturz-Differenz im Tagesbericht.
- `frontend/src/admin/kasse/KasseAbschliessenSection.tsx` — Zählfeld, Vergleich, Rückfrage.
- `frontend/src/lib/Backend.ts — Backend.request(), throwIfNotOk()` — jeder API-Aufruf; heute ohne Zeitlimit.
- `frontend/src/hooks/use-action-submit.ts — useActionSubmit()` — Absenden mit Fehler-Toast.
- `frontend/src/lib/errorMessages.ts — getActionErrorMessage()` — Texte je Fehlercode.
- `frontend/src/lib/queryClient.ts — createQueryClient(), sollWiederholen()` — Wiederholungen und globaler Fehler-Toast.
- `frontend/src/hooks/use-vorgang.ts — useVorgang()`, `use-mengen.ts — useMengen()` — Auswahl, Kommentare und Idempotenz-Schlüssel.
- `frontend/src/service/table/TablePage.tsx`, `TableSelectionPage.tsx`, `ZahlungTab.tsx` — Tischseite, Tischauswahl, Kassieren.
- `frontend/src/service/kassieren/KassierAbschluss.tsx` — Zahlungsblatt für Tisch und Direktverkauf.
- `backend/domain/kasse/offene_arbeit.go — AnzahlEigeneOffenePositionen()` — eigene offene Positionen je Tisch.
- `e2e/support/servicekraft.ts`, `viewport.ts`, `kasse.ts` — Helfer, an denen fast jede Spec hängt.
- `e2e/website/screenshots.mjs` — wartet auf sichtbare Texte der App. Die Bilder selbst gehören `plan-website`.

## Open questions / Risks

Entschieden:

- **Neustart des Abschlusses.** Ein zweiter Kassensturz braucht keine neue Event-Version. Eindeutig ist nur `(subject, version)`, und alle Leser vertragen mehrere.
- **Schwelle für große Differenz.** Ab 20,00 € färbt die Rückfrage die Differenz rot und rät zum Nachzählen. Der Abschluss bleibt möglich.
- **Kein Löschen beim Abmelden.** Der gespeicherte Vorgang trägt die Benutzer-ID und verfällt nach 12 Stunden. Ein anderer Helfer sieht ihn nie.
- **Der Code in der Adresse steht im Fragment.** `/set-password#benutzer=…&code=…` erreicht keinen Server und kein Log.

Offen, die Empfehlung gilt bis zu Nicos Einspruch:

1. **Sterne an Tischen (Phase 9).** Empfehlung: entfernen. Alle aktiven Tische stehen in einem Raster, eigene offene zuerst.
   Bei Einspruch bleiben Sterne und „Alle Tische"; Phase 9 zeigt dann nur eigene offene Tische von selbst an.
2. **Kommentar an Tisch-Zahlungen (Phase 10).** Empfehlung: Feld entfernen. Das Event-Feld bleibt optional, alte Kommentare bleiben in der Historie sichtbar.
   Im Direktverkauf bleibt das Feld, weil der Abholbon den Kommentar druckt.
3. **Dauer einer Anmeldung (Phase 4).** Empfehlung: 24 statt 12 Stunden. Ein verlorenes Handy sperrt weiter der Passwort-Reset.
4. **`GetEigeneUebersicht` im Barrierestatus.** Empfehlung: Nullen hinnehmen. Phase 8 erklärt den Zustand auf dem Bildschirm und streicht den Backlog-Punkt.

Risiken:

- Specs wählen über sichtbaren Text. Parallele Arbeit an `e2e/support/servicekraft.ts` kollidiert mit `plan-qa-automatisierung` Phase 9.
  Phase 11 entfernt `zeigeAlleAn()`; wer später landet, passt die andere Spec an.
- `plan-qa-automatisierung` Phase 7 klickt durch den TSE-Assistenten. Phase 15 behält dessen Beschriftungen.
- `docs/leitfaden/installation.md` und `veranstaltungstag.md` ändert auch `plan-windows-einzeldatei` Phase 13. Sie läuft nach v0.20.0 und damit danach.

## Phase 1: Abschluss nur mit Zählung

**Depends on**: none

**Files**: `frontend/src/admin/kasse/KasseAbschliessenSection.tsx`, `frontend/src/admin/kasse/KassensitzungPage.tsx`, `frontend/src/admin/kasse/KassensitzungPage.test.tsx`, `frontend/src/admin/components/kasse/KasseBackend.ts`, `frontend/src/components/common/FormFields.tsx`, `frontend/src/components/common/EuroInput.tsx`, `frontend/src/components/common/EuroInput.test.tsx`, `frontend/src/lib/utils.ts`, `frontend/src/lib/utils.test.ts`, `frontend/src/admin/reporting/KassenberichtePage.test.tsx`, `frontend/src/admin/reporting/AdminDashboardPage.test.tsx`, `e2e/support/kasse.ts`, `e2e/tests/admin-kassenfuehrung.spec.ts`

### Context

- Das Zählfeld startet mit `istBestandCents: 0`. Ein leeres Feld öffnet deshalb die Rückfrage mit 0,00 €.
- `EuroInput.tsx — formatBlur()` leert auch eine getippte Null, weil `parseCents()` für Null und für Ungültiges 0 liefert.
- `formatEuro()` zeigt „1290,00 €"; Beträge sind schwer zu lesen.

### What to build

- `EuroField` bekommt die Eigenschaft `leerIstNull` (neu): Ein leeres Feld liefert `null`, der Wert 0 steht als „0,00" im Feld. Andere Formulare behalten 0 als Leerwert.
- `utils.ts — parseCentsOderNull(text)` (neu) liefert `null` für leere und ungültige Eingaben, 0 nur für eine echte Null. `parseCents()` ruft sie auf und macht aus `null` weiter 0.
- `formatBlur()` lässt eine echte Null als „0,00" stehen. Ungültiges wie „0.500" oder „1,290.00" leert das Feld weiter und liefert mit `leerIstNull` `null`.
- Das Zählfeld startet mit `null`. `KasseAbschliessenSchema` weist `null` mit „Trag den gezählten Betrag ein." ab. Gezählte 0,00 € bleiben gültig.
- `BestandVergleich` zeigt für „Gezählt" und „Differenz" einen Strich, bis ein Betrag eingetragen ist.
- „Kasse endgültig abschließen…" ist gesperrt, solange Tische offen sind oder Soll-Bestand und offene Tische noch laden.
  Scheitert das Laden der offenen Tische, bleibt der Knopf bedienbar; das Backend lehnt offene Tische ohnehin ab. Ohne Soll-Bestand bleibt er gesperrt.
- Bei `abschlussUnterbrochen` sperren offene Tische den Knopf nicht; `KassensitzungPage.tsx` reicht den Wert durch.
  In diesem Status lehnt das Backend jede Zahlung ab. Erst ein neuer Abschlussversuch setzt ihn auf `offen` zurück.
- Die Warnung listet jeden offenen Tisch mit Betrag als Link auf `/service/tische/<tischId>`.
- `AbschlussBestaetigungDialog` färbt eine Differenz ab `GROSSE_DIFFERENZ_CENTS = 2000` (neu) in beide Richtungen rot.
  Darunter steht: „Das ist viel. Zähl das Bargeld noch einmal, bevor du abschließt."
- `formatEuro()` gruppiert Tausender: „1.290,00 €", „-1.291,21 €". `formatCents()` bleibt ohne Punkt, weil es Eingabefelder füllt.
- `e2e/support/kasse.ts — leseSollBestandCents()` liest Beträge mit Tausenderpunkt.
- `admin-kassenfuehrung.spec.ts` prüft bei offenen Tischen den gesperrten Knopf und die Links statt der Server-Meldung.

### Acceptance criteria

- [ ] Ohne Zählung öffnet sich keine Rückfrage, der Vergleich zeigt Striche: `pnpm --dir frontend exec vitest run src/admin/kasse/KassensitzungPage.test.tsx --reporter=verbose | grep '✓.*verlangt eine Zählung vor der Rückfrage'`
- [ ] Gezählte 0,00 € lassen sich abschließen: `pnpm --dir frontend exec vitest run src/admin/kasse/KassensitzungPage.test.tsx --reporter=verbose | grep '✓.*schließt mit gezählten 0,00 € ab'`
- [ ] Offene Tische sperren den Knopf und sind verlinkt: `pnpm --dir frontend exec vitest run src/admin/kasse/KassensitzungPage.test.tsx --reporter=verbose | grep '✓.*sperrt den Abschluss bei offenen Tischen und verlinkt jeden Tisch'`
- [ ] Ein unterbrochener Abschluss lässt sich trotz offener Tische wiederholen: `pnpm --dir frontend exec vitest run src/admin/kasse/KassensitzungPage.test.tsx --reporter=verbose | grep '✓.*lässt einen unterbrochenen Abschluss trotz offener Tische wiederholen'`
- [ ] Eine getippte Null bleibt stehen, Ungültiges leert das Feld: `pnpm --dir frontend exec vitest run src/components/common/EuroInput.test.tsx --reporter=verbose | grep '✓.*behält eine getippte Null'`
- [ ] Eine Differenz ab 20,00 € rät zum Nachzählen, 19,99 € nicht: `pnpm --dir frontend exec vitest run src/admin/kasse/KassensitzungPage.test.tsx --reporter=verbose | grep '✓.*rät bei großer Differenz zum Nachzählen'`
- [ ] Beträge sind gruppiert, auch negative: `pnpm --dir frontend exec vitest run src/lib/utils.test.ts --reporter=verbose | grep '✓.*gruppiert Tausender mit Punkt'`
- [ ] Die Oberfläche hält den Weg ein: `grep -q 'toBeDisabled' e2e/tests/admin-kassenfuehrung.spec.ts && E2E_STACK_PORT=8091 E2E_STACK_PROJECT=jotti-e2e-uiux ./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test admin-kassenfuehrung`

## Phase 2: Nach einer Geldbewegung neu zählen

**Depends on**: 1

**Files**: `backend/api/kasse/kassenfuehrung/application/command.go`, `backend/api/kasse/kassenfuehrung/application/errors.go`, `backend/api/kasse/kassenfuehrung/application/kassenabschluss_gate.go`, `backend/api/kasse/kassenfuehrung/application/kassenabschluss_test.go`, `backend/api/kasse/kassenfuehrung/application/kassenabschluss_gate_test.go`, `backend/api/kasse/kassenfuehrung/application/kassenabschluss_gate_integration_test.go`, `backend/api/kasse/kassenfuehrung/application/kassenabschluss_integration_test.go`, `backend/api/kasse/kassenfuehrung/application/kassenabschluss_wiederanlauf_integration_test.go`, `backend/api/kasse/kassenfuehrung/http/command_handler.go`, `backend/api/kasse/kassenfuehrung/http/command_handler_test.go`, `backend/api/fiskal/tse_live/tse_live_ausfall_integration_test.go`, `backend/api/fiskal/tse_live/tse_live_suite_integration_test.go`, `backend/domain/kasse/kassensitzung.go`, `backend/domain/kasse/kassensitzung_test.go`, `backend/seed/seed_integration_test.go`, `backend/repository/repotest/kassenjournal.go`, `backend/repository/reporting_repo/repo.go`, `backend/repository/reporting_repo/repo_integration_test.go`, `backend/sqlc/queries/reporting.sql`, `backend/sqlc/dbgen/`, `frontend/src/admin/components/kasse/KasseBackend.ts`, `frontend/src/admin/kasse/KasseAbschliessenSection.tsx`, `frontend/src/admin/kasse/KassensitzungPage.test.tsx`, `frontend/src/lib/errorMessages.ts`, `docs/handbuch.md`, `docs/backlog.md`

### Context

- Bricht ein Abschluss nach dem Kassensturz ab, fällt der Status auf `offen` zurück. Folgt eine Buchung, scheitert jeder weitere Versuch mit `ErrBuchungenNachKassensturz`.
- `findeVorhandenenKassensturz()` nimmt den ersten Kassensturz des Streams und bricht beim ersten fremden Event danach ab.
- Vorzeichen: Das Event trägt Soll − Ist. `GetKassenbestand` zieht die Summe aller Differenzen vom Soll ab. Der Tagesbericht dreht das Vorzeichen für die Anzeige.
- `StatusFehlgeschlagen` steckt heute in `AusfallResteAnzahl`. Die Meldung verspricht dafür ein Nachsignieren, das nie kommt.

### What to build

- `ermittleAbschlussBestand()` liest den **letzten** Kassensturz, die Summe `D` der Differenz-Events danach und jedes spätere Event, das kein Abschluss-Event ist.
  `C` ist der aktuelle `SollBestandCents`.
- **Wiederanlauf** gilt nur, wenn alle drei Bedingungen halten:
  - Kein fremdes Event folgt auf den Kassensturz.
  - `C + D` entspricht dem Soll des Kassensturzes, es gab also auch in den Tisch-Streams keine Buchung.
  - Der eingesandte Ist-Bestand entspricht dem Ist des Kassensturzes.
- Im Wiederanlauf schreibt der Abschluss keinen Kassensturz. Er bucht nur eine noch fehlende Differenz `C − Ist`; nach gebuchter Differenz ist sie 0.
- Sonst schreibt er einen neuen Kassensturz mit Soll `C` und dem neuen Ist und bucht dessen Differenz.
- Die Anfrage trägt `sollBestandCents` (neu, Pflichtfeld): den Soll-Bestand, den die Rückfrage beim Bestätigen zeigt.
  Er darf negativ sein, weil Entnahmen keine Untergrenze haben: im Backend `z.Ptr(z.Int()).NotNil`, im Frontend `z.number().int()` statt `BetragCentsSchema`.
  Braucht der Abschluss einen neuen Kassensturz und weicht der Wert von `C` ab, endet er mit `buchungen_nach_kassensturz`. Der Status kehrt nach `offen` zurück.
- Die Oberfläche reagiert auf diesen Code so: Rückfrage schließen, Zählfeld leeren, Kassenbestand neu laden.
  Text: „Seit der Zählung wurde noch gebucht. Zähl das Bargeld neu und trag den Betrag ein."
- Nach jedem gescheiterten Versuch lädt die Oberfläche auch `KASSENBESTAND_KEY` neu. Eine schon gebuchte Differenz verschiebt den Soll-Bestand.
- `kassensturzDifferenzCents` im Tagesbericht ist die Summe der gebuchten Differenzen, ohne Kassensturz `NULL`. `make sqlc` erzeugt `dbgen` neu, `repo.go` liest die Summe statt des Event-JSON.
- `KassenabschlussErgebnis` bekommt `FehlgeschlagenAnzahl` (neu), im JSON `fehlgeschlagenAnzahl`. `AusfallResteAnzahl` zählt nur noch Aufträge, die der Worker nachholt.
  Die Meldung nennt sie getrennt: „3 Vorgänge hat die TSE abgelehnt. Sie bleiben ohne Signatur."
- `SollBestandOhneDifferenzCents()` verliert seinen Aufrufer und entfällt samt Test. `seed_integration_test.go` summiert die Komponenten selbst.
- `repotest/kassenjournal.go` zieht gebuchte Differenz-Events vom Soll-Bestand ab, damit der Unit-Test den Wiederanlauf nach der Differenzbuchung prüft.
- Tests, die den Abbruch nach einer Zwischenbuchung festhalten, erwarten jetzt den zweiten Kassensturz.
- `docs/handbuch.md` §3.7 und §3.10 beschreiben die Neuzählung, §3.13 die getrennten Zahlen. In `docs/backlog.md` entfallen die Zeile zum Kassenabschluss und der Folgekandidat zu `kassenjournal.go`.

### Acceptance criteria

- [ ] Nach einer Einlage zwischen zwei Versuchen gelingt der Abschluss mit neuer Zählung; Soll nach Differenzen gleicht dem Ist: `TEST_PG_CONTAINER=jotti-pg-uiux TEST_PG_PORT=5462 TEST_PKG='./api/kasse/kassenfuehrung/application/' TEST_RUN='^TestKasseAbschliessen_NeueZaehlungNachGeldbewegung$' make check-integration | grep -- '--- PASS: TestKasseAbschliessen_NeueZaehlungNachGeldbewegung '`
- [ ] Alle Fälle der Entscheidung stehen in einer Tabelle: verlorene Antwort, korrigierte Zählung, Tischzahlung dazwischen, veralteter Soll: `cd backend && go test -count=1 -run '^TestKasseAbschliessen_Neuzaehlung$' -v ./api/kasse/kassenfuehrung/application/ | grep -- '--- PASS: TestKasseAbschliessen_Neuzaehlung '`
- [ ] Der Tagesbericht summiert zwei Differenzen: `TEST_PG_CONTAINER=jotti-pg-uiux TEST_PG_PORT=5462 TEST_PKG='./repository/reporting_repo/' TEST_RUN='^TestGetReporting_DifferenzAusMehrerenKassenstuerzen$' make check-integration | grep -- '--- PASS: TestGetReporting_DifferenzAusMehrerenKassenstuerzen '`
- [ ] Die Oberfläche fordert zur Neuzählung auf und leert das Feld: `pnpm --dir frontend exec vitest run src/admin/kasse/KassensitzungPage.test.tsx --reporter=verbose | grep '✓.*verlangt nach einer Zwischenbuchung eine neue Zählung'`
- [ ] Gescheiterte Signaturen stehen getrennt in der Meldung: `pnpm --dir frontend exec vitest run src/admin/kasse/KassensitzungPage.test.tsx --reporter=verbose | grep '✓.*nennt abgelehnte Vorgänge getrennt vom Nachsignieren'`
- [ ] Generierter Code und Event-Verträge sind unverändert gültig: `grep -q 'differenz-soll-ist-gebucht:v1' backend/sqlc/queries/reporting.sql && make check-backend`

## Phase 3: Neue Helfer, Tische und Varianten sind aktiv

**Depends on**: 2

**Files**: `backend/domain/user/user.go`, `backend/domain/tisch/tisch.go`, `backend/domain/produkt/variante.go`, `backend/domain/produkt/variante_test.go`, `backend/api/stammdaten/tisch/application/command_test.go`, `frontend/src/admin/products/NewVariantDialog.tsx`, `frontend/src/admin/users/HelferPanels.tsx`, `scripts/ops-smoke.sh`, `e2e/tests/admin-benutzer-verwalten.spec.ts`, `e2e/tests/admin-produkte-verwalten.spec.ts`, `docs/handbuch.md`

### What to build

- `NewUser()`, `NewTisch()` und `NewVariante()` setzen `ActiveStatus`. Der Schalter in der Liste bleibt zum Abschalten.
- `NewVariantDialog.tsx` verliert den Satz „Sie können später aktiviert werden."
- `HelferPanels.tsx` nennt im letzten Schritt, dass der Helfer danach sofort arbeiten kann.
- `ops-smoke.sh` verliert den Schritt `activate-variante`.
- `admin-benutzer-verwalten.spec.ts` legt an, setzt das Passwort und meldet den Helfer ohne Aktivierung an.
  Der letzte Schritt prüft die Adresse `/service/tische` statt des Knopfs „Alle Tische", den Phase 9 entfernt.
- `admin-produkte-verwalten.spec.ts` erwartet die neue Variante eingeschaltet und schaltet sie einmal aus und wieder ein.
- `docs/handbuch.md` §4.3 und §5.2: Neue Benutzer starten aktiv, der Schritt „Admin aktiviert" entfällt. Das Einmalpasswort bleibt die einzige Hürde vor dem ersten Login.

### Acceptance criteria

- [ ] Ein neuer Tisch ist sofort aktiv: `cd backend && go test -count=1 -run '^TestTischErstellen_IstAktiv$' -v ./api/stammdaten/tisch/application/ | grep -- '--- PASS: TestTischErstellen_IstAktiv '`
- [ ] Eine neue Variante ist sofort aktiv: `grep -q 'v.Status != ActiveStatus' backend/domain/produkt/variante_test.go && cd backend && go test -count=1 -run '^TestNewVariante_Preisgrenze$' ./domain/produkt/`
- [ ] Ein neuer Helfer meldet sich ohne Zutun des Admins an, eine neue Variante ist verkaufbar: `! grep -q 'inaktiv' e2e/tests/admin-benutzer-verwalten.spec.ts && E2E_STACK_PORT=8091 E2E_STACK_PROJECT=jotti-e2e-uiux ./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test admin-benutzer-verwalten admin-produkte-verwalten`
- [ ] Oberfläche und Handbuch versprechen keine Aktivierung mehr: `! grep -rq 'später aktiviert\|Admin aktiviert' frontend/src docs/handbuch.md`

## Phase 4: Eine Anmeldung hält einen Festtag

**Depends on**: 2

**Files**: `backend/internal/jwt/jwt.go`, `backend/internal/jwt/jwt_test.go`, `frontend/src/lib/Backend.ts`, `frontend/src/lib/Backend.test.ts`, `frontend/src/lib/AuthBackend.ts`, `frontend/src/lib/rueckweg.ts` (neu), `frontend/src/lib/rueckweg.test.ts` (neu), `frontend/src/components/common/LoginForm.tsx`, `frontend/src/components/common/LoginForm.test.tsx`, `docs/anforderungen.md`, `docs/verfahrensdokumentation.md`, `docs/language.md`, `docs/leitfaden/veranstaltungstag.md`, `docs/backlog.md`

### What to build

- `GenerateJWTTokenForUser()` stellt Token für 24 Stunden aus.
- `Backend.ts — throwIfNotOk()` leitet bei 401 auf `/login?abgelaufen=1&weiter=<Pfad>` um. Der Pfad ist `location.pathname`, kodiert.
- `LoginForm.tsx` zeigt bei `abgelaufen=1` über dem Formular: „Sitzung abgelaufen. Melde dich neu an, dann geht es hier weiter."
- `rueckweg.ts — rueckwegNachLogin(suche)` (neu) liefert den Pfad aus `weiter` oder `null`.
  Gültig ist nur ein Pfad, der mit `/service/` oder `/admin/` beginnt. Alles andere ergibt `null` und damit das heutige Ziel.
- Die Wächter in `frontend/src/routes.ts` prüfen die Rolle wie bisher; sie ändern sich nicht.
- `AuthBackend.ts — LoginSchema` verlangt vom Passwort nur noch ein nicht leeres Feld. `.trim()` bleibt, weil das Backend beim Setzen und Anmelden trimmt. `PasswordSchema` bleibt beim Setzen des Passworts.
- Die Doku nennt 24 Stunden. `veranstaltungstag.md` sagt: „Eine Anmeldung gilt 24 Stunden. An jedem Festtag melden sich die Helfer einmal neu an."
- In `docs/backlog.md` entfällt der Punkt „Login-Formular".

### Acceptance criteria

- [ ] Ein Token gilt nach 23 Stunden noch: `cd backend && go test -count=1 -run '^TestTokenGiltEinenFesttag$' -v ./internal/jwt/ | grep -- '--- PASS: TestTokenGiltEinenFesttag '`
- [ ] Ein 401 merkt sich die Seite: `pnpm --dir frontend exec vitest run src/lib/Backend.test.ts --reporter=verbose | grep '✓.*merkt sich bei 401 die Seite für die Rückkehr'`
- [ ] Fremde Adressen, `//host`, `/\host` und `/login` ergeben `null`: `pnpm --dir frontend exec vitest run src/lib/rueckweg.test.ts`
- [ ] Nach der Anmeldung geht es an derselben Stelle weiter, der Hinweis ist sichtbar: `pnpm --dir frontend exec vitest run src/components/common/LoginForm.test.tsx --reporter=verbose | grep '✓.*kehrt nach abgelaufener Sitzung auf die vorige Seite zurück'`
- [ ] Kein Dokument nennt mehr 12 Stunden: `! grep -rnE '12 Stunden|\(12 h' docs/anforderungen.md docs/verfahrensdokumentation.md docs/language.md docs/leitfaden`

## Phase 5: Buchung ohne Antwort

**Depends on**: 2, 4

**Files**: `frontend/src/lib/Backend.ts`, `frontend/src/lib/Backend.test.ts`, `frontend/src/lib/queryClient.ts`, `frontend/src/lib/queryClient.test.ts`, `frontend/src/lib/errorMessages.ts`, `frontend/src/lib/errorMessages.test.ts`, `frontend/src/hooks/use-action-submit.ts`, `frontend/src/hooks/use-action-submit.test.ts`, `frontend/src/service/AbschlussFehler.tsx` (neu), `frontend/src/service/StornoDrawer.tsx`, `frontend/src/service/kassieren/KassierAbschluss.tsx`, `frontend/src/service/table/BestellungAbschluss.tsx`, `frontend/src/service/table/HistorieUmbuchungDrawer.tsx`, `frontend/src/service/table/ZahlungDrawer.test.tsx`, `e2e/tests/verbindungsabbruch.mobile.spec.ts` (neu)

### Context

- `Backend.request()` wartet ohne Limit. Hängt die Antwort, sperrt das Blatt beide Knöpfe, und nur ein Neuladen hilft.
- Der Text zu Serverfehlern rät zum Neuladen. Das löscht Korb und Idempotenz-Schlüssel und kann doppelt buchen.

### What to build

- `Backend.request()` bricht Anfragen an `service/` und `serviceleitung/` nach 10 s ab, über `AbortController` und `setTimeout`.
  Das Limit gilt, bis der Inhalt der Antwort gelesen ist, also auch für `response.json()` in `post()`.
- `VerbindungsFehler` (neu, in `Backend.ts`) trägt `art`: `keine-verbindung` für einen gescheiterten `fetch`, `keine-antwort` für das Zeitlimit.
- `sollWiederholen()` wiederholt `keine-verbindung` wie bisher zweimal und `keine-antwort` nicht.
- `useActionSubmit` bekommt die Option `fehlerImBlatt` (neu) und gibt `fehler: string | null` zurück.
  Mit der Option entfällt der Toast. Der Text bleibt bis zum nächsten Versuch stehen. Codes mit eigener Anzeige über `onCode` bleiben, wie sie sind.
- `pfandrueckgabe_abweichend` bleibt in `KassierAbschluss` ein Toast. Im Direktverkauf schließt dieser Code das Blatt, ein Text darin wäre weg.
- `AbschlussFehler.tsx` zeigt den Text im Fuß des Blatts über dem Bestätigen-Knopf, mit `role="alert"`.
- Bestellung, Zahlung, Pfandauszahlung, Storno und Umbuchung nutzen die Option. Der Belegdruck in `service/beleg.ts` behält den Toast.
- `getActionErrorMessage()` unterscheidet drei Fälle:

| Fall             | Text im Blatt                                                                          |
| ---------------- | -------------------------------------------------------------------------------------- |
| Keine Verbindung | „Keine Verbindung zur Kasse. Prüfe das WLAN und tippe nochmal."                        |
| Keine Antwort    | „Keine Antwort von der Kasse. Tippe nochmal – es wird nicht doppelt gebucht."          |
| Serverfehler     | „Die Kasse meldet einen Fehler. Tippe nochmal – es wird nicht doppelt gebucht." + Ref. |

- Ohne `fehlerImBlatt` entfällt der Zusatz „es wird nicht doppelt gebucht".
- Kein Text in `errorMessages.ts` rät mehr zum Neuladen. Die Codes, die auf veraltete Listen hinweisen, sagen „Bitte die Ansicht neu öffnen."
- `verbindungsabbruch.mobile.spec.ts` (neu) enthält zwei Fälle:
  - „ohne Netz": Netz aus, absenden, Meldung im Blatt, Netz an, zweiter Tipp bucht.
  - „hängende Antwort": Die Anfrage erreicht den Server, die Antwort bleibt aus. Nach dem Zeitlimit bucht der zweite Tipp nicht doppelt; die Historie zeigt eine Bestellung.

### Acceptance criteria

- [ ] Ein Service-Aufruf endet nach 10 s als „keine Antwort", ein Admin-Aufruf läuft weiter: `pnpm --dir frontend exec vitest run src/lib/Backend.test.ts --reporter=verbose | grep '✓.*bricht nur Service-Aufrufe nach 10 s ab'`
- [ ] Eine ausgebliebene Antwort wiederholt die Abfrage nicht: `pnpm --dir frontend exec vitest run src/lib/queryClient.test.ts --reporter=verbose | grep '✓.*wiederholt nach dem Zeitlimit nicht'`
- [ ] Drei Fälle, drei Texte, keiner rät zum Neuladen: `! grep -q 'neu laden' frontend/src/lib/errorMessages.ts && pnpm --dir frontend exec vitest run src/lib/errorMessages.test.ts --reporter=verbose | grep '✓.*trennt keine Verbindung, keine Antwort und Serverfehler'`
- [ ] Die Meldung steht im Blatt und verschwindet beim nächsten Versuch: `pnpm --dir frontend exec vitest run src/service/table/ZahlungDrawer.test.tsx --reporter=verbose | grep '✓.*zeigt den Fehler über dem Knopf bis zum nächsten Versuch'`
- [ ] Beide Fälle laufen am echten Stack: `E2E_STACK_PORT=8091 E2E_STACK_PROJECT=jotti-e2e-uiux ./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test verbindungsabbruch`

## Phase 6: Das Bild bleibt ohne Verbindung stehen

**Depends on**: 5

**Files**: `frontend/src/lib/queryClient.ts`, `frontend/src/lib/queryClient.test.ts`, `frontend/src/service/VerbindungsBanner.tsx` (neu), `frontend/src/service/VerbindungsBanner.test.tsx` (neu), `frontend/src/service/ServiceLayout.tsx`, `frontend/src/service/table/hooks.ts`, `frontend/src/service/direktverkauf/hooks.ts`, `frontend/src/service/product/hooks.ts`, `frontend/src/service/pfand/hooks.ts`, `frontend/src/service/table/TablePage.tsx`, `frontend/src/service/table/TablePage.test.tsx`, `frontend/src/service/table/TableSelectionPage.tsx`, `frontend/src/service/table/TableSelectionPage.test.tsx`, `frontend/src/service/direktverkauf/DirektverkaufPage.tsx`, `frontend/src/service/direktverkauf/DirektverkaufPage.test.tsx`, `e2e/tests/verbindungsabbruch.mobile.spec.ts`

### Context

- `TablePage` prüft `stateError || historieError`. Eine gescheiterte Aktualisierung ersetzt so Korb und Reiter durch eine Fehlerkarte.
- Ohne `networkMode` hält TanStack Query Abfragen offline an. Der Tisch lädt dann endlos.

### What to build

- `createQueryClient()` setzt `networkMode: 'always'` und `refetchOnReconnect: true`. Den zweiten Wert schaltet TanStack sonst mit dem ersten ab.
- Abfragen der vier Service-Hooks tragen `meta: SERVICE_ABFRAGE` (neu, in `queryClient.ts`). Für sie entfällt der globale Fehler-Toast.
- Die Seiten zeigen den ganzseitigen Fehler nur bei `isLoadingError`, also wenn noch nie Daten da waren.
- `VerbindungsBanner.tsx` steht im `ServiceLayout` unter dem Kopf. Es erscheint, sobald eine aktive Service-Abfrage gescheitert ist, aber Daten hat.
  - Bei `VerbindungsFehler`: „Keine Verbindung – Stand von 11:55". Die Uhrzeit ist die älteste `dataUpdatedAt` der gescheiterten Abfragen.
  - Bei anderen Fehlern: „Aktualisieren fehlgeschlagen – Stand von 11:55".
  - Ein Knopf „Erneut versuchen" lädt alle aktiven Service-Abfragen neu. Nach Erfolg verschwindet das Banner.
- Das Banner verschiebt den Inhalt, deckt also weder Zurück-Link noch Saldo zu.
- Die Spec bekommt den Fall „gescheiterte Aktualisierung": Korb füllen, Abfrage scheitern lassen, Fenster aufwecken.
  Danach stehen Korb und Reiter noch, ein Tipp lädt neu.

### Acceptance criteria

- [ ] Korb und Reiter überstehen eine gescheiterte Aktualisierung: `pnpm --dir frontend exec vitest run src/service/table/TablePage.test.tsx --reporter=verbose | grep '✓.*behält Korb und Reiter, wenn eine Aktualisierung scheitert'`
- [ ] Offline endet das Laden mit Fehler statt Platzhaltern: `pnpm --dir frontend exec vitest run src/lib/queryClient.test.ts --reporter=verbose | grep '✓.*meldet offline einen Fehler statt zu warten'`
- [ ] Ein Tipp lädt alle gescheiterten Abfragen: `pnpm --dir frontend exec vitest run src/service/VerbindungsBanner.test.tsx --reporter=verbose | grep '✓.*lädt mit einem Tipp alles neu'`
- [ ] Der Fall steht am echten Stack: `E2E_STACK_PORT=8091 E2E_STACK_PROJECT=jotti-e2e-uiux ./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test verbindungsabbruch -g 'gescheiterte Aktualisierung'`

## Phase 7: Ein angefangener Vorgang überlebt

**Depends on**: 6

**Files**: `frontend/src/hooks/use-vorgang.ts`, `frontend/src/hooks/use-vorgang.test.ts`, `frontend/src/hooks/use-mengen.ts`, `frontend/src/hooks/use-mengen.test.ts`, `frontend/src/lib/vorgangsAblage.ts` (neu), `frontend/src/lib/vorgangsAblage.test.ts` (neu), `frontend/src/service/table/TablePage.tsx`, `frontend/src/service/table/TablePage.test.tsx`, `frontend/src/service/direktverkauf/DirektverkaufPage.tsx`, `frontend/src/service/direktverkauf/DirektverkaufPage.test.tsx`, `frontend/src/service/direktverkauf/DirektverkaufAbschluss.test.tsx`, `frontend/src/service/direktverkauf/DirektverkaufTab.test.tsx`, `frontend/src/service/table/BestellungAbschluss.test.tsx`, `frontend/src/service/table/BestellungDrawer.test.tsx`, `frontend/src/service/table/BestellungTab.test.tsx`, `frontend/src/service/table/ZahlungAbschluss.test.tsx`, `frontend/src/service/table/ZahlungDrawer.test.tsx`, `frontend/src/service/table/ZahlungTab.test.tsx`, `e2e/tests/verbindungsabbruch.mobile.spec.ts`

### What to build

- `vorgangsAblage.ts` (neu) liest und schreibt einen Vorgang im `sessionStorage`.
  - Schlüssel: `JOTTI_VORGANG:<userId>:<art>:<tischId>`. `art` ist `bestellung`, `zahlung`, `pfand` oder `direktverkauf`, im Direktverkauf gilt `tischId` 0.
  - Inhalt: Mengen, `vorgangId`, `letzterVersuch`, Kommentar, Positionskommentare und der Zeitpunkt. Zod prüft ihn beim Lesen.
  - Ungültige und über 12 Stunden alte Einträge löscht das Lesen. Ist der Speicher gesperrt, arbeitet die App ohne Ablage weiter.
- `useVorgang()` nimmt den Schlüssel als Pflichtargument, startet mit dem abgelegten Stand und schreibt jede Änderung. Eine leere Auswahl entfernt den Eintrag.
  Ohne `AuthSingleton.userId` legt sie nichts ab. Die Tests der Service-Blätter rufen `useVorgang()` selbst auf und geben den Schlüssel mit.
- `TablePage` rendert seinen Inhalt in einer eigenen Komponente mit `key={tischId}`. Der Block, der die Auswahl beim Tischwechsel von Hand leert, entfällt.
- `deckeleAuswahl()` läuft erst, wenn der Tischzustand geladen ist. Vorher sind die offenen Mengen leer und die Auswahl ginge verloren.
- `VorgangsRegister.ts` und der Versions-Wächter bleiben: Ein erzwungenes Neuladen wartet weiter auf offene Vorgänge.
- Der Test „startet die Auswahl bei einem Tischwechsel leer" prüft jetzt, dass jeder Tisch seine eigene Auswahl behält.
- Die Spec bekommt den Fall „Vorgang übersteht Neuladen": hängende Antwort, Seite neu laden, erneut absenden, eine Bestellung in der Historie.

### Acceptance criteria

- [ ] Auswahl, Kommentar und Schlüssel kehren zurück, ein Retry bucht unter demselben Schlüssel: `pnpm --dir frontend exec vitest run src/hooks/use-vorgang.test.ts --reporter=verbose | grep '✓.*stellt Auswahl, Kommentar und Schlüssel nach dem Neuladen wieder her'`
- [ ] Fremde Benutzer, abgelaufene und kaputte Einträge liefern nichts: `pnpm --dir frontend exec vitest run src/lib/vorgangsAblage.test.ts`
- [ ] Jeder Tisch behält seinen Korb: `pnpm --dir frontend exec vitest run src/service/table/TablePage.test.tsx --reporter=verbose | grep '✓.*behält je Tisch den eigenen Korb'`
- [ ] Der Fall steht am echten Stack: `E2E_STACK_PORT=8091 E2E_STACK_PROJECT=jotti-e2e-uiux ./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test verbindungsabbruch -g 'Vorgang übersteht Neuladen'`

## Phase 8: Geschlossene Kasse ist sofort sichtbar

**Depends on**: 3, 7

**Files**: `backend/api/service.go`, `backend/api/kasse/kassenfuehrung/http/query_handler.go`, `backend/api/kasse/kassenfuehrung/http/query_handler_test.go`, `frontend/src/service/KassenBackend.ts` (neu), `frontend/src/service/KassenstatusBanner.tsx` (neu), `frontend/src/service/KassenstatusBanner.test.tsx` (neu), `frontend/src/service/ServiceLayout.tsx`, `frontend/src/lib/errorMessages.ts`, `e2e/tests/kassenabschluss.mobile.spec.ts`, `docs/handbuch.md`, `docs/backlog.md`

### What to build

- `POST /service/get-kassenstatus` (neu) antwortet `{"status": "offen" | "wird_abgeschlossen" | "geschlossen"}`. Der Handler nutzt `application/query.go — GetAktiveKassensitzung()`; ohne aktive Kassensitzung gilt `geschlossen`.
- `KassenBackend.ts` hält Schema, Aufruf und Hook. Der Hook fragt alle 30 s und beim Aufwecken und trägt `SERVICE_ABFRAGE`.
- `KassenstatusBanner.tsx` steht im `ServiceLayout` auf allen Service-Seiten:
  - `geschlossen`: „Die Kasse ist noch geschlossen. Bitte beim Admin melden."
  - `wird_abgeschlossen`: „Die Kasse wird gerade abgeschlossen. Neue Buchungen sind nicht möglich."
  - Admins sehen statt der Bitte den Link „Zum Kassentag" auf `/admin/kasse`.
- Das Banner sperrt nichts. Das Backend weist Buchungen weiter mit `kasse_nicht_geoeffnet` ab.
- Der Text zu `kasse_nicht_geoeffnet` lautet: „Die Kasse ist noch geschlossen. Bitte beim Admin melden."
- `docs/handbuch.md` §7.1 nennt den Kassenstatus unter den Service-Ansichten. Im Backlog entfällt der Punkt zu `GetEigeneUebersicht`.

### Acceptance criteria

- [ ] Der Endpunkt liefert alle drei Zustände: `cd backend && go test -count=1 -run '^TestGetKassenstatus$' -v ./api/kasse/kassenfuehrung/http/ | grep -- '--- PASS: TestGetKassenstatus '`
- [ ] Helfer sehen die Bitte, Admins den Link: `pnpm --dir frontend exec vitest run src/service/KassenstatusBanner.test.tsx`
- [ ] Nach dem Abschluss sieht die Servicekraft das Banner, bevor sie tippt: `grep -q 'Die Kasse ist noch geschlossen' e2e/tests/kassenabschluss.mobile.spec.ts && E2E_STACK_PORT=8091 E2E_STACK_PROJECT=jotti-e2e-uiux ./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test kassenabschluss`

## Phase 9: Alle Tische auf einen Blick

**Depends on**: 8, 14

**Files**: `backend/api/service.go`, `backend/api/deps.go`, `backend/api/kasse/tischgeschaeft/application/query.go`, `backend/api/kasse/tischgeschaeft/application/query_test.go`, `backend/api/kasse/tischgeschaeft/application/command_umbuchung_test.go`, `backend/api/kasse/tischgeschaeft/http/query_handler.go`, `backend/api/kasse/tischgeschaeft/http/query_handler_test.go`, `backend/api/stammdaten/tisch/application/command.go`, `backend/api/stammdaten/tisch/application/command_test.go`, `backend/api/stammdaten/tisch/http/command_handler.go`, `backend/api/stammdaten/tisch/http/command_handler_test.go`, `backend/domain/tisch/tisch.go`, `backend/repository/favorit_repo/`, `backend/repository/tisch_repo/repo.go`, `backend/repository/tisch_repo/repo_integration_test.go`, `backend/repository/kassenjournal_repo/tisch_session.go`, `backend/repository/kassenjournal_repo/repo_integration_test.go`, `backend/repository/repotest/favorit.go`, `backend/repository/repotest/tisch.go`, `backend/repository/repotest/kassenjournal.go`, `backend/repository/repotest/dbreset/dbreset.go`, `backend/sqlc/queries/favoriten.sql`, `backend/sqlc/queries/tische.sql`, `backend/sqlc/queries/tisch_sessions.sql`, `backend/sqlc/queries/seed.sql`, `backend/sqlc/dbgen/`, `backend/seed/szenario.go`, `backend/seed/writer.go`, `backend/seed/seed_integration_test.go`, `frontend/src/service/ServiceLayout.tsx`, `frontend/src/service/table/TableSelectionPage.tsx`, `frontend/src/service/table/TableSelectionPage.test.tsx`, `frontend/src/service/table/MeinTischCard.tsx`, `frontend/src/service/table/MeinTischCard.test.tsx`, `frontend/src/service/table/TischKachel.tsx` (neu), `frontend/src/service/table/TischKachel.test.tsx` (neu), `frontend/src/service/table/TischAuswahlDrawer.tsx`, `frontend/src/service/table/TischAuswahlDrawer.test.tsx`, `frontend/src/service/table/HistorieUmbuchungDrawer.tsx`, `frontend/src/service/table/HistorieUmbuchungDrawer.test.tsx`, `frontend/src/service/table/TischHistorie.test.tsx`, `frontend/src/service/table/TischBackend.ts`, `frontend/src/service/table/Tisch.ts`, `frontend/src/service/table/hooks.ts`, `e2e/support/servicekraft.ts`, `e2e/tests/tischservice-viewport-ueberlauf.mobile.spec.ts`, `e2e/website/screenshots.mjs`, `README.md`, `docs/anforderungen.md`, `docs/handbuch.md`, `docs/language.md`, `docs/backlog.md`

### Context

- Ein neuer Helfer startet auf „Keine Tische markiert". Tische erreicht er über Karten, Suchfeld und ein eigenes Blatt.
- Eigene offene Bestellungen an einem Tisch ohne Stern zeigt die Startseite nicht.

### What to build

- `POST /service/get-aktive-tische` (neu) liefert je aktivem Tisch `{id, name, saldoCents, anzahlEigeneOffen}`.
  Die Zahl kommt aus `AnzahlEigeneOffenePositionen()` für den angemeldeten Benutzer.
- Das Backend sortiert: zuerst Tische mit eigenen offenen Positionen, dann die übrigen, beide nach Name mit natürlicher Zahlenfolge.
- Es entfallen die Endpunkte `favorit-hinzufuegen`, `favorit-entfernen`, `get-aktive-tische-mit-favoriten` und `get-meine-tische-state` samt Repository, Abfragen, Typen, Seed-Daten und Tests.
  Tabelle und Migration bleiben. `dbreset.go` leert sie weiter. In `seed.sql` entfällt ihre Zeile, `TRUNCATE … CASCADE` leert sie mit.
- `TischKachel.tsx` ersetzt `MeinTischCard`. Eine Kachel zeigt Name, offenen Betrag und „2 von dir". Ein Tisch ohne offenen Betrag zeigt nur den Namen.
  Das `aria-label` trennt die Teile: „Tisch 1, 10,00 € offen, 2 von dir". Ohne Trenner läse sich die Kachel als „Tisch 110,00 €", und Specs suchen `^Tisch 1\b`.
  Eigene offene Positionen markiert der gelbe Punkt. Grün steht in `text-primary`, nicht in `text-green-600`.
- `TableSelectionPage` zeigt ein Raster: zwei Spalten am Handy, drei ab 640 px, vier ab 1024 px. Ein Tipp öffnet den Tisch.
  Überschriften „Deine offenen Tische" und „Weitere Tische" erscheinen nur, wenn eigene offene Tische da sind.
- Das Suchfeld erscheint ab 21 aktiven Tischen.
- Ohne aktive Tische steht dort: „Es gibt noch keine Tische. Bitte beim Admin melden." Admins bekommen den Link auf `/admin/tische`.
- Kopf und Zurück-Link heißen „Tische".
- `HistorieUmbuchungDrawer` nutzt die neue Abfrage. Danach verliert `TischAuswahlDrawer.tsx` seinen letzten Aufrufer und entfällt.
- `servicekraft.ts — oeffneTisch()` tippt die Kachel an. `offeneTischNamen()` liest die Kacheln statt des Blatts.
- `screenshots.mjs` wartet auf „Deine offenen Tische".
- Doku: `anforderungen.md` K-06, K-11 und K-14 (entfällt, die ID bleibt frei), `handbuch.md` §4, §4.4, §5.1 und §7.1, `language.md` und `README.md` ohne Favoriten. Die Backlog-Zeile entfällt.

### Acceptance criteria

- [ ] Eigene offene Tische stehen vorn, „Tisch 2" vor „Tisch 10", fremde Positionen zählen nicht: `cd backend && go test -count=1 -run '^TestGetAktiveTische$' -v ./api/kasse/tischgeschaeft/application/ | grep -- '--- PASS: TestGetAktiveTische '`
- [ ] Alle aktiven Tische kommen mit Saldo der laufenden Kassensitzung: `TEST_PG_CONTAINER=jotti-pg-uiux TEST_PG_PORT=5462 TEST_PKG='./repository/kassenjournal_repo/' TEST_RUN='^TestReadAktiveTischStates$' make check-integration | grep -- '--- PASS: TestReadAktiveTischStates '`
- [ ] Die Seite zeigt alle Tische ohne Stern und die Suche erst ab 21: `pnpm --dir frontend exec vitest run src/service/table/TableSelectionPage.test.tsx --reporter=verbose | grep '✓.*zeigt die Suche erst ab 21 Tischen'`
- [ ] Favoriten sind aus Code und Doku verschwunden: `! grep -rqi --exclude-dir=dbreset 'favorit' backend/api backend/domain backend/repository backend/seed backend/sqlc/queries frontend/src README.md docs/handbuch.md docs/anforderungen.md docs/language.md && make check-frontend check-backend`
- [ ] Servicewege finden jeden Tisch: `! grep -q 'Alle Tische' e2e/support/servicekraft.ts && E2E_STACK_PORT=8091 E2E_STACK_PROJECT=jotti-e2e-uiux ./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test --project=mobile-service`

## Phase 10: Das Zahlungsblatt zeigt Betrag und Rückgeld

**Depends on**: 7

**Files**: `frontend/src/service/kassieren/KassierAbschluss.tsx`, `frontend/src/service/kassieren/BarzahlungFelder.tsx`, `frontend/src/service/kassieren/ScheinChips.tsx` (neu), `frontend/src/service/kassieren/ScheinChips.test.tsx` (neu), `frontend/src/service/kassieren/AufrundenChips.tsx`, `frontend/src/service/kassieren/AufrundenChips.test.tsx`, `frontend/src/service/drawerUtils.ts`, `frontend/src/service/drawerUtils.test.ts`, `frontend/src/service/Receipt.tsx`, `frontend/src/service/Receipt.test.tsx`, `frontend/src/service/pfand/PfandAbschnitt.tsx`, `frontend/src/service/pfand/PfandVerrechnung.tsx`, `frontend/src/service/table/ZahlungAbschluss.tsx`, `frontend/src/service/table/ZahlungAbschluss.test.tsx`, `frontend/src/service/table/ZahlungDrawer.test.tsx`, `frontend/src/service/direktverkauf/DirektverkaufAbschluss.tsx`, `frontend/src/service/direktverkauf/DirektverkaufAbschluss.test.tsx`, `e2e/tests/tischservice-lange-bestellung.mobile.spec.ts`

### Context

- Die Trinkgeld-Chips stehen ohne Überschrift unter „Erhalten" und wirken wie erhaltenes Geld.
- Der zu kassierende Betrag ist mit 14 px kleiner als der Tischname.

### What to build

Das Blatt zeigt von oben nach unten:

1. „Zu kassieren" mit dem Betrag in 32 px, der größte Text im Blatt. Verrechnetes Pfand ist abgezogen.
2. `ScheinChips.tsx`: „Passend" und bis zu drei runde Beträge. Jeder Chip nennt das Rückgeld, etwa „20 € · 12,00 € zurück". Ein Tipp setzt „Erhalten".
3. Das Feld „Erhalten" für andere Beträge, darunter „Rückgeld".
4. Die Schaltfläche „Trinkgeld". Erst ein Tipp öffnet die `AufrundenChips` unter der Überschrift „Trinkgeld".
5. Die Positionen des Belegs, ohne zweite Gesamtsumme in großer Schrift.
6. Pfand als eine Zeile „Pfand zurücknehmen". Ein Tipp klappt den Abschnitt auf. Mit gewähltem Pfand oder ohne Positionen ist er offen. Die doppelte Überschrift entfällt.

- `drawerUtils.ts — scheinVorschlaege(betragCents)` (neu) rundet auf das nächste Vielfache von 10, 20, 50 und 100 € über dem Betrag.
  Doppelte entfallen, die kleinsten drei bleiben: 8,00 → 10, 20, 50; 15,00 → 20, 50, 100; 53,50 → 60, 100. Mit Trinkgeld zählt der Zielbetrag.
- Das Kommentarfeld entfällt bei Tisch-Zahlung und Pfandauszahlung am Tisch; die Anfrage trägt einen leeren Kommentar. Im Direktverkauf bleibt es.
- Der Knopf heißt weiter „Kassieren". `bestaetigeZahlung()` in den Specs hängt daran.
- `tischservice-lange-bestellung.mobile.spec.ts` öffnet das Trinkgeld über die neue Schaltfläche und prüft, dass „Zu kassieren" und der Knopf im Bild bleiben.

### Acceptance criteria

- [ ] Vorschläge stimmen für 8,00, 15,00, 10,00 und 53,50 €: `pnpm --dir frontend exec vitest run src/service/drawerUtils.test.ts --reporter=verbose | grep '✓.*schlägt runde Beträge über der Summe vor'`
- [ ] Ein Tipp auf einen Schein zeigt das Rückgeld ohne Tastatur: `pnpm --dir frontend exec vitest run src/service/kassieren/ScheinChips.test.tsx`
- [ ] Trinkgeld ist zu, bis jemand es öffnet, und ändert dann das Rückgeld: `pnpm --dir frontend exec vitest run src/service/table/ZahlungAbschluss.test.tsx --reporter=verbose | grep '✓.*öffnet Trinkgeld erst auf Tipp'`
- [ ] Die Tisch-Zahlung hat kein Kommentarfeld, der Direktverkauf schon: `pnpm --dir frontend exec vitest run src/service/table/ZahlungAbschluss.test.tsx --reporter=verbose | grep '✓.*bietet am Tisch kein Kommentarfeld an'`
- [ ] Betrag und Knopf bleiben am Handy sichtbar: `grep -q 'Zu kassieren' e2e/tests/tischservice-lange-bestellung.mobile.spec.ts && E2E_STACK_PORT=8091 E2E_STACK_PROJECT=jotti-e2e-uiux ./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test tischservice-lange-bestellung tischservice-teilzahlung direktverkauf-storno pfandrueckgabe`

## Phase 11: Alles kassieren mit einem Tipp

**Depends on**: 9, 10

**Files**: `frontend/src/service/table/ZahlungTab.tsx`, `frontend/src/service/table/ZahlungTab.test.tsx`, `frontend/src/service/table/ZahlungDrawer.tsx`, `frontend/src/service/table/ZahlungDrawer.test.tsx`, `frontend/src/service/table/AlleAuswaehlenButton.tsx`, `frontend/src/service/direktverkauf/DirektverkaufDrawer.tsx`, `frontend/src/service/direktverkauf/DirektverkaufTab.test.tsx`, `frontend/src/service/PositionAuswahlListe.tsx`, `frontend/src/service/PositionAuswahlListe.test.tsx`, `frontend/src/service/ServiceDock.tsx`, `e2e/support/servicekraft.ts`, `e2e/website/screenshots.mjs`, `e2e/tests/pfandrueckgabe.mobile.spec.ts`, `e2e/tests/tischservice-lange-bestellung.mobile.spec.ts`

### What to build

- Ohne Auswahl heißt der große Knopf im Kassieren-Tab „Alles kassieren · 15,00 €". Er wählt alle offenen Positionen, auch fremde, und öffnet das Blatt.
  Ab 1024 px gibt es kein Blatt. Dort steht über der Liste `AlleAuswaehlenButton` mit `variante="alle"`, die Abschluss-Spalte bleibt, wie sie ist.
- Mit Auswahl zeigt er wie bisher Anzahl und Summe.
- Gibt es Pfand-Produkte, steht darüber der kleinere Zweitknopf „Pfand zurück", solange nichts ausgewählt ist. Er öffnet das Blatt mit aufgeklapptem Pfand.
  `ServiceDock.tsx — dockFreiraum` wächst um seine Höhe, sonst verdeckt das Dock die letzte Zeile.
- Positionen anderer Helfer stehen aufgeklappt unter den eigenen, jede Gruppe mit dem Namen der Servicekraft.
- „Meine … Positionen auswählen" bleibt für getrenntes Kassieren und entfällt, wenn alle offenen Positionen eigene sind.
- Ein beglichener Tisch zeigt: „Alles bezahlt. Hier ist nichts offen." Der große Knopf entfällt, der Zweitknopf bleibt.
- Im Direktverkauf ist „Kassieren" ohne Auswahl gesperrt; daneben steht derselbe Zweitknopf.
- `servicekraft.ts`: `zeigeAlleAn()` entfällt. `settleAlleOffenenTische()` nutzt „Alles kassieren". `waehleAlleVollAus()` bleibt für die Spec mit langer Bestellung.
- `screenshots.mjs` importiert `zeigeAlleAn()`; Import und Aufruf entfallen, sonst bricht `make website-screenshots` ab.

### Acceptance criteria

- [ ] Ein Tipp wählt eigene und fremde Positionen und öffnet das Blatt mit der vollen Summe: `pnpm --dir frontend exec vitest run src/service/table/ZahlungTab.test.tsx --reporter=verbose | grep '✓.*kassiert ohne Auswahl alle offenen Positionen'`
- [ ] Fremde Positionen sind ohne Tipp sichtbar und tragen den Namen: `pnpm --dir frontend exec vitest run src/service/table/ZahlungTab.test.tsx --reporter=verbose | grep '✓.*zeigt fremde Positionen offen mit Namen'`
- [ ] Der Direktverkauf sperrt „Kassieren" ohne Auswahl und bietet Pfand an: `pnpm --dir frontend exec vitest run src/service/direktverkauf/DirektverkaufTab.test.tsx --reporter=verbose | grep '✓.*bietet ohne Auswahl nur die Pfandrückgabe an'`
- [ ] Abschluss und Pfandrückgabe laufen über die neuen Knöpfe: `grep -q 'Alles kassieren' e2e/support/servicekraft.ts && ! grep -rq --exclude-dir=node_modules 'zeigeAlleAn' e2e && E2E_STACK_PORT=8091 E2E_STACK_PROJECT=jotti-e2e-uiux ./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test kassenabschluss pfandrueckgabe tischservice`

## Phase 12: Große Tippflächen, ganze Produktzeile

**Depends on**: 11

**Files**: `frontend/src/components/ui/button.tsx`, `frontend/src/components/ui/tabs.tsx`, `frontend/src/components/ui/dropdown-menu.tsx`, `frontend/src/components/common/UserDropdown.tsx`, `frontend/src/service/ServiceLayout.tsx`, `frontend/src/service/ProductList.tsx`, `frontend/src/service/Stepper.tsx`, `frontend/src/service/Stepper.test.tsx`, `frontend/src/service/CommentField.tsx`, `frontend/src/service/Receipt.tsx`, `frontend/src/service/StornoDrawer.tsx`, `frontend/src/service/VorgangHistorie.tsx`, `frontend/src/service/kassieren/KassierAbschluss.tsx`, `frontend/src/service/kassieren/BarzahlungFelder.tsx`, `frontend/src/service/kassieren/AufrundenChips.tsx`, `frontend/src/service/table/BestellungAbschluss.tsx`, `frontend/src/service/table/BestellungTab.test.tsx`, `frontend/src/service/table/HistorieUmbuchungDrawer.tsx`, `frontend/src/service/table/TablePage.tsx`, `frontend/src/service/table/TischHistorie.tsx`, `frontend/src/service/direktverkauf/DirektverkaufPage.tsx`, `e2e/support/viewport.ts`, `e2e/tests/tischservice-viewport-ueberlauf.mobile.spec.ts`, `e2e/tests/variantenname-umbruch.mobile.spec.ts`

### What to build

- `button.tsx` bekommt die Größen `touch` (48 px) und `abschluss` (56 px). Admin-Seiten behalten ihre Größen.
- Im Service sind Reiter, Kategorie-Chips, „Kommentar" und Zweitknöpfe 48 px hoch. Der Zurück-Link füllt die Höhe des Kopfs.
- Der Bestätigen-Knopf in Bestellung, Zahlung, Storno und Umbuchung ist 56 px hoch. „Abbrechen" folgt mit 16 px Abstand.
- Betragsfelder, Positionskommentar, Ziel-Tisch und die Knöpfe im Historien-Detail sind heute 36 px hoch und bekommen mindestens 44 px.
- Das Benutzermenü ist mindestens 220 px breit, seine Einträge 48 px hoch. „Zu Direktverkauf wechseln" steht ungekürzt.
- `ProductList.tsx — VariantRow()`: Ein Tipp irgendwo in der Zeile fügt ein Stück hinzu.
  Der Plus-Knopf spannt dafür eine unsichtbare Fläche über die Zeile und behält den Namen „Variante hinzufügen". Minus liegt darüber.
- Der Produktname steht in 16 px und normaler Textfarbe über seinen Varianten.
- Ab 768 px Breite der Produktliste (Container-Abfrage) stehen die Produkte zweispaltig. Die Kategorieleiste klebt in beiden Anordnungen oben.
- `viewport.ts — erwarteTouchGroessen(page, screen)` (neu) misst jedes sichtbare Bedienelement einer Service-Seite. Unter 44 px Höhe oder Breite scheitert sie und nennt das Element.
  Die Überlauf-Spec ruft sie für Tische, Bestellen, Kassieren, Historie, Direktverkauf und die offenen Blätter auf.

### Acceptance criteria

- [ ] Kein Bedienelement im Service liegt unter 44 px: `grep -q 'erwarteTouchGroessen' e2e/tests/tischservice-viewport-ueberlauf.mobile.spec.ts && E2E_STACK_PORT=8091 E2E_STACK_PROJECT=jotti-e2e-uiux ./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test tischservice-viewport-ueberlauf`
- [ ] Ein Tipp auf den Variantennamen legt ein Stück in den Korb, Minus nimmt eines heraus: `E2E_STACK_PORT=8091 E2E_STACK_PROJECT=jotti-e2e-uiux ./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test variantenname-umbruch -g 'Tipp auf den Namen'`
- [ ] Zeilen springen nicht, die Kategorieleiste klebt weiter: `grep -q 'touch:' frontend/src/components/ui/button.tsx && E2E_STACK_PORT=8091 E2E_STACK_PROJECT=jotti-e2e-uiux ./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test variantenname-umbruch produktliste-sticky-split drawer-tableiste-inert`

## Phase 13: Erster Start

**Depends on**: 3, 4

**Files**: `frontend/src/components/common/PasswordForm.tsx`, `frontend/src/components/common/PasswordForm.test.tsx`, `frontend/src/components/common/LoginForm.tsx`, `frontend/src/components/common/LoginForm.test.tsx`, `frontend/src/lib/einladung.ts` (neu), `frontend/src/lib/einladung.test.ts` (neu), `frontend/src/admin/AdminSidebar.tsx`, `frontend/src/admin/AdminSidebar.test.tsx`, `frontend/src/admin/reporting/ErststartListe.tsx` (neu), `frontend/src/admin/reporting/ErststartListe.test.tsx` (neu), `frontend/src/admin/reporting/AdminDashboardPage.tsx`, `frontend/src/admin/reporting/AdminDashboardPage.test.tsx`, `frontend/src/admin/reporting/LiveReportingSection.tsx`, `frontend/src/admin/reporting/LiveReportingSection.test.tsx`, `frontend/src/admin/reporting/UebersichtStatusZeile.tsx`, `e2e/tests/admin-benutzer-verwalten.spec.ts`, `docs/leitfaden/installation.md`

### Context

- `plan-windows-einzeldatei` Phase 10 öffnet aus der Status-Seite `<Adresse>/set-password#benutzer=admin&code=<Code>`. Diese Phase liefert die Gegenseite und hängt nicht von ihr ab.
- Nach dem Setzen des Passworts landet der Benutzer heute auf einem leeren Login.

### What to build

- `einladung.ts — leseEinladung(hash)` (neu) liefert Benutzername und Code aus dem Fragment. Ein Code, der nicht aus sechs Ziffern besteht, zählt als leer.
- `PasswordForm.tsx` füllt beide Felder vor und entfernt das Fragment sofort mit `history.replaceState` aus Adresse und Verlauf.
- Nach dem Setzen meldet sich das Formular mit dem neuen Passwort selbst an und öffnet die Startseite der Rolle. Es setzt das Token und leert den Query-Cache wie `LoginForm.tsx`. Scheitert nur die Anmeldung, geht es auf `/login`.
- `LoginForm.tsx` leitet bei `no_password_set` auf `/set-password#benutzer=<Name>` weiter. Dort steht: „Leg zuerst dein eigenes Passwort fest."
- `ErststartListe.tsx` ersetzt den leeren Zustand der Übersicht, solange noch nie eine Kassensitzung abgeschlossen wurde und keine offen ist.
  Jede Zeile führt auf ihre Seite und hakt sich aus vorhandenen Abfragen selbst ab:

| Zeile                | Erledigt, wenn                                    | Ziel                    |
| -------------------- | ------------------------------------------------- | ----------------------- |
| Vereinsdaten         | `useBetreiber()` meldet `istVollstaendig`         | `/admin/finanzamt`      |
| TSE                  | TSE eingerichtet und `istTestUmgebung()` falsch   | `/admin/finanzamt`      |
| Produkte             | mindestens eine aktive Variante                   | `/admin/produkte`       |
| Tische               | mindestens ein aktiver Tisch                      | `/admin/tische`         |
| Helfer               | mindestens ein aktiver Benutzer außer dem eigenen | `/admin/benutzer`       |
| Drucker (freiwillig) | eine Druckstation oder ein Zusatzdrucker mit IP   | `/admin/druckstationen` |
| Kasse öffnen         | nie, letzte Zeile mit Knopf                       | `/admin/kasse`          |

- Eine TSE in der Testumgebung hakt nicht ab und trägt den Zusatz „nur zum Testen". Die Zeile Tische trägt „nicht nötig für Direktverkauf".
- „Finanzamt & TSE" steht in der Seitenleiste unter „Vorbereitung".
- Ohne eingerichteten Drucker zeigt die Statuszeile „Kein Drucker eingerichtet" statt „Drucker bereit".
- `installation.md` beschreibt den Weg: Passwort festlegen, danach seid ihr angemeldet, dann die Liste abarbeiten. Texte zu `jotti.exe` gehören `plan-windows-einzeldatei` Phase 13.

### Acceptance criteria

- [ ] Fragment mit Name und Code wird gelesen, falsche Codes nicht: `pnpm --dir frontend exec vitest run src/lib/einladung.test.ts`
- [ ] Felder sind vorbelegt, die Adresse ist danach ohne Code: `pnpm --dir frontend exec vitest run src/components/common/PasswordForm.test.tsx --reporter=verbose | grep '✓.*übernimmt die Einladung und löscht sie aus der Adresse'`
- [ ] Wer noch kein Passwort hat, landet mit seinem Namen auf der richtigen Seite: `pnpm --dir frontend exec vitest run src/components/common/LoginForm.test.tsx --reporter=verbose | grep '✓.*führt ohne Passwort zum Festlegen'`
- [ ] Zeilen haken sich ab, und die Liste verschwindet nach dem ersten Abschluss: `pnpm --dir frontend exec vitest run src/admin/reporting/ErststartListe.test.tsx`
- [ ] Ohne Drucker meldet die Übersicht keinen bereiten Drucker: `pnpm --dir frontend exec vitest run src/admin/reporting/AdminDashboardPage.test.tsx --reporter=verbose | grep '✓.*nennt einen fehlenden Drucker beim Namen'`
- [ ] Ein Helfer ist nach dem Setzen des Passworts angemeldet: `! grep -q "username: 'petra'" e2e/tests/admin-benutzer-verwalten.spec.ts && E2E_STACK_PORT=8091 E2E_STACK_PROJECT=jotti-e2e-uiux ./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test admin-benutzer-verwalten`

## Phase 14: Tische und Produkte in einem Zug

**Depends on**: 3

**Files**: `backend/domain/tisch/namen.go` (neu), `backend/domain/tisch/namen_test.go` (neu), `backend/api/stammdaten/tisch/application/command.go`, `backend/api/stammdaten/tisch/application/command_test.go`, `backend/api/stammdaten/tisch/http/command_handler.go`, `backend/api/stammdaten/tisch/http/command_handler_test.go`, `backend/repository/tisch_repo/repo.go`, `backend/repository/tisch_repo/repo_integration_test.go`, `backend/repository/repotest/tisch.go`, `backend/api/stammdaten/produkt/application/command.go`, `backend/api/stammdaten/produkt/application/command_test.go`, `backend/api/stammdaten/produkt/http/command_handler.go`, `backend/api/stammdaten/produkt/http/command_handler_test.go`, `backend/repository/produkt_repo/repo.go`, `backend/repository/produkt_repo/repo_integration_test.go`, `backend/repository/repotest/produkt.go`, `frontend/src/admin/tables/NewTischDialog.tsx`, `frontend/src/admin/tables/AdminTablesPage.tsx`, `frontend/src/admin/tables/TischBackend.ts`, `frontend/src/admin/tables/Tische.test.tsx`, `frontend/src/admin/products/NewProductDialog.tsx`, `frontend/src/admin/products/ProduktBackend.ts`, `frontend/src/admin/products/Products.test.tsx`, `e2e/tests/admin-tische-verwalten.spec.ts`, `e2e/tests/admin-produkte-verwalten.spec.ts`, `e2e/tests/admin-kontrast-axe.spec.ts`

### What to build

- `/admin/create-tisch` nimmt optional `anzahl` (1 bis 50) und antwortet mit `{"ids": […]}` statt `{"id": …}`. Ohne `anzahl` entsteht ein Tisch mit genau dem eingegebenen Namen.
- `namen.go — NaechsteNamen(basis, anzahl, vorhandene)` (neu) bildet „<Basis> <Nummer>" und zählt ab der höchsten vorhandenen Nummer weiter.
  „Tisch" mit 3 ergibt „Tisch 1" bis „Tisch 3", bei vorhandenem „Tisch 20" „Tisch 21" bis „Tisch 23". Gelöschte Tische zählen nicht.
- Alle Tische entstehen in einer Transaktion; verstößt ein Name gegen `TischNameSchema`, entsteht keiner.
- Der Dialog bekommt den Schalter „Mehrere Tische" mit dem Feld „Anzahl" und zeigt die Vorschau „Tisch 1 bis Tisch 20".
  Die Vorschau rechnet nur für die Anzeige aus der geladenen Liste. Verbindlich zählt das Backend.
- `/admin/create-produkt` nimmt optional `variante` mit `name` und `preisCents`. Produkt und Variante entstehen in einer Transaktion. Ohne das Feld bleibt der Aufruf wie heute.
- Der Produktdialog fragt „Preis" und „Name der Variante" ab, vorbelegt mit „Normal". Darunter: „Weitere Größen legst du danach an."
- Die Specs legen Produkt samt Preis in einem Dialog an und eine Reihe von drei Tischen.

### Acceptance criteria

- [ ] Die Nummern setzen die vorhandene Reihe fort: `cd backend && go test -count=1 -run '^TestNaechsteNamen$' -v ./domain/tisch/ | grep -- '--- PASS: TestNaechsteNamen '`
- [ ] Scheitert ein Tisch der Reihe, entsteht keiner: `TEST_PG_CONTAINER=jotti-pg-uiux TEST_PG_PORT=5462 TEST_PKG='./repository/tisch_repo/' TEST_RUN='^TestCreateTische_AllesOderNichts$' make check-integration | grep -- '--- PASS: TestCreateTische_AllesOderNichts '`
- [ ] Produkt und erste Variante entstehen gemeinsam oder gar nicht: `TEST_PG_CONTAINER=jotti-pg-uiux TEST_PG_PORT=5462 TEST_PKG='./repository/produkt_repo/' TEST_RUN='^TestCreateProdukt_MitVariante$' make check-integration | grep -- '--- PASS: TestCreateProdukt_MitVariante '`
- [ ] Beide Dialoge führen in einem Zug zum Ziel: `grep -q 'Mehrere Tische' e2e/tests/admin-tische-verwalten.spec.ts && E2E_STACK_PORT=8091 E2E_STACK_PROJECT=jotti-e2e-uiux ./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test admin-tische-verwalten admin-produkte-verwalten admin-kontrast-axe`

## Phase 15: TSE-Seite mit Titel und sicherer Ablage

**Depends on**: none

**Files**: `frontend/src/admin/tse/TSEEinrichtungPage.tsx`, `frontend/src/admin/tse/TSEEinrichtungPage.test.tsx` (neu), `frontend/src/admin/tse/TSEKonfigurationSection.tsx`, `frontend/src/admin/tse/TSEKonfigurationSection.test.tsx`, `frontend/src/admin/tse/TSEEinrichtungWizard.tsx`, `frontend/src/admin/tse/TSEEinrichtungWizard.test.tsx`, `frontend/src/admin/tse/ErgebnisSchritt.tsx`, `docs/leitfaden/tse-sonderfaelle.md`

### What to build

- Die Seite trägt den Titel „TSE einrichten" über `AdminPageHeader` und den Link „Anleitung öffnen" auf `https://jotti.rocks/docs/leitfaden/tse-einrichten/`.
- „Manuelle Konfiguration (Experten)" ist zugeklappt (`components/ui/collapsible.tsx`). Nach den Zugangsdaten ist sie ausgeblendet, bis der Assistent endet.
  Sie bleibt bei „TSE in nicht übernehmbarem Zustand" und bei „Verbindung mit Auffälligkeiten" stehen. Beide Texte verweisen auf die Einrichtung „unten".
- `ErgebnisSchritt.tsx — GeheimnisVerwahrung()` bekommt „Kopieren" und „Blatt drucken", ebenso die unvollständige Einrichtung.
  - „Kopieren" schreibt PUK und PIN mit Beschriftung in die Zwischenablage. Fehlt `navigator.clipboard` oder lehnt der Browser ab, sagt ein Hinweis: „Bitte abschreiben."
  - „Blatt drucken" ruft `window.print()`; die übrige Seite trägt `print:hidden` wie beim Tagesbericht. Der Ausdruck enthält nur Vereinsname, TSS-ID, PUK, PIN und Datum.
    Darunter steht: „Getrennt von der Kasse aufbewahren." Den Vereinsnamen liefert `useBetreiber()`, die TSS-ID steht in `ergebnis.tssId`.
- Der Verwahr-Haken bleibt Pflicht.
- Bestehende Beschriftungen des Assistenten ändern sich nicht.
- `tse-sonderfaelle.md`: Schritt 2 der manuellen Konfiguration beginnt mit „Klappt den Kasten … auf und tragt …".

### Acceptance criteria

- [ ] Die Experten-Eingabe ist zu und während des Assistenten weg: `pnpm --dir frontend exec vitest run src/admin/tse/TSEEinrichtungPage.test.tsx --reporter=verbose | grep '✓.*blendet die manuelle Konfiguration während der Einrichtung aus'`
- [ ] „Kopieren" legt PUK und PIN beschriftet ab: `pnpm --dir frontend exec vitest run src/admin/tse/TSEEinrichtungWizard.test.tsx --reporter=verbose | grep '✓.*kopiert PUK und PIN mit Beschriftung'`
- [ ] „Blatt drucken" druckt Vereinsname, PUK und PIN: `pnpm --dir frontend exec vitest run src/admin/tse/TSEEinrichtungWizard.test.tsx --reporter=verbose | grep '✓.*druckt das Blatt mit Vereinsname, PUK und PIN'`
- [ ] Zitate im Leitfaden stimmen: `grep -q 'Klappt den Kasten' docs/leitfaden/tse-sonderfaelle.md && make check-repo`

## Phase 16: Schmale Bildschirme und Kontrast

**Depends on**: 2, 12, 13

**Files**: `frontend/src/admin/kasse/LaufenderBetriebSection.tsx`, `frontend/src/admin/kasse/KasseAbschliessenSection.tsx`, `frontend/src/admin/reporting/ReportingResults.tsx`, `frontend/src/admin/users/Users.tsx`, `frontend/src/admin/users/UserRow.tsx`, `frontend/src/admin/users/UsersSpalten.ts`, `frontend/src/components/ui/badge.tsx`, `frontend/src/components/common/FormFields.tsx`, `frontend/src/components/common/PasswordForm.test.tsx`, `frontend/src/service/table/TischHistorie.tsx`, `frontend/src/service/table/ZahlungTab.tsx`, `e2e/support/viewport.ts`, `e2e/support/axe.ts` (neu), `e2e/tests/admin-kontrast-axe.spec.ts`, `e2e/tests/admin-schmal.spec.ts` (neu), `e2e/tests/service-kontrast-axe.mobile.spec.ts` (neu)

### What to build

- Knopfzeile bei Einlage und Entnahme und die Vergleichszeile am Abschluss brechen um.
- Steuertabelle und Benutzerzeilen stehen unter 640 px gestapelt, mit Beschriftung je Wert. Im Ausdruck bleibt die Tabelle.
- `viewport.ts — erwarteKeinenHorizontalenUeberlauf()` prüft auch jeden Behälter im Hauptbereich. Ausgenommen sind Behälter mit `overflow-x: auto` oder `scroll`, gekürzte Texte mit `text-overflow: ellipsis` und `sr-only`-Elemente.
- `admin-schmal.spec.ts` (neu) ruft sie bei 390 px für Übersicht, Kassentag, Berichte, Helfer, Tische, Produkte und Finanzamt auf.
- Die Variante `warn` in `badge.tsx` nutzt im hellen Design `text-amber-800`.
- `OTPField` bekommt die Beschriftung „Einmalpasswort (6 Ziffern)"; der Satz „Gib deinen Code ein." entfällt.
- `ItemGroup` trägt `role="list"`, ihre Einträge in `TischHistorie.tsx` und `ZahlungTab.tsx` aber keine Rolle. Sie bekommen `role="listitem"`, die Historien-Knöpfe über ein umschließendes Element.
- In `TischHistorie.tsx` weicht `text-emerald-600` einem Grün mit Kontrast 4,5:1. Weitere Befunde behebt die Phase in der Datei, die axe nennt.
- `axe.ts` (neu) nimmt die Prüfung aus `admin-kontrast-axe.spec.ts` auf und bekommt die Regeln als Argument.
  Der Admin-Lauf prüft weiter nur `color-contrast`, der Service-Lauf zusätzlich `aria-required-children`.
  `service-kontrast-axe.mobile.spec.ts` (neu) prüft Tische, Bestellen, Kassieren, Historie, Direktverkauf und `/set-password` in hell und dunkel.

### Acceptance criteria

- [ ] Kein Admin-Bereich schneidet bei 390 px Inhalt ab: `E2E_STACK_PORT=8091 E2E_STACK_PROJECT=jotti-e2e-uiux ./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test admin-schmal`
- [ ] Service-Bildschirme und Passwortseite bestehen axe in beiden Designs: `E2E_STACK_PORT=8091 E2E_STACK_PROJECT=jotti-e2e-uiux ./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test service-kontrast-axe`
- [ ] Bestehende Layoutprüfungen gelten weiter: `grep -q 'support/axe' e2e/tests/admin-kontrast-axe.spec.ts && E2E_STACK_PORT=8091 E2E_STACK_PROJECT=jotti-e2e-uiux ./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test admin-kontrast-axe admin-finanzamt-einrichtung tischservice-viewport-ueberlauf`

## Phase 17: Ein Wort je Sache, eine Schrift

**Depends on**: 15, 16

**Files**: `frontend/src/admin/kasse/EroeffnenSection.tsx`, `frontend/src/admin/kasse/KassensitzungPage.test.tsx`, `frontend/src/admin/components/reporting/hooks.ts`, `frontend/src/admin/reporting/ReportingResults.tsx`, `frontend/src/admin/reporting/ReportingResults.test.tsx`, `frontend/src/admin/reporting/KassenberichtePage.tsx`, `frontend/src/admin/reporting/KassenberichtePage.test.tsx`, `frontend/src/admin/reporting/VerkaufStatistik.tsx`, `frontend/src/admin/reporting/SitzungsListe.tsx`, `frontend/src/admin/reporting/LiveReportingSection.tsx`, `frontend/src/admin/reporting/LiveReportingSection.test.tsx`, `frontend/src/admin/reporting/AdminDashboardPage.test.tsx`, `frontend/src/admin/tse/TSEKonfigurationSection.tsx`, `frontend/src/admin/tse/setupFehler.ts`, `frontend/src/admin/users/EinmalcodeDialog.tsx`, `frontend/src/admin/users/RoleField.tsx`, `frontend/src/service/direktverkauf/DirektverkaufPage.tsx`, `frontend/src/service/pfand/PfandrueckgabenAbschnitt.tsx`, `frontend/src/service/table/TablePage.tsx`, `frontend/src/service/table/TablePage.test.tsx`, `frontend/src/lib/errorMessages.ts`, `frontend/src/index.css`, `frontend/package.json`, `frontend/pnpm-lock.yaml`, `docs/language.md`, `docs/leitfaden/veranstaltungstag.md`, `docs/leitfaden/installation.md`

### What to build

- Jeder sichtbare Text mit „Kassensitzung" sagt „Kassentag", etwa „Kassentag eröffnen" und „Noch kein abgeschlossener Kassentag". Bezeichner, API-Felder und Kommentare bleiben.
- `EinmalcodeDialog.tsx` beschriftet den Code mit „Einmalpasswort".
- `RoleField.tsx`: „Servicekräfte können bestellen und kassieren."
- Die zweite Statuszeile der Tischseite („Für dich erledigt", „Für dich noch offen") entfällt.
- `@fontsource-variable/space-grotesk` verlässt `package.json`, Lockfile und `index.css`. `--font-heading` zeigt auf Inter. Die Schriften der Website gehören `plan-website`.
- `docs/language.md` hält die Regel fest: Oberfläche „Kassentag" und „Einmalpasswort", sonst „Kassensitzung".
- `veranstaltungstag.md` und `installation.md` zitieren die neuen Beschriftungen.

### Acceptance criteria

- [ ] Kein sichtbarer Text sagt mehr „Kassensitzung"; Importe, Kommentare und Tests zählen nicht: `! grep -rnP '\bKassensitzung(s-\w+)?\b' frontend/src --include='*.ts' --include='*.tsx' | grep -vP "\.test\.tsx?:|^[^:]+:\d+:\s*(//|\*|/\*|\{/\*)|/Kassensitzung'"`
- [ ] Rolle und Tischkopf sind bereinigt: `! grep -rqE 'liefern und kassieren|Für dich (erledigt|noch offen)' frontend/src`
- [ ] Nur Inter wird geladen: `! grep -rqi 'space.grotesk' frontend/package.json frontend/pnpm-lock.yaml frontend/src && make check-frontend`
- [ ] Leitfaden und Oberfläche stimmen überein, alle Abläufe sind grün: `grep -q 'Kassentag eröffnen' docs/leitfaden/veranstaltungstag.md && make check-repo && E2E_STACK_PORT=8091 E2E_STACK_PROJECT=jotti-e2e-uiux ./scripts/e2e-stack.sh pnpm --dir e2e exec playwright test`
