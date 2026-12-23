# Backlog

Offene Produktentscheidungen und Folgekandidaten. Die Reihenfolge bis v1.0.0 steht in der
[Roadmap](plans/plan-release-v1.0.0.md).

## Eingeplant bis v1.0.0

| Punkt                                                               | Plan                                             |
| ------------------------------------------------------------------- | ------------------------------------------------ |
| Kassenabschluss lässt sich nach einer Geldbewegung nicht fortsetzen | [UI und UX](plans/plan-ui-ux.md)                 |
| Tische mit eigenen offenen Bestellungen automatisch zeigen          | [UI und UX](plans/plan-ui-ux.md)                 |
| Letzter Admin hat sein Passwort vergessen                           | [Einzeldatei](plans/plan-windows-einzeldatei.md) |
| Bondrucker hängt still, Relay meldet nichts                         | [Einzeldatei](plans/plan-windows-einzeldatei.md) |
| Eigenes Backup unter Windows zurückspielen                          | [Einzeldatei](plans/plan-windows-einzeldatei.md) |
| `dsfinvkpruefung` prüft `MaxLength`                                 | [QA](plans/plan-qa-automatisierung.md)           |
| TSE-Tabellen ohne Schutz gegen Löschen in der Datenbank             | [QA](plans/plan-qa-automatisierung.md)           |
| Bons auf Druckern mit 42 Zeichen je Zeile                           | [QA](plans/plan-qa-automatisierung.md)           |
| Anfrage-Mail ohne Zeilenumbrüche                                    | [Website](plans/plan-website.md)                 |
| Englische Domänennamen im Frontend                                  | [Roadmap](plans/plan-release-v1.0.0.md)          |

## Produktentscheidungen

- [ ] `GetEigeneUebersicht` im Barrierestatus: liest weiter `GetOffeneKassensitzungNr`; die eigene
      Übersicht der Servicekraft zeigt Nullen, solange die Kassensitzung `wird_abgeschlossen` ist.
      Auf `GetAktiveKassensitzung` umstellen oder die Nullen hinnehmen.
- [ ] Login-Formular: `frontend/src/lib/AuthBackend.ts` prüft den Login mit dem vollen
      `PasswordSchema` (min 6/max 72). Das verrät die Passwort-Policy; der Login-Endpunkt prüft
      nur trim + min 1. Eigenes Login-Schema (trim + min 1).
- [ ] Rabatt und Gutschrift: Ein Verein fragt danach. Eine Gutschrift für ein reklamiertes Getränk deckt
      die Stornierung ab. Ein Rabatt bräuchte eine negative Positionszeile vom Typ „Rabatt" je Steuersatz
      (DSFinV-K Tz. 4.2.4) und Folgeversionen der Zahlungs-Events. Offen: nur bei weiterer Nachfrage.

## Folgekandidaten

- [ ] `scripts/check-ui-labels.sh` prüft das Vorkommen zitierter Bedienelemente in `frontend/src`;
      ein Zitat, das nur als Bezeichner oder Kommentar vorkommt, läuft durch. Treffer in
      Bezeichnern und Kommentaren ausschließen — schärfer ginge es nur gegen gerenderte Texte.
- [ ] `backend/repository/repotest/kassenjournal.go` kann keine Summe der Differenzbuchungen ≠ 0
      abbilden; den unterscheidenden Fall deckt nur der Integrationstest. Abbildbar machen.
- [ ] `tisch_sessions.unbezahlte_positionen` persistiert `[]kasse.Position` (ohne JSON-Tags,
      PascalCase-Schlüssel) als Projektion; außerhalb des Event-Vertragsgates, ein Umbenennen der
      Felder wäre ein Bruch persistierter Daten. Guard ergänzen oder als Kommentar am
      Projektionstyp festhalten.
- [ ] `api/auth/http/command_handler.go` ruft `user.PasswordSchema.Required()` auf dem geteilten
      Paket-Schema auf (zog mutiert in place) — latente Falle, heute ohne Auswirkung. Eine Kopie
      verwenden.
- [ ] Status-Seite: Eine alte `install.json` mit einer Subdomain, die den Subdomain-Regex verletzt,
      lässt den Proxy nur mit der internen CA weiterlaufen. Die Status-Seite rät dann zu einem
      Neustart, der nichts ändert. Der Fall ist theoretisch, weil acme-dns Kleinbuchstaben-UUIDs
      vergibt.
- [ ] Umlaute auf Epson-Bondruckern (#144): jotti druckt in PC437 (`ESC t 0`), der Testbon zeigt
      eine Umlautzeile. Offen: Druckprobe auf Epson TM-T20IV und Sam4s Hcube. Danach #144 schließen.
- [ ] Migration vorab gegen eine Kopie prüfen: `make prod-update` sichert vor der Migration und nennt
      bei einem Fehlschlag den Restore-Weg. Eine Migration, die an Bestandsdaten scheitert, fällt aber
      erst im Live-Stack auf. Dort bleibt `schema_migrations` auf `dirty = true`, und der Stack fährt
      nicht hoch. `scripts/prod-backup-verify.sh` spielt den Dump schon in ein Wegwerf-Postgres. Vor
      `up -d` dort das `jotti-migrate`-Image der Zielversion laufen lassen. Dessen `CMD` erwartet den
      Host `postgres`. Unter Windows spielt die geplante
      [Einzeldatei](plans/plan-windows-einzeldatei.md) das Backup selbst zurück.
- [ ] IPv6 im Public-Stack: `app-network` hat kein IPv6. Alle Handys mit IPv6 erscheinen deshalb unter einer
      Adresse und teilen sich das Limit von 30 Anfragen pro Sekunde. Kein Verein hat das gemeldet.
      `enable_ipv6` braucht Docker 27 auf den Servern. Angehen, sobald ein Verein Fehler 429 meldet.
- [ ] Lasttest nach v1.0.0: Die FAQ legt jotti auf Teams bis 30 Helfer aus, der Self-Hosting-Leitfaden
      nennt einen kleinen VPS. Keine Messung stützt beides, das Repo hat keinen Lasttest. Ein Verein
      fragt nach der Grenze unter hoher Last. Einmal messen: 30 Servicekräfte buchen und kassieren
      parallel gegen den Prod-Stack mit fiskaly-Testumgebung. Das Ergebnis als Grenze in FAQ und
      Leitfaden eintragen.
- [ ] WLAN mit mehreren Access Points: Ein Verein hatte drei Router unter derselben SSID. Jedes Handy
      musste nach einem Wechsel die Adresse neu eingeben; mit einem Router lief es. Das WLAN hatte kein Internet,
      mobile Daten waren aus. Ursache klären und in die Fehlersuche des Leitfadens aufnehmen.
- [ ] Visual-C++-Laufzeit ohne Internet: `jotti.exe` lädt sie beim ersten Start von Microsoft. Zwei Wege machen
      das überflüssig. Erstens Postgres selbst mit MinGW-w64 bauen: Das braucht weder die Dateien noch
      eine Lizenz von Microsoft (ungeprüft). Zweitens die drei DLLs mitliefern: Das verlangt eine
      Visual-Studio-Lizenz und einen Zusatz in den Nutzungsbedingungen. Nach v1.0.0 entscheiden.
- [ ] Eigener Testserver bei netcup: Der Server-Test läuft in einer VM auf dem Entwicklungsrechner. Er
      prüft weder öffentliches DNS noch das echte Let's Encrypt. Ein kleiner Server (VPS Lite 1, 5,86 € im
      Monat, Stand 23. Dezember 2026) ließe sich vor jedem Lauf per REST-API neu aufsetzen
      (`POST /api/v1/servers/{serverId}/image`). Die Anmeldung verfällt laut Forum nach 30 Tagen ohne Nutzung.
- [ ] DSFinV-K 3.0: Der Export folgt der DSFinV-K 2.4. Version 3.0 gilt für Aufzeichnungen nach dem
      31.12.2028 und ist nach dem 31.12.2027 wahlweise anwendbar (BMF 30.10.2026). 2.4 gegen 3.0
      abgleichen, Einstieg ist der Änderungsnachweis. Danach ein PRD für die Migration schreiben.
      Wer 3.0 vor dem 1.1.2029 nutzt, muss ab da auch den neuen AEAO zu § 146a anwenden. Beides zusammen umstellen.
- [ ] Devcontainer: Image und Features folgen dem Handbuch, ein Build damit steht aus. Einmal bauen und
      `make check-all` darin laufen lassen.
