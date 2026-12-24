# Programm: Roadmap bis v1.0.0

Ausführung von [plan-release-v1.0.0.md](plan-release-v1.0.0.md), freigegeben für alle Etappen. Diese Datei ist der einzige Status.
Die Tabelle nennt die Etappen 1 und 3 und vorgezogene Teile späterer Etappen; die übrigen Spuren folgen, wenn ihre Etappe beginnt.

Eine Spur startet, sobald ihre Voraussetzungen auf `main` stehen. Höchstens sechs schreiben zugleich.
QA steht für `plan-qa-automatisierung`, UI für `plan-ui-ux`, WEB für `plan-website`, EZ für `plan-windows-einzeldatei`.

| Spur        | Phasen                                       | Voraussetzung                          | Postgres-Port, E2E-Port | Status |
| ----------- | -------------------------------------------- | -------------------------------------- | ----------------------- | ------ |
| kasse       | UI 1, 2                                      | keine                                  | 5462, 8091              | fertig |
| fiskal      | QA 1, 2, 3, 4, 5                             | keine                                  | 5461, 8094              | fertig |
| windows     | EZ 15, 7; QA 10                              | keine                                  | 5464, 8095              | fertig |
| website     | WEB 1, 2; UI 15                              | keine                                  | 5467, 8093              | fertig |
| druck       | QA 8; EZ 9; QA 13                            | QA 13 nach windows                     | 5465, 8096              | fertig |
| service     | UI 4, 5, 6, 7, 8                             | kasse; 8 nach UI 3                     | 5462, 8091              | fertig |
| verwaltung  | UI 3, 14, 13                                 | kasse; 13 nach UI 4                    | 5463, 8092              | fertig |
| live        | QA 6, 15, 7                                  | fiskal, kasse                          | 5461, 8094              | fertig |
| server      | QA 14, 9; EZ 18; QA 11                       | QA 11 nach fiskal und windows          | 5466, 8097              | fertig |
| kassieren   | UI 10                                        | UI 7                                   | 5468, 8098              | fertig |
| tische      | UI 9, 11, 12; Service-Teil von 16, 17        | service, verwaltung; 11 nach kassieren | 5462, 8091              | fertig |
| einzeldatei | EZ 8, 10, 11, 12                             | windows; 10 nach druck und server      | 5447, 8099              | fertig |
| oberflaeche | UI 16, 17 ohne Service-Teil                  | verwaltung                             | 5463, 8092              | fertig |
| pruefstand  | EZ 16, 17                                    | EZ 11; Landen nach EZ 12 und UI 17     | 5464, 8095              | läuft  |
| ohne-zip    | EZ 14                                        | pruefstand gebaut; Landen nach EZ 17   | 5465, 8096              | fertig |
| umzug       | EZ 13                                        | EZ 12; Landen nach EZ 14               | keiner                  | fertig |
| durchgang   | Roadmap 2, Schritt 1 ohne windows/, scripts/ | ohne-zip gebaut; Landen nach EZ 13     | 5461, 8094              | läuft  |
| startseite  | WEB 4, 5, 6 ohne neue Bilder und Umzugstexte | website; Landen nach EZ 13 und WEB 3   | 5467, 8093              | läuft  |
| bilder      | WEB 3                                        | oberflaeche                            | 5462, 8091              | fertig |

## Regeln

- **Migrationen.** Nummer 20 gehört QA 14. Keine andere Phase legt eine an.
- **Engstellen.** `.github/workflows/ci.yml` und `scripts/areas` gehören zuerst windows, danach druck.
  `scripts/lib.sh` und `release.yml` gehören zuerst fiskal, danach live. Im `Makefile` ändert jede Spur nur ihre eigenen Ziele.
- **Doku.** `docs/backlog.md`, `docs/handbuch.md`, `docs/language.md` und `docs/compliance.md` ändern mehrere Spuren. Wer später landet, zieht nach.
- **Kosten.** Nur fiskaly TEST, kostenlos und nur aus den Spuren fiskal und live, nie zugleich.
- **Landen.** Die Leitung landet: Rebase auf `main`, grüner CI-Lauf des Branches, Push.
