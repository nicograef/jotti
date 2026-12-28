# Plan: Externer Prüfer für den DSFinV-K-Export

> Source PRD: n/a — Goal und Belege stehen in diesem Plan

## Goal

Ein fremder Dienst prüft Export, TAR und QR-Texte aus dem Live-Lauf gegen fiskaly TEST. Er ist eine zweite Meinung zu den eigenen Prüfungen.
Der Plan ist freiwillig und läuft, sobald ein Schlüssel da ist, auch lange nach v1.0.0. Kein anderer Plan und kein Release wartet darauf.

## Architectural decisions

- **Nie Teil eines Releases.** Die Prüfung hat einen eigenen Workflow. `release.yml`, `ci.yml` und `tse-live.yml` rufen ihn nicht auf, auch nicht, wenn der Schlüssel da ist.
  Ein Ausfall des Dienstes oder ein abgelaufener Vertrag hält so keine Version auf.
- **Ohne Schlüssel kein Fehler.** Fehlt das Secret, endet der Lauf grün mit einem Hinweis, dass nichts geprüft wurde.
- **Ein Befund ist ein Fehler zum Nachgehen.** Der Lauf wird rot. Die nächste Version behebt, was sich bestätigt.
- **Nur Testdaten.** Hinaus gehen allein die Dateien des Artefakts `tse-live-export`. Echte Vereinsdaten nie.
- **Eigenes Secret.** Der Job nutzt nur die Umgebung `dsfinvk-pruefer` und sieht die fiskaly-Secrets nicht.

### Was Nico einrichtet

Sobald der Schlüssel da ist: `gh api -X PUT repos/nicograef/jotti/environments/dsfinvk-pruefer`, dann `gh secret set AMADEUSVERIFY_API_KEY --env dsfinvk-pruefer`.

## Inventory

- `.github/workflows/tse-live.yml` — läuft wöchentlich, von Hand und aus `release.yml`; Job `suite` lädt `tse-live-export` mit `export.zip`, `export.tar` und `qr.txt` hoch.
- `scripts/test-tse-live.sh` — erzeugt dieselben Dateien lokal im Ordner `JOTTI_TSE_LIVE_ABLAGE`.
- `docs/compliance.md` §6.1 — nennt die eigenen Nachweise.

## Open questions / Risks

- **Anbieter.** Gastro-MIS hat am 28. Dezember 2026 geantwortet: Die API heißt „Verify as a Service" und ist in Betrieb.
  Sie kostet je geprüfter Transaktion, prüft DSFinV-K 2.4 und hat keinen kostenlosen Testschlüssel. Die Dokumentation steht hinter dem Login.
  Daten einer TEST-TSS sollten laut Support bis auf die Meldungen 203 und 204 bestehen; zugesagt ist das nicht.
  Offen sind der Preis und ob ein Export als eine Transaktion zählt. Der Anbieter klärt beides intern und meldet sich im Ticket. Der Shop zeigt nur das Windows-Programm für 499 € netto je Rechner, ohne API.
  AmadeusVerify ist der einzige gefundene Dienst, der einen fremden Export per API mit Schlüssel prüft. fiskaly nimmt keinen fertigen Export an.
- **Preis passt nicht.** Dann entfällt dieser Plan. Einmalige Prüfungen im Browser bleiben möglich: Caseware nennt kostenlos die Zahl kritischer Fehler, Fiskal-Check (Kassensysteme Nord-Ost) zusätzlich Details für 50 € netto.
- **Alte Dokumentation.** Sie stammt von 2022. Felder und Antworten vor dem Bau gegen einen echten Aufruf prüfen.

## Phase 1: Export, TAR und QR-Texte extern prüfen

**Depends on**: Umgebung `dsfinvk-pruefer` mit `AMADEUSVERIFY_API_KEY`

**Files**: `scripts/dsfinvk-extern-pruefen.sh` (neu), `.github/workflows/dsfinvk-extern.yml` (neu), `docs/compliance.md`

### Context

- `POST https://amadeusverify.de/verify/api/dsfinvk` und `/tar` nehmen die Datei im Feld `archive`, `/qrcode` nimmt den QR-Text. Kopfzeile `authorization: bearer <Key>`; ein TAR darf 5 MB groß sein.
- `/addtse` meldet eine neue TSS an, und jeder Lauf hat eine neue.
- Für eine TEST-TSS sind zwei Meldungen normal: 203 (keine PKI kennt die Seriennummer) und 204 (falsches Root-Zertifikat).

### What to build

- `scripts/dsfinvk-extern-pruefen.sh <Ordner>` schickt `export.zip`, `export.tar` und die Zeilen aus `qr.txt` an den Dienst.
  - Bestanden ist nur „Signatur gültig" ohne andere Meldung als 203 und 204. Jede unbekannte Antwort ist ein Fehler.
  - Ende mit 0 bei bestanden, 1 bei abgelehnt, 2 bei fehlender Datei, fehlendem oder falschem Schlüssel und unerreichbarem Dienst.
  - Der Schlüssel geht über eine Datei an curl, nie über die Befehlszeile.
- `dsfinvk-extern.yml` läuft wöchentlich nach dem Live-Lauf und von Hand. Der Job `extern` lädt das jüngste Artefakt `tse-live-export` von `main` und ruft das Skript auf.
- `docs/compliance.md` §6.1 nennt den Dienst.

### Acceptance criteria

- [ ] Der Dienst bestätigt Export, TAR und QR-Texte: `id="$(gh run list -w dsfinvk-extern.yml -e workflow_dispatch -c "$(git rev-parse HEAD)" -L 1 --json databaseId -q '.[0].databaseId')" && gh run watch "$id" --exit-status >/dev/null && gh run view "$id" --log | grep -q 'Signatur gültig'`
- [ ] Der Dienst lehnt verfälschte Dateien ab, mit dem Schlüssel in der Umgebung: `d="$(mktemp -d)" && for f in export.zip export.tar qr.txt; do printf 'kein Export' >"$d/$f"; done && { ./scripts/dsfinvk-extern-pruefen.sh "$d"; test $? -eq 1; }`
- [ ] Kein anderer Workflow hängt daran: `test -e .github/workflows/dsfinvk-extern.yml && ! grep -ln 'dsfinvk-extern' .github/workflows/ci.yml .github/workflows/release.yml .github/workflows/tse-live.yml`
