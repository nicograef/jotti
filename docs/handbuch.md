# Entwickler-Handbuch: jotti

> **Zweck:** Architektur-Referenz: Bounded Contexts, Aggregate, Invarianten und Design-Entscheidungen. Feld-Schemata und Implementierungsdetails stehen kanonisch im Code (`backend/domain/`, `database/migrations/`); Start und Betrieb im [README](../README.md) und im [Leitfaden](leitfaden/was-ist-jotti.md). Fachbegriffe mit Code-Mapping je Schicht: [language.md](language.md); Anforderungs-IDs und Nicht-Ziele: [anforderungen.md](anforderungen.md).

## 1. Überblick

jotti ist ein self-hosted mPOS-System (Go-Backend, React-Frontend, PostgreSQL, Docker Compose). Servicekräfte nutzen ihre eigenen Smartphones (BYOD) im Browser. Das Kassenjournal basiert auf Event-Sourcing; Stammdaten sind CRUD. Die bewusst ausgeschlossenen Funktionen mit Begründung: [anforderungen.md](anforderungen.md#nicht-ziele).

> **TSE-Pflicht und Rechtsgrundlagen:** → [compliance.md](compliance.md).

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

> Der Druck/Ausgabe-Kontext ist eigenständig. Die Arbeitsbon-Policy (→ [3.12 Policies](#312-policies)) liegt samt ESC/POS-Formatierung, Outbox-Verwaltung und Relay-Transport im Druck-Kontext. Die Kasse-Commands rufen sie auf und schreiben ihre Druckaufträge in derselben Transaktion wie das Event.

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

Der Kasse-Kontext schützt sich über eine Anti-Corruption Layer (ACL) vor Stammdaten-Änderungen. Bestellungs-Events enthalten alle relevanten Produktdaten zum Zeitpunkt der Bestellung (Fat Events). Spätere Preis- oder Stammdaten-Änderungen haben keinen Einfluss auf historische Bestellungen und wirken sofort in künftigen Bestellungen, ohne vorherigen Kassenabschluss (→ [3.11](#311-tagesabschluss-z-bon)). Die read-only Rückkante Kasse→Stammdaten dient dem Tisch-Saldo. Die Admin-Tischliste liest die `tisch_sessions`-Projektion der aktiven Kassensitzung, auch während des Abschlusses (Saldo-Anzeige). Sie verhindert das Löschen oder Deaktivieren eines Tischs mit offenem Saldo. So strandet kein Geld auf einem nicht mehr kassier-/stornier-/umbuchbaren Tisch. Statuswechsel und saldoerhöhende Buchung serialisieren über die Tisch-Zeile (`FOR UPDATE` gegen `FOR SHARE`), so überholt keine gleichzeitige Buchung die Prüfung.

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

Das Kassenjournal (Tabelle `kassenjournal`) ist die zentrale, append-only Tabelle für alle finanziellen Geschäftsvorfälle. Es ist die chronologische, vollständige, unveränderbare Aufzeichnung im Sinne von § 146 AO. Datenbank-Trigger verhindern UPDATE, DELETE und TRUNCATE.

Architektonisch tragende Spalten:

- `subject`: Stream-Schlüssel (→ [3.3](#33-subject-design-hierarchische-subjects))
- `version`: aufsteigend pro Subject; der Constraint `UNIQUE(subject, version)` realisiert OCC (→ [6.6](#66-mehrbenutzerfähigkeit-occ))
- `type`: Event-Typ, z. B. `bestellung-aufgenommen:v1`
- `data`: JSONB
- `user_id`/`user_name`: Fat Event, Benutzername (Login) zum Zeitpunkt der Aktion, nicht der Klarname
- `kassensitzung_nr`: trägt die Cross-Stream-Aggregationen (Reporting, Kassenbestand) ohne LIKE-Patterns auf Subjects

### 3.3 Subject-Design: Hierarchische Subjects

Subjects folgen einer hierarchischen Konvention mit zwei Ebenen:

```
kassensitzung-{nr}                             → Globaler Betriebstag (Kassensitzung)
kassensitzung-{nr}/tisch-{tischId}              → Abrechnungskreis (Tisch-Session)
kassensitzung-{nr}/direktverkauf-{uuid}         → Direktverkauf (ein Stream pro Verkauf)
kassensitzung-{nr}/pfandrueckgabe-{rueckgabeId} → Pfandrückgabe (ein Stream pro Rückgabe)
```

**Kassensitzung-Subject:** `kassensitzung-1`, Nummer aus `kassensitzungen.z_nr`.

**Tisch-Session-Subject:** `kassensitzung-1/tisch-42`, entsteht implizit mit der ersten Bestellung oder dem ersten Umbuchungs-Zugang (kein „Tisch-Öffnen"-Event).

**Direktverkauf-Subject:** `kassensitzung-1/direktverkauf-<uuid>`, ein eigener Stream pro Barverkauf an der Theke, ohne Projektion. `direktverkauf-getaetigt` ist `version = 1`; positionsgenaue Stornierungen sind Folge-Versionen im selben Stream. Die Storno-Validierung läuft per On-Demand-Replay des einzelnen Verkauf-Streams. Stornierbar sind nur Positionen, die noch nicht (vollständig) storniert wurden, höchstens in der ursprünglich verkauften Menge. Die Bargeld-Rückgabe ist Teil des Storno-Vorgangs selbst und mindert den Soll-Kassenbestand direkt, analog zur Warenrücknahme bezahlter Tisch-Positionen. Die kompakte Direktverkauf-Historie (eine Zeile pro Verkauf) entsteht durch Cross-Stream-Replay aller `direktverkauf-*`-Events der offenen Kassensitzung.

**Pfandrückgabe-Subject:** `kassensitzung-1/pfandrueckgabe-<rueckgabeId>`, ein eigener Stream pro Pfandrückgabe, ohne Projektion, für Tisch und Theke gleich. Die Rückgabe ist `version = 1`, jede positionsgenaue Stornierung eine Folge-Version. Beide Events tragen die `tischId` (0 = Direktverkauf); darüber zeigt die Tisch- oder Direktverkauf-Historie die Rückgabe im Abschnitt „Pfandrückgaben". Die Tisch-Projektion bleibt unberührt, eine Rückgabe erzeugt kein Guthaben am Tisch. Stornierbar ist je Position höchstens die zurückgegebene, noch nicht stornierte Menge; geprüft wird per Replay des Rückgabe-Streams.

Separate Tisch-Subjects sind notwendig, weil der OCC-Constraint `UNIQUE(subject, version)` bei einem einzigen Subject alle Schreibvorgänge serialisieren würde, bei 5–30 Servicekräften nicht praktikabel.

**Kanonische Query-Strategie:**

| Zugriffsmuster                                              | Kanonische Strategie                  | Beispiel                                        |
| ----------------------------------------------------------- | ------------------------------------- | ----------------------------------------------- |
| Single-Stream-Replay (ein Tisch, eine KS)                   | Exakter `subject`-Match               | `WHERE subject = 'kassensitzung-1/tisch-42'`    |
| Cross-Stream-Aggregation (Reporting, Kassenbestand, Export) | `kassensitzung_nr`                    | `WHERE kassensitzung_nr = $1`                   |
| Tischübersicht (alle Tische einer KS)                       | `kassensitzung_nr` + `tisch_sessions` | JOIN auf Projektion                             |
| Globale Queries (alle KS eines Tisches, Debug)              | Subject-LIKE                          | `WHERE subject LIKE 'kassensitzung-%/tisch-42'` |

### 3.4 Tisch-Session (Abrechnungskreis-Aggregat)

Die Tisch-Session ist die transaktionale Grenze für tischbezogene Vorgänge. Jeder Tisch bildet je Kassensitzung einen eigenen Abrechnungskreis mit eigenem Event-Stream, eigener Versionierung und eigenem Saldo. Das Projektions-Modell `TischSession` materialisiert den aktuellen Zustand (→ [3.8](#38-synchrone-projektion-crud-entität-und-event-replay)). Jede KS startet mit leerer Projektion.

### 3.5 Kassensitzung-Lifecycle

Die Kassensitzung durchläuft: Eröffnung (Datum, Bezeichnung, Anfangsbestand/Wechselgeld) → Betrieb (Bestellungen, Zahlungen, Stornierungen, Kassenbewegungen) → Kassensturz (Soll-Ist-Abgleich) → Tagesabschluss (Z-Bon, KS schließen).

### 3.6 Domain Events

Namenskonvention: deutsch, Partizip-Form, Pattern `{Substantiv}-{Partizip}:v{N}`. Die Feld-Schemata (Felder, Typen, Validierung) stehen kanonisch im Code: `backend/domain/kasse/*_events.go`.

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

Der Saldo ist die Summe der noch offenen (bestellten, nicht bezahlten, nicht korrigierten/umgebuchten) Positionen und stets ≥ 0. Saldo = 0 bedeutet: alle Positionen bezahlt, korrigiert oder umgebucht. Die kassenwirksame Warenrücknahme bereits bezahlter Positionen (`stornierung-erteilt:v1`) verändert den Saldo nicht; sie wirkt allein auf den Kassenbestand (Bar-Rückgabe).

- **Kassensitzung-Invariante:** Jeder schreibende Tisch-Vorgang erfordert eine offene Kassensitzung. Prüfung via `kassensitzungen`-Entität im Application Service. Keine offene KS → HTTP 409.
- **Bezahl-Invariante:** Nur bestellte, nicht-stornierte, nicht-bezahlte Positionen können bezahlt werden. Der Zahlungsbetrag ergibt sich aus der Summe der gewählten Positionen, Überzahlung nicht möglich. Teilzahlungen zulässig.
- **Stornierungsinvariante:** Nur bestellte, nicht-stornierte Positionen sind stornierbar. Eine „Stornieren"-Anforderung wird serverseitig nach Bezahlstatus aufgeteilt. Noch unbezahlte Positionen werden geldneutral korrigiert (`bestellung-korrigiert:v1`). Bereits bezahlte werden als kassenwirksame Warenrücknahme zurückgenommen (`stornierung-erteilt:v1`). Die Anforderung verlangt immer einen Kommentar (min. 3 Zeichen); das Korrektur-Event selbst lässt ihn leer zu. Je betroffener Zahlung entsteht dabei ein Event mit genau einer `zahlungId`, FIFO nach Zahlung. Die entstehenden Events werden atomar geschrieben, jedes mit eigener TSE-Transaktion; der Saldo bleibt stets ≥ 0.
- **Wiederholungs-Invariante:** Zahlung, Tisch-Stornierung, Umbuchung und Direktverkauf-Stornierung tragen einen Client-Schlüssel je Versuch (`zahlungId`, `stornoId`, `umbuchungId`, `stornierungId`). Ein Retry derselben Auswahl behält ihn, eine neue Auswahl bekommt einen neuen. Bestellung, Zahlung, Pfandrückgabe und Direktverkauf sperren nach einem Versuch ohne Antwort die Auswahl, bis ein Retry den Ausgang klärt (`useVorgang`). Scheitert der Retry immer wieder, zuerst die Historie prüfen, dann den Tab schließen und jotti neu öffnen. Bei Storno und Umbuchung zählen die noch verfügbaren Mengen zum Inhalt. Gleicher Schlüssel mit gleichen Mengen antwortet ohne neue Buchung mit Erfolg, mit anderen Mengen mit 409 `vorgang_abweichend`. Jede Event-ID einer Tisch-Stornierung ist die UUIDv5 aus Schlüssel und Index. So weist der BON_ID-Index auch eine parallele Wiederholung ab. Pfandrückgabe (`rueckgabeId`) und ihre Stornierung (`stornierungId`) folgen derselben Regel mit dem Code `pfandrueckgabe_abweichend`. Zahlung und Direktverkauf mit abweichendem oder fehlendem Pfand antworten ebenfalls mit 409. Bestellung (`bestellungId`), Geldtransit (`geldtransitId`) und Direktverkauf ohne Pfand (`verkaufId`) antworten bei bekanntem Schlüssel mit Erfolg. Sie vergleichen den Inhalt nicht; beim Direktverkauf muss auch der gespeicherte Verkauf unverrechnet sein.
- **Mindestmengen-Invariante:** Jede positionsbasierte Operation erfordert mindestens eine Position. Bestellung, Zahlung oder Stornierung ohne Positionen sind ungültig.

#### Kassensitzung-Invarianten

| Invariante              | Regel                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| ----------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Einzigkeits-Invariante  | Maximal eine Kassensitzung ist aktiv (`offen` oder `wird_abgeschlossen`).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| Nummern-Invariante      | `z_nr` ist fortlaufend und strikt aufsteigend (Identity-Sequenz beim INSERT in `kassensitzungen`); fehlgeschlagene Eröffnungen können technische Lücken hinterlassen.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| Kassensturz-Reihenfolge | `kassensturz-durchgefuehrt:v1` ist Voraussetzung für `tagesabschluss-erstellt:v1`. Eine Kassensitzung darf mehrere tragen; der letzte gilt.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
| Tisch-Saldo-Sperre      | `tagesabschluss-erstellt:v1` ist nur möglich, wenn alle Tisch-Sessions der Kassensitzung Saldo = 0 haben.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| Abschluss-Barriere      | Der Kassenabschluss committet als erste Handlung den Status `wird_abgeschlossen`. Jeder Event-Write liest den Status mit `FOR SHARE`: Er committet vor der Barriere und fällt unter die Tisch-Saldo-Sperre, oder er scheitert. In `wird_abgeschlossen` sind nur die Abschluss-Events erlaubt; der Tagesabschluss setzt in derselben Transaktion `abgeschlossen`. Ein gescheiterter Abschluss setzt den Status zurück auf `offen`, außer bei einem Konflikt mit einem zweiten Abschluss. Weil der zweite so die Barriere des ersten aufheben kann, schreibt jotti ein Abschluss-Event nur in `wird_abgeschlossen` und nur, wenn seit dem Lesen der Summen kein Event dazukam. Sonst endet der Abschluss mit HTTP 409. Nach einem Prozessabbruch bleibt `wird_abgeschlossen` stehen; ein erneuter Abschluss setzt dort fort. |
| Abschluss-Invariante    | `tagesabschluss-erstellt:v1` schließt die KS → Status `abgeschlossen`. Danach keine Events mehr im Stream.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |

> **Keine Bewegungs-Invariante:** Kassenbewegungen werden ohne Prüfung des Soll-Bestands gebucht.

### 3.8 Synchrone Projektion, CRUD-Entität und Event Replay

Eine synchrone Projektion (`tisch_sessions`) + eine CRUD-Entität (`kassensitzungen`) werden in derselben Transaktion wie das Event-INSERT aktualisiert (Write-Through). Ein expliziter `StreamType`-Parameter steuert das Routing, nicht das Subject.

**Routing via StreamType:**

| `streamType`       | Kassenjournal-INSERT | `kassensitzungen` | `tisch_sessions`     |
| ------------------ | -------------------- | ----------------- | -------------------- |
| `"kassensitzung"`  | ✅                   | ✅ INSERT/UPDATE  | —                    |
| `"tisch-session"`  | ✅                   | —                 | ✅ UPSERT            |
| `"direktverkauf"`  | ✅                   | —                 | — (keine Projektion) |
| `"pfandrueckgabe"` | ✅                   | —                 | — (keine Projektion) |

Die Zustandsberechnung (`ApplyEvent()` in `backend/domain/kasse/tisch_session.go`) ist eine reine Funktion der Domain-Schicht ohne DB-Zugriff. Sie nimmt `TischSession` + `Event` entgegen und schreibt pro Event-Typ die Positionslisten fort. `SaldoCents` wird danach einmal aus `UnbezahltePositionen` abgeleitet (Σ Einzelpreis × Menge), statt in jedem Zweig getrennt fortgeschrieben zu werden. `GesamtZahlungenCents` bleibt ein echter Akkumulator und wird je Event-Typ fortgeschrieben.

**`kassensitzungen` (CRUD-Entität, Hot-Path):** hält `z_nr`, `datum`, `bezeichnung` und `status` und wird bei jedem Tisch-Schreibvorgang gelesen (Kassensitzung-Sperre). Anfangsbestand und Kassenbewegungen liest eine SQL-Aggregation aus dem Kassenjournal (→ [3.9](#39-kassenbestand-read-model)). Nur der Tagesabschluss summiert die Events der Kassensitzung im Speicher (`ComputeAbschlussSummen`).

**`tisch_sessions` (session-scoped Projektion):** pro Subject eine Zeile mit Tisch-Referenz, Saldo, unbezahlten Positionen (JSONB) sowie der ID/Version des zuletzt verarbeiteten Events. Operative Queries lesen direkt aus der Projektion; die Historie liest den Event-Stream via `ReadEventsBySubject()`. Jeder Backend-Start berechnet die Projektion aus dem Kassenjournal neu (`RebuildAllProjections`, Single Source of Truth). Ein Fehler dabei bricht den Start ab.

### 3.9 Kassenbestand (Read Model)

SQL-Aggregation über das Kassenjournal (eine `SELECT`-Query über `kassensitzung_nr`):

$$\text{Soll} = \text{Anfangsbestand}_{\text{KS}} + \sum_{\text{Tische}} \text{Zahlungen} - \sum_{\text{Tische}} \text{Warenrücknahmen} + \sum \text{Direktverkauf} - \sum \text{Direktverkauf-Storno} - \sum \text{Pfandrückgaben} + \sum \text{Pfandrückgabe-Stornos} + \text{Kassenbewegungen}_{\text{netto}} - \text{DifferenzSollIst}$$

Alle Summanden stammen aus dem Kassenjournal. Keine Cross-Context-Projektion. Direktverkauf- und Pfand-Events (`direktverkauf-getaetigt`, `direktverkauf-storniert:v1`, `pfand-zurueckgegeben:v1`, `pfandrueckgabe-storniert:v1`) haben keine eigene Projektion, sind aber vollständig kassenwirksam und fließen in den Soll-Bestand ein.

Die API liefert den Soll-Bestand zusätzlich als Vier-Komponenten-Aufschlüsselung (`Kassenbestand`-Struct, `domain/kasse/kassensitzung.go`): `Anfangsbestand + Bareinnahmen + Einlagen − Entnahmen = Soll` (solange keine Kassensturz-Differenz gebucht ist). `Bareinnahmen` bündelt die kassenwirksamen Verkaufsbewegungen (Tisch-Zahlungen abzüglich Warenrücknahmen, Direktverkäufe abzüglich Storno; ausgezahltes Pfand mindert sie, Pfandrückgabe-Stornos heben das auf), `Einlagen`/`Entnahmen` die Geldtransit-Bewegungen. Die einzelnen Bargeldbewegungen sind zusätzlich als Geldtransit-Liste (`Geldtransit`-Read-Model, `POST /admin/get-geldtransit-liste`) abrufbar — reine Projektion der `geldtransit-gebucht:v1`-Events.

### 3.10 Kassensturz

Am Ende einer Schicht vergleicht der Admin den errechneten Soll-Bestand (→ [3.9](#39-kassenbestand-read-model)) mit dem physisch gezählten Ist-Bestand. Der Application Service schreibt im Kassenabschluss (→ [3.11](#311-tagesabschluss-z-bon)) nacheinander `kassensturz-durchgefuehrt:v1` (immer) und `differenz-soll-ist-gebucht:v1` (nur wenn `differenzCents ≠ 0`). Die Events speichern Soll − Ist, ein Fehlbetrag ist dort positiv. Oberfläche und Signatur weisen Ist − Soll aus. Eine umschließende Transaktion über die Abschluss-Events gibt es bewusst nicht. Differenzen werden nie per `UPDATE` korrigiert; sie sind eigene Geschäftsvorfälle. Das Differenz-Event bekommt eine eigene `kassenjournal.id`. Es ist direkt als Zeile in `businesscases.csv` exportierbar (`GV_TYP = DifferenzSollIst`).

**Wiederanlauf und Neuzählung:** Bricht ein Abschluss nach dem Kassensturz ab, entscheidet der nächste Aufruf über den letzten Kassensturz:

- **Wiederanlauf:** Seit dem Kassensturz wurde nichts gebucht, und der gezählte Ist-Bestand ist derselbe. Der Kassensturz gilt weiter; der Aufruf bucht nur eine noch fehlende Differenz.
- **Neuzählung:** In jedem anderen Fall schreibt der Aufruf einen neuen Kassensturz gegen den aktuellen Soll-Bestand und bucht dessen Differenz. Die Tagesabrechnung zeigt die Summe aller Differenzen.

Die Anfrage trägt den Soll-Bestand, den die Rückfrage zeigt. Weicht er bei einer Neuzählung vom aktuellen ab, endet der Aufruf mit `buchungen_nach_kassensturz`. Dann ist das Bargeld neu zu zählen.

Rechtliche Grundlagen und Betreiberpflichten (Zählprotokoll, Differenzbuchung, Aufbewahrung) → [compliance.md §4](compliance.md#4-gobd-konformität) und [§8](compliance.md#8-betreiberpflichten).

### 3.11 Tagesabschluss (Z-Bon)

Der Z-Bon ist das Ergebnis des `tagesabschluss-erstellt:v1`-Events, er aggregiert alle Geschäftsvorfälle einer Kassensitzung. Invarianten → [3.7](#37-invarianten).

**Kein Stammdaten-Snapshot beim Abschluss:** Steuersätze frieren pro Position ein (→ [2.2](#22-beziehungen-zwischen-kontexten)). Betreiber-Stammdaten und Tischnamen liest der DSFinV-K-Export erst beim Export live, nicht als Snapshot vom Tagesabschluss (→ [compliance.md §6](compliance.md#6-dsfinv-k-export-schnittstelle)). TSE-Stammdaten hält jotti je TSS (`tse_stammdaten_je_tss`). Der Export ordnet jeder Signatur die Stammdaten ihrer TSS zu.

Rechtliche Grundlagen und Betreiber-Ablauf (Z-Bon statt X-Bon, Zählprotokoll, Aufbewahrung) → [compliance.md §8](compliance.md#8-betreiberpflichten).

### 3.12 Policies

- **Stornierungsberechtigung (K-04):** Die JWT-Rollen-Middleware des `/serviceleitung/*`-Bereichs (`rolesServiceleitung`, `backend/app/routes.go`) erzwingt sie, bevor der Request die Anwendungsschicht erreicht. Rollen → [5.1](#51-rollen-und-berechtigungsmatrix).
- **Arbeitsbon-Druck (K-12):** Jedes `bestellung-aufgenommen:v1`- und `direktverkauf-getaetigt`-Event löst die Arbeitsbon-Policy aus. Sie reiht Druckaufträge in die Outbox ein (→ [4.5 Bondruck](#45-bondruck-arbeitsbon-und-kassenbeleg-k-12)).
- **Umbuchung (K-09):** Verschiebt unbezahlte Positionen geldneutral von Quell- auf Ziel-Tisch (`bestellung-umgebucht:v1`). Beide Streams schreibt eine Cross-Aggregat-Transaktion atomar.

### 3.13 TSE-Architektur

> Compliance-spezifische Architektur-Entscheidungen für die TSE-Integration. Rechtliche Grundlagen → [compliance.md §3–§8](compliance.md).

**Signier-Interface:** Der Signatur-Worker signiert über das anbieter-agnostische `TSEClient`-Interface (`StartTransaction` / `FinishTransaction`, → `backend/domain/tse/client.go`). Jeder jotti-Vorgang ist eine eigenständige, sofort geschlossene Transaktion (atomares „Festzelt-Muster"): `Start` ohne Inhalt, `Finish` mit dem finalen Schema. `UpdateTransaction` fehlt im Interface. jotti braucht es nicht, und laut DSFinV-K Anhang I wird es beim processType Kassenbeleg nicht verwendet. jotti adressiert die Transaktion über eine selbst erzeugte UUIDv4 (`tx_id`). Die fiskalische Projektion (Event → signaturpflichtig, processType, processData; `backend/domain/kasse/fiskalische_projektion.go`) und die processData-Formatter liegen in `backend/domain/kasse`.

**Setup-Flow (zweiter fiskaly-Sprecher):** Neben dem Signierpfad spricht die geführte TSE-Einrichtung der Admin-Einstellungen eigenständig mit fiskaly. Das geschieht zwangsläufig auch ohne fertige Konfiguration. Schritte: TSS anlegen oder übernehmen, Lebenszyklus vollenden (personalisieren, Admin-PIN setzen, initialisieren), Client registrieren, Stammdaten ziehen, Verbindung testen. Interface `SetupClient` (`backend/domain/tse/setup.go`), Implementierung `FiskalyTSESetupClient` (`backend/repository/tse_repo/fiskaly_setup.go`); Endpunkte `/admin/tse-einrichten`, `/admin/tse-uebernehmen`, `/admin/update-tse-konfiguration` (Zugangsdaten von Hand), `/admin/tse-setup-pruefen`, `/admin/test-tse-verbindung`, `/admin/get-tse-konfiguration`, `/admin/get-tse-status`.

**Setup-Invarianten:** Neuanlage, Übernahme und manueller Zugangsdaten-Wechsel teilen ein prozessinternes Schloss (`einrichtungLaeuft`). Ein zweiter Aufruf wartet nicht, sondern endet sofort mit 409 `tse_setup_laeuft_bereits`. Ohne Schloss legte ein Wiederholversuch eine zweite, bezahlte TSS an, oder der letzte Schreiber gewänne. Ein prozessinternes Schloss genügt, weil je Verein genau eine Backend-Instanz läuft. Bei aktiver Kassensitzung (`offen` oder `wird_abgeschlossen`) ändert kein Pfad die Konfiguration. So wechselt das Signaturgerät nie mitten im Kassentag. Weicht die bestätigte Umgebung von der tatsächlichen ab, endet die Einrichtung vor jeder Schreiboperation (LIVE-Schutz). Eine TSS im Zustand CREATED, UNINITIALIZED oder INITIALIZED sperrt die Neuanlage, ebenso ein unbekannter Zustand. Nur in TEST darf der Admin die Sperre bewusst übergehen. Gespeichert wird erst nach vollendetem Lebenszyklus. Scheitert das Speichern, sammelt eine Übernahme die TSS bei fiskaly ein. Beim Übergang zu konfiguriert markiert dieselbe Transaktion die offenen Aufträge `tse_nicht_konfiguriert` und schließt den `keine_konfiguration`-Zeitraum.

**Übernahme nach Ausgangszustand:** Bei CREATED bezieht die Übernahme den PUK erneut und setzt eine frische Admin-PIN. Ab UNINITIALIZED braucht sie die verwahrte Admin-PIN oder setzt mit dem Admin-PUK eine frische. Eine INITIALIZED TSS mit REGISTERED Client braucht keine PIN, weil keine privilegierte Operation folgt. Ein DEREGISTERED Client wird reaktiviert statt neu angelegt, weil `serial_number` je TSS eindeutig ist. Neu entstandene Geheimnisse zeigt jotti genau einmal an; sie werden nie persistiert oder geloggt. Scheitert danach ein Schritt, liefert die Fehlerantwort `tse_einrichtung_unvollstaendig` sie mit, und eine Übernahme schließt die Einrichtung ab.

**Entkoppelter Lebenszyklus:** Die schreibenden Setup-Endpunkte entkoppeln den Lebenszyklus vom Client-Abbruch; ein Leck-Wächter begrenzt ihn auf fünfzehn Minuten. Ein Abbruch hinterließe sonst eine bezahlte, halbfertige TSS, deren Admin-PIN nur in der verlorenen Antwort stand. Der Handler läuft trotzdem synchron und antwortet erst nach dem Lebenszyklus. Ein Prozessende bricht den Lebenszyklus ab; während einer Einrichtung darf daher kein Neustart erfolgen.

**Signaturauftrag (transaktionale Outbox):** Das Buchen blockiert nie auf die TSE. Jeder signaturpflichtige Vorgang schreibt im selben Commit wie das Event genau einen Signaturauftrag (`tse_signaturauftraege`, `event_id` UNIQUE), auch ohne TSE-Konfiguration und immer als `offen`. Der Auftrag trägt einen processData-Snapshot und ist zugleich der einzige Signatur-Store. Die Signaturspalten (Transaktionsnummer, Signaturzähler, TSE-Seriennummer, logTime Start/Ende, Signatur, QR-Code-Daten) bleiben NULL bis zur Quittierung. Dann werden sie genau einmal beschrieben. Kein Auftrag zu einem Event heißt nicht signaturpflichtig. Status: `offen`, `erledigt`, `fehlgeschlagen`, `tse_nicht_konfiguriert`; die beiden Ausfall-Endstatus sind `fehlgeschlagen` (jotti-Bug, nach den Auftragsversuchen) und `tse_nicht_konfiguriert`. Die Tabelle ist aufbewahrungspflichtig (GoBD, AEAO zu § 146a, 1.14.1). Datenbank-Trigger verhindern DELETE und TRUNCATE; UPDATE bleibt für die Quittierung erlaubt.

**Signatur-Worker:** Einziger Sprecher für Signaturtransaktionen (`backend/api/fiskal/signatur/tse_signatur_worker.go`). Er wird nach jedem Commit sofort angestoßen (In-Process-Trigger, Polling-Tick als Fallback für verlorene Trigger). Er arbeitet die offenen Aufträge FIFO ab und heilt hängende Transaktionen per Ist-Abfrage. Quittiert wird mit einem einzelnen Update am Auftrag. Ein session-gebundener Advisory Lock auf einer gepinnten Connection sichert die Single-Prozess-Annahme. Eine zweite Instanz bricht nicht ab, sondern loggt einen Fehler und versucht es jeden Tick erneut. Eine Fehlertaxonomie trennt auftragsspezifische von TSE-weiten Fehlern. Ein auftragsspezifischer Fehler zählt als Fehlversuch am Auftrag mit Backoff; nach drei Versuchen ist der Auftrag endgültig `fehlgeschlagen`. Ein TSE-weiter Fehler schaltet den Worker in einen Störungszustand mit eigenem Backoff und Half-Open-Wiedereinstieg. Er zählt keine Auftrags-Fehlversuche. Der Worker signiert seriell. Gegen die fiskaly-TEST-TSS gemessen dauert eine Signatur rund 0,3 s (p50 und p95). Bei 24 gleichzeitigen Aufträgen lag p95 Ende-zu-Ende bei rund 7 s; jede einzelne Signatur blieb bei rund 0,3 s.

**Störungsprotokoll und Signaturstatus:** Ein Störungsprotokoll (`tse_stoerungen`) bildet den Ausfall ab. Je Störung gibt es einen Störungszeitraum (Beginn, Ende, Grund-Art `tse_fehler`/`rueckstand`/`keine_konfiguration`). Höchstens einer ist aktiv. Datenbank-Trigger verhindern DELETE und TRUNCATE. Schreiber sind:

- der Worker, bei TSE-weitem Fehler und bei der ersten erfolgreichen Signatur. Ohne TSE-Konfiguration öffnet er beim endgültigen Markieren den `keine_konfiguration`-Zeitraum.
- ein Rückstands-Watchdog (`backend/api/fiskal/signatur/tse_rueckstand_watchdog.go`), ab zwei Minuten Alter des ältesten offenen Auftrags.
- die Einrichtung, die den `keine_konfiguration`-Zeitraum beim Übergang zu konfiguriert schließt.

Die zustandslose Signaturstatus-Funktion (`backend/domain/tse/signaturstatus.go`) ist die einzige Implementierung des Ausfallbegriffs. Sie liefert genau eines von vier Ergebnissen:

- Signatur vorhanden
- vorhanden mit Nachsigniert-Kennzeichen
- Ausfall mit Grund (Endstatus oder offener Auftrag bei aktivem Störungszeitraum)
- Signatur ausstehend

**Ein Leseweg (Beleg und Export):** Beleg und DSFinV-K-Export lesen ausschließlich die Auftragstabelle. Es gibt keine zweite Signaturquelle und keine fiskalische Projektion zur Lesezeit. Der Beleg-Abruf (`/service/beleg-drucken`) antwortet sofort mit Status `eingereiht` oder `ausstehend`. Bei `eingereiht` liegt ein Druckauftrag mit TSE-Abschnitt aus den Signaturspalten des Auftrags vor. Bei `ausstehend` gibt es keinen Druckauftrag; die UI fasst nach. Der Export (`/admin/export/dsfinvk`) bündelt Stammdaten-, Einzelaufzeichnungs- und Z-Bon-Daten als DSFinV-K-CSV mit der amtlichen `index.xml` und DTD zu einem ZIP. Die Orchestrierung liegt in `backend/api/fiskal/export`, Mapper und Archiv in `backend/api/fiskal/dsfinvk`. Der Export verknüpft Events und Aufträge per LEFT JOIN (kein Auftrag = nicht signaturpflichtig). Ausweisung von Ausfall und Nachsignierung in Beleg und Export → [compliance.md §3.8](compliance.md#38-asynchrone-signierung-outbox-und-signatur-worker). Datei-Struktur und Pflichtfelder → [compliance.md §6](compliance.md#6-dsfinv-k-export-schnittstelle).

**Kassenabschluss-Gate:** Der Ein-Klick-Kassenabschluss (`/admin/kasse-abschliessen`) prüft vor der wird-abgeschlossen-Barriere jeden offenen Auftrag über dieselbe Signaturstatus-Funktion. Er blockiert genau dann mit 409 (Anzahl der offenen Aufträge), wenn mindestens einer ausstehend ist. Alle anderen Aufträge lassen den Abschluss zu. Die Abschlussmeldung nennt ihre Zahlen getrennt: Ausfall-Reste (offen im aktiven Störungszeitraum), endgültig fehlgeschlagene und `tse_nicht_konfiguriert`. Nur die Ausfall-Reste signiert die TSE nach. Die signaturpflichtigen Abschluss-Events (Differenzbuchung, Tagesabschluss) laufen regulär über die Queue. Nach dem Abschluss verbliebene offene Reste signiert der Worker bei Rückkehr der TSE nach.

**Monitoring (statt Verwaltung):** Die Admin-Seite ist reines Monitoring ohne mutierende Aktionen auf Signaturaufträgen. Zwei Lesewege genügen:

- der Queue-Zustand (`/admin/get-tse-signatur-queue`): offene Aufträge, Rückstand (Alter des ältesten offenen Auftrags), Durchsatz und Signierdauer-p95 (global über ein gleitendes 15-Minuten-Fenster). Dazu kommt die Zahl endgültig fehlgeschlagener Aufträge der aktiven Kassensitzung samt letztem Fehlertext.
- das Störungsprotokoll (`/admin/get-tse-stoerungen`)

Die fehlgeschlagen-Zählung ist sitzungsbezogen: Der Kassenabschluss weist die fehlgeschlagenen Aufträge aus, danach endet die Warnung von selbst. `fehlgeschlagen` entsteht praktisch nur durch einen jotti-Bug, den kein Vereinshelfer per Klick beheben kann. Die Admin-Seite bietet daher bewusst keine Verwaltung (Liste, Zurücksetzen, Verwerfen) für Signaturaufträge.

**Reparatur nach Bugfix (SQL-Runbook):** Ein Endstatus `fehlgeschlagen` hat seine Ursache in einem jotti-Bug. Nach dem Fix reiht der Betreiber die betroffenen Aufträge bewusst per SQL wieder ein; dafür gibt es keine UI. Das Kommando setzt den Status zurück auf `offen`, nullt die Versuche und macht den Auftrag sofort fällig. Der Auftrag behält dabei seinen processData-Snapshot vom Buchen. Lag der Fehler im Worker oder im fiskaly-Client, signiert der Worker ihn danach nach. War processData selbst fehlerhaft, scheitert der Auftrag erneut:

```sql
UPDATE tse_signaturauftraege
SET status = 'offen',
    versuche = 0,
    letzter_fehler = NULL,
    naechster_versuch_am = NOW()
WHERE status = 'fehlgeschlagen';
```

**Vorgang → processType:** [compliance.md §3.3](compliance.md#33-offizielle-processtype-werte).

**Anbieter- und Meldeweg-Entscheidungen:** TSE-Anbieter → [compliance.md §3.5](compliance.md#35-tse-varianten-und-anbieter-entscheidung), Kassenmeldung → [§7](compliance.md#7-elektronische-meldepflicht-elster).

## 4. Stammdaten

Produkte, Varianten, Tische und Benutzer verwenden Soft-Delete via `status = 'deleted'`. Sie werden nie physisch gelöscht, weil referenzielle Integrität und Nachvollziehbarkeit (Fat Events im Kassenjournal) das erfordern. Zusatzdrucker sind Konfiguration und werden physisch gelöscht.

### 4.1 Produkt-Aggregat

Das Produkt-Aggregat verwaltet den Produktkatalog der Veranstaltung. Jedes Produkt gehört zu einer Kategorie (`essen`, `getraenk`, `sonstiges`) und kann beliebig viele Varianten besitzen. Jede Variante hat einen eigenen Namen und Preis.

**Invarianten:** Produkt- und Variantennamen 3–100 Zeichen (getrimmt); Kategorie gültig; Preis 1–99999 Cent. Varianten können unabhängig vom Produkt deaktiviert werden (`inactive`) und erscheinen dann nicht im Service-Katalog.

**Pfand-Kennzeichen:** `produkte.pfand` (Standard aus) markiert ein Pfand-Produkt. Es steuert, welche Varianten die Pfandrückgabe anbietet; verkauft wird ein Pfand-Produkt wie jedes andere. Zahlung und Direktverkauf frieren es je Position ein, für den `GV_TYP` `Pfand` im DSFinV-K-Export. `POST /service/get-aktive-produkte` liefert die aktiven Pfand-Produkte zusätzlich als `pfandProdukte`. Die Rückgabe übernimmt Name, Preis und Steuersatz des Pfand-Produkts in ihre Positionen; eine Variante ohne Kennzeichen lehnt sie mit `kein_pfand_produkt` ab.

**Pfand-Verknüpfung:** `produkt_varianten.pfand_variante_id` (nullable) verweist auf die Pfand-Variante, die der Warenkorb je Stück dazulegt; JSON-Feld `pfandVarianteId` (Zahl oder `null`) in `admin/create-variante`, `admin/update-variante` und beiden Lesepfaden. Variante anlegen und ändern prüfen den Verweis gegen den ganzen Admin-Katalog, in dieser Reihenfolge:

- Ziel-Variante fehlt, ist gelöscht oder gehört zu keinem Pfand-Produkt: `pfand_ziel_ungueltig`.
- Die verknüpfende Variante gehört selbst zu einem Pfand-Produkt: `pfand_verkettet`.
- Steuersatz von Variante und Pfand verschieden: `pfand_steuersatz_abweichend`. `kombi` verknüpft nur `kombi`, ohne Sonderfall.

`admin/update-produkt` prüft jede Verknüpfung von und zu den Varianten des Produkts gegen den geänderten Stand. Ein Steuersatzwechsel scheitert mit `pfand_steuersatz_abweichend`, Kennzeichen an bei eigenen Verknüpfungen mit `pfand_verkettet`. Kennzeichen aus, solange Varianten auf das Produkt zeigen, scheitert mit `pfand_noch_verknuepft`. Ein inzwischen ungültiges Ziel einer eigenen Variante ergibt `pfand_ziel_ungueltig`. Dann ist ihr Pfand neu zu wählen. Variante löschen und Produkt löschen setzen in derselben Transaktion jeden Verweis auf die gelöschten Varianten auf `NULL`; Deaktivieren lässt Verweise stehen.

Ein inaktives Ziel bleibt erlaubt. `admin/get-all-produkte` liefert den gespeicherten Verweis; `service/get-aktive-produkte` setzt ihn auf `null`, wenn das Ziel nicht als Variante derselben Antwort erscheint.

**Reihenfolge:** Produkte und Varianten tragen eine vom Admin gepflegte Anzeigereihenfolge (`reihenfolge`). Produkte sortieren nach `(Kategorie, Reihenfolge, ID)`, Varianten innerhalb ihres Produkts nach `(Reihenfolge, ID)`; die ID bleibt Tiebreaker. Neue Einträge landen am Ende ihres Geltungsbereichs, ein Kategoriewechsel setzt das Produkt ans Ende der Zielkategorie. Verschoben werden Ränge, nicht Werte. Der Geltungsbereich wird in derselben Transaktion dicht nummeriert, bevor die beiden Nachbarn tauschen. Sonst bliebe ein Verschieben bei gleichen Werten wirkungslos. `/admin/sortiere-varianten` ordnet die Varianten eines Produkts einmalig alphabetisch. Die Reihenfolge ist reine Persistenz; das Backend liefert die fertig sortierte Liste.

### 4.2 Tisch-Stammdaten

Tisch-Stammdaten sind Name + Status. Der Name hat 3–100 Zeichen (getrimmt). Nur aktive Tische (`active`) erscheinen in der Tischübersicht der Servicekräfte. `POST /service/get-aktive-tische` sortiert sie: zuerst Tische mit eigenen offenen Positionen, dann die übrigen, beide nach Name mit natürlicher Zahlenfolge.

**Abgrenzung zum Kasse-Kontext:** In den Stammdaten ist der Tisch eine CRUD-Entität; im Kasse-Kontext eine Event-Sourced Tisch-Session (Abrechnungskreis, → [3.4](#34-tisch-session-abrechnungskreis-aggregat)). Beide teilen `tisch_id`.

### 4.3 Benutzer-Aggregat

Das Benutzer-Aggregat verwaltet Zugangsdaten und Rollen (`admin`, `serviceleitung`, `service`) der Helfer und Admins.

**Invarianten:** Benutzername systemweit eindeutig; Rolle gültig; Passwörter nur als Argon2id-Hash persistiert, Klartext nie. Deaktivierte (`inactive`) und entfernte (`deleted`) Benutzer können sich nicht anmelden. Neue Benutzer starten mit Status `active` und einem Einmalpasswort aus 6 Ziffern (→ [5.2](#52-onboarding-ablauf)).

### 4.5 Bondruck: Arbeitsbon und Kassenbeleg (K-12)

Bondruck umfasst zwei fachlich getrennte Bon-Familien auf einer gemeinsamen Druck-Infrastruktur. Sie teilen keinen Auslöser, Inhalt oder Rechtsstatus, nur die Druckauftrags-Outbox (`druckauftraege`) als Transport.

| Familie     | Auslöser                                                             | Rechtsstatus           | Inhalt                                          |
| ----------- | -------------------------------------------------------------------- | ---------------------- | ----------------------------------------------- |
| Arbeitsbon  | `bestellung-aufgenommen:v1`, `direktverkauf-getaetigt` (automatisch) | nicht-fiskalisch       | Ware ohne Preise (Küche/Theke)                  |
| Kassenbeleg | `POST /service/beleg-drucken` (auf Anforderung)                      | fiskalisch (§ 146a AO) | Positionen mit Preisen, Vereinsdaten, Kassen-ID |

Dazu kommt der Testbon (`bon_art = 'testbon'`). Der Admin druckt ihn je Druckstation (`/admin/testbon-drucken`) oder Zusatzdrucker (`/admin/zusatzdrucker-testbon-drucken`).

**Arbeitsbon (operativ, K-12):** Eine Policy im Druck-Kontext, aufgerufen von den Kasse-Commands (→ [3.12 Policies](#312-policies)). Bei `bestellung-aufgenommen:v1` gruppiert die Arbeitsbon-Policy (`backend/api/druck/bondruck`) die Positionen nach Druckziel. Auflösungsregel: Zusatzdrucker des Produkts vor Druckstation der Kategorie. Die `druckstationen`-Tabelle hat eine Zeile pro Kategorie, `zusatzdrucker_produkte` ordnet einem Zusatzdrucker einzelne Produkte zu. Je Druckziel gelten dessen Drucker-IP (Admin-Konfiguration mit beidseitiger IPv4-Validierung) und Bonmodus (`pro_position` oder `pro_bestellung`). Dann formatiert die Policy den ESC/POS-Payload und reiht je einen Druckauftrag in die Outbox ein. Die Druckziele folgen dabei der Reihenfolge ihrer ersten Position. Ein Druckziel ohne IP erzeugt keinen Auftrag; ein Zusatzdrucker ohne IP fällt nicht auf die Kategorie zurück. Inhalt: Tischname, Positionen (Art + Menge) mit ihrem Positionskommentar, Bestellkommentar am Ende, Uhrzeit, Servicekraft, keine Preise. Kein Beleg i. S. v. § 146a AO. Pfand-Positionen stehen auf keinem Arbeitsbon, in keinem Bonmodus und an keinem Druckziel. Pfand ist Geld, keine Arbeit für Küche oder Theke. Pfand erkennt die Policy am Pfand-Kennzeichen des Produkts in den Stammdaten, da `bestellung-aufgenommen:v1` keines trägt. Eine Bestellung nur aus Pfand druckt keinen Bon. Bei `direktverkauf-getaetigt` wählt dieselbe Policy Abholbon oder Arbeitsbons nach dem Direktverkauf-Routing unten.

**Kassenbeleg (fiskalisch, auf Anforderung):** Ein Service-Command (`POST /service/beleg-drucken`) erzeugt pro Anforderung höchstens einen Druckauftrag an den Kassenbeleg-Drucker (keinen, solange die Signatur aussteht). Er nimmt eine von sechs Body-Formen an:

- `tischId`+`zahlungId`: Tischzahlung (`zahlung-kassiert`)
- `verkaufId`: Direktverkauf (`direktverkauf-getaetigt`)
- `rueckgabeId`: Pfandbeleg (`pfand-zurueckgegeben:v1`)
- `tischId`+`stornierungId`: Stornobeleg zur Tisch-Stornierung
- `verkaufId`+`stornierungId`: Stornobeleg zur Direktverkauf-Stornierung
- `rueckgabeId`+`stornierungId`: Stornobeleg zur Pfandrückgabe-Stornierung

Der Pfandbeleg ist ein Kassenbeleg mit negativen Positionen, negativer Steuermatrix und negativem Gesamtbetrag. Ein Stornobeleg verweist auf die Belegnummer des stornierten Vorgangs und kehrt dessen Vorzeichen um. Er ist also negativ zu Zahlung und Direktverkauf, positiv zur Pfandrückgabe. Die Outbox-Referenz ist die Event-ID des referenzierten Vorgangs. Inhalt: Vereinsdaten (K-20), Kassen-Seriennummer (F-01), Datum/Uhrzeit, Positionen mit Einzelpreis × Menge, Gesamtbetrag, Zahlungsart „bar", Bon-Nummer. Der Zahlungsbeleg druckt den TSE-Start der ersten Bestellung der Tisch-Session oder eines Umbuchungs-Zugangs davor (Pflicht → [compliance.md §3.6](compliance.md#36-das-festzelt-muster-atomare-tse-transaktionen)). Ist dieses Event nicht signiert, druckt er seine Event-Zeit. Erneuter Aufruf druckt nach, ohne den Vorgang fachlich zu wiederholen. Das geht nur in der offenen Kassensitzung des Vorgangs. Ohne offene Sitzung antwortet der Endpunkt mit 409, in einer neuen Sitzung mit `…_not_found` (400). Belegausgabepflicht und Befreiung → [compliance.md §5.1](compliance.md#51-gesetzliche-grundlage). Der Beleg enthält die Steueraufteilung (F-07) und (sofern eine TSE konfiguriert ist) die TSE-Pflichtfelder inkl. QR-Code (F-02).

**Druckauftrags-Outbox (`druckauftraege`):** Single Source of Truth für alle Druckjobs, eine technische Warteschlange (Ziel-IP, ESC/POS-Payload, `bon_art`, fachliche Referenz), kein fiskalisches Journal. Statusmodell: `offen → gedruckt`; nach sechs gemeldeten Fehlversuchen `fehlgeschlagen`, von dort `verworfen` oder zurück auf `offen`. Der Tagesabschluss verwirft alle fehlgeschlagenen Druckaufträge. Zwischen den Versuchen wächst die Wartezeit (Backoff 5 s, 15 s, 30 s, 60 s, 180 s).

**Direktverkauf-Routing (Ableitungsregel):** Der Bondruck für `direktverkauf-getaetigt` wird aus den konfigurierten Druckstationen abgeleitet:

- Trägt die Abholbon-Station den Bonmodus `kein_bon`, entsteht kein Auftrag, auch nicht an den Produktstationen. Ihre IP spielt dann keine Rolle.
- Ist die Abholbon-Station konfiguriert, entstehen Abholbons an dieser Station gemäß ihrem Bonmodus. `pro_bestellung` ergibt einen Sammel-Abholbon, `pro_position` einen je Position, `pro_stueck` einen je Einheit. Jeder Abholbon trägt den Positionskommentar seiner Position, `pro_stueck` auf jedem Stückbon. Pfand-Positionen erscheinen auf keinem Abholbon; ein reiner Pfand-Verkauf erzeugt keinen Auftrag.
- Sonst entstehen Arbeitsbons am Zusatzdrucker des Produkts, für die übrigen Positionen an den Produktstationen.
- Ohne konfigurierte Stationen und Zusatzdrucker entsteht kein Auftrag.

Der Kassenbeleg-Drucker ist die Druckstation `kassenbeleg`; fehlt ihre IP, schlägt `POST /service/beleg-drucken` mit klarer Fehlermeldung fehl.

**Relay = Transport:** Das Print-Relay (`windows/relay/`) holt offene Aufträge via `POST /relay/poll` und druckt sie. Vor jedem Bon fragt es den Drucker nach Offline-Status und Papier. Ist er offline, ohne Papier oder antwortet er nicht mehr, zählt das als Fehlversuch. Nach dem Bon fragt es erneut: Erst die Antwort belegt, dass der Drucker den ganzen Bon angenommen hat. Bleibt sie 10 s aus, zählt das als Fehlversuch. Das gilt nur für Drucker, die seit dem Start des Relays schon einen Bon bestätigt haben. **Risiko:** Erholt sich ein hängender Drucker, kann er denselben Bon zweimal drucken. Ein Drucker, der seit dem Start des Relays nie geantwortet hat, druckt ohne Prüfung. Es meldet das Ergebnis via `POST /relay/ergebnis` (gedruckte IDs und Fehlversuche); das Backend setzt die Status entsprechend. Das Relay formatiert nichts, kennt keine Kategorien und führt keinen Cursor. Der DB-Status ist autoritativ. Noch offene Aufträge liefert der nächste Poll erneut (beim nicht-fiskalischen Arbeitsbon unkritisch). In `jotti.exe` läuft es im Dienst mit; `jotti-relay.exe` ist nur für Vereine mit eigenem Server. Zwei Relays an einer Kasse drucken jeden Bon doppelt, weil der Poll nichts sperrt. Start und Konfiguration → [README §Print-Relay](../README.md#print-relay).

## 5. Auth und Rollen

### 5.1 Rollen und Berechtigungsmatrix

Die Autorisierung liest die Rolle live aus dem Benutzer-Datensatz, nicht aus dem Token-Claim — eine Rollenänderung wirkt ab dem nächsten Request.

| Rolle          | Code-Bezeichnung | Beschreibung                                                         |
| -------------- | ---------------- | -------------------------------------------------------------------- |
| Admin          | `admin`          | Voller Zugriff auf Stammdaten, Kasse (inkl. Kassensitzung) und Admin |
| Serviceleitung | `serviceleitung` | Kasse-Tischoperationen einschließlich Stornierung                    |
| Servicekraft   | `service`        | Kasse-Tischoperationen ohne Stornierung                              |

**Berechtigungsmatrix:**

| Aktion                         | Admin | Serviceleitung | Servicekraft |
| ------------------------------ | :---: | :------------: | :----------: |
| _Stammdaten_                   |       |                |              |
| Produkte verwalten             |   ✔   |                |              |
| Tische verwalten               |   ✔   |                |              |
| Benutzer verwalten             |   ✔   |                |              |
| Passwort zurücksetzen          |   ✔   |                |              |
| Betreiber-Stammdaten verwalten |   ✔   |                |              |
| _Kasse: Tisch-Operationen_     |       |                |              |
| Bestellung aufnehmen           |   ✔   |       ✔        |      ✔       |
| Zahlung kassieren              |   ✔   |       ✔        |      ✔       |
| Stornierung erteilen           |   ✔   |       ✔        |              |
| Bestellung umbuchen            |   ✔   |       ✔        |      ✔       |
| Tischübersicht einsehen        |   ✔   |       ✔        |      ✔       |
| Kassenjournal einsehen         |   ✔   |       ✔        |      ✔       |
| _Kasse: Direktverkauf_         |       |                |              |
| Direktverkauf tätigen          |   ✔   |       ✔        |      ✔       |
| Direktverkauf stornieren       |   ✔   |       ✔        |              |
| _Kasse: Pfand_                 |       |                |              |
| Pfand zurückgeben, verrechnen  |   ✔   |       ✔        |      ✔       |
| Pfandrückgaben einsehen        |   ✔   |       ✔        |      ✔       |
| Pfandrückgabe stornieren       |   ✔   |       ✔        |              |
| _Kasse: Kassensitzung_         |       |                |              |
| Kassensitzung eröffnen         |   ✔   |                |              |
| Anfangsbestand setzen          |   ✔   |                |              |
| Kassenbestand einsehen         |   ✔   |                |              |
| Kassenbewegung buchen          |   ✔   |                |              |
| Kassensturz durchführen        |   ✔   |                |              |
| Tagesabschluss (Z-Bon)         |   ✔   |                |              |
| _Abrechnung_                   |       |                |              |
| Tagesabrechnung einsehen       |   ✔   |                |              |
| Datenexport                    |   ✔   |                |              |
| Eigene Übersicht einsehen      |   ✔   |       ✔        |      ✔       |
| _Allgemein_                    |       |                |              |
| Kassenbeleg drucken            |   ✔   |       ✔        |      ✔       |
| Abmelden                       |   ✔   |       ✔        |      ✔       |

### 5.2 Onboarding-Ablauf

Onboarding in drei Schritten; am Ende kennt nur der Benutzer sein Passwort:

1. **Benutzer anlegen:** Admin erstellt Benutzer (Name, Benutzername, Rolle, Status `active`). System generiert ein Einmalpasswort aus genau 6 Ziffern, das der Admin dem Benutzer mitteilt.
2. **„Neues Passwort festlegen":** Benutzer öffnet über den Login-Link „Neues Passwort festlegen" die Seite `/set-password`. Dort vergibt er mit Benutzername und Einmalpasswort sein Passwort (min. 6 Zeichen, Argon2id-Hash). Bis dahin leitet die reguläre Anmeldung (`no_password_set`) dorthin. Benutzername und Code füllt die Seite aus dem Fragment `#benutzer=…&code=…` vor und löscht es aus Adresse und Verlauf.
3. **Anmeldung:** Nach dem Festlegen ist der Benutzer angemeldet; später meldet er sich mit Benutzername und eigenem Passwort an.

**Passwort-Reset:** Admin-Reset generiert neues Einmalpasswort, leert `password_hash` → Benutzer durchläuft Onboarding erneut. Reset und Passwortwechsel beenden alle laufenden Sitzungen des Benutzers: Ein davor ausgestelltes Token beantwortet die Middleware mit 401 `session_revoked`. So sperrt ein Reset ein verlorenes Telefon aus.

**Sperre des Einmalpassworts:** Nach fünf Fehlversuchen wird das Einmalpasswort ungültig (`MaxOnetimePasswordAttempts`, `backend/domain/user/user.go`); der Admin muss ein neues erzeugen.

**Ausgesperrter Admin:** Kommt kein Admin mehr hinein, setzt der Unterbefehl `jotti admin-zuruecksetzen [Benutzername]` einen aktiven Admin zurück (`ResetAdmin`, `backend/bootstrap/bootstrap.go`). Er zeigt das neue Einmalpasswort nur auf der Konsole, nie im Log. Auf dem Server ruft ihn `make prod-admin-zuruecksetzen` auf, bei `jotti.exe` erledigt es der Menüpunkt „Admin-Passwort zurücksetzen".

**Initial-Admin:** Der erste Admin ist nicht fest in der Migration hinterlegt. Beim Backend-Start legt das System den Benutzer `admin` an (aktiv, ohne Passwort) und erzeugt ein Einmalpasswort aus 6 Ziffern. In den Containern steht es im Startlog, `make prod-init` zeigt es am Ende seiner Ausgabe. `jotti.exe` zeigt es nur auf der Status-Seite. Solange kein Passwort gesetzt ist, rotiert das Einmalpasswort bei jedem Neustart; nach dem Setzen unterbleibt der Eingriff. Es gibt kein festes Vorgabepasswort.

**Login-Fehlermeldungen (bewusste Abwägung):** Der Login unterscheidet die Fälle „kein Passwort gesetzt" (`no_password_set`) und „Benutzer inaktiv" (`user_inactive`) vom allgemeinen „Benutzername oder Passwort falsch" (`invalid_credentials`). Ein Angreifer kann daraus im Einzelfall ablesen, dass ein Benutzerkonto existiert (Enumerationsrisiko). Die Abwägung ist bewusst getroffen. Die Zielgruppe sind nicht-technische, ehrenamtliche Helfer, die mit einer klaren Fehlermeldung ihr Anmeldeproblem selbst lösen. Eine serverseitige Anmeldedrosselung begrenzt automatisiertes Durchprobieren.

## 6. Architekturprinzipien

### 6.1 Schichtenarchitektur

Das Backend ist in vier Schichten gegliedert: HTTP → Application → Domain → Repository/Infra. `api/` ist nach Kontexten unterteilt, `domain/` trägt die fachlichen Pakete.

- **HTTP-Schicht:** Request-Parsing, Schema-Validierung (zog), Response-Serialisierung, eigene DTOs mit `json`-Tags. Übersetzt Fehler der Application-Schicht in Fehlercodes. Domain-Modelle nie direkt serialisiert, dedizierte Mapper. Keine Business-Logik.
- **Application-Schicht:** Use-Case-Koordination: Aggregat-State laden, Domain-Logik aufrufen, persistieren. Übersetzt Repository- und Domain-Fehler in Sentinel-Fehler des Kontexts.
- **Domain-Schicht:** Invarianten, Event-Konstruktion, Zustandsberechnung. Kein DB- oder HTTP-Zugriff; JSON nur zum Kodieren und Dekodieren der Event-Data-Structs. Keine `json`-Tags (Ausnahme: Event-Data-Structs).
- **Repository/Infra-Schicht:** Datenbankzugriffe. Kasse: Kassenjournal (append-only) + synchrone Projektion + CRUD-Entität. Stammdaten: CRUD. Basis: sqlc-generierte Queries.

### 6.2 API-Design

**POST-only:** Alle API-Endpunkte sind POST-Endpunkte. Jede Aktion wird explizit benannt (z. B. `/service/bestellung-aufnehmen` statt `PUT /tables/5`).

**Ausnahme:** `GET /health` ist erlaubt, damit Container-Orchestrierung und Reverse-Proxy den Backend-Status per Healthcheck prüfen können.

**JSON:** Request- und Response-Bodies sind JSON; nur der DSFinV-K-Export antwortet mit einem ZIP.

**Authentifizierung:** Jeder Endpunkt außer `/auth/*`, `/relay/*` (statischer Token im Body) und `GET /health` erwartet ein gültiges JWT im `Authorization: Bearer <token>`-Header. Die Middleware prüft Signatur und Gültigkeit. Der Testbereich `/test/*` setzt die Datenbank ohne JWT zurück. Er existiert nur mit `JOTTI_ENABLE_TEST_API=1`, das allein der E2E-Stack setzt.

**Fehlerformat:** `{ "code": "<string>", "details": <optional> }`. `code` ist ein stabiler, maschinenlesbarer Schlüssel (snake_case). `details` ist typlos (`any`) und nur in drei Fällen strukturiert. Bei `validation_error` enthält es die zog-Issues als `map[feld][]meldung`. Bei `signaturen_ausstehend` ist es ein Objekt mit der Zahl der offenen Signaturen. Bei `tse_einrichtung_unvollstaendig` trägt es das Einrichtungsergebnis samt PUK und Admin-PIN. Nur die letzten beiden parst das Frontend. Sonst höchstens ein kurzer englischer Diagnosetext für Betrieb und Logs.

HTTP-Statuscodes tragen ihre übliche Bedeutung. `409` steht für einen fachlichen Konflikt: OCC, keine offene Kassensitzung, ausstehende Signaturen.

**Lange Handler (Schreibfrist):** Die Schreibfrist des Servers (`WriteTimeout`, 10 s, `backend/app/app.go`) ist ein absoluter Zeitpunkt. Sie beginnt beim Lesen der Request-Header und läuft während des ganzen Handlers. Ein länger arbeitender Handler schreibt in eine abgelaufene Frist; das Ergebnis erreicht den Client nie. Bei der TSE-Einrichtung verlöre der Admin so PUK und Admin-PIN. jotti liefert sie genau einmal aus und speichert sie nirgends. Ein langlaufender Handler ruft `helper.ExtendWriteDeadline` deshalb zweimal auf: als erste Anweisung und unmittelbar vor dem Schreiben der Antwort. So erhält auch eine frühe Ablehnung dieses Budget, und das Schreiben hat ein eigenes. Lässt sich die Frist nicht setzen (z. B. `httptest.ResponseRecorder`), wird nur gewarnt.

**Bereichsgliederung:**

| Bereich        | Pfad-Präfix         | Auth                                                    |
| -------------- | ------------------- | ------------------------------------------------------- |
| Auth           | `/auth/*`           | — (öffentlich)                                          |
| Admin          | `/admin/*`          | JWT, Rolle `admin`                                      |
| Service        | `/service/*`        | JWT, Rolle `service`/`serviceleitung`/`admin`           |
| Senior Service | `/serviceleitung/*` | JWT, Rolle `serviceleitung`/`admin`                     |
| Relay          | `/relay/*`          | Statischer Token im Body (`RELAY_AUTH_TOKEN`), kein JWT |

### 6.3 Frontend-Architektur

**Seitenstruktur:**

| Bereich   | Seiten                                                                                                                                                                                                                                                                                                                                                           |
| --------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Service   | Tischübersicht → Tisch-Detail (Tabs: Bestellen, Kassieren, Historie). Stornieren ist für `serviceleitung`/`admin` im Historie-Tab verfügbar. Direktverkauf (eigene Seite, Tabs: Verkaufen, Historie) nimmt Bestellung und Zahlung ohne Tisch in einem Schritt auf. Beide Abschlüsse bieten „Pfand zurücknehmen", beide Historien den Abschnitt „Pfandrückgaben". |
| Admin     | Übersicht (Dashboard) · Kassentag (Kassensitzung führen) · Produkte & Preise · Tische · Helfer & Zugänge · Bondrucker (`DruckstationConfigPage`, IP und Bonmodus pro Kategorie, Zusatzdrucker mit Produktzuordnung) · Finanzamt & TSE · Berichte & Export · TSE einrichten (Assistent, von Finanzamt & TSE verlinkt)                                             |
| Allgemein | Login · Passwort setzen (Erstanmeldung)                                                                                                                                                                                                                                                                                                                          |

**Ein Breakpoint, zwei Darstellungen:** `useIsMobile` (`hooks/use-mobile.ts`, `MOBILE_BREAKPOINT = 1024`) ist die einzige Desktop-Schwelle. Unter `lg` tragen das fixierte Service-Dock (Aktionsbutton plus Tab-Leiste) und Drawer (Bottom-Sheets) den Abschluss von Bestellen, Kassieren und Direktverkauf. Ab `lg` mountet stattdessen `ServiceSplitLayout` mit dauerhaft sichtbarer Abschluss-Spalte; Historie und Tischauswahl behalten volle Breite. Der Drawer wird dort zum mittig zentrierten Dialog. Je Fläche existiert genau eine darstellungsneutrale Abschluss-Komponente; `useIsMobile()` entscheidet, welcher Container sie mountet — nie beide. So existieren Zustand und Idempotenz-Schlüssel je Vorgang nur einmal.

### 6.4 Validierung

Alle Eingaben werden auf beiden Seiten unabhängig validiert: Frontend (Zod, vor Absenden) + Backend (zog, bei jedem Request). Das Backend ist die Single Source of Truth, das Frontend-Schema ist eine UX-Optimierung, keine Sicherheitsmaßnahme.

### 6.5 Geldbeträge

Alle Geldbeträge sind ganzzahlige Cent-Werte (`int` / `INTEGER` / JSON-Zahl), durchgehend von Datenbank über Backend und API bis Frontend und Events. Keine Fließkommazahlen. Darstellung als „3,50 €" erfolgt ausschließlich im Frontend (`formatEuro()`, das auf `formatCents()` aufsetzt).

### 6.6 Mehrbenutzerfähigkeit (OCC)

Kasse ist event-sourced, weil die Geschichte fachlich relevant ist (Kassenjournal, Buchhaltung, Compliance). Stammdaten sind CRUD, weil nur ihr aktueller Zustand gebraucht wird und die Fat Events die historischen Daten abdecken. Mehrere Servicekräfte arbeiten gleichzeitig, auch am selben Tisch. Schreibkonflikte werden über Optimistic Concurrency Control gelöst (Subject- und OCC-Modell → [3.3](#33-subject-design-hierarchische-subjects)). Die erwartete Version bestimmt der Server. Die Anwendungsschicht schreibt mit der Version des Zustands, gegen den sie validiert hat (`LastEventVersion` der Projektion in `ZahlungKassieren`, `backend/api/kasse/tischgeschaeft/application/command.go`). Der Client sendet keine Version mit. Ein OCC-Konflikt wird nicht serverseitig wiederholt, sondern als HTTP 409 mit Code `conflict` beantwortet. Der Benutzer lädt neu und wiederholt den Vorgang.

### 6.7 Sicherheit

Maßnahmen mit Anforderungs-ID → [anforderungen.md](anforderungen.md):

- HTTPS/TLS (Q-06)
- Rate Limiting je IP-Adresse: 5 Anfragen pro Sekunde auf `/auth/*` und `/relay/*`, 30 auf die API im Public-Stack (Q-07)
- Security Headers (Q-08)
- Validierung auf beiden Seiten (Q-03)
- Login mit JWT und Argon2id (A-01)

Alle Secrets (JWT-Schlüssel, DB-Passwort, `RELAY_AUTH_TOKEN`) kommen aus Umgebungsvariablen, nie aus dem Code.

### 6.8 Versions-Handshake (erzwungenes Neuladen)

Frontend und Backend werden gemeinsam ausgeliefert; ein Client mit altem Bundle spricht nach einem Update gegen ein neues Backend. Statt Kompatibilität über Releases hinweg zu garantieren, erzwingt das Frontend das Neuladen. **Antwortformate dürfen sich deshalb frei ändern**, solange der Handshake intakt bleibt (siehe Abschnitt „Freeze discipline“ in `AGENTS.md`). Der Reload ist dabei verzögert, nicht sofort. Er wartet bis zu 30 s auf die nächste Abfrage. Bei offenem Vorgang wartet er bis zu dessen Abschluss, im gebremsten Zustand unterbleibt er ganz. In diesem Fenster spricht ein altes Bundle weiter gegen das neue Backend. Ein geändertes Antwortformat muss dort ohne Datenschaden scheitern dürfen.

- **Erkennung:** `useVersion` (`hooks/use-version.ts`) pollt `POST /health` alle 30 s (`VERSIONSABFRAGE_INTERVALL_MS`) und holt die Abfrage beim Zurückkehren in den Vordergrund nach (kein `staleTime`). Solange keine Antwort vorliegt, ist die Version `undefined` und es passiert nichts. Ein Fehlschlag ersetzt die zuletzt bekannte Version nicht (react-query behält sie). Ein Serverneustart ist damit kein Versionswechsel.
- **Vergleich:** `istVersionsabweichung` (`lib/version.ts`) meldet nur, wenn **beide** Seiten dem Release-Muster `v<major>.<minor>.<patch>` mit optionalem Suffix genügen und sich unterscheiden. Vorabversionen wie `v1.2.3-rc1` zählen mit und schalten den Handshake scharf. In Dev und E2E (`dev`, `dev-<sha>`) ist der Handshake still; die Tests laufen als feste Release-Version gegen einen `/health`-Fake. Richtungslos: Ein Rollback auf eine ältere Serverversion zählt ebenso.
- **Vorgangs-Register:** `VorgangsRegisterSingleton` (`lib/VorgangsRegister.ts`) zählt offene Vorgänge — gefüllter Korb, getroffene Auswahl, laufende Mutation, angefangenes Formular. Angemeldet wird ausschließlich über `useOffenerVorgang(offen)`, das im Effekt-Cleanup abmeldet. Bei leerem Register lädt `useVersionsGuard` (`hooks/use-versions-guard.ts`) sofort neu; sonst wartet er, bis der letzte Vorgang abgeschlossen oder verworfen ist. Träger des Guards ist `VersionsHinweis` (`components/common/VersionsHinweis.tsx`, montiert in `App.tsx`, nicht wegklickbar, nicht-modal). Die Komponente zeigt nicht nur den Sperrhinweis, sie ist der einzige Aufrufer von `useVersionsGuard`. Ohne sie läuft auch der unsichtbare Regelfall, der sofortige Reload, nicht.
- **Schleifenbremse:** Vor dem Reload vermerkt der Guard die Zielversion unter `JOTTI_RELOAD_ZIELVERSION` im `sessionStorage`. Trägt der Client danach immer noch nicht diese Version, unterbleibt jeder weitere Reload. Der Hinweis bietet stattdessen „Jetzt neu laden" an. Nötig ist das, weil `docker-compose.prod.yml` das Backend per `depends_on` vor dem Reverse-Proxy startet. Im Update-Fenster meldet das neue Backend bereits die neue Version. Der alte Proxy-Container liefert währenddessen weiter das alte Bundle aus. Ohne Bremse liefe jedes Gerät in eine Endlosschleife. Ein Limit je Seitenleben hilft nicht, denn jeder Reload beginnt ein neues Seitenleben. Der Vermerk wird bei Einigkeit mit dem Server gelöscht, gleich welche Version dort steht.
- **Clientversion:** `CLIENT_VERSION` (`lib/version.ts`) wird zur Bauzeit eingebrannt. Die Kette ist `.github/workflows/release.yml` (`--build-arg VERSION=$VERSION`) → `reverse-proxy/Dockerfile` (`ARG VERSION=dev` im App-Build, im `RUN` konsumiert, damit ein Versionswechsel die Build-Schicht invalidiert) → `frontend/vite.config.ts` (`__CLIENT_VERSION__`). Für `jotti.exe` reicht `make build-einzeldatei-windows VERSION=…` die Version über `scripts/einzeldatei-assets.sh` an denselben Vite-Build weiter. Fällt das Build-Arg irgendwo aus der Kette, meldet der Client `dev`. Dann liefert `istVersionsabweichung` für jedes Paar `false`, und der Handshake ist lautlos tot. Es gibt weder einen Fehler noch einen roten Test, denn `frontend/vitest.config.ts` setzt `__CLIENT_VERSION__` unabhängig vom Build fest.

## 7. Read Models

### 7.1 Service-Ansichten

| Name             | ID   | Quelle                                           | Inhalt (Kurzfassung)                                                                                                                                                                                                                                                                                                                                                                                                         |
| ---------------- | ---- | ------------------------------------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Tischübersicht   | K-06 | `tisch_sessions` + Stammdaten                    | Pro aktivem Tisch: Name, Saldo, Anzahl eigener offener Positionen. Startseite des Service-Bereichs. JOIN auf `kassensitzung_nr`.                                                                                                                                                                                                                                                                                             |
| Tischdetails     | K-06 | `tisch_sessions`                                 | Alle Positionen mit Status, gruppiert nach Bestellung. Tabs: Bestellen, Kassieren, Historie.                                                                                                                                                                                                                                                                                                                                 |
| Produktkatalog   | —    | Produkt-Stammdaten                               | Aktive Produkte und Varianten, nach Kategorie gruppiert und darin nach der Admin-Reihenfolge sortiert (→ [4.1](#41-produkt-aggregat)). Im Bestellvorgang geladen (kein eigenes Navigationsziel).                                                                                                                                                                                                                             |
| Kassenjournal    | K-07 | Kassenjournal (Event Stream, Replay per Subject) | Chronologische Liste aller Vorgänge am Tisch: Zeitstempel, Typ, Positionen, Betrag, Servicekraft, Kommentar. Unveränderlich.                                                                                                                                                                                                                                                                                                 |
| Eigene Übersicht | R-06 | `kassenjournal` (SQL-Aggregation)                | KPIs der eigenen Servicekraft: Anzahl und Summe eigener Bestellungen sowie kassierter Zahlungen, gefiltert auf `user_id` und `kassensitzung_nr`. Dazu Warenrücknahmen nach Storno-Zuordnung, am Tisch ausgezahltes Pfand und `abzugebenCents` wie in der Abrechnung pro Servicekraft (→ [§7.2](#72-admin-ansichten-reporting)). Geldneutrale Korrekturen zählen hier nicht. Endpunkt: `POST /service/get-eigene-uebersicht`. |
| Kassenstatus     | —    | `kassensitzungen`                                | `offen`, `wird_abgeschlossen` oder `geschlossen`. Banner auf jeder Service-Seite, solange die Kasse nicht offen ist; es sperrt nichts. Abfrage alle 30 s. Endpunkt: `POST /service/get-kassenstatus`.                                                                                                                                                                                                                        |

### 7.2 Admin-Ansichten (Reporting)

Reporting ist Admin-only und wird on-demand per SQL-Aggregation über `kassenjournal` und `tisch_sessions` berechnet, ohne eigenen Schreibpfad. Das Live-Dashboard fragt alle 30 s neu ab. Daneben nutzt die Admin-Tischverwaltung eine Tischliste mit offenem Saldo. Endpunkte:

| Endpunkt                                         | Scope                                       | Inhalt                                                                                                                                                                                                                                |
| ------------------------------------------------ | ------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `POST /admin/get-live-reporting`                 | offene Kassensitzung (ohne Parameter)       | KPIs, offene Tische, offene Saldi, Stornierungen, `produktStatistik`                                                                                                                                                                  |
| `POST /admin/get-abrechnung`                     | bestimmte Kassensitzung (`kassensitzungNr`) | `metadaten` (`eroeffnetAm`, `abgeschlossenAm`, `abgeschlossenVon`, `kassensturzDifferenzCents`), `summary`, `breakdowns` (`abrechnungProServicekraft`), `umsatzProSteuersatz`, `stornierungen`, `produktStatistik`                    |
| `POST /admin/get-abgeschlossene-kassensitzungen` | alle abgeschlossenen Kassensitzungen        | Liste `AbgeschlosseneSitzung`: `zNr`, `datum`, `bezeichnung`, `umsatzGesamtCents`, `abgeschlossenAm` (aus `tagesabschluss-erstellt:v1`) — Auswahlliste der Kassenberichte                                                             |
| `POST /admin/get-all-tische`                     | alle Tische (Stammdaten)                    | Tischliste mit offenem Saldo (`TischMitSaldo`): Tisch-Stammdaten + `saldoCents` aus der `tisch_sessions`-Projektion der aktiven Kassensitzung (Saldo-Anzeige, Lösch-/Deaktivier-Schutz, → [§2.2](#22-beziehungen-zwischen-kontexten)) |

Beide `summary`-Sektionen enthalten die Direktverkauf-Kennzahlen `anzahlDirektverkaeufe` und `direktverkaufUmsatzCents` (netto: Verkauf minus Storno) sowie die Pfand-Kennzahlen `anzahlPfandrueckgaben` und `pfandrueckgabenCents` (netto: Rückgaben minus deren Stornierungen). `gesamtUmsatzCents` und `umsatzProSteuersatz` ziehen Pfandrückgaben ab und addieren deren Stornierungen. Anforderungs-IDs (R-01–R-07) → [anforderungen.md](anforderungen.md).

**Abrechnung pro Servicekraft (R-04) und Storno-Zuordnung.** `breakdowns.abrechnungProServicekraft` ist die Bargeld-Abrechnung des Tischservice je Servicekraft: `kassiertCents` (Summe der `zahlung-kassiert`-Events nach Akteur) − `ruecknahmenCents` − `pfandCents` = `abzugebenCents`, dazu `anzahlStornierungen` als kombinierter Kontroll-Zähler über beide Tisch-Storno-Arten. Im Live-Dashboard trägt `breakdowns.servicekraefte` dieselben Zahlen, zusammengeführt mit der offenen eigenen Arbeit.

Read-Model-Regel dahinter: Ein Storno wird nicht dem Akteur zugerechnet, sondern der Servicekraft, deren Vorgang er rückgängig macht. Die Zuordnung entsteht zur Lesezeit aus dem Rückverweis des Events, jeweils innerhalb derselben Kassensitzung:

- `stornierung-erteilt:v1` über `zahlungId` auf den Kassierer
- `bestellung-korrigiert:v1` über die Positions-IDs auf die Besteller (mehrwertig: jeder betroffene Besteller zählt)
- `direktverkauf-storniert:v1` über `verkaufId` auf den Verkäufer
- `pfandrueckgabe-storniert:v1` über das Subject auf den Akteur der Pfandrückgabe

Lässt sich ein Verweis nicht auflösen, fällt die Zeile auf den Akteur zurück. Nur die kassenwirksame Warenrücknahme trägt einen Betrag; die geldneutrale Korrektur erhöht ausschließlich den Zähler. Direktverkäufe und Direktverkauf-Stornos gehen in keine dieser Zahlen ein — der Direktverkauf hat eine eigene Kasse. Dasselbe gilt für Pfandrückgaben mit `tischId = 0`. `pfandCents` zählt nur Rückgaben am Tisch, beim Akteur der Rückgabe und netto nach Stornierungen. Diese Zuordnung steht allein in der Query `GetPfandProServicekraft`; Abrechnung, Live-Dashboard und Eigene Übersicht lesen sie von dort.

Eine Servicekraft erscheint, sobald sie kassiert hat oder ihr ein Tisch-Storno oder eine Pfandrückgabe am Tisch zugeordnet ist. Im Live-Dashboard genügt auch offene Arbeit. Sortiert wird nach `abzugebenCents` absteigend. `abzugebenCents` darf negativ sein. Kassiert minus Rücknahmen bleibt nie negativ, weil eine Rücknahme nur Positionen der referenzierten Zahlung zurücknimmt (FIFO-Aufteilung, `domain/kasse/storno_aufteilung.go`). Ausgezahltes Pfand kann diese Differenz übersteigen. Weil die Zuordnung zur Lesezeit entsteht, gilt sie rückwirkend auch für abgeschlossene Kassensitzungen. Kassenjournal, TSE-Signatur und DSFinV-K-Export bleiben davon unberührt; sie führen den Akteur als erfassende Person.

`produktStatistik` (R-05) ist in beiden Antworten identisch. Sie enthält die Verkäufe je Produkt und Variante der Kassensitzung, aus den eingefrorenen Fat-Event-Positionen aggregiert (kein Stammdaten-Join). Beide Zahlen ruhen auf der Bestellbasis (Bestellung − Korrektur + Direktverkauf): `ausgegebeneMenge` summiert die Mengen, `umsatzCents` den Bestellwert (Einzelpreis × Menge). Zahlungen, Warenrücknahmen, Direktverkauf-Stornos und Pfandrückgaben ändern den Produkt-Umsatz nicht. Die Umsatzsumme weicht daher von `umsatzProSteuersatz` ab, das auf der kassierten Basis rechnet (`kj_extract_umsatz_pro_steuersatz`). Drei Abweichungen sind Warenrücknahmen, Direktverkauf-Stornos (`direktverkauf-storniert:v1`) und Pfandrückgaben netto nach Stornierung: Die kassierte Basis rechnet sie ein, `GetProduktStatistik` ignoriert sie. Dazu zählen unbezahlte Positionen nur im Produkt-Umsatz; erst eine abgeschlossene Kassensitzung hat keine mehr. Die Anwendungsschicht gruppiert die flachen SQL-Zeilen zu Kategorie-Abschnitten (Essen → Getränke → Sonstiges) und sortiert je Kategorie nach Menge absteigend.
