# Programm: Etappe 1 der Roadmap

Ausführung der Etappe 1 aus [plan-release-v1.0.0.md](plan-release-v1.0.0.md). Diese Datei ist der einzige Status.

Eine Spur startet, sobald ihre Voraussetzungen auf `main` stehen und einer der vier Plätze frei ist.
QA steht für `plan-qa-automatisierung`, UI für `plan-ui-ux`, WEB für `plan-website`, EZ für `plan-windows-einzeldatei`.

| Spur       | Phasen                 | Voraussetzung        | Postgres-Port, E2E-Port | Status |
| ---------- | ---------------------- | -------------------- | ----------------------- | ------ |
| kasse      | UI 1, 2                | keine                | 5462, 8091              | läuft  |
| fiskal     | QA 1, 2, 3, 4, 5       | keine                | 5461, 8094              | läuft  |
| windows    | EZ 15, 7; QA 10        | keine                | 5464, 8095              | läuft  |
| website    | WEB 1, 2; UI 15        | keine                | 5467, 8093              | läuft  |
| druck      | QA 8; EZ 9; QA 13      | windows              | 5465, 8096              | offen  |
| service    | UI 4, 5, 6, 7, 8       | kasse                | 5462, 8091              | offen  |
| verwaltung | UI 3, 14, 13           | kasse; 13 nach UI 4  | 5463, 8092              | offen  |
| live       | QA 6, 15, 7            | fiskal, kasse        | 5461, 8094              | offen  |
| server     | EZ 18; QA 14, 11, 9    | fiskal, windows      | 5466, 8097              | offen  |
| kassieren  | UI 10                  | UI 7                 | 5468, 8098              | offen  |
| tische     | UI 9, 11, 12, 16, 17   | service, verwaltung  | 5462, 8091              | offen  |

## Regeln

- **Migrationen.** Nummer 20 gehört QA 14. Keine andere Phase legt eine an.
- **Engstellen.** `.github/workflows/ci.yml` und `scripts/areas` gehören zuerst windows, danach druck.
  `Makefile`, `scripts/lib.sh` und `release.yml` gehören zuerst fiskal, danach live, dann server.
- **Doku.** `docs/backlog.md`, `docs/handbuch.md`, `docs/language.md` und `docs/compliance.md` ändern mehrere Spuren. Wer später landet, zieht nach.
- **Kosten.** Nur fiskaly TEST, kostenlos und nur aus den Spuren fiskal und live, nie zugleich.
- **Landen.** Die Leitung landet: Rebase auf `main`, grüner CI-Lauf des Branches, Push.
