# Entwickler-Handbuch: jotti

Architektur-Referenz: Bounded Contexts, Invarianten und Design-Entscheidungen. Feld-Schemata stehen im Code (`backend/domain/`, `database/migrations/`), Start und Betrieb im [README](../README.md) und im [Leitfaden](leitfaden/was-ist-jotti.md). Fachbegriffe: [language.md](language.md). Anforderungs-IDs und Nicht-Ziele: [anforderungen.md](anforderungen.md). Rechtsgrundlagen: [compliance.md](compliance.md).

## 1. Überblick

jotti ist ein self-hosted mPOS-System: Go-Backend, React-Frontend, PostgreSQL. Servicekräfte nutzen ihre eigenen Smartphones (BYOD) im Browser.

Kasse ist event-sourced, weil die Geschichte fachlich zählt: Kassenjournal, Buchhaltung, Compliance. Stammdaten sind CRUD, weil nur ihr aktueller Zustand gebraucht wird. Historische Daten tragen die Fat Events.

## 2. Bounded Contexts

### 2.1 Kontextübersicht

| Context        | Typ                   | Beschreibung                                                                                                                           | Persistenz                                                                                                                                                                                                     |
| -------------- | --------------------- | -------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Kasse          | Core Domain           | Alle finanziellen Geschäftsvorfälle: Bestellen, Bezahlen/Kassieren, Stornieren, Kassenbewegungen, Kassensturz, Tagesabschluss          | Event-Sourcing (Kassenjournal)                                                                                                                                                                                 |
| Fiskalisierung | Supporting Sub-Domain | TSE-Signierung (Outbox, Worker, Watchdog), DSFinV-K-Export, Setup und Kassenidentität                                                  | Outbox (`tse_signaturauftraege`), Störungsprotokoll (`tse_stoerungen`), CRUD (`tse_konfiguration`, `tse_stammdaten`), insert-once `kassenidentitaet`, `tse_stammdaten_je_tss` (eine Zeile je TSS, kein DELETE) |
| Druck/Ausgabe  | Supporting Sub-Domain | Arbeitsbon und Kassenbeleg: Bondruck-Policy, ESC/POS-Formatierung, Druckauftrags-Outbox, Relay-Transport, Druckstationen-Konfiguration | Outbox (`druckauftraege`), CRUD (`druckstationen`, `zusatzdrucker`, `zusatzdrucker_produkte`)                                                                                                                  |
| Stammdaten     | Supporting Sub-Domain | Verwaltung von Produkten, Tischen, Benutzern, Betreiber-Stammdaten (CRUD)                                                              | CRUD                                                                                                                                                                                                           |
| Reporting      | Supporting Sub-Domain | Live-Reporting und Abrechnung: on-demand SQL-Aggregation über das Kassenjournal                                                        | kein eigener Store (reines Read Model)                                                                                                                                                                         |
| Auth           | Generic Sub-Domain    | Login, Logout, Passwort-Management, Token-Verwaltung                                                                                   | Infrastruktur                                                                                                                                                                                                  |

### 2.2 Beziehungen zwischen Kontexten

| Upstream      | Downstream     | Beziehungstyp                 | Beschreibung                                                                                                                                    |
| ------------- | -------------- | ----------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| Stammdaten    | Kasse          | Customer/Supplier + ACL       | Kasse liest Produkte/Tische, friert Daten zum Bestellzeitpunkt in Fat Events ein                                                                |
| Kasse         | Fiskalisierung | Published Event (Outbox)      | Jeder signaturpflichtige Vorgang schreibt einen Signaturauftrag in die Outbox                                                                   |
| Kasse         | Druck/Ausgabe  | Published Event (Outbox)      | Bestellaufnahme und Direktverkauf schreiben Druckaufträge in die Outbox                                                                         |
| Kassenjournal | Reporting      | Open Host Service             | Reporting liest direkt aus `kassenjournal` (SQL-Aggregation, kein eigener Store)                                                                |
| Kasse         | Stammdaten     | Open Host Service (read-only) | Stammdaten liest `tisch_sessions`/`kassensitzungen` für Saldo-Anzeige und Lösch-/Deaktivier-Schutz; nur Projektionsspalten, kein Event-Contract |
| Auth          | Kasse          | Open Host Service             | Token mit Benutzer-ID und Rolle                                                                                                                 |
| Auth          | Stammdaten     | Open Host Service             | Token mit Benutzer-ID und Rolle                                                                                                                 |

Bestellungs-Events frieren alle Produktdaten zum Bestellzeitpunkt ein (Fat Events). Das ist die Anti-Corruption Layer (ACL) der Kasse. Preis- und Stammdaten-Änderungen wirken nur auf künftige Bestellungen, dort sofort und ohne vorherigen Kassenabschluss.

Die read-only Rückkante Kasse→Stammdaten dient dem Tisch-Saldo. Die Admin-Tischliste liest die `tisch_sessions`-Projektion der aktiven Kassensitzung, auch während des Abschlusses. Ein Tisch mit offenem Saldo lässt sich nicht löschen oder deaktivieren, sonst strandete dort Geld. Statuswechsel und saldoerhöhende Buchung serialisieren über die Tisch-Zeile (`FOR UPDATE` gegen `FOR SHARE`), so überholt keine gleichzeitige Buchung die Prüfung.

### 2.3 Laufzeitkomponenten

| Komponente          | Ort                    | Aufgabe                                                                                                   |
| ------------------- | ---------------------- | --------------------------------------------------------------------------------------------------------- |
| Backend             | `backend/`             | API, Signatur-Worker, Watchdog                                                                            |
| Reverse-Proxy       | `reverse-proxy/`       | Caddy: TLS, App-Auslieferung, `/api`, Status-Seite im LAN-Modus                                           |
| Print-Relay         | `windows/relay/`       | Transport der Druckaufträge an die Bondrucker                                                             |
| Windows-Einzeldatei | `windows/einzeldatei/` | `jotti.exe`: alles für den Kassenrechner in einer Datei, ohne Docker (→ [2.4](#24-betrieb-unter-windows)) |
| Resolver            | `resolver/`            | DNS der Zone `lokal.jotti.rocks`, läuft nur beim Maintainer                                               |

Zwei Betriebswege: `jotti.exe` auf dem Kassenrechner und Docker Compose auf einem Server (`docker-compose.prod.yml`, `make prod-*`).

### 2.4 Betrieb unter Windows

**Dienst.** `jotti.exe` richtet den Windows-Dienst `jotti` ein (Anzeigename „jotti Kasse"). Er läuft unter dem virtuellen Konto `NT SERVICE\jotti` und führt `jotti.exe dienst` aus. Postgres läuft als Kindprozess, Backend, Caddy, Status-Seite und Relay laufen im Dienst selbst. Er startet nur über die Konsole, nie mit Windows. Beim Beenden stoppt er Relay, Caddy, Backend und zuletzt Postgres. Nach einem Absturz startet Windows ihn bis zu dreimal je Stunde neu. Fällt Postgres aus, startet der Dienst es bis zu fünfmal in zehn Minuten neu.

**Konsole.** Der Doppelklick ohne Argument verlangt Administratorrechte. Die Konsole richtet ein, übernimmt eine Docker-Installation, aktualisiert und zeigt sonst das Menü. Aufträge an den Dienst liegen als Datei in `auftraege\`, damit sie einen Stromausfall überstehen.

**Ports.** Im lokalen Netz erreichbar sind nur 80 und 443; die Firewall-Regel `jotti-einzeldatei` lässt das lokale Subnetz zu. Postgres (15432), Backend (13000) und Status-Seite (8484) lauschen auf `127.0.0.1`.

**Ablage.**

| Ort                                                               | Inhalt                                                                  | Zugriff                                                 |
| ----------------------------------------------------------------- | ----------------------------------------------------------------------- | ------------------------------------------------------- |
| `%ProgramFiles%\jotti\<version>\`                                 | `jotti.exe`, `postgres\`, `app\`; die aktuelle und die vorige Version   | Dienst und Benutzer lesen, Administratoren schreiben    |
| `%ProgramData%\jotti\`                                            | `last-version`, `install.json` (Zugang zur grünen Adresse)              | Dienst, SYSTEM, Administratoren                         |
| `pgdata\`, `caddy\`, `zugang\`, `backups\`, `logs\`, `auftraege\` | Datenbank, Zertifikate, `zugangsdaten.env`, Dumps, Protokolle, Aufträge | wie oben, mit eigener Rechteliste (DACL) ohne Vererbung |

Den angemeldeten Benutzer schließen die Rechte aus: Über `pgdata\` und `caddy\` könnte er sonst Code als Dienst ausführen. Ein vorgefundenes `pgdata\` nutzt jotti nur, wenn es dem Dienstkonto gehört.

**Backups.** Vor jedem Versionswechsel zieht der Dienst einen Dump (`jotti-<zeit>-<version>.dump`, `pg_dump -Fc`) und liest ihn zur Probe; ohne Dump läuft keine Migration. Fünf bleiben liegen. Kommt die neue Version nicht hoch, spielt die vorige diesen Dump ein. Menüpunkt 5 schreibt einen Dump in einen Ordner nach Wahl, Menüpunkt 3 spielt `.dump` und `.sql` ein.

**Kein Pfad löscht Buchungen.** Beim Einspielen entsteht die neue Datenbank daneben. Die alte heißt danach `pgdata-verworfen-<zeit>`. Auch „jotti entfernen" lässt das Datenverzeichnis stehen. Eine ältere Version verweigert den Start mit neueren Daten.

**Übernahme.** Findet die Konsole ohne eigene Datenbank das Volume `jotti-local_postgres-data`, bietet sie die Übernahme an. Sie liest die Volumes nur, spielt den Dump ein und vergleicht Schema, Zeilen, Zähler und die Prüfsumme des Kassenjournals. Scheitert ein Schritt, laufen die Container wieder.

**Protokolle.** `logs\jotti.log` (JSON, drei Dateien zu 5 MB), `caddy.log`, `postgres-<Wochentag>.log` und `absturz.log`.

## 3. Kasse (Core Domain)

### 3.1 Kassensitzung und Abrechnungskreis

| Begriff          | Scope                            | DSFinV-K-Feld                  | Beschreibung                                                                                                                           |
| ---------------- | -------------------------------- | ------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------- |
| Kassensitzung    | Global, 1× pro Veranstaltungstag | `Z_NR` (Kassenabschlussnummer) | Der administrative Rahmen: Eröffnung durch Admin, Anfangsbestand, Kassenbewegungen, Kassensturz, Tagesabschluss (Z-Bon).               |
| Abrechnungskreis | Pro Tisch pro Kassensitzung      | `ABRECHNUNGSKREIS`             | Die buchhalterische Einheit: Alle Bestellungen, Zahlungen, Stornierungen und Umbuchungen an einem Tisch innerhalb einer Kassensitzung. |

### 3.2 Kassenjournal (Event Store)

Das Kassenjournal (Tabelle `kassenjournal`) ist die chronologische, vollständige, unveränderbare Aufzeichnung im Sinne von § 146 AO. Datenbank-Trigger verhindern UPDATE, DELETE und TRUNCATE.

Tragende Spalten:

- `subject`: Stream-Schlüssel (→ [3.3](#33-subject-design-hierarchische-subjects))
- `version`: aufsteigend pro Subject; der Constraint `UNIQUE(subject, version)` realisiert OCC (→ [6.6](#66-mehrbenutzerfähigkeit-occ))
- `type`: Event-Typ, z. B. `bestellung-aufgenommen:v1`
- `user_id`/`user_name`: Fat Event, Benutzername (Login) zum Zeitpunkt der Aktion, nicht der Klarname
- `kassensitzung_nr`: trägt die Cross-Stream-Aggregationen (Reporting, Kassenbestand) ohne LIKE-Patterns auf Subjects

### 3.3 Subject-Design: Hierarchische Subjects

```
kassensitzung-{nr}                             → Globaler Betriebstag (Kassensitzung)
kassensitzung-{nr}/tisch-{tischId}              → Abrechnungskreis (Tisch-Session)
kassensitzung-{nr}/direktverkauf-{uuid}         → Direktverkauf (ein Stream pro Verkauf)
kassensitzung-{nr}/pfandrueckgabe-{rueckgabeId} → Pfandrückgabe (ein Stream pro Rückgabe)
```

Die Nummer stammt aus `kassensitzungen.z_nr`.

**Tisch-Session-Subject:** entsteht implizit mit der ersten Bestellung oder dem ersten Umbuchungs-Zugang; ein „Tisch-Öffnen"-Event gibt es nicht. Ein einziges Subject für alle Tische würde über `UNIQUE(subject, version)` alle Schreibvorgänge serialisieren.

**Direktverkauf-Subject:** ein eigener Stream pro Barverkauf an der Theke, ohne Projektion. `direktverkauf-getaetigt` ist `version = 1`, jede positionsgenaue Stornierung eine Folge-Version. Stornierbar ist je Position höchstens die verkaufte, noch nicht stornierte Menge; geprüft wird per Replay des Verkauf-Streams. Die Bargeld-Rückgabe ist Teil des Stornos und mindert den Soll-Kassenbestand direkt. Die Direktverkauf-Historie entsteht durch Replay aller `direktverkauf-*`-Events der offenen Kassensitzung.

**Pfandrückgabe-Subject:** ein eigener Stream pro Pfandrückgabe, ohne Projektion, für Tisch und Theke gleich. Versionen und Stornoprüfung folgen dem Direktverkauf. Beide Events tragen die `tischId` (0 = Direktverkauf); darüber zeigt die Tisch- oder Direktverkauf-Historie die Rückgabe im Abschnitt „Pfandrückgaben". Die Tisch-Projektion bleibt unberührt, eine Rückgabe erzeugt kein Guthaben am Tisch.

### 3.4 Tisch-Session (Abrechnungskreis-Aggregat)

Die Tisch-Session ist die transaktionale Grenze für tischbezogene Vorgänge. Jeder Tisch hat je Kassensitzung einen eigenen Stream mit eigener Versionierung und eigenem Saldo. Die Projektion `TischSession` materialisiert den aktuellen Zustand (→ [3.8](#38-synchrone-projektion-crud-entität-und-event-replay)).

### 3.5 Kassensitzung-Lifecycle

Eröffnung (Datum, Bezeichnung, Anfangsbestand) → Betrieb → Kassensturz (Soll-Ist-Abgleich) → Tagesabschluss (Z-Bon, schließt die Kassensitzung). Status: `offen`, `wird_abgeschlossen`, `abgeschlossen`; Übergänge → [3.7](#37-invarianten).

### 3.6 Domain Events

Namen folgen dem Muster `{Substantiv}-{Partizip}:v{N}`. Die Feld-Schemata stehen in `backend/domain/kasse/*_events.go`.

**Tisch-Session-Events** (Subject `kassensitzung-{nr}/tisch-{id}`):

| Event                       | Semantik                                                            | Tragende Constraints                                                                                                                                                    |
| --------------------------- | ------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `bestellung-aufgenommen:v1` | Servicekraft nimmt eine Bestellung am Tisch auf                     | ≥ 1 Position; Produktname, Variante, Kategorie, Steuersatz und Einzelpreis als Fat Event eingefroren; optional `kommentar` je Position, additiv ohne neue Event-Version |
| `zahlung-kassiert:v1`       | Barzahlung kassiert                                                 | Betrag = Summe der gewählten Positionen; Teilzahlungen möglich                                                                                                          |
| `zahlung-kassiert:v2`       | Barzahlung kassiert, mit Pfand-Kennzeichen je Position              | Wie v1; `pfand` je Position beim Kassieren aus dem Produkt eingefroren; neue Zahlungen schreiben nur v2                                                                 |
| `stornierung-erteilt:v1`    | Kassenwirksame Warenrücknahme bezahlter Positionen                  | Genau eine `zahlungId` (FIFO je Zahlung); negativer Umsatz am Ursprungssteuersatz + Bar-Rückgabe; Kommentar Pflicht (min. 3 Zeichen)                                    |
| `bestellung-korrigiert:v1`  | Geldneutrale Stornierung unbezahlter Positionen                     | Positionsbezug; ohne Geld- und Umsatzwirkung; Kommentar optional                                                                                                        |
| `bestellung-umgebucht:v1`   | Geldneutrale Umbuchung unbezahlter Positionen zwischen zwei Tischen | Quell-/Zielstrom mit gemeinsamer `umbuchungId`; ohne Geldwirkung; Kommentar optional                                                                                    |

**Direktverkauf-Events** (Subject `kassensitzung-{nr}/direktverkauf-{uuid}`):

| Event                        | Semantik                                                     | Tragende Constraints                                                                                                            |
| ---------------------------- | ------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------- |
| `direktverkauf-getaetigt:v1` | Barverkauf an der Theke: Bestellen + Zahlen in einem Schritt | Immer `version = 1` des Streams                                                                                                 |
| `direktverkauf-getaetigt:v2` | Wie v1, mit Pfand-Kennzeichen je Position                    | `pfand` je Position aus dem Produkt eingefroren; optional `kommentar` je Position, additiv; neue Verkäufe schreiben nur v2      |
| `direktverkauf-storniert:v1` | Positionsgenauer Storno eines Direktverkaufs                 | Folge-Version im selben Stream; Fat-Positionen; Bargeld-Rückgabe inklusive (→ [3.3](#33-subject-design-hierarchische-subjects)) |

**Pfand-Events** (Subject `kassensitzung-{nr}/pfandrueckgabe-{rueckgabeId}`):

| Event                         | Semantik                                                           | Tragende Constraints                                                                                                                                   |
| ----------------------------- | ------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `pfand-zurueckgegeben:v1`     | Pfandrückgabe: der Gast erhält den Pfandbetrag bar oder verrechnet | Immer `version = 1`; nur Varianten eines Pfand-Produkts; `rueckgabeId` vom Client, eindeutig im Kassenjournal; Kommentar optional                      |
| `pfandrueckgabe-storniert:v1` | Positionsgenaue Stornierung einer Pfandrückgabe                    | Folge-Version im selben Stream; `stornierungId` vom Client, eindeutig im Kassenjournal; `tischId` aus der Rückgabe; Kommentar Pflicht (min. 3 Zeichen) |

Beide Summen sind positiv; das Vorzeichen „Auszahlung" trägt der Event-Typ. Eine Verrechnung schreibt Zahlung oder Direktverkauf und Rückgabe in einer Transaktion, jedes Event mit eigener TSE-Transaktion.

**Kassensitzung-Events** (Subject `kassensitzung-{nr}`):

| Event                           | Semantik                                                              | Tragende Constraints                                                                           |
| ------------------------------- | --------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `kassensitzung-eroeffnet:v1`    | Admin eröffnet die Kassensitzung (Datum, Bezeichnung, Anfangsbestand) | Anfangsbestand (`betragCents`) ist Teil der Eröffnung, kein eigenes Event                      |
| `geldtransit-gebucht:v1`        | Einlage oder Entnahme (`richtung`)                                    | Kommentar Pflicht (min. 3 Zeichen)                                                             |
| `kassensturz-durchgefuehrt:v1`  | Soll-Ist-Abgleich                                                     | Erster Schritt des Kassenabschlusses (→ [3.10](#310-kassensturz))                              |
| `differenz-soll-ist-gebucht:v1` | Differenzbuchung nach Kassensturz                                     | Nur wenn Differenz ≠ 0; eigener Write direkt nach dem Kassensturz (→ [3.10](#310-kassensturz)) |
| `tagesabschluss-erstellt:v1`    | Z-Bon: aggregiert die Kassensitzung und schließt sie                  | → [3.7](#37-invarianten)                                                                       |

### 3.7 Invarianten

#### Tisch-Session-Invarianten

$$\text{Saldo} = \sum \text{Bestellungen} - \sum \text{Zahlungen} - \sum \text{Korrekturen} \pm \sum \text{Umbuchungen}$$

Der Saldo ist die Summe der offenen Positionen und stets ≥ 0. Die Warenrücknahme bezahlter Positionen (`stornierung-erteilt:v1`) verändert ihn nicht; sie wirkt allein auf den Kassenbestand.

- **Kassensitzung-Invariante:** Jeder schreibende Tisch-Vorgang erfordert eine offene Kassensitzung. Sonst antwortet die API mit HTTP 409.
- **Bezahl-Invariante:** Nur bestellte, nicht-stornierte, nicht-bezahlte Positionen können bezahlt werden. Der Betrag ist die Summe der gewählten Positionen, eine Überzahlung daher unmöglich.
- **Stornierungsinvariante:** Nur bestellte, nicht-stornierte Positionen sind stornierbar. Eine „Stornieren"-Anforderung wird serverseitig nach Bezahlstatus aufgeteilt. Noch unbezahlte Positionen werden geldneutral korrigiert (`bestellung-korrigiert:v1`). Bereits bezahlte werden als kassenwirksame Warenrücknahme zurückgenommen (`stornierung-erteilt:v1`). Die Anforderung verlangt immer einen Kommentar (min. 3 Zeichen); das Korrektur-Event selbst lässt ihn leer zu. Je betroffener Zahlung entsteht dabei ein Event mit genau einer `zahlungId`, FIFO nach Zahlung. Die entstehenden Events werden atomar geschrieben, jedes mit eigener TSE-Transaktion; der Saldo bleibt stets ≥ 0.
- **Wiederholungs-Invariante:** Zahlung, Tisch-Stornierung, Umbuchung und Direktverkauf-Stornierung tragen einen Client-Schlüssel je Versuch (`zahlungId`, `stornoId`, `umbuchungId`, `stornierungId`). Ein Retry derselben Auswahl behält ihn, eine neue Auswahl bekommt einen neuen. Bestellung, Zahlung, Pfandrückgabe und Direktverkauf sperren nach einem Versuch ohne Antwort die Auswahl, bis ein Retry den Ausgang klärt (`useVorgang`). Scheitert der Retry immer wieder, zuerst die Historie prüfen, dann den Tab schließen und jotti neu öffnen. Bei Storno und Umbuchung zählen die noch verfügbaren Mengen zum Inhalt. Gleicher Schlüssel mit gleichen Mengen antwortet ohne neue Buchung mit Erfolg, mit anderen Mengen mit 409 `vorgang_abweichend`. Jede Event-ID einer Tisch-Stornierung ist die UUIDv5 aus Schlüssel und Index. So weist der BON_ID-Index auch eine parallele Wiederholung ab. Pfandrückgabe (`rueckgabeId`) und ihre Stornierung (`stornierungId`) folgen derselben Regel mit dem Code `pfandrueckgabe_abweichend`. Zahlung und Direktverkauf mit abweichendem oder fehlendem Pfand antworten ebenfalls mit 409. Bestellung (`bestellungId`), Geldtransit (`geldtransitId`) und Direktverkauf ohne Pfand (`verkaufId`) antworten bei bekanntem Schlüssel mit Erfolg. Sie vergleichen den Inhalt nicht; beim Direktverkauf muss auch der gespeicherte Verkauf unverrechnet sein.
- **Mindestmengen-Invariante:** Jede positionsbasierte Operation erfordert mindestens eine Position.

#### Kassensitzung-Invarianten

| Invariante              | Regel                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| ----------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Einzigkeits-Invariante  | Maximal eine Kassensitzung ist aktiv (`offen` oder `wird_abgeschlossen`).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| Nummern-Invariante      | `z_nr` ist fortlaufend und strikt aufsteigend (Identity-Sequenz beim INSERT in `kassensitzungen`); fehlgeschlagene Eröffnungen können technische Lücken hinterlassen.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| Kassensturz-Reihenfolge | `kassensturz-durchgefuehrt:v1` ist Voraussetzung für `tagesabschluss-erstellt:v1`. Eine Kassensitzung darf mehrere tragen; der letzte gilt.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| Tisch-Saldo-Sperre      | `tagesabschluss-erstellt:v1` ist nur möglich, wenn alle Tisch-Sessions der Kassensitzung Saldo = 0 haben.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| Abschluss-Barriere      | Der Kassenabschluss committet als erste Änderung den Status `wird_abgeschlossen`. Jeder Event-Write liest den Status mit `FOR SHARE`: Er committet vor der Barriere und fällt unter die Tisch-Saldo-Sperre, oder er scheitert. In `wird_abgeschlossen` sind nur die Abschluss-Events erlaubt; der Tagesabschluss setzt in derselben Transaktion `abgeschlossen`. Ein gescheiterter Abschluss setzt den Status zurück auf `offen`, außer bei einem Konflikt mit einem zweiten Abschluss. Weil der zweite so die Barriere des ersten aufheben kann, schreibt jotti ein Abschluss-Event nur in `wird_abgeschlossen` und nur, wenn seit dem Lesen der Summen kein Event dazukam. Sonst endet der Abschluss mit HTTP 409. Nach einem Prozessabbruch bleibt `wird_abgeschlossen` stehen; ein erneuter Abschluss setzt dort fort. |
| Abschluss-Invariante    | `tagesabschluss-erstellt:v1` schließt die KS → Status `abgeschlossen`. Danach keine Events mehr im Stream.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |

> **Keine Bewegungs-Invariante:** Kassenbewegungen werden ohne Prüfung des Soll-Bestands gebucht.

### 3.8 Synchrone Projektion, CRUD-Entität und Event Replay

Die Projektion `tisch_sessions` und die CRUD-Entität `kassensitzungen` ändern sich in derselben Transaktion wie das Event-INSERT (Write-Through). Ein expliziter `StreamType`-Parameter steuert, welche davon ein Event fortschreibt, nicht das Subject. Direktverkauf und Pfandrückgabe schreiben nur ins Kassenjournal.

Die Zustandsberechnung (`ApplyEvent()` in `backend/domain/kasse/tisch_session.go`) ist eine reine Funktion ohne DB-Zugriff. `SaldoCents` wird nach jedem Event einmal aus `UnbezahltePositionen` abgeleitet, statt in jedem Zweig getrennt fortgeschrieben zu werden. `GesamtZahlungenCents` ist ein echter Akkumulator.

**`kassensitzungen`:** wird bei jedem Tisch-Schreibvorgang gelesen (Kassensitzung-Sperre). Anfangsbestand und Kassenbewegungen stehen nicht dort, sie liest eine SQL-Aggregation aus dem Kassenjournal (→ [3.9](#39-kassenbestand-read-model)). Nur der Tagesabschluss summiert die Events der Kassensitzung im Speicher (`ComputeAbschlussSummen`).

**`tisch_sessions`:** eine Zeile pro Subject. Operative Queries lesen die Projektion, die Historie liest den Event-Stream. Jeder Backend-Start berechnet die Projektion aus dem Kassenjournal neu (`RebuildAllProjections`). Ein Fehler dabei bricht den Start ab.

### 3.9 Kassenbestand (Read Model)

SQL-Aggregation über das Kassenjournal (eine `SELECT`-Query über `kassensitzung_nr`):

$$\text{Soll} = \text{Anfangsbestand}_{\text{KS}} + \sum_{\text{Tische}} \text{Zahlungen} - \sum_{\text{Tische}} \text{Warenrücknahmen} + \sum \text{Direktverkauf} - \sum \text{Direktverkauf-Storno} - \sum \text{Pfandrückgaben} + \sum \text{Pfandrückgabe-Stornos} + \text{Kassenbewegungen}_{\text{netto}} - \text{DifferenzSollIst}$$

Die API liefert ihn zusätzlich in vier Komponenten (`Kassenbestand`-Struct, `domain/kasse/kassensitzung.go`): `Anfangsbestand + Bareinnahmen + Einlagen − Entnahmen = Soll`. Das gilt, solange keine Kassensturz-Differenz gebucht ist. `Bareinnahmen` bündelt Zahlungen, Direktverkäufe, Pfandrückgaben und deren Stornos, `Einlagen` und `Entnahmen` die Geldtransit-Bewegungen.

### 3.10 Kassensturz

Der Application Service schreibt im Kassenabschluss (→ [3.11](#311-tagesabschluss-z-bon)) nacheinander `kassensturz-durchgefuehrt:v1` (immer) und `differenz-soll-ist-gebucht:v1` (nur wenn `differenzCents ≠ 0`). Die Events speichern Soll − Ist, ein Fehlbetrag ist dort positiv. Oberfläche und Signatur weisen Ist − Soll aus. Eine umschließende Transaktion über die Abschluss-Events gibt es bewusst nicht. Eine Differenz ist ein eigener Geschäftsvorfall und erscheint im Export als `GV_TYP = DifferenzSollIst`.

**Wiederanlauf und Neuzählung:** Bricht ein Abschluss nach dem Kassensturz ab, entscheidet der nächste Aufruf über den letzten Kassensturz:

- **Wiederanlauf:** Seit dem Kassensturz wurde nichts gebucht, und der gezählte Ist-Bestand ist derselbe. Der Kassensturz gilt weiter; der Aufruf bucht nur eine noch fehlende Differenz.
- **Neuzählung:** In jedem anderen Fall schreibt der Aufruf einen neuen Kassensturz gegen den aktuellen Soll-Bestand und bucht dessen Differenz. Die Tagesabrechnung zeigt die Summe aller Differenzen.

Die Anfrage trägt den Soll-Bestand, den die Rückfrage zeigt. Weicht er bei einer Neuzählung vom aktuellen ab, endet der Aufruf mit `buchungen_nach_kassensturz`. Dann ist das Bargeld neu zu zählen.

Betreiberpflichten (Zählprotokoll, Aufbewahrung) → [compliance.md §8](compliance.md#8-betreiberpflichten).

### 3.11 Tagesabschluss (Z-Bon)

Der Z-Bon (`tagesabschluss-erstellt:v1`) aggregiert alle Geschäftsvorfälle einer Kassensitzung. Invarianten → [3.7](#37-invarianten), rechtliche Anforderungen → [compliance.md §8](compliance.md#8-betreiberpflichten).

**Kein Stammdaten-Snapshot beim Abschluss:** Steuersätze frieren pro Position ein. Betreiber-Stammdaten und Tischnamen liest der DSFinV-K-Export live (Folge für die Archivierung → [compliance.md §4.3](compliance.md#43-aufbewahrungsstrategie-f-10)). TSE-Stammdaten hält jotti je TSS (`tse_stammdaten_je_tss`). Der Export ordnet jeder Signatur die Stammdaten ihrer TSS zu.

### 3.12 Policies

- **Stornierungsberechtigung (K-04):** Die Rollen-Middleware des Bereichs `/serviceleitung/*` erzwingt sie (`backend/app/routes.go`). Rollen → [5.1](#51-rollen-und-berechtigungsmatrix).
- **Arbeitsbon-Druck (K-12):** Jedes `bestellung-aufgenommen:v1`- und `direktverkauf-getaetigt`-Event löst die Arbeitsbon-Policy des Druck-Kontexts aus. Die Kasse-Commands rufen sie auf und schreiben die Druckaufträge in derselben Transaktion wie das Event (→ [4.5](#45-bondruck-arbeitsbon-und-kassenbeleg-k-12)).
- **Umbuchung (K-09):** Verschiebt unbezahlte Positionen geldneutral von Quell- auf Ziel-Tisch (`bestellung-umgebucht:v1`). Beide Streams schreibt eine Cross-Aggregat-Transaktion atomar.

### 3.13 TSE-Architektur

Rechtliche Grundlagen → [compliance.md §3](compliance.md#3-tse-integration-technische-sicherheitseinrichtung).

**Signier-Interface:** Der Signatur-Worker signiert über das anbieter-agnostische `TSEClient`-Interface (`backend/domain/tse/client.go`). Jeder Vorgang ist eine eigenständige, sofort geschlossene Transaktion mit selbst erzeugter UUIDv4 (→ [compliance.md §3.2](compliance.md#32-protokollierungs-ablauf-transaktions-lebenszyklus)). Welches Event signaturpflichtig ist, entscheidet allein `backend/domain/kasse/fiskalische_projektion.go` (Zuordnung → [compliance.md §3.3](compliance.md#33-offizielle-processtype-werte)).

**Setup-Flow (zweiter fiskaly-Sprecher):** Die geführte TSE-Einrichtung spricht eigenständig mit fiskaly, weil sie ohne fertige Konfiguration laufen muss (Interface `SetupClient`, `backend/domain/tse/setup.go`). Schritte: TSS anlegen oder übernehmen, personalisieren, Admin-PIN setzen, initialisieren, Client registrieren, Stammdaten ziehen, Verbindung testen.

**Setup-Invarianten:** Neuanlage, Übernahme und manueller Zugangsdaten-Wechsel teilen ein prozessinternes Schloss (`einrichtungLaeuft`). Ein zweiter Aufruf wartet nicht, sondern endet sofort mit 409 `tse_setup_laeuft_bereits`. Ohne Schloss legte ein Wiederholversuch eine zweite, bezahlte TSS an, oder der letzte Schreiber gewänne. Ein prozessinternes Schloss genügt, weil je Verein genau eine Backend-Instanz läuft. Bei aktiver Kassensitzung (`offen` oder `wird_abgeschlossen`) ändert kein Pfad die Konfiguration. So wechselt das Signaturgerät nie mitten im Kassentag. Weicht die bestätigte Umgebung von der tatsächlichen ab, endet die Einrichtung vor jeder Schreiboperation (LIVE-Schutz). Eine TSS im Zustand CREATED, UNINITIALIZED oder INITIALIZED sperrt die Neuanlage, ebenso ein unbekannter Zustand. Nur in TEST darf der Admin die Sperre bewusst übergehen. Gespeichert wird erst nach vollendetem Lebenszyklus. Scheitert das Speichern, sammelt eine Übernahme die TSS bei fiskaly ein. Beim Übergang zu konfiguriert markiert dieselbe Transaktion die offenen Aufträge `tse_nicht_konfiguriert` und schließt den `keine_konfiguration`-Zeitraum.

**Übernahme nach Ausgangszustand:** Bei CREATED bezieht die Übernahme den PUK erneut und setzt eine frische Admin-PIN. Ab UNINITIALIZED braucht sie die verwahrte Admin-PIN oder setzt mit dem Admin-PUK eine frische. Eine INITIALIZED TSS mit REGISTERED Client braucht keine PIN, weil keine privilegierte Operation folgt. Ein DEREGISTERED Client wird reaktiviert statt neu angelegt, weil `serial_number` je TSS eindeutig ist. Neu entstandene Geheimnisse zeigt jotti genau einmal an; sie werden nie persistiert oder geloggt. Scheitert danach ein Schritt, liefert die Fehlerantwort `tse_einrichtung_unvollstaendig` sie mit, und eine Übernahme schließt die Einrichtung ab.

**Entkoppelter Lebenszyklus:** Einrichtung und Übernahme entkoppeln den Lebenszyklus vom Client-Abbruch; ein Leck-Wächter begrenzt ihn auf fünfzehn Minuten. Ein Abbruch hinterließe sonst eine bezahlte, halbfertige TSS, deren Admin-PIN nur in der verlorenen Antwort stand. Der Handler läuft trotzdem synchron und antwortet erst nach dem Lebenszyklus. Ein Prozessende bricht den Lebenszyklus ab; während einer Einrichtung darf daher kein Neustart erfolgen.

**Signaturauftrag (transaktionale Outbox):** Jeder signaturpflichtige Vorgang schreibt genau einen Signaturauftrag (`tse_signaturauftraege`, `event_id` UNIQUE), im selben Commit wie das Event. Er entsteht auch ohne TSE-Konfiguration und immer als `offen`. Der Auftrag trägt einen processData-Snapshot und ist zugleich der einzige Signatur-Store. Die Signaturspalten bleiben NULL bis zur Quittierung und werden dann genau einmal beschrieben. Kein Auftrag zu einem Event heißt nicht signaturpflichtig. Status: `offen`, `erledigt` und die beiden Ausfall-Endstatus `fehlgeschlagen` und `tse_nicht_konfiguriert`. Die Tabelle ist aufbewahrungspflichtig (GoBD, AEAO zu § 146a, 1.14.1). Datenbank-Trigger verhindern DELETE und TRUNCATE; UPDATE bleibt für die Quittierung erlaubt.

**Signatur-Worker:** Einziger Sprecher für Signaturtransaktionen (`backend/api/fiskal/signatur/tse_signatur_worker.go`). Er wird nach jedem Commit sofort angestoßen (In-Process-Trigger, Polling-Tick als Fallback für verlorene Trigger). Er arbeitet die offenen Aufträge FIFO ab und heilt hängende Transaktionen per Ist-Abfrage. Quittiert wird mit einem einzelnen Update am Auftrag. Ein session-gebundener Advisory Lock auf einer gepinnten Connection sichert die Single-Prozess-Annahme. Eine zweite Instanz bricht nicht ab, sondern loggt einen Fehler und versucht es jeden Tick erneut. Ein auftragsspezifischer Fehler zählt als Fehlversuch am Auftrag mit Backoff; nach drei Versuchen ist der Auftrag endgültig `fehlgeschlagen`. Ein TSE-weiter Fehler schaltet den Worker in einen Störungszustand mit eigenem Backoff und Half-Open-Wiedereinstieg. Er zählt keine Auftrags-Fehlversuche. Der Worker signiert seriell. Gegen die fiskaly-TEST-TSS gemessen dauert eine Signatur rund 0,3 s (p50 und p95). Bei 24 gleichzeitigen Aufträgen lag p95 Ende-zu-Ende bei rund 7 s; jede einzelne Signatur blieb bei rund 0,3 s.

**Störungsprotokoll und Signaturstatus:** Ein Störungsprotokoll (`tse_stoerungen`) bildet den Ausfall ab. Je Störung gibt es einen Störungszeitraum (Beginn, Ende, Grund-Art `tse_fehler`/`rueckstand`/`keine_konfiguration`). Höchstens einer ist aktiv. Datenbank-Trigger verhindern DELETE und TRUNCATE. Schreiber sind:

- der Worker, bei TSE-weitem Fehler und bei der ersten erfolgreichen Signatur. Ohne TSE-Konfiguration öffnet er beim endgültigen Markieren den `keine_konfiguration`-Zeitraum.
- ein Rückstands-Watchdog (`backend/api/fiskal/signatur/tse_rueckstand_watchdog.go`), ab zwei Minuten Alter des ältesten offenen Auftrags.
- die Einrichtung, die den `keine_konfiguration`-Zeitraum beim Übergang zu konfiguriert schließt.

Die zustandslose Signaturstatus-Funktion (`backend/domain/tse/signaturstatus.go`) ist die einzige Implementierung des Ausfallbegriffs. Sie liefert genau eines von vier Ergebnissen:

- Signatur vorhanden
- vorhanden mit Nachsigniert-Kennzeichen
- Ausfall mit Grund (Endstatus oder offener Auftrag bei aktivem Störungszeitraum)
- Signatur ausstehend

**Ein Leseweg (Beleg und Export):** Beleg und DSFinV-K-Export lesen ausschließlich die Auftragstabelle. Es gibt keine zweite Signaturquelle und keine fiskalische Projektion zur Lesezeit. Der Beleg-Abruf (`/service/beleg-drucken`) antwortet sofort mit Status `eingereiht` oder `ausstehend`. Bei `ausstehend` gibt es keinen Druckauftrag; die UI fasst nach. Ausweisung von Ausfall und Nachsignierung in Beleg und Export → [compliance.md §3.8](compliance.md#38-asynchrone-signierung-outbox-und-signatur-worker). Datei-Struktur und Pflichtfelder → [compliance.md §6](compliance.md#6-dsfinv-k-export-schnittstelle).

**Kassenabschluss-Gate:** Der Ein-Klick-Kassenabschluss (`/admin/kasse-abschliessen`) prüft vor der wird-abgeschlossen-Barriere jeden nicht erledigten Auftrag über dieselbe Signaturstatus-Funktion. Er blockiert genau dann mit 409 (Anzahl der offenen Aufträge), wenn mindestens einer ausstehend ist. Alle anderen Aufträge lassen den Abschluss zu. Die Abschlussmeldung nennt ihre Zahlen getrennt: Ausfall-Reste (offen im aktiven Störungszeitraum), endgültig fehlgeschlagene und `tse_nicht_konfiguriert`. Nur die Ausfall-Reste signiert die TSE nach. Die signaturpflichtigen Abschluss-Events (Differenzbuchung, Tagesabschluss) laufen regulär über die Queue. Nach dem Abschluss verbliebene offene Reste signiert der Worker bei Rückkehr der TSE nach.

**Monitoring (statt Verwaltung):** Die Admin-Seite zeigt nur Queue-Zustand und Störungsprotokoll. `fehlgeschlagen` entsteht praktisch nur durch einen jotti-Bug, den kein Vereinshelfer per Klick beheben kann. Aktionen auf Signaturaufträgen (Liste, Zurücksetzen, Verwerfen) fehlen deshalb bewusst. Die Zahl der fehlgeschlagenen Aufträge gilt je Kassensitzung: Der Kassenabschluss weist sie aus, danach endet die Warnung von selbst. Durchsatz und Signierdauer-p95 rechnen global über ein gleitendes 15-Minuten-Fenster.

**Reparatur nach Bugfix (SQL-Runbook):** Nach dem Fix reiht der Betreiber die betroffenen Aufträge per SQL wieder ein. Der Auftrag behält dabei seinen processData-Snapshot vom Buchen. Lag der Fehler im Worker oder im fiskaly-Client, signiert der Worker ihn danach nach. War processData selbst fehlerhaft, scheitert der Auftrag erneut:

```sql
UPDATE tse_signaturauftraege
SET status = 'offen',
    versuche = 0,
    letzter_fehler = NULL,
    naechster_versuch_am = NOW()
WHERE status = 'fehlgeschlagen';
```

## 4. Stammdaten

Produkte, Varianten, Tische und Benutzer verwenden Soft-Delete via `status = 'deleted'`. Sie werden nie physisch gelöscht, weil referenzielle Integrität und Nachvollziehbarkeit (Fat Events im Kassenjournal) das erfordern. Zusatzdrucker sind Konfiguration und werden physisch gelöscht.

### 4.1 Produkt-Aggregat

Ein Produkt hat beliebig viele Varianten mit eigenem Namen und Preis (1–99999 Cent). Varianten lassen sich unabhängig vom Produkt deaktivieren (`inactive`) und fehlen dann im Service-Katalog.

**Pfand-Kennzeichen:** `produkte.pfand` (Standard aus) markiert ein Pfand-Produkt. Es steuert, welche Varianten die Pfandrückgabe anbietet; verkauft wird ein Pfand-Produkt wie jedes andere. Zahlung und Direktverkauf frieren es je Position ein, für den `GV_TYP` `Pfand` im DSFinV-K-Export.

**Pfand-Verknüpfung:** `produkt_varianten.pfand_variante_id` verweist auf die Pfand-Variante, die der Warenkorb je Stück dazulegt. Regeln (`backend/domain/produkt/variante.go`):

- Das Ziel existiert, ist nicht gelöscht und gehört zu einem Pfand-Produkt.
- Die verknüpfende Variante gehört selbst zu keinem Pfand-Produkt.
- Beide tragen denselben Steuersatz; `kombi` verknüpft nur `kombi`.
- Solange Varianten auf ein Produkt zeigen, lässt sich dessen Pfand-Kennzeichen nicht entfernen.
- Löschen setzt in derselben Transaktion jeden Verweis auf die gelöschten Varianten auf `NULL`. Deaktivieren lässt ihn stehen, denn ein inaktives Ziel ist erlaubt.
- `service/get-aktive-produkte` setzt den Verweis auf `null`, wenn das Ziel nicht in derselben Antwort erscheint.

**Reihenfolge:** Produkte sortieren nach `(Kategorie, Reihenfolge, ID)`, Varianten innerhalb ihres Produkts nach `(Reihenfolge, ID)`. Neue Einträge landen am Ende ihres Geltungsbereichs, ein Kategoriewechsel setzt das Produkt ans Ende der Zielkategorie. Beim Verschieben wird der Geltungsbereich in derselben Transaktion dicht nummeriert, bevor die beiden Nachbarn tauschen. Sonst bliebe ein Verschieben bei gleichen Werten wirkungslos.

### 4.2 Tisch-Stammdaten

Nur aktive Tische erscheinen in der Tischübersicht. `POST /service/get-aktive-tische` sortiert sie: zuerst Tische mit eigenen offenen Positionen, dann die übrigen, beide nach Name mit natürlicher Zahlenfolge.

In den Stammdaten ist der Tisch eine CRUD-Entität, im Kasse-Kontext eine Tisch-Session (→ [3.4](#34-tisch-session-abrechnungskreis-aggregat)). Beide teilen `tisch_id`.

### 4.3 Benutzer-Aggregat

Der Benutzername ist systemweit eindeutig. Deaktivierte (`inactive`) und entfernte (`deleted`) Benutzer können sich nicht anmelden. Neue Benutzer starten `active` mit einem Einmalpasswort (→ [5.2](#52-onboarding-ablauf)).

### 4.5 Bondruck: Arbeitsbon und Kassenbeleg (K-12)

Zwei fachlich getrennte Bon-Familien teilen nur die Druckauftrags-Outbox (`druckauftraege`) als Transport, nicht Auslöser, Inhalt oder Rechtsstatus.

| Familie     | Auslöser                                                             | Rechtsstatus           | Inhalt                                          |
| ----------- | -------------------------------------------------------------------- | ---------------------- | ----------------------------------------------- |
| Arbeitsbon  | `bestellung-aufgenommen:v1`, `direktverkauf-getaetigt` (automatisch) | nicht-fiskalisch       | Ware ohne Preise (Küche/Theke)                  |
| Kassenbeleg | `POST /service/beleg-drucken` (auf Anforderung)                      | fiskalisch (§ 146a AO) | Positionen mit Preisen, Vereinsdaten, Kassen-ID |

Dazu kommt der Testbon, den der Admin je Druckstation oder Zusatzdrucker druckt.

**Arbeitsbon (operativ, K-12):** Die Policy (`backend/api/druck/bondruck`) gruppiert die Positionen nach Druckziel:

- Der Zusatzdrucker des Produkts geht vor die Druckstation der Kategorie.
- Ein Druckziel ohne IP erzeugt keinen Auftrag. Ein Zusatzdrucker ohne IP fällt nicht auf die Kategorie zurück.
- Der Bonmodus des Druckziels (`pro_position` oder `pro_bestellung`) bestimmt, wie viele Aufträge entstehen. Die Druckziele folgen der Reihenfolge ihrer ersten Position.
- Pfand steht auf keinem Arbeitsbon, denn es ist Geld und keine Arbeit für Küche oder Theke. Eine Bestellung nur aus Pfand druckt keinen Bon.
- Pfand erkennt die Policy am Kennzeichen des Produkts in den Stammdaten, da `bestellung-aufgenommen:v1` keines trägt.

**Kassenbeleg (fiskalisch, auf Anforderung):** `POST /service/beleg-drucken` erzeugt pro Anforderung höchstens einen Druckauftrag an den Kassenbeleg-Drucker, keinen, solange die Signatur aussteht. Er nimmt eine von sechs Body-Formen an:

- `tischId`+`zahlungId`: Tischzahlung
- `verkaufId`: Direktverkauf
- `rueckgabeId`: Pfandbeleg
- `tischId`+`stornierungId`: Stornobeleg zur Tisch-Stornierung
- `verkaufId`+`stornierungId`: Stornobeleg zur Direktverkauf-Stornierung
- `rueckgabeId`+`stornierungId`: Stornobeleg zur Pfandrückgabe-Stornierung

Der Pfandbeleg ist ein Kassenbeleg mit negativen Beträgen. Ein Stornobeleg verweist auf die Belegnummer des stornierten Vorgangs und kehrt dessen Vorzeichen um. Er ist also negativ zu Zahlung und Direktverkauf, positiv zur Pfandrückgabe.

Der Zahlungsbeleg druckt den TSE-Start der ersten Bestellung der Tisch-Session oder eines Umbuchungs-Zugangs davor (Pflicht → [compliance.md §5.3](compliance.md#53-besondere-anforderung-beim-festzelt-muster-durchbedienen)). Ist dieses Event nicht signiert, druckt er seine Event-Zeit.

Ein erneuter Aufruf druckt nach, ohne den Vorgang zu wiederholen. Das geht nur in der offenen Kassensitzung des Vorgangs. Ohne offene Sitzung antwortet der Endpunkt mit 409, in einer neuen Sitzung mit `…_not_found` (400). Pflichtangaben und Befreiung → [compliance.md §5](compliance.md#5-belegausgabepflicht).

**Druckauftrags-Outbox (`druckauftraege`):** eine technische Warteschlange, kein fiskalisches Journal. Statusmodell: `offen → gedruckt`; nach sechs gemeldeten Fehlversuchen `fehlgeschlagen`, von dort `verworfen` oder zurück auf `offen`. Der Tagesabschluss verwirft alle fehlgeschlagenen Druckaufträge. Zwischen den Versuchen wächst die Wartezeit (Backoff 5 s, 15 s, 30 s, 60 s, 180 s).

**Direktverkauf-Routing (Ableitungsregel):** Die konfigurierten Druckstationen bestimmen den Bondruck für `direktverkauf-getaetigt`:

- Trägt die Abholbon-Station den Bonmodus `kein_bon`, entsteht kein Auftrag, auch nicht an den Produktstationen. Ihre IP spielt dann keine Rolle.
- Ist die Abholbon-Station konfiguriert, entstehen Abholbons an dieser Station gemäß ihrem Bonmodus. `pro_stueck` ergibt einen je Einheit. Für Pfand gilt die Regel des Arbeitsbons.
- Sonst entstehen Arbeitsbons am Zusatzdrucker des Produkts, für die übrigen Positionen an den Produktstationen.

Der Kassenbeleg-Drucker ist die Druckstation `kassenbeleg`; ohne ihre IP schlägt `POST /service/beleg-drucken` fehl.

**Relay = Transport:** Das Print-Relay (`windows/relay/`) holt offene Aufträge via `POST /relay/poll` und druckt sie. Vor jedem Bon fragt es den Drucker nach Offline-Status und Papier. Ist er offline, ohne Papier oder antwortet er nicht mehr, zählt das als Fehlversuch. Nach dem Bon fragt es erneut: Erst die Antwort belegt, dass der Drucker den ganzen Bon angenommen hat. Bleibt sie 10 s aus, zählt das als Fehlversuch. Das gilt nur für Drucker, die seit dem Start des Relays schon einen Bon bestätigt haben. **Risiko:** Erholt sich ein hängender Drucker, kann er denselben Bon zweimal drucken. Ein Drucker, der seit dem Start des Relays nie geantwortet hat, druckt ohne Prüfung. Das Ergebnis meldet das Relay via `POST /relay/ergebnis`. Es formatiert nichts und führt keinen Cursor: Der DB-Status ist autoritativ, noch offene Aufträge liefert der nächste Poll erneut. In `jotti.exe` läuft es im Dienst mit; `jotti-relay.exe` ist nur für Vereine mit eigenem Server. Zwei Relays an einer Kasse drucken jeden Bon doppelt, weil der Poll nichts sperrt. Start und Konfiguration → [README §Print-Relay](../README.md#print-relay).

## 5. Auth und Rollen

### 5.1 Rollen und Berechtigungsmatrix

Die Autorisierung liest die Rolle live aus dem Benutzer-Datensatz, nicht aus dem Token-Claim — eine Rollenänderung wirkt ab dem nächsten Request.

| Aktion                                                                                                                                | Admin | Serviceleitung | Servicekraft |
| ------------------------------------------------------------------------------------------------------------------------------------- | :---: | :------------: | :----------: |
| Tische einsehen, bestellen, kassieren, umbuchen, Direktverkauf, Pfandrückgabe, Kassenbeleg drucken, Historie, eigene Übersicht        |   ✔   |       ✔        |      ✔       |
| Stornieren: Tisch, Direktverkauf, Pfandrückgabe                                                                                       |   ✔   |       ✔        |              |
| Stammdaten, Kassensitzung (eröffnen bis Tagesabschluss), Kassenbestand, Kassenbewegungen, Tagesabrechnung, Datenexport, TSE und Druck |   ✔   |                |              |

### 5.2 Onboarding-Ablauf

Am Ende kennt nur der Benutzer sein Passwort:

1. **Benutzer anlegen:** Das Backend generiert ein Einmalpasswort aus genau 6 Ziffern, das der Admin dem Benutzer mitteilt.
2. **„Neues Passwort festlegen":** Benutzer öffnet über den Login-Link „Neues Passwort festlegen" die Seite `/set-password`. Dort vergibt er mit Benutzername und Einmalpasswort sein Passwort (min. 6 Zeichen). Bis dahin leitet die reguläre Anmeldung (`no_password_set`) dorthin. Benutzername und Code füllt die Seite aus dem Fragment `#benutzer=…&code=…` vor und löscht es aus Adresse und Verlauf.
3. **Anmeldung:** Nach dem Festlegen ist der Benutzer angemeldet.

**Passwort-Reset:** Admin-Reset generiert neues Einmalpasswort, leert `password_hash` → Benutzer durchläuft Onboarding erneut. Reset und Passwortwechsel beenden alle laufenden Sitzungen des Benutzers (401 `session_revoked`). So sperrt ein Reset ein verlorenes Telefon aus.

**Sperre des Einmalpassworts:** Nach fünf Fehlversuchen wird das Einmalpasswort ungültig (`MaxOnetimePasswordAttempts`, `backend/domain/user/user.go`); der Admin muss ein neues erzeugen.

**Ausgesperrter Admin:** Kommt kein Admin mehr hinein, setzt der Unterbefehl `jotti admin-zuruecksetzen [Benutzername]` einen aktiven Admin zurück (`ResetAdmin`, `backend/bootstrap/bootstrap.go`). Er zeigt das neue Einmalpasswort nur auf der Konsole, nie im Log. Auf dem Server ruft ihn `make prod-admin-zuruecksetzen` auf, bei `jotti.exe` erledigt es der Menüpunkt „Admin-Passwort zurücksetzen".

**Initial-Admin:** Beim ersten Start legt das Backend den Benutzer `admin` ohne Passwort an und erzeugt ein Einmalpasswort (Fundort → [README](../README.md#erster-login-admin-zugang)). Solange kein Passwort gesetzt ist, rotiert das Einmalpasswort bei jedem Neustart. Es gibt kein festes Vorgabepasswort.

**Login-Fehlermeldungen (bewusste Abwägung):** Der Login unterscheidet die Fälle „kein Passwort gesetzt" (`no_password_set`) und „Benutzer inaktiv" (`user_inactive`) vom allgemeinen „Benutzername oder Passwort falsch" (`invalid_credentials`). Ein Angreifer kann daraus im Einzelfall ablesen, dass ein Benutzerkonto existiert (Enumerationsrisiko). Das ist gewollt: Ehrenamtliche Helfer lösen ihr Anmeldeproblem mit einer klaren Meldung selbst. Eine Anmeldedrosselung begrenzt automatisiertes Durchprobieren.

## 6. Architekturprinzipien

### 6.1 Schichtenarchitektur

HTTP → Application → Domain → Repository/Infra. `api/` ist nach Kontexten unterteilt, `domain/` trägt die fachlichen Pakete.

- **HTTP-Schicht:** Request-Parsing, Schema-Validierung (zog), Response-Serialisierung, eigene DTOs mit `json`-Tags. Übersetzt Fehler der Application-Schicht in Fehlercodes. Domain-Modelle werden nie direkt serialisiert. Keine Business-Logik.
- **Application-Schicht:** Use-Case-Koordination: Aggregat-State laden, Domain-Logik aufrufen, persistieren. Übersetzt Repository- und Domain-Fehler in Sentinel-Fehler des Kontexts.
- **Domain-Schicht:** Invarianten, Event-Konstruktion, Zustandsberechnung. Kein DB- oder HTTP-Zugriff; JSON nur zum Kodieren und Dekodieren der Event-Data-Structs. Keine `json`-Tags (Ausnahme: Event-Data-Structs).
- **Repository/Infra-Schicht:** Datenbankzugriffe. Basis sind sqlc-generierte Queries.

### 6.2 API-Design

**POST-only:** Jede Aktion wird explizit benannt (z. B. `/service/bestellung-aufnehmen` statt `PUT /tables/5`). `GET /health` ist die Ausnahme, damit Container-Orchestrierung und Reverse-Proxy den Backend-Status prüfen können.

**JSON:** Bodies sind JSON; nur der DSFinV-K-Export antwortet mit einem ZIP.

**Authentifizierung:** Jeder Endpunkt außer `/auth/*`, `/relay/*` (statischer Token im Body) und `GET /health` erwartet ein gültiges JWT im `Authorization: Bearer <token>`-Header. Welche Rollen ein Bereich zulässt, steht in `backend/app/routes.go`. Der Testbereich `/test/*` setzt die Datenbank ohne JWT zurück. Er existiert nur mit `JOTTI_ENABLE_TEST_API=1`, das allein der E2E-Stack setzt.

**Fehlerformat:** `{ "code": "<string>", "details": <optional> }`. `code` ist ein stabiler, maschinenlesbarer Schlüssel (snake_case). `details` ist typlos (`any`) und nur in drei Fällen strukturiert. Bei `validation_error` enthält es die zog-Issues als `map[feld][]meldung`. Bei `signaturen_ausstehend` ist es ein Objekt mit der Zahl der offenen Signaturen. Bei `tse_einrichtung_unvollstaendig` trägt es das Einrichtungsergebnis samt PUK und Admin-PIN. Nur die letzten beiden parst das Frontend. Sonst höchstens ein kurzer englischer Diagnosetext für Betrieb und Logs.

`409` steht für einen fachlichen Konflikt: OCC, keine offene Kassensitzung, ausstehende Signaturen.

**Lange Handler (Schreibfrist):** Die Schreibfrist des Servers (`WriteTimeout`, 10 s, `backend/app/app.go`) ist ein absoluter Zeitpunkt. Sie beginnt beim Lesen der Request-Header und läuft während des ganzen Handlers. Ein länger arbeitender Handler schreibt in eine abgelaufene Frist; das Ergebnis erreicht den Client nie. Bei der TSE-Einrichtung verlöre der Admin so PUK und Admin-PIN. jotti liefert sie genau einmal aus und speichert sie nirgends. Ein langlaufender Handler ruft `helper.ExtendWriteDeadline` deshalb zweimal auf: als erste Anweisung und unmittelbar vor dem Schreiben der Antwort. So erhält auch eine frühe Ablehnung dieses Budget, und das Schreiben hat ein eigenes. Lässt sich die Frist nicht setzen (z. B. `httptest.ResponseRecorder`), wird nur gewarnt.

### 6.3 Frontend-Architektur

**Ein Breakpoint, zwei Darstellungen:** `useIsMobile` (`hooks/use-mobile.ts`, `MOBILE_BREAKPOINT = 1024`) ist die einzige Desktop-Schwelle. Unter `lg` tragen das fixierte Service-Dock (Aktionsbutton plus Tab-Leiste) und Drawer (Bottom-Sheets) den Abschluss von Bestellen, Kassieren und Direktverkauf. Ab `lg` mountet stattdessen `ServiceSplitLayout` mit dauerhaft sichtbarer Abschluss-Spalte; Historie und Tischauswahl behalten volle Breite. Der Drawer wird dort zum mittig zentrierten Dialog. Je Fläche existiert genau eine darstellungsneutrale Abschluss-Komponente; `useIsMobile()` entscheidet, welcher Container sie mountet — nie beide. So existieren Zustand und Idempotenz-Schlüssel je Vorgang nur einmal.

### 6.6 Mehrbenutzerfähigkeit (OCC)

Schreibkonflikte löst Optimistic Concurrency Control (Subject-Modell → [3.3](#33-subject-design-hierarchische-subjects)). Die erwartete Version bestimmt der Server, der Client sendet keine mit. Die Anwendungsschicht schreibt mit der Version des Zustands, gegen den sie validiert hat (`LastEventVersion` der Projektion). Einen Konflikt wiederholt der Server nicht, sondern antwortet mit HTTP 409 und Code `conflict`. Der Benutzer lädt neu und wiederholt den Vorgang.

### 6.8 Versions-Handshake (erzwungenes Neuladen)

Frontend und Backend werden gemeinsam ausgeliefert; ein Client mit altem Bundle spricht nach einem Update gegen ein neues Backend. Statt Kompatibilität über Releases hinweg zu garantieren, erzwingt das Frontend das Neuladen. **Antwortformate dürfen sich deshalb frei ändern**, solange der Handshake intakt bleibt. Der Reload ist verzögert. Er wartet bis zu 30 s auf die nächste Abfrage. Bei offenem Vorgang wartet er bis zu dessen Abschluss, im gebremsten Zustand unterbleibt er ganz. In diesem Fenster spricht ein altes Bundle weiter gegen das neue Backend. Ein geändertes Antwortformat muss dort ohne Datenschaden scheitern dürfen.

- **Erkennung:** `useVersion` (`hooks/use-version.ts`) pollt `POST /health` alle 30 s und bei der Rückkehr in den Vordergrund. Ein Fehlschlag ersetzt die zuletzt bekannte Version nicht. Ein Serverneustart ist damit kein Versionswechsel.
- **Vergleich:** `istVersionsabweichung` (`lib/version.ts`) meldet nur, wenn **beide** Seiten ein Release-Tag tragen und sich unterscheiden. Vorabversionen wie `v1.2.3-rc1` zählen mit, in Dev und E2E ist der Handshake still. Ein Rollback auf eine ältere Serverversion zählt ebenso.
- **Vorgangs-Register:** `VorgangsRegisterSingleton` (`lib/VorgangsRegister.ts`) zählt offene Vorgänge: gefüllter Korb, getroffene Auswahl, laufende Mutation, angefangenes Formular. Angemeldet wird ausschließlich über `useOffenerVorgang(offen)`. Bei leerem Register lädt `useVersionsGuard` sofort neu, sonst nach dem letzten Vorgang. Einziger Aufrufer des Guards ist `VersionsHinweis` (montiert in `App.tsx`). Ohne die Komponente unterbleibt auch der unsichtbare Regelfall, der sofortige Reload.
- **Schleifenbremse:** Vor dem Reload vermerkt der Guard die Zielversion unter `JOTTI_RELOAD_ZIELVERSION` im `sessionStorage`. Trägt der Client danach immer noch nicht diese Version, unterbleibt jeder weitere Reload. Der Hinweis bietet stattdessen „Jetzt neu laden" an. Nötig ist das, weil `docker-compose.prod.yml` das Backend per `depends_on` vor dem Reverse-Proxy startet. Im Update-Fenster meldet das neue Backend bereits die neue Version. Der alte Proxy-Container liefert währenddessen weiter das alte Bundle aus. Ohne Bremse liefe jedes Gerät in eine Endlosschleife.
- **Clientversion:** `CLIENT_VERSION` (`lib/version.ts`) wird zur Bauzeit eingebrannt. Die Kette ist `.github/workflows/release.yml` (`--build-arg VERSION=$VERSION`) → `reverse-proxy/Dockerfile` (`ARG VERSION=dev` im App-Build, im `RUN` konsumiert, damit ein Versionswechsel die Build-Schicht invalidiert) → `frontend/vite.config.ts` (`__CLIENT_VERSION__`). Für `jotti.exe` reicht `make build-einzeldatei-windows VERSION=…` die Version über `scripts/einzeldatei-assets.sh` an denselben Vite-Build weiter. Fällt das Build-Arg irgendwo aus der Kette, meldet der Client `dev`. Dann liefert `istVersionsabweichung` für jedes Paar `false`, und der Handshake ist lautlos tot. Es gibt weder einen Fehler noch einen roten Test, denn `frontend/vitest.config.ts` setzt `__CLIENT_VERSION__` unabhängig vom Build fest.

## 7. Read Models

### 7.1 Service-Ansichten

Quellen: Tischübersicht (K-06) und Tischdetails lesen `tisch_sessions`, die Historie (K-07) den Event-Stream des Subjects.

- **Produktkatalog:** aktive Produkte und Varianten in der Admin-Reihenfolge (→ [4.1](#41-produkt-aggregat)).
- **Eigene Übersicht (R-06):** SQL-Aggregation über `kassenjournal` für die eigene Servicekraft und die aktive Kassensitzung. Warenrücknahmen, am Tisch ausgezahltes Pfand und `abzugebenCents` folgen der Abrechnung pro Servicekraft (→ [7.2](#72-admin-ansichten-reporting)). Geldneutrale Korrekturen zählen hier nicht.
- **Kassenstatus:** `offen`, `wird_abgeschlossen` oder `geschlossen`. Das Banner steht auf jeder Service-Seite, solange die Kasse nicht offen ist; es sperrt nichts.

### 7.2 Admin-Ansichten (Reporting)

Reporting ist Admin-only. SQL aggregiert es bei jedem Abruf über `kassenjournal` und `tisch_sessions`, ohne eigenen Schreibpfad. Live-Dashboard (`POST /admin/get-live-reporting`) und Tagesabrechnung (`POST /admin/get-abrechnung`) teilen die Regeln dieses Abschnitts. `direktverkaufUmsatzCents` und `pfandrueckgabenCents` sind netto nach Stornierungen. `gesamtUmsatzCents` und `umsatzProSteuersatz` ziehen Pfandrückgaben ab und addieren deren Stornierungen.

**Abrechnung pro Servicekraft (R-04) und Storno-Zuordnung.** `breakdowns.abrechnungProServicekraft` ist die Bargeld-Abrechnung des Tischservice: `kassiertCents` (nach Akteur der Zahlung) − `ruecknahmenCents` − `pfandCents` = `abzugebenCents`, dazu `anzahlStornierungen` als kombinierter Kontroll-Zähler über beide Tisch-Storno-Arten. Im Live-Dashboard trägt `breakdowns.servicekraefte` dieselben Zahlen, zusammengeführt mit der offenen eigenen Arbeit.

Read-Model-Regel dahinter: Ein Storno wird nicht dem Akteur zugerechnet, sondern der Servicekraft, deren Vorgang er rückgängig macht. Die Zuordnung entsteht zur Lesezeit aus dem Rückverweis des Events, jeweils innerhalb derselben Kassensitzung:

- `stornierung-erteilt:v1` über `zahlungId` auf den Kassierer
- `bestellung-korrigiert:v1` über die Positions-IDs auf die Besteller (mehrwertig: jeder betroffene Besteller zählt)
- `direktverkauf-storniert:v1` über `verkaufId` auf den Verkäufer
- `pfandrueckgabe-storniert:v1` über das Subject auf den Akteur der Pfandrückgabe

Lässt sich ein Verweis nicht auflösen, fällt die Zeile auf den Akteur zurück. Nur die kassenwirksame Warenrücknahme trägt einen Betrag; die geldneutrale Korrektur erhöht ausschließlich den Zähler. Direktverkäufe und deren Stornos gehen in keine dieser Zahlen ein, denn der Direktverkauf hat eine eigene Kasse. Dasselbe gilt für Pfandrückgaben mit `tischId = 0`. `pfandCents` zählt nur Rückgaben am Tisch, beim Akteur der Rückgabe und netto nach Stornierungen. Diese Zuordnung steht allein in der Query `GetPfandProServicekraft`; Abrechnung, Live-Dashboard und Eigene Übersicht lesen sie von dort.

Eine Servicekraft erscheint, sobald sie kassiert hat oder ihr ein Tisch-Storno oder eine Pfandrückgabe am Tisch zugeordnet ist. Im Live-Dashboard genügt auch offene Arbeit. `abzugebenCents` darf negativ sein. Kassiert minus Rücknahmen bleibt nie negativ, weil eine Rücknahme nur Positionen der referenzierten Zahlung zurücknimmt (FIFO-Aufteilung, `domain/kasse/storno_aufteilung.go`). Ausgezahltes Pfand kann diese Differenz übersteigen. Weil die Zuordnung zur Lesezeit entsteht, gilt sie rückwirkend auch für abgeschlossene Kassensitzungen. Kassenjournal, TSE-Signatur und DSFinV-K-Export bleiben davon unberührt; sie führen den Akteur als erfassende Person.

`produktStatistik` (R-05) aggregiert je Kassensitzung die eingefrorenen Fat-Event-Positionen, ohne Stammdaten-Join. Beide Zahlen ruhen auf der Bestellbasis (Bestellung − Korrektur + Direktverkauf): `ausgegebeneMenge` summiert die Mengen, `umsatzCents` den Bestellwert. Die Umsatzsumme weicht daher von `umsatzProSteuersatz` ab, das auf der kassierten Basis rechnet:

- Warenrücknahmen, Direktverkauf-Stornos und Pfandrückgaben mindern nur die kassierte Basis.
- Unbezahlte Positionen zählen nur im Produkt-Umsatz; erst eine abgeschlossene Kassensitzung hat keine mehr.
