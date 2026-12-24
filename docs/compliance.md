---
title: Compliance-Anforderungen
description: 'Fiskalische Grundlagen für jotti: KassenSichV, TSE, GoBD, DSFinV-K und ELSTER mit Rechtsnormen sowie Entwickler- und Betreiberpflichten.'
---

jotti ist ein elektronisches Aufzeichnungssystem (§ 1 KassenSichV) und unterliegt nach § 146a AO der TSE-Pflicht (→ §2.1). Umgesetzte Funktionen: [anforderungen.md](anforderungen.md); Architektur-Entscheidungen: [handbuch.md §3.13](handbuch.md#313-tse-architektur).

## 2. Rechtliche Grundlagen

### 2.1 Abgabenordnung (AO): § 146a

§ 146a Abs. 1 AO verpflichtet jeden Betreiber eines elektronischen Aufzeichnungssystems zu zwei Dingen. Er erfasst jeden Geschäftsvorfall einzeln, vollständig, richtig, zeitgerecht und geordnet. Er schützt die Aufzeichnungen durch eine zertifizierte TSE. Das gilt unabhängig von Rechtsform, Gemeinnützigkeit, Betriebsdauer oder Gewinnerzielungsabsicht. [1]

Im Direktverkauf (K-24) sind Verkauf und Storno je eigene Geschäftsvorfälle; der Storno korrigiert durch Gegeneintrag (→ §6.6).

### 2.2 Kassensicherungsverordnung (KassenSichV)

Die KassenSichV konkretisiert § 146a AO. § 1 KassenSichV definiert als Aufzeichnungssysteme „elektronische oder computergestützte Kassensysteme oder Registrierkassen". jotti fällt als browserbasiertes Kassensystem eindeutig darunter.

Für mobile Geräte gilt: Kann ein Gerät Zahlungsvorgänge eigenständig und offline erfassen, braucht es eine eigene TSE-Anbindung. Fungiert es nur als Eingabeterminal mit sofortiger Weiterleitung an ein TSE-gesichertes Backend, genügt die Backend-TSE. jotti ordnet die Smartphones der Servicekräfte im BYOD-Modell als reine Eingabegeräte ein. Konsequenzen:

1. Die Smartphones benötigen keine eigene TSE; TSE-Absicherung, Protokollierung und DSFinV-K-Speicherung erfolgen zentral im Backend.
2. **Architektonische Eigenschaft:** Jeder Vorgang ist ein synchroner Backend-Request. Das Frontend hat keinen Service Worker, keine optimistischen Updates und keinen Offline-Speicher für Vorgangsdaten. Ohne Verbindung schlägt jede Erfassung fehl. Eine Offline-Erfassung von Barzahlungen ist damit technisch ausgeschlossen. Darauf stützt jotti die Einordnung als Eingabegerät; zur Gegenposition bei der Meldepflicht → §7.5. [2, 11, 15]

### 2.3 GoBD

Die GoBD (BMF-Schreiben 28.11.2019, geändert 11.03.2024 und 14.07.2025) fordern Nachvollziehbarkeit, Vollständigkeit, Richtigkeit, Zeitgerechtigkeit, Ordnung und Unveränderbarkeit. Sie gelten für alle Buchführungs- und Aufzeichnungspflichtigen, einschließlich gemeinnütziger Vereine im wirtschaftlichen Geschäftsbetrieb. [4]

### 2.4 Belegausgabepflicht (§ 146a Abs. 2 AO, § 6 KassenSichV)

Pflicht, Form und Befreiung: Abschnitt 5.

### 2.5 DSFinV-K

§ 4 KassenSichV verlangt eine einheitliche digitale Schnittstelle für den Datenexport an die Finanzverwaltung; die DSFinV-K definiert das Format. [5] Verbindliche Version, Dateiaufbau und Felder: Abschnitt 6.

### 2.6 Elektronische Kassenmeldepflicht (§ 146a Abs. 4 AO)

Elektronische Aufzeichnungssysteme sind dem zuständigen Finanzamt zu melden. Fristen, Meldeweg und Daten: Abschnitt 7. [1, 11]

### 2.7 Sonderfall: Source-Available Self-hosted (Pflichten des Entwicklers)

jotti ist kein SaaS: Der Code ist öffentlich auf GitHub. Die Vereine betreiben das System eigenverantwortlich (Windows-Rechner im Vereinsheim oder eigener Server). Das trennt die Rechtspflichten von Entwickler (Hersteller) und Betreibern (Vereinen).

**Pflichten des Entwicklers:** Kassensoftware, die keine zertifizierte TSE anbinden kann, darf niemand gewerbsmäßig bewerben oder gewerbsmäßig in den Verkehr bringen. Das verbietet § 146a Abs. 1 Satz 5 AO i.V.m. § 379 Abs. 1 Nr. 6 AO. [1, 14] Vorsorglich behandelt jotti auch das kostenlose Bereitstellen des Codes auf GitHub wie ein In-Verkehr-Bringen. Daraus folgt:

- TSE-Schnittstelle (`TSEClient`-Interface) und DSFinV-K-Export müssen im Code vorhanden und nutzbar sein.
- Entscheidet ein Verein, keinen TSE-API-Key einzutragen, liegt das rechtliche Risiko ausschließlich beim Verein.
- Der Entwickler hat keine Meldepflicht für fremdbetriebene Installationen, mitteilungspflichtig ist nur, wer das System tatsächlich verwendet.
- Eine Muster-Verfahrensdokumentation liegt im Repository bereit ([verfahrensdokumentation.md](verfahrensdokumentation.md), F-11). Der Verein passt sie an seine Instanz an und legt sie Betriebsprüfern vor.

**Pflichten der Betreiber:** → Abschnitt 8.

## 3. TSE-Integration (Technische Sicherheitseinrichtung)

### 3.1 Hintergrund

Die TSE ist die kryptografische Kernkomponente eines konformen Kassensystems. Sie besteht aus drei Modulen: Sicherheitsmodul (SMAERS-Datenaufbereitung + CSP-Signatur), Speichermedium (lokale Sicherung der signierten Daten) und Einheitliche Digitale Schnittstelle (EDS, Export). [3]

### 3.2 Protokollierungs-Ablauf (Transaktions-Lebenszyklus)

jotti nutzt das atomare Muster (→ §3.6): Jeder Vorgang wird mit `StartTransaction` eröffnet und sofort mit `FinishTransaction` abgeschlossen. Beide Aufrufe adressieren die Transaktion über die von jotti erzeugte `txID` (UUIDv4). Die optionale `UpdateTransaction` (Zwischenaktualisierung eines offen gehaltenen Vorgangs) nutzt jotti nicht; das `TSEClient`-Interface bildet nur Start und Finish ab.

| Operation           | Wann                                                                                                   | Request                                                                                     | Response                                                                     |
| ------------------- | ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------- |
| `StartTransaction`  | Norm: unmittelbar bei Vorgangsbeginn (keine maximale Transaktionsdauer in BSI TR-03153); jotti: → §3.8 | `txID`; `processType` und `processData` sind bei Start immer leer (DSFinV-K Anhang I)       | Fortlaufende Transaktionsnummer, `logTime`, TSE-Seriennummer, Signaturzähler |
| `FinishTransaction` | Bei Abschluss des Vorgangs                                                                             | `txID`, finale `processType` und `processData` (Summen nach Steuersätzen und Zahlungsarten) | Signatur, `logTime`, finaler Signaturzähler                                  |

### 3.3 Offizielle processType-Werte

Die `processType`-Werte sind in der DSFinV-K, Anhang I, festgelegt; der AEAO zu § 146a, Nr. 2.2.3.6 verweist darauf. Die -V1-Endung ist nur bei `Kassenbeleg-V1` und `Bestellung-V1` Bestandteil des offiziellen Strings, der dritte Typ heißt `SonstigerVorgang` (ohne Suffix).

| processType        | Verwendung                                                                                                                                                 |
| ------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Kassenbeleg-V1`   | Zahlungsbeleg (Rechnung), der dem Kunden ausgehändigt wird; auch Eigenbelege über Ein-/Auszahlungen wie Geldtransit und Kassendifferenz (AEAO 2.2.3.6.1)   |
| `Bestellung-V1`    | Zwischenabsicherung einer Bestellung ohne sofortige Zahlung (Gastronomie)                                                                                  |
| `SonstigerVorgang` | Alle anderen abzusichernden Vorgänge, die weder belegartig noch TSE-Systemfunktion oder TSE-Audit-Ereignis sind, z. B. der Tagesabschluss (AEAO 2.2.3.6.3) |

**Mapping auf jotti-Events:**

| jotti-Event                         | processType        | Anmerkung                                                                                     |
| ----------------------------------- | ------------------ | --------------------------------------------------------------------------------------------- |
| `bestellung-aufgenommen:v1`         | `Bestellung-V1`    | Sofort geschlossen (Festzelt-Muster, §3.6)                                                    |
| `zahlung-kassiert:v1`, `:v2`        | `Kassenbeleg-V1`   | Tisch-Teilzahlung oder Vollzahlung                                                            |
| `direktverkauf-getaetigt:v1`, `:v2` | `Kassenbeleg-V1`   | Atomar, keine vorgelagerte `Bestellung-V1`, da Bestellung und Zahlung zeitgleich stattfinden  |
| `direktverkauf-storniert:v1`        | `Kassenbeleg-V1`   | Stornobeleg mit negativem Betrag, `REF_BON_ID` auf den Ursprungsverkauf                       |
| `pfand-zurueckgegeben:v1`           | `Kassenbeleg-V1`   | Pfandrückgabe mit negativen Beträgen am Satz des Pfand-Produkts, ohne Referenz                |
| `pfandrueckgabe-storniert:v1`       | `Kassenbeleg-V1`   | Stornierung einer Pfandrückgabe mit positiven Beträgen, `REF_BON_ID` auf die Rückgabe         |
| `stornierung-erteilt:v1`            | `Kassenbeleg-V1`   | Warenrücknahme bezahlter Positionen, negative Beträge, `REF_BON_ID` auf die Zahlung           |
| `bestellung-korrigiert:v1`          | `Bestellung-V1`    | Geldneutrale Korrektur unbezahlter Positionen, ohne Zahlungszeile                             |
| `bestellung-umgebucht:v1`           | `Bestellung-V1`    | Geldneutrale Umbuchung unbezahlter Positionen zwischen Tischen, ohne Zahlungszeile            |
| `kassensitzung-eroeffnet:v1`        | `Kassenbeleg-V1`   | Eigenbeleg über die Bareinlage, nur bei Anfangsbestand > 0                                    |
| `geldtransit-gebucht:v1`            | `Kassenbeleg-V1`   | Eigenbeleg über die Ein- oder Auszahlung                                                      |
| `differenz-soll-ist-gebucht:v1`     | `Kassenbeleg-V1`   | Eigenbeleg über die Kassendifferenz                                                           |
| `tagesabschluss-erstellt:v1`        | `SonstigerVorgang` | Tagesabschluss (Z-Bon); `processData` trägt Z-Nummer und Zeitraum, die Summen stehen im Event |
| `kassensturz-durchgefuehrt:v1`      | —                  | Nicht signaturpflichtig                                                                       |

### 3.4 Datenformat-Vorgaben (`processData`)

- **Encoding:** UTF-8 oder ASCII, kein BOM
- **Dezimaltrennzeichen:** ausschließlich Punkt (`.`); keine Tausendertrennzeichen, keine Exponentialschreibweise, kein `+`; mindestens eine Stelle vor dem Punkt (`0.5`, nicht `.5`)
- **Format `Kassenbeleg-V1`:** `Beleg^<Betraege>^<Zahlungen>`. Die fünf Brutto-Steuerbeträge sind `_`-getrennt in fester Reihenfolge: 1. Allgemeiner Steuersatz (19 %) · 2. Ermäßigter Steuersatz (7 %) · 3.–4. land-/forstwirtschaftliche Durchschnittssätze nach § 24 Abs. 1 Nr. 3 und Nr. 1 UStG [17] · 5. 0 %. jotti belegt nur die Positionen 1, 2 und 5; die Durchschnittssatz-Positionen bleiben stets `0.00`. Mehrere Zahlungen ebenfalls `_`-getrennt als `<Betrag>:<Zahlungsart>`; Zahlungen von `0.00` entfallen.
  > **Kombi-Positionen (70/30):** Speisen-Anteil (70 %) → Position 2 (ermäßigt), Getränke-Anteil (30 %) → Position 1 (allgemein); steuerbefreite Positionen → Position 5 (0 %).
- **Format `Bestellung-V1`:** CSV-Darstellung, pro Position eine Zeile `<Menge>;"<Bezeichnung>";<Brutto-Einzelpreis>`, Zeilentrenner `\r` (U+000D), Bezeichnung in Anführungszeichen (innere `"` werden verdoppelt), Preis mit exakt 2 Nachkommastellen. Beispiel aus DSFinV-K Anhang I: `2;"Eisbecher ""Himbeere""";3.99`

### 3.5 TSE-Varianten und Anbieter-Entscheidung

| Variante     | Beschreibung                                       | Beispiel-Anbieter                                       |
| ------------ | -------------------------------------------------- | ------------------------------------------------------- |
| Hardware-TSE | Physisches Gerät (USB-Stick, microSD-/SD-Karte)    | Swissbit, Epson, Diebold Nixdorf, cryptovision (Eviden) |
| Cloud-TSE    | TSE als Cloud-Service, Kommunikation via HTTPS-API | fiskaly, Deutsche Fiskal, Swissbit, Diebold Nixdorf     |

jotti bindet die Cloud-TSE von fiskaly an (API-first, BSI-zertifiziert nach TR-03153, unterstützt alle drei processTypes); Warum keine Hardware-TSE: [anforderungen.md, Nicht-Ziele](anforderungen.md#nicht-ziele). Das Backend-Interface `TSEClient` bleibt anbieter-agnostisch (Adapter-Pattern); `Credentials` und die Einrichtung sind auf fiskaly zugeschnitten, ein zweiter Anbieter wäre mehr als ein Adapter-Austausch.

### 3.6 Das Festzelt-Muster: Atomare TSE-Transaktionen

Im Festzelt-Betrieb laufen an einem Tisch über Stunden Bestellrunden und Teilzahlungen auf. Eine einzige TSE-Transaktion so lange offenzuhalten wäre technisch riskant und ist laut BMF-FAQ nicht erforderlich. Die DSFinV-K dokumentiert in Nr. 2.7 und Anhang H eine Vereinfachungsregelung für langanhaltende Bestellvorgänge („Erleichterungsregelung beim Durchbedienen"). Danach ist jede atomare Aktion eine eigene, sofort geschlossene TSE-Transaktion. [13]

- **Schicht 1 (Bestellabsicherung):** jede Bestellrunde als `StartTransaction(processType="Bestellung-V1")` → sofort `FinishTransaction`; `processData` enthält die Positionen.
- **Schicht 2 (Zahlungsabsicherung):** jede Teil- oder Vollzahlung als `StartTransaction(processType="Kassenbeleg-V1")` → sofort `FinishTransaction`; `processData` enthält Gesamtbetrag, Steuersätze, Zahlungsart.
- **Verknüpfung:** Alle Transaktionen eines Tisches teilen im DSFinV-K-Export denselben `ABRECHNUNGSKREIS` (→ §6.5).

**Szenario Maihock, Tisch 42:** jeder Vorgang eine eigene, sofort geschlossene Transaktion, alle mit `ABRECHNUNGSKREIS = "Tisch 42"`:

| Zeit  | Vorgang                           | TSE-Transaktion             |
| ----- | --------------------------------- | --------------------------- |
| 18:01 | Bestellung 4× Bier, 2× Weißwurst  | `Bestellung-V1` (Nr. 1001)  |
| 19:30 | Nachbestellung 4× Bier            | `Bestellung-V1` (Nr. 1002)  |
| 20:00 | Teilzahlung 14,00 € bar (2 Gäste) | `Kassenbeleg-V1` (Nr. 1003) |
| 21:00 | Restzahlung 18,00 € bar (2 Gäste) | `Kassenbeleg-V1` (Nr. 1004) |

Jeder Zahlungsbeleg trägt zusätzlich den TSE-Startzeitpunkt der ersten Bestellung in Klarschrift (Durchbedienen-Pflicht → §5.3). Der Betriebsprüfer rekonstruiert den vollständigen Tischverlauf über den gemeinsamen `ABRECHNUNGSKREIS` (Vergabe und Verhalten bei mehreren Gästegruppen am selben Tisch → §6.5).

### 3.7 Seriennummer-Generierung ohne Kassenhardware

Ohne physische Kassenhardware gibt es kein Typenschild, die gesetzlich geforderte eindeutige Seriennummer (§ 146a AO, § 6 KassenSichV, DSFinV-K) wird softwareseitig erfüllt:

- Beim allerersten Start (Datenbank-Initialisierung) generiert jotti eine UUID als Kassen-Seriennummer. Sie ist herstellerunabhängig und weltweit eindeutig, eine zentrale Registrierung ist nicht nötig. jotti speichert sie dauerhaft und überschreibt sie nie, auch nicht bei Updates oder Neustarts.
- Die Seriennummer wird im Admin-Bereich unter „Finanzamt & TSE" angezeigt (für ELSTER-Meldung und DSFinV-K-Export).
- **Disaster Recovery:** Geht die Datenbank ohne Backup verloren, muss die alte Seriennummer beim Finanzamt abgemeldet werden. Die neue Instanz wird dann neu angemeldet. Datenbank-Backups sichern die Seriennummern-Kontinuität.

| Verwendungsort                               | Feld / Kontext                                             |
| -------------------------------------------- | ---------------------------------------------------------- |
| ELSTER-Meldung                               | „Seriennummer des elektronischen Aufzeichnungssystems"     |
| DSFinV-K Export (`cashregister.csv`)         | Feld `KASSE_SERIENNR`                                      |
| Kassenbon (Pflichtfeld nach § 6 KassenSichV) | Angedruckter String, z. B. `Kassen-ID: 7f3a9d12-...`       |
| TSE-Kommunikation                            | `serial_number` des fiskaly-Clients (Client-Registrierung) |

### 3.8 Asynchrone Signierung (Outbox und Signatur-Worker)

Die TSE-Signierung ist vom Kassier-Pfad entkoppelt, das Buchen wartet nie auf die TSE. Die Mechanik steht in [handbuch.md §3.13](handbuch.md#313-tse-architektur): transaktionale Outbox `tse_signaturauftraege`, Signatur-Worker, Störungsprotokoll, Abschluss-Gate.

Konformitätsbedingungen dieses Pfades:

- **Keine still unsignierten Vorgänge:** Der Auftrag entsteht atomar mit dem Event, auch ohne TSE-Konfiguration. Ein Vorgang ohne Signatur ist immer ein offener oder endgültig markierter Auftrag, nie ein verlorener. Bei TSE-Ausfall oder Signatur-Rückstand verzögert sich die Signatur; der Vorgang bleibt gebucht. Ohne TSE-Konfiguration markiert jotti den Auftrag endgültig als `tse_nicht_konfiguriert`; er wird nie nachsigniert.
- **Ausfalldokumentation:** Das Störungsprotokoll (`tse_stoerungen`) dokumentiert jede TSE-weite Störung als Zeitraum mit Grund (AEAO zu § 146a, 1.14.1). Die Auftragstabelle hält den Status jedes einzelnen Vorgangs.
- **Belegausweisung:** Ein nach dem Ausfall nachsignierter Beleg trägt den Vermerk „Nachsigniert am …"; die TSE-Zeitpunkte weichen dann vom Belegdatum ab. Ein Beleg ohne Signatur nennt unter „TSE-Hinweis" den Grund. Möglich sind: TSE vorübergehend nicht erreichbar (wird nachsigniert), keine TSE konfiguriert, Signatur fehlgeschlagen. Im DSFinV-K-Export erhalten noch unsignierte Vorgänge eine `TSE_TA_FEHLER`-Zeile. Ihr Text nennt den Auftragsstand: „Signatur ausstehend" (offen), „TSE-Ausfall" (fehlgeschlagen) oder „keine TSE konfiguriert".

Einordnung zur Protokollierungspflicht (AEAO zu § 146a, Nr. 2.2.2): Die Norm verlangt einen frühen Start der Protokollierung. Sie beginnt in der TSE „unmittelbar mit Beginn eines aufzuzeichnenden Vorgangs". jotti startet die TSE-Transaktion nicht im Kassier-Request. Der Signatur-Worker startet sie wenige Sekunden später (Start und Finish unmittelbar nacheinander, §3.2).

Diese Entkopplung ist eine bewusste Architekturentscheidung:

- Der Vorgang selbst ist ab dem Commit unveränderlich erfasst (Kassenjournal und Signaturauftrag in einer Datenbanktransaktion).
- Das Buchen hängt nicht an der Verfügbarkeit der Cloud-TSE.
- Jede Verzögerung ist nachweisbar statt verdeckt:
  - Störungszeiträume im Störungsprotokoll
  - verspätete Signaturen mit Nachsigniert-Vermerk auf dem Beleg
  - unsignierte Vorgänge mit `TSE_TA_FEHLER`-Zeile im Export

Die typische Latenz liegt im Sekundenbereich (Ziel: p95 unter fünf Sekunden). Die gemessenen Werte stehen in [handbuch.md §3.13](handbuch.md#313-tse-architektur).

## 4. GoBD-Konformität

### 4.1 Umsetzung der GoBD-Grundsätze

Die Event-Sourcing-Architektur erfüllt die GoBD-Grundsätze:

| GoBD-Grundsatz             | Umsetzung in jotti                                                                                                                                                            |
| -------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Unveränderbarkeit          | Kassenjournal ist append-only, kein UPDATE/DELETE                                                                                                                             |
| Nachvollziehbarkeit        | Lückenloses Kassenjournal pro Tisch-Session                                                                                                                                   |
| Vollständigkeit            | Jeder Geschäftsvorfall wird als Event erfasst                                                                                                                                 |
| Zeitgerechte Buchung       | Events mit Echtzeit-Zeitstempel                                                                                                                                               |
| Ordnungsmäßigkeit          | Strukturiertes Datenmodell, typisierte Events                                                                                                                                 |
| Kryptografische Verkettung | TSE-Signatur (fiskaly Cloud-TSE) für alle Geschäftsvorfälle; Signaturdaten am Signaturauftrag (Outbox `tse_signaturauftraege`), Ausfälle dokumentiert und nachsigniert (§3.8) |
| 10-Jahres-Aufbewahrung     | DSFinV-K-Export (F-04) und DB-Backup decken die Daten ab (F-10); Aufbewahrungsstrategie in §4.3. Die Aufbewahrung selbst ist Betreiberpflicht (§8)                            |

Einmalige Ausnahme vom Radierverbot: Die Migration `03_ausgabe_entfernen` (jotti v0.16.0) hat alle `ausgabe-bestaetigt:v1`-Events gelöscht. Diese Statusereignisse lösten nie eine TSE-Signatur aus. Eine vor v0.16.0 betriebene Instanz zeigt deshalb Lücken in `kassenjournal.id` und in der Versionierung der Tisch-Ströme.

### 4.2 Anforderungen gemäß §§ 146, 147 AO und GoBD

- **Aufbewahrungspflicht:** § 147 Abs. 3 AO staffelt die Fristen. Bücher und Aufzeichnungen (§ 147 Abs. 1 Nr. 1) sind zehn Jahre aufzubewahren, Buchungsbelege (Nr. 4) acht Jahre. Für die sonstigen Unterlagen gelten sechs Jahre. Das Kassenjournal ist eine Aufzeichnung und fällt damit unter die Zehnjahresfrist, die jotti deshalb durchgehend ansetzt. Die Daten müssen jederzeit verfügbar, unverzüglich lesbar, vollständig und unveränderbar sein. [16]
- **Elektronisches Radierverbot:** Kein `UPDATE` oder `DELETE` nach der Erfassung.
- **Stornierungen:** Immer als neue Buchungssätze (neuer Zeitstempel, neue TSE-Signatur), die den alten Wert ausgleichen.
- **Verfahrensdokumentation:** Wie das System Daten erzeugt, verarbeitet und archiviert, muss dokumentiert sein. [4] Sie zu führen und anzupassen ist Betreiberpflicht (§8); jottis Muster: → §2.7.

### 4.3 Aufbewahrungsstrategie (F-10)

Die aufzubewahrenden Daten entstehen in offenen, ohne proprietäre Software lesbaren Formaten. Der DSFinV-K-Export ist die maschinell auswertbare Standardform. Das Datenbank-Backup enthält das vollständige Kassenjournal im Rohformat samt TSE-Signaturen und Stammdaten. Die Log-Nachrichten der TSE speichert jotti nicht, nur die Signaturdaten je Vorgang. Sie sind als TAR-Export der TSE aufzubewahren (§ 146a Abs. 1 Satz 4 AO; AEAO zu § 146a, Nr. 1.13.1 und 1.15.2).

Der DSFinV-K-Export liest Betreiber-Stammdaten, Tischnamen und Softwareversion zum Exportzeitpunkt (→ [handbuch.md §3.11](handbuch.md#311-tagesabschluss-z-bon)). Maßgeblich ist deshalb der direkt nach dem Veranstaltungstag archivierte Export. Vor einer Änderung dieser Daten oder einem Update archiviert der Betreiber den Export jeder Kassensitzung. Die Aufbewahrung selbst (Speicherung, Lesbarkeit über 10 Jahre, Zugriffsschutz) bleibt Betreiberpflicht (§8).

| Artefakt                                                                  | Format                                         | Quelle                                                             | Aufbewahrung                                                     | Wiederherstellung / Lesbarkeit                                               |
| ------------------------------------------------------------------------- | ---------------------------------------------- | ------------------------------------------------------------------ | ---------------------------------------------------------------- | ---------------------------------------------------------------------------- |
| DSFinV-K-Export je Kassensitzung                                          | CSV, index.xml, DTD (ZIP)                      | Admin-Bereich → „Berichte & Export" → „Archiv herunterladen (ZIP)" | 10 Jahre, an mindestens zwei getrennten Orten                    | mit jeder Tabellenkalkulation oder Prüfsoftware (IDEA) lesbar                |
| Datenbank-Backup (rohes Kassenjournal samt TSE-Signaturen und Stammdaten) | pg_dump (.dump; Server: .sql.gz)               | automatisch vor jedem Update; Server: `make prod-backup`           | 10 Jahre                                                         | Menü „Backup zurückspielen" in `jotti.exe` bzw. `make prod-restore` (Server) |
| Z-Bons (Tagesabschlüsse)                                                  | im Kassenjournal und DSFinV-K-Export enthalten | Tagesabschluss (K-22)                                              | 10 Jahre                                                         | Teil von Export und Backup                                                   |
| Zählprotokolle (Kassensturz)                                              | Papier oder digital                            | manuell beim Kassensturz (K-21)                                    | 10 Jahre                                                         | Betreiber                                                                    |
| Kassen-Seriennummer                                                       | UUID                                           | Admin-Bereich; im DB-Backup enthalten                              | dauerhaft                                                        | aus Admin-Bereich oder Backup                                                |
| TSE-Export je TSS                                                         | TAR nach BSI TR-03153-1 Kap. 5.2               | beim TSE-Anbieter (fiskaly), nicht in jotti                        | 10 Jahre; vor Außerbetriebnahme der TSS oder Vertragsende ziehen | Übergabe an den Prüfer zur Verifikation (AEAO Nr. 1.13.1)                    |

Laienverständliche Anleitung für Vereine: [Leitfaden, Datenaufbewahrung](leitfaden/datenaufbewahrung.md).

## 5. Belegausgabepflicht

### 5.1 Gesetzliche Grundlage

Gemäß § 146a Abs. 2 AO und § 6 KassenSichV muss für jeden Kassiervorgang in unmittelbarem zeitlichem Zusammenhang ein Beleg erzeugt werden. Er wird dem Kunden zur Verfügung gestellt, gedruckt oder (mit Zustimmung) elektronisch. [1, 2]

> **Befreiung (§ 146a Abs. 2 Satz 2 AO):** Das Finanzamt kann von der Pflicht zur Aushändigung befreien. Voraussetzung ist ein „Verkauf von Waren an eine Vielzahl von nicht bekannten Personen". Zu beachten:
>
> - Die Befreiung betrifft nur die Aushändigung, TSE-Absicherung, Erfassung und Belegerzeugung bleiben Pflicht; der Beleg muss jederzeit erstellbar sein.
> - Sie wird nicht automatisch gewährt: Antrag beim Finanzamt nach § 148 AO, nur für den Einzelfall, widerruflich.
> - Sie setzt eine nachgewiesene sachliche Härte für den einzelnen Verein voraus. Die Kosten der Belegausgabe allein sind keine (AEAO zu § 146a, Nr. 2.5.9). [15]
> - Verlangt ein Gast einen Beleg, ist er auszuhändigen.
>
> Ohne bewilligte Befreiung muss der Verein für jeden Kassiervorgang einen Beleg erstellen und ihn dem Gast anbieten. Erst mit bewilligter Befreiung genügt der Druck auf Verlangen. jotti druckt den Kassenbeleg auf Anforderung (→ [anforderungen.md F-03](anforderungen.md)). Ohne bewilligte Befreiung fordert die Servicekraft ihn deshalb für jeden Kassiervorgang an und bietet ihn an (AEAO Nr. 2.5.8). Erstellbar ist er jederzeit.

> **Arbeitsbon ≠ Kassenbeleg:** Der automatische Arbeitsbon (Küche/Theke, ohne Preise) ist rein operativ, kein Beleg i. S. v. § 146a AO, keine TSE-Transaktion. Nur der Kassenbeleg (auf Anforderung pro Kassiervorgang) ist der fiskalische Beleg mit den Pflichtangaben aus §5.2. Details: [handbuch.md §4.5](handbuch.md#45-bondruck-arbeitsbon-und-kassenbeleg-k-12).

### 5.2 Pflichtangaben auf dem Beleg

**Standard-Kassendaten:**

- Vollständiger Name und Anschrift des leistenden Unternehmens (Verein)
- Datum der Belegausgabe
- Menge und Art der gelieferten Gegenstände / Umfang der Dienstleistung
- Entgelt und darauf entfallender Steuerbetrag, oder Hinweis auf Steuerbefreiung
- Bonnummer (fortlaufende Belegnummer des Kassensystems). Die Transaktionsnummer nach § 6 Satz 1 Nr. 4 KassenSichV ist die TSE-Transaktionsnummer; sie steht unten bei den TSE-Pflichtdaten.
- Pro Position: Steuerkennzeichen (z. B. `A` für 19 %, `B` für 7 %). Bei `kombi`-Positionen (70/30): zwei Teilzeilen oder gemeinsamer Positionstext mit Verweis auf die Steuermatrix.
- Im Belegfuß, Steuermatrix: Brutto, Netto und Steuerbetrag je Steuersatz; `kombi`-Anteile fließen anteilig in die 7-%- und 19-%-Zeilen ein.

**TSE-Pflichtdaten (§ 6 KassenSichV):**

- Zeitpunkt des Vorgangsbeginns und der Vorgangsbeendigung (TSE-`logTime` aus Start/Finish)
- Seriennummer des Aufzeichnungssystems (Kassen-ID) und der TSE
- TSE-Transaktionsnummer, Signaturzähler, Prüfwert der Vorgangsbeendigung (Signatur aus Finish)
- Die Angaben müssen im Klartext lesbar, aus einem QR-Code auslesbar oder in einer E-Rechnung enthalten sein (§ 6 Satz 2 KassenSichV). Der QR-Code folgt der DSFinV-K, Anhang I (AEAO zu § 146a, Nr. 2.4.1).

**Beleg-Archivierung:** Die fiskalischen Daten liegen im Kassenjournal (Event samt TSE-Signatur) und im DSFinV-K-Export; der Beleg ist daraus jederzeit reproduzierbar.

### 5.3 Besondere Anforderung beim Festzelt-Muster (Durchbedienen)

Manche Bestellungen werden mit `Bestellung-V1` abgesichert und erst später bezahlt (→ §3.6). Für sie gilt laut BMF-FAQ: „Zusätzlich ist auf den Bon der Startzeitpunkt der ersten Bestellung in Klarschrift aufzudrucken." [11, 13]

Der Zahlungsbeleg trägt also drei Zeitstempel aus der TSE:

- Start und Ende der aktuellen `Kassenbeleg-V1`-Transaktion (TSE-`logTime`)
- den Start der ersten `Bestellung-V1`-Transaktion der Tisch-Session in Klarschrift, wie DSFinV-K Tz. 2.7.2 ihn verlangt

Ist ein Vorgang nicht signiert (TSE-Ausfall, keine TSE konfiguriert), gibt es keine TSE-Zeit. Der Beleg druckt dann die Erfassungszeit des Events und den TSE-Hinweis statt der TSE-Daten.

Beispiel (Tisch 42, Maihock):

```
KASSENBELEG

Volksverein Musterstadt e.V.
Musterstrasse 1
79100 Musterstadt

Datum: 01.05.2026 20:00
Bon-Nr: 1003
Kassen-ID:
  7f3a9d12-...
Erste Bestellung: 01.05.2026 18:01:07   ← Pflichtfeld beim Durchbedienen
---
2x Maß Bier
  7,00 x 2 = 14,00 EUR (A)
---
GESAMT: 14,00 EUR
Zahlungsart: bar

Steueraufteilung:
  A (19 %): Brutto 14,00 EUR
    Netto 11,76 EUR, Steuer 2,24 EUR

TSE-Daten:
  TSE-Transaktion: 1003
  Signaturzaehler: 5871
  TSE-Seriennummer: 3b1f...
  TSE-Start: 01.05.2026 20:00:12
  TSE-Ende: 01.05.2026 20:00:14
  Signatur: ...
[QR-Code mit TSE-Daten]
```

### 5.4 Umsetzung der Belegausgabe im BYOD-Setup

Die Servicekräfte nutzen private Smartphones ohne mobile Bondrucker. Die Belegausgabe läuft über einen zentralen Bondrucker an der Theke:

- Die Servicekraft kassiert auf dem Smartphone.
- Im Regelfall sendet das Backend den Druckbefehl erst nach erfolgreichem TSE-Abschluss (`FinishTransaction`). Erst dann stehen die Prüfwerte fest.
- Ist die Signatur noch ausstehend, wird der Druck zurückgestellt.
- In einem dokumentierten TSE-Ausfall wird der Beleg mit Ausfallvermerk statt TSE-Daten gedruckt. Die Belegausgabepflicht bleibt vom Ausfall unberührt (AEAO zu § 146a, Nr. 1.14.2 f. → §3.8).
- Die Servicekraft bietet dem Gast den Bon an.

Lehnt der Gast ab, ist die Pflicht dennoch erfüllt. § 146a Abs. 2 AO verlangt das „Ausstellen und Zur-Verfügung-Stellen", nicht die Annahme.

## 6. DSFinV-K Export-Schnittstelle

### 6.1 Verbindliche Version und Prüfsoftware

Bei Kassen-Nachschau oder Betriebsprüfung verlangt die Finanzverwaltung einen genormten Export nach DSFinV-K, lesbar durch die Prüfsoftware IDEA. Verbindlich ist v2.4, Stand Dezember 2023. [5] Version 3.0 gilt verpflichtend für Aufzeichnungen nach dem 31.12.2028 und ist für Aufzeichnungen nach dem 31.12.2027 erlaubt (BMF 30.10.2026). Den Versionsstring hält jotti in der Konstante `dsfinvk.Version`. Der Umstieg auf 3.0 ist mehr als diese Konstante: Er ändert processTypes, Vorgangstypen, Dateien, Felder und Belegangaben (siehe [backlog.md](backlog.md)).

Das Paket `backend/dsfinvkpruefung` prüft einen Export gegen die Struktur- und Inhaltsregeln der DSFinV-K 2.4, auch gegen die Feldlängen (`MaxLength`) der `index.xml`. Ein Integrationstest prüft damit die Exporte des Seed-Szenarios, der Befehl `jotti dsfinvk-pruefen [-ohne-tse] [-signaturen] <Datei|->` jedes fertige ZIP ohne Datenbank. Mit `-signaturen` prüft er die Signaturen der Vorgangsarten `Kassenbeleg-V1` und `Bestellung-V1` kryptografisch. Einen `SonstigerVorgang` (Tagesabschluss) zählt er nur als nicht prüfbar, weil der Export dessen `processData` nicht enthält. Jeder Bon braucht eine Zeile in `transactions_tse.csv`, signiert oder mit `TSE_TA_FEHLER`; eine fehlende Zeile ist ein Befund. Schlüssel und Seriennummer stammen aus demselben ZIP. Die Prüfung belegt daher, dass Daten und Signaturen zusammenpassen, nicht dass eine echte TSE signiert hat. Das Paket parst CSV und `index.xml` unabhängig vom Erzeuger (`api/fiskal/dsfinvk`), damit ein beiderseits geteilter Formatfehler auffällt. Beträge plausibilisiert es nicht; das leisten die Golden-Row-Tests des Erzeugers.

Den Nachweis gegen eine echte TSE liefert der Live-Lauf (`make test-tse-live`, Workflow `tse-live.yml`), wöchentlich und vor jedem Release. Er signiert alle Vorgangsarten mit einer TSS in fiskaly TEST, exportiert die Kassensitzung und prüft sie so:

- Der Export hat keinen Befund.
- Jede Signatur ist gültig, im Export wie im QR-Text. Der QR-Text enthält die `processData` und deckt deshalb auch den Tagesabschluss ab.
- Export und TAR-Export der TSE enthalten dieselben Vorgänge mit gleicher Transaktionsnummer, gleichem Signaturzähler und gleicher Signatur.
- Gegenprobe: fiskaly baut aus den Events derselben Kassensitzung einen eigenen DSFinV-K-Export (DSFINVK DE). Bonköpfe, Umsatzsteuer, Zahlarten, Positionen und die Summen je Geschäftsvorfall und Zahlart stimmen mit dem Export von jotti überein. Fünf Spalten weichen wegen der API von fiskaly ab, jede nur auf die genannte Art:
  - `Z_KASSE_ID`: Seriennummer der Kasse bei jotti, Client-ID bei fiskaly
  - `ZAHLWAEH_BETRAG`: bei fiskaly leer, bei jotti gleich `BASISWAEH_BETRAG`
  - `INHAUS`: bei jotti leer, bei fiskaly immer `1`
  - `ART_NR`: bei jotti nur in Geldbewegungen leer
  - `GV_TYP`: bei jotti nur in Bestellungen (`AVBestellung`) leer

Die Gegenprobe findet Fehler in Format, Feldern, Schlüsseln und Summen. Einen falsch zugeordneten Geschäftsvorfall oder Steuersatz findet sie nicht, weil beide Wege die Zuordnung von jotti bekommen.

### 6.2 Dateiformat und Grundregeln

- **Gesamtstruktur:** ZIP-Archiv mit CSV-Dateien, einer `index.xml` (Metadaten für das Prüftool) und der zugehörigen `gdpdu-01-09-2004.dtd` (Beschreibungsstandard nach GoBD-Anlage „Ergänzende Informationen zur Datenträgerüberlassung") [20]. Die `index.xml` deklariert die vorhandenen Tabellen samt Spalten, Feldtypen und Trennzeichen; sie ist zwingend, ebenso die DTD. Das ZIP enthält nur `index.xml`, die DTD und CSV-Dateien, alle flach im Wurzelverzeichnis. Die GDPdU-Beschreibung lässt im Element `URL` nur relative Dateinamen zu.
- **CSV-Regeln:**
  - Header-Zeile zwingend
  - Semikolon-Trennung, CRLF
  - Komma als Dezimaltrennzeichen (in der amtlichen `index.xml` als `DecimalSymbol` deklariert)
  - keine Tausendertrennzeichen, mindestens eine Stelle vor dem Komma, keine führenden Nullen
  - Spaltenreihenfolge exakt nach Spezifikation
- **Dateinamen:** englisch und kleingeschrieben (`transactions.csv`, `lines.csv`, `cashregister.csv`, `tse.csv`, …), nicht abänderbar. Die deutschen Begriffe der Spezifikation („Bonkopf", „Bonpos") sind logische Bezeichnungen, keine Dateinamen: Wer `Bonkopf.csv` exportiert, erzeugt eine nicht konforme Datei.
- **Custom-Felder:** Zusätzliche Spalten am Ende erlaubt, müssen in `index.xml` definiert sein

### 6.3 Modul-Struktur und offizielle Dateinamen

Drei Module; jeweils offizieller Dateiname (englisch) und logische DSFinV-K-Bezeichnung (deutsch). Die DSFinV-K erlaubt, nicht befüllte Dateien wegzulassen. Die offizielle `index.xml` deklariert aber alle 20 Dateien, daher exportiert jotti nicht befüllte header-only.

#### A. Stammdatenmodul

| Dateiname (offiziell)  | Logische Bezeichnung | Inhalt                                                                                                                                                                                                                                                                                                                                          |
| ---------------------- | -------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `cashpointclosing.csv` | Stamm_Abschluss      | Metadaten zum Z-Bon: Unternehmensname, Steuernummer, Start-/End-Vorgangs-ID                                                                                                                                                                                                                                                                     |
| `location.csv`         | Stamm_Orte           | Standortdaten der Betriebsstätte                                                                                                                                                                                                                                                                                                                |
| `cashregister.csv`     | Stamm_Kassen         | Kassendaten: Hersteller, Seriennummer, Software-Typ und -Version                                                                                                                                                                                                                                                                                |
| `slaves.csv`           | Stamm_Terminals      | Slave-/Terminal-Kassen. Für jotti gegenstandslos (eine Kasse), header-only exportiert                                                                                                                                                                                                                                                           |
| `pa.csv`               | Stamm_Agenturen      | Stammdaten bei Agenturgeschäft. Für jotti gegenstandslos, header-only exportiert                                                                                                                                                                                                                                                                |
| `vat.csv`              | Stamm_USt            | Stammdaten der USt-Schlüssel 1–7 (→ [§6.7](#67-steuersatz-verwaltung))                                                                                                                                                                                                                                                                          |
| `tse.csv`              | Stamm_TSE            | Eine Zeile je TSS, die in der Kassensitzung signiert hat, dazu die aktuelle TSS bei noch unsignierten Vorgängen: TSE-Referenz-ID (nur innerhalb eines Kassenabschlusses), Signaturalgorithmus, TSE-Seriennummer (64-stelliger Hexadezimalstring), Public Key und Zertifikat (Base64). jotti verwahrt die Stammdaten jeder je eingerichteten TSS |

#### B. Einzelaufzeichnungsmodul (Bonmodul)

| Dateiname (offiziell)   | Logische Bezeichnung | Inhalt                                                                                                                           |
| ----------------------- | -------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| `transactions.csv`      | Bonkopf              | Ein Datensatz pro Kassenbon: `BON_ID`, `BON_NR`, `BON_TYP`, `BON_START`, `BON_ENDE` (ISO 8601), Gesamtbruttoumsatz, `BON_STORNO` |
| `transactions_vat.csv`  | Bonkopf_USt          | USt-Aufschlüsselung pro Bon nach Steuerschlüsseln (Brutto, Netto, USt)                                                           |
| `allocation_groups.csv` | Bonkopf_AbrKreis     | Zuordnung eines Bons zu einem `ABRECHNUNGSKREIS` (Tisch-Verknüpfung im Festzelt)                                                 |
| `datapayment.csv`       | Bonkopf_Zahlarten    | Zahlungsart pro Bon; jotti kennt nur `Bar`                                                                                       |
| `references.csv`        | Bon_Referenzen       | Referenzen auf andere Bons, u. a. `REF_BON_ID` bei Stornos                                                                       |
| `lines.csv`             | Bonpos               | Einzelne Artikel: `POS_ZEILE`, `ART_NR`, `MENGE`, `EINHEIT`, `STK_BR` (Stückpreis brutto)                                        |
| `lines_vat.csv`         | Bonpos_USt           | USt-Aufschlüsselung pro Artikelzeile                                                                                             |
| `itemamounts.csv`       | Bonpos_Preisfindung  | Preisfindung je Position (Rabatte, Zu-/Abschläge). Für jotti gegenstandslos, header-only exportiert                              |
| `subitems.csv`          | Bonpos_Zusatzinfo    | Zusatzinformationen je Position. Für jotti gegenstandslos, header-only exportiert                                                |
| `transactions_tse.csv`  | TSE_Transaktionen    | Kritisch: TSE-Transaktionsnummer (`TSE_TANR`), Signaturzähler (`TSE_TA_SIGZ`), Krypto-Signatur (`TSE_TA_SIG`)                    |

`BON_NR` ist die Event-ID des Vorgangs im Kassenjournal und damit die Bon-Nr, die der Kassenbeleg druckt.

#### C. Kassenabschlussmodul (Z-Bon)

| Dateiname (offiziell)   | Logische Bezeichnung | Inhalt                                                         |
| ----------------------- | -------------------- | -------------------------------------------------------------- |
| `businesscases.csv`     | Z_GV_Typ             | Aggregierte Beträge pro Geschäftsvorfall-Typ nach Steuersätzen |
| `payment.csv`           | Z_Zahlart            | Summe je Zahlungsart; jotti kennt nur `Bar`                    |
| `cash_per_currency.csv` | Z_Waehrungen         | Bargeldbestand je Währung zum Abschluss                        |

### 6.4 Schlüsselfelder (Relationale Verknüpfung)

Fast jede CSV-Datei führt in den ersten Spalten: `Z_KASSE_ID` (Kassen-ID), `Z_ERSTELLUNG` (Zeitstempel des Kassenabschlusses), `Z_NR` (fortlaufende Z-Bon-Nummer), `BON_ID` (Vorgangs-ID).

Der Bonkopf (`transactions.csv`) führt zusätzlich `BEDIENER_ID` und `BEDIENER_NAME`. Die DSFinV-K definiert `BEDIENER_NAME` (Feldlänge 50) als „unternehmensinternen Namen der Person, die den Vorgang erfasst". jotti füllt `BEDIENER_ID` mit der stabilen Benutzer-ID (`user_id`) und `BEDIENER_NAME` mit dem zum Buchungszeitpunkt eingefrorenen Benutzernamen (`kassenjournal.user_name`), nicht mit dem bürgerlichen Klarnamen. Der unternehmensinterne Benutzername erfüllt die Felddefinition vollständig; der Klarname wird bewusst nicht exportiert (Datenminimierung nach Art. 5 Abs. 1 lit. c DSGVO) [19]. Die Zuordnung `BEDIENER_ID` → Person hält die Benutzerverwaltung (`users.name`) als Bedienerliste für die Betriebsprüfung vor (→ [verfahrensdokumentation.md](verfahrensdokumentation.md)). Ein Admin kann einen Benutzer umbenennen und den alten Namen neu vergeben; über die Aufbewahrungsfrist eindeutig ist nur `BEDIENER_ID`.

### 6.5 Abrechnungskreis: Tisch-Verknüpfung für Festzelt

Das Feld `ABRECHNUNGSKREIS` (in `allocation_groups.csv`, je `BON_ID`) verknüpft Bestellungen und Zahlungen eines Tisches zu einer logischen Einheit, Beispieltabelle und Ablauf: → [§3.6](#36-das-festzelt-muster-atomare-tse-transaktionen).

- **Vergabe:** pro Tisch und Kassensitzung, Wert = Tischname (z. B. `Tisch 42`), intern Subject `kassensitzung-{nr}/tisch-{id}`. Das Format erlaubt beliebige Strings bis 50 Zeichen. jotti kürzt längere Namen auf 50 Zeichen. Fehlt der Tisch in den Stammdaten, setzt jotti `Tisch {ID}`. Jeder Tisch erhält seinen eigenen Abrechnungskreis, ein Gesamt-Schlüssel für alle Tische verstieße gegen die GoBD-Nachvollziehbarkeit. Der Tagesabschluss schließt die Kassensitzung und damit alle Tisch-Sessions.
- **Mehrere Gästegruppen am selben Tisch:** teilen sich einen Abrechnungskreis — zulässig, solange alle Bons korrekt verknüpft sind.
- **Direktverkauf:** sofort geschlossene Transaktion ohne Tisch, im Export ohne `ABRECHNUNGSKREIS` (das Feld ist optional). Keine `Bestellung-V1` nötig, direkt als `Kassenbeleg-V1` abgesichert.
- **Pfandrückgabe:** Rückgabe und Stornierung tragen den Tischnamen aus der `tischId` ihres eigenen Events. Mit `tischId` 0 (Theke) bleibt `ABRECHNUNGSKREIS` leer.

### 6.6 Storno-Handling in DSFinV-K

Stornierungen erzeugen immer neue Datensätze (GoBD-Radierverbot), nie Änderungen am Ursprungsbon:

- **Positions-Storno (vor Zahlung):** neuer Bon mit negativer Menge, `REF_BON_ID` in `references.csv` auf den Ursprungsbon, eigene TSE-Signatur, gleicher `ABRECHNUNGSKREIS`.
- **Bon-Storno (nach Zahlung):** neuer Bon mit negativem Gesamtbetrag, `REF_BON_ID` auf den Original-Zahlungsbeleg, eigene `Kassenbeleg-V1`-Transaktion.
- **`BON_STORNO`:** `1` am Stornobeleg, wenn ein einziger Storno alle Mengen seines Ursprungsbelegs zurücknimmt (DSFinV-K Tz. 4.2.2, Anhang E), sonst `0`. Das gilt für Zahlung, Direktverkauf und Pfandrückgabe. Teilrücknahmen tragen `0` (Tz. 4.2.5), auch wenn mehrere zusammen den Beleg leeren. Korrektur und Umbuchung tragen `0`, denn Bestellungen sind keine Belege (Tz. 4.2.3). Vorzeichen und Referenz hängen nicht vom Kennzeichen ab. Ein erneuter Export einer alten Kassensitzung kann von einem älteren abweichen. Am Storno eines ganzen Belegs steht dann `1` statt `0`.
- **Direktverkauf:** `direktverkauf-getaetigt` (positiver Geschäftsvorfall) und `direktverkauf-storniert:v1` (negativer Geschäftsvorfall) sind je eigene Belegvorgänge. Jedes Event wird 1:1 auf einen Belegvorgang abgebildet. Der Storno verweist per `REF_BON_ID` auf den Ursprungsverkauf.
- **Pfandrückgabe:** Die Rückgabe ist ein negativer `Beleg` ohne Referenz. Pfandrückgaben mindern das Entgelt unabhängig vom Verkauf (Abschn. 10.1 Abs. 8 Satz 3 UStAE). Ihre Stornierung ist ein positiver `Beleg` mit `REF_BON_ID` auf die Rückgabe.
- **Abgrenzung:** Ein Storno ist ein negativer `Beleg`-Bon mit `GV_TYP = Umsatz` oder `Pfand` in `lines.csv` oder ein positiver mit `PfandRueckzahlung`. Negative Bargeldabflüsse (`GV_TYP = Geldtransit` oder `DifferenzSollIst`) und Pfandrückgaben (`PfandRueckzahlung`) sind keine Stornos und brauchen keine Referenz.
- **Rechtsgrundlage:** Warenrücknahme und Positionskorrektur folgen der Negativ-Darstellung nach DSFinV-K Tz. 4.2.5 und Tz. 4.2.3. Die Korrektur negiert `MENGE`, statt `P_STORNO` zu setzen. Die Referenz auf den Ursprungsbon folgt Tz. 4.2.2.
- **Umbuchung:** Abgang und Zugang sind je ein geldneutraler `AVBestellung`-Bon. Der Abgang trägt die `umbuchungId` als `BON_ID`, der Zugang verweist per `REF_BON_ID` darauf. Der Abgang negiert `MENGE` in `lines.csv`, der Zugang führt sie positiv. Version 2.4 regelt die Umbuchung nicht; jotti folgt darin im Vorgriff DSFinV-K 3.0 Tz. 4.2.8, ohne deren neue Felder `BON_ID_VON` und `BON_ID_NACH`. So stimmt der Export mit dem vorzeichenbehafteten `processData` der TSE überein.
- **`references.csv`:** `REF_TYP` ist `Transaktion`, `POS_ZEILE` bleibt leer (Verweis aus dem Bonkopf). Ursprung und Verweis liegen in derselben Kassensitzung. Daher tragen `REF_DATUM`, `REF_Z_KASSE_ID` und `REF_Z_NR` die Werte dieses Abschlusses.

### 6.7 Steuersatz-Verwaltung

USt-Sätze als Stammdaten:

- 19 % (Regelsteuersatz, z. B. Getränke)
- 7 % (ermäßigt, z. B. Speisen)
- 0 % / steuerbefreit (Kleinunternehmer nach § 19 UStG)
- Kombi 70/30 (Kombinationsangebote nach Abschn. 10.1 Abs. 12 UStAE) [18]

Produkte erhalten einen konfigurierbaren Steuersatz-Schlüssel. Bei `kombi`-Positionen entfaltet der Export den Pauschalpreis in zwei Steueranteile (70 % → 7 %, 30 % → 19 %): zwei VAT-Einträge in `lines_vat.csv`, beide Anteile in `transactions_vat.csv`. Steuerregeln: [steuerrecht.md](steuerrecht.md).

`vat.csv` führt alle USt-Schlüssel 1–7 der DSFinV-K-Anlage 2, nicht nur die verwendeten, weil Prüfsoftware sie erwartet. Die historischen Sätze ab ID 11 entfallen. `UST_SATZ` trägt für 1–4 den bei Erfassung geltenden Satz, für 5–7 fest 0,00.

### 6.8 Bontypen und Geschäftsvorfälle

- **Umsatz bei Zahlung:** Umsatz entsteht erst mit der Zahlung (DSFinV-K Tz. 2.7.2, Durchbedienen mit Bestell-Absicherung).
- **`BON_TYP` (Anhang B):** Zahlung, Warenrücknahme, Direktverkauf samt Storno, Pfandrückgabe samt Stornierung und Bargeldbewegungen sind `Beleg`. Bestellung, Korrektur und Umbuchung sind `AVBestellung`. Der Tagesabschluss ist `AVSonstige`.
- **Geldneutrale Bons:** `AVBestellung` und `AVSonstige` sind TSE-gesichert, tragen aber keinen Umsatz (`UMS_BRUTTO` 0,00). Sie haben weder USt- noch Zahlart- noch Kassenbestandswirkung. Die Positionen einer `AVBestellung` stehen informativ in `lines.csv`, ohne `GV_TYP`. Sonst wiese eine Summe der Bonpos je `GV_TYP` mehr Umsatz aus als der Kassenabschluss.
- **`Pfand` (Anhang C):** Eine Position mit Pfand-Kennzeichen in `zahlung-kassiert:v2` oder `direktverkauf-getaetigt:v2` trägt diesen `GV_TYP`, die übrigen Positionen desselben Bons `Umsatz`. Die Warenrücknahme und der Direktverkauf-Storno übernehmen das Kennzeichen der zurückgenommenen Position aus dem Ursprungsverkauf. `businesscases.csv` summiert `Pfand` je USt-Schlüssel. Verkaufs-Events der Version 1 tragen kein Kennzeichen; ihre Pfand-Positionen bleiben `Umsatz`. Ein Ableiten aus den Stammdaten deutete alte Events nach jeder Stammdatenänderung um.
- **`PfandRueckzahlung` (Anhang C):** Pfandrückgabe und deren Stornierung tragen diesen `GV_TYP`, mit Zahlart Bar. Die Rückgabe negiert `MENGE` und Beträge je USt-Schlüssel (Tz. 4.2.5). `businesscases.csv` summiert `PfandRueckzahlung` je USt-Schlüssel.
- **Bargeldbewegungen (Anhang C):** Anfangsbestand, Geldtransit und `DifferenzSollIst` sind `Beleg` mit genau einer Position. `ARTIKELTEXT` und `GV_TYP` tragen den GV-Typ, `UST_SCHLUESSEL` ist 5 (nicht steuerbar). Sie haben keinen `ABRECHNUNGSKREIS`. Ein Anfangsbestand von 0 erzeugt keinen Bon (Anhang C: Erfassung nicht zwingend).
- **Tagesabschluss:** Der Tagesabschluss ist ein `AVSonstige`-Bon ohne Positionen mit `BON_NAME` „Tagesabschluss“. Bei `AVSonstige` ist `BON_NAME` Pflicht (Anhang B, Tz. 4.1.2). Er steht im Export, damit seine TSE-Signatur eine Zeile in `transactions_tse.csv` erhält. So geht der Abgleich TSE ↔ Export je Kassensitzung auf.

## 7. Elektronische Meldepflicht (ELSTER)

### 7.1 Gesetzliche Grundlage und Fristen

Nach § 146a Abs. 4 AO müssen elektronische Aufzeichnungssysteme beim zuständigen Finanzamt gemeldet werden; das Mitteilungsverfahren ist seit dem 1. Januar 2025 aktiv. [1, 12]

| Datum                                    | Ereignis                                                                  |
| ---------------------------------------- | ------------------------------------------------------------------------- |
| 1. Januar 2025                           | Meldeportal öffnet; Mitteilungsverfahren ist aktiv                        |
| 31. Juli 2025                            | Abgabefrist für alle Systeme, die vor dem 1. Juli 2025 angeschafft wurden |
| Innerhalb 1 Monat nach Anschaffung       | Abgabefrist für Systeme, die ab dem 1. Juli 2025 neu angeschafft werden   |
| Innerhalb 1 Monat nach Außerbetriebnahme | Abgabefrist bei Stilllegung eines Systems                                 |

### 7.2 Übermittlungswege und gewählter Ansatz

Die Finanzverwaltung stellt die Übermittlung über zwei Wege bereit (BMF-Schreiben vom 28.06.2024) [6, 12]:

- die Direkteingabe im Portal „Mein ELSTER" (manuell)
- die programmatische Übermittlung über ERiC (ELSTER Rich Client), die offizielle Komponente der Finanzverwaltung mit lokaler Vorab-Validierung und Bestätigungsprotokoll

**Gewählter Ansatz für jotti** (Self-hosted, ehrenamtliche Betreiber): die manuelle Meldung über das ELSTER-Webportal (F-05). Der Admin-Bereich stellt dazu alle meldepflichtigen Daten strukturiert bereit; der Vorstand überträgt sie einmalig ins Portal.

**Nicht-Ziel:** Eine programmatische Übermittlung (ERiC-C-Library oder fiskaly-Submission-API) ist bewusst nicht vorgesehen. Die Meldung fällt pro Instanz nur einmal an (Inbetriebnahme, Außerbetriebnahme). Der Automatisierungsaufwand steht in keinem Verhältnis zu diesem einmaligen Vorgang (→ [anforderungen.md, Nicht-Ziele](anforderungen.md#nicht-ziele)).

### 7.3 Meldepflichtige Daten (Payload)

- Name und Steuernummer des Steuerpflichtigen
- Art des Kassensystems (Softwaretyp, Versionsnummer)
- Seriennummer des Kassensystems
- Anzahl der insgesamt je Betriebsstätte eingesetzten elektronischen Aufzeichnungssysteme (§ 146a Abs. 4 Satz 1 Nr. 5 AO, AEAO Nr. 1.16.2.4)
- Zertifizierungs-ID der TSE (Format `BSI-K-TR-nnnn-yyyy`)
- Seriennummer der TSE (64-stelliger Hexadezimalstring, 0–9/A–F, nicht zu verwechseln mit dem Base64-Public-Key in `tse.csv`)
- Anschaffungs- bzw. Inbetriebnahmedatum
- Betriebsstättenadresse

### 7.4 Meldestatus

Der Meldestatus ist manuell setzbar („Noch offen" / „Gemeldet am TT.MM.JJJJ") und in den Stammdaten persistiert.

### 7.5 BYOD-Smartphones: Meldepflicht

Nach jottis Einordnung meldet der Verein nur seine jotti-Instanz, nicht die Smartphones der Helfer. AEAO zu § 146a Nr. 2.6 nimmt verbundene Systeme ohne Kassenfunktion von der Mitteilung aus. jotti ordnet die Smartphones als reine Eingabegeräte ein (→ §2.2). Dagegen spricht AEAO Nr. 1.2: Kassenfunktion hat ein System, das der Erfassung barer Zahlungsvorgänge dienen kann. Die Servicekräfte kassieren auf den Smartphones. AEAO Nr. 1.16.2.4 verlangt bei Verbundsystemen mit einer TSE die Mitteilung jedes einzelnen Geräts. Der Verein klärt die Meldung der Smartphones mit Finanzamt oder Steuerberater. Eine fehlerhafte Mitteilung ist unverzüglich zu korrigieren (AEAO Nr. 1.16.3.1). [15] Die vollständige Pflichtenverteilung Entwickler/Betreiber: → Abschnitt 8.

## 8. Betreiberpflichten

Die Vereine tragen als Betreiber die volle operative und rechtliche Verantwortung für ihre jotti-Instanz. Anleitungen für die Betreiber:

- [Leitfaden](leitfaden/was-ist-jotti.md): laienverständliche Anleitung
- [TSE einrichten](leitfaden/tse-einrichten.md): die TSE-Einrichtung Schritt für Schritt (fiskaly-Konto, Wizard, PUK/PIN-Verwahrung, TEST→LIVE)
- [Leitfaden, Checkliste](leitfaden/checkliste.md): die abhakbare Praxisliste

**Pflichtenverteilung Entwickler / Betreiber:**

| Pflicht                                  | Entwickler (jotti)        | Verein (Betreiber)                                                               |
| ---------------------------------------- | ------------------------- | -------------------------------------------------------------------------------- |
| TSE-Schnittstelle im Code implementieren | ✅ Pflicht                | —                                                                                |
| DSFinV-K-Export im Code implementieren   | ✅ Pflicht                | —                                                                                |
| Verfahrensdokumentation (GoBD)           | ✅ Vorlage bereitgestellt | ✅ Pflicht (anpassen, führen)                                                    |
| Cloud-TSE-Vertrag abschließen            | —                         | ✅ Pflicht                                                                       |
| TSE-API-Keys konfigurieren (Admin-UI)    | —                         | ✅ Pflicht                                                                       |
| ELSTER-Meldung (§ 146a Abs. 4 AO)        | ❌ Keine Pflicht          | ✅ Pflicht (Frist: 1 Monat)                                                      |
| BYOD-Smartphones melden                  | —                         | Mit Finanzamt oder Steuerberater klären (→ §7.5)                                 |
| 10-Jahres-Archivierung (GoBD)            | —                         | ✅ Pflicht                                                                       |
| Server-Betrieb und Datensicherung        | —                         | ✅ Pflicht                                                                       |
| AVV mit dem Hoster (Art. 28 DSGVO)       | —                         | ✅ Pflicht (nur bei gemietetem Server, → [Leitfaden](leitfaden/self-hosting.md)) |

Zwei Betreiberpflichten, die sich aus jottis Bauweise ergeben:

- **TSE-Zugangsdaten:** API-Key und Secret werden über den geführten Einrichtungs-Assistenten im Admin-Bereich hinterlegt. Beide liegen danach in der Datenbank und sind über die API nicht auslesbar. Ihr Schutz hängt am Zugriffsschutz für Server und Backups. jotti legt TSS und Client selbst an, das Anbieter-Dashboard kann das nicht (→ [TSE einrichten](leitfaden/tse-einrichten.md)).
- **Kassensturz und Z-Bon:** Beim Kassensturz den gezählten Ist-Bestand in einem Zählprotokoll festhalten. Nach jedem Veranstaltungstag einen Z-Bon erstellen (ein X-Bon/Zwischenbericht ersetzt ihn rechtlich nicht). Differenzen ehrlich buchen. Eine Kasse, die „immer auf den Cent genau stimmt", gilt der Finanzverwaltung als manipulationsverdächtig (IDEA-Prüfung). Z-Bons und Zählprotokolle fallen unter die 10-Jahres-Aufbewahrung.

## 9. Quellenverzeichnis

Verweise im Text (z. B. [1]) beziehen sich auf die Nummern dieser Liste.

| #   | Quelle                                                                                                                                                  | URL                                                                                                                                                                   |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | § 146a AO: Ordnungsvorschrift für die Buchführung und für Aufzeichnungen mittels elektronischer Aufzeichnungssysteme                                    | https://www.gesetze-im-internet.de/ao_1977/__146a.html                                                                                                                |
| 2   | KassenSichV: Kassensicherungsverordnung                                                                                                                 | https://www.gesetze-im-internet.de/kassensichv/BJNR351500017.html                                                                                                     |
| 3   | BSI TR-03153 (v1.1.1): Technische Richtlinie für Technische Sicherheitseinrichtungen                                                                    | https://www.bsi.bund.de/DE/Themen/Unternehmen-und-Organisationen/Standards-und-Zertifizierung/Technische-Richtlinien/TR-nach-Thema-sortiert/tr03153/tr03153_node.html |
| 4   | GoBD: BMF-Schreiben zur ordnungsmäßigen Führung elektronischer Bücher                                                                                   | https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Weitere_Steuerthemen/Abgabenordnung/2019-11-28-GoBD.html                                    |
| 5   | DSFinV-K: Digitale Schnittstelle der Finanzverwaltung für Kassensysteme (BZSt)                                                                          | https://www.bzst.de/DE/Unternehmen/Aussenpruefungen/DigitaleSchnittstelleFinV/digitaleschnittstellefinv_node.html                                                     |
| 6   | ELSTER für Entwickler: Offizielle Entwickler-Dokumentation                                                                                              | https://www.elster.de/elsterweb/infoseite/entwickler                                                                                                                  |
| 7   | § 14 AO: Wirtschaftlicher Geschäftsbetrieb                                                                                                              | https://www.gesetze-im-internet.de/ao_1977/__14.html                                                                                                                  |
| 8   | § 64 AO: Steuerpflicht wirtschaftlicher Geschäftsbetriebe                                                                                               | https://www.gesetze-im-internet.de/ao_1977/__64.html                                                                                                                  |
| 9   | § 67a AO: Sportliche Veranstaltungen (Zweckbetrieb)                                                                                                     | https://www.gesetze-im-internet.de/ao_1977/__67a.html                                                                                                                 |
| 10  | § 19 UStG: Kleinunternehmerregelung                                                                                                                     | https://www.gesetze-im-internet.de/ustg_1980/__19.html                                                                                                                |
| 11  | BMF-FAQ zu § 146a AO (Stand Januar 2026): Meldepflicht und processType-Erläuterungen                                                                    | https://www.bundesfinanzministerium.de/Content/DE/FAQ/FAQ-steuergerechtigkeit-belegpflicht.html                                                                       |
| 12  | BMF-Schreiben 28. Juni 2024: Elektronische Kassenmeldepflicht nach § 146a Abs. 4 AO                                                                     | https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Weitere_Steuerthemen/Abgabenordnung/2024-06-28-mitteilungsverpflichtung-nach-AO.html        |
| 13  | DSFinV-K Nr. 2.7 und Anhang H: Vereinfachungen für langanhaltende Bestellvorgänge (Festzelt-/Durchbedienen-Muster)                                      | https://www.bzst.de/DE/Unternehmen/Aussenpruefungen/DigitaleSchnittstelleFinV/digitaleschnittstellefinv_node.html                                                     |
| 14  | § 379 AO: Steuergefährdung (bis 25.000 € Bußgeld)                                                                                                       | https://www.gesetze-im-internet.de/ao_1977/__379.html                                                                                                                 |
| 15  | AEAO zu § 146a AO: Anwendungserlass zur Abgabenordnung, Klarstellungen zu Eingabegeräten, Meldepflicht und Seriennummer                                 | https://www.bundesfinanzministerium.de/Content/DE/Downloads/BMF_Schreiben/Weitere_Steuerthemen/Abgabenordnung/AO-Anwendungserlass/2023-06-30-AEAO-Par-146-AO.html     |
| 16  | §§ 146, 147 AO: Ordnungsvorschriften für Aufzeichnungen; Aufbewahrungspflicht (10/8/6 Jahre je Unterlagenart, § 147 Abs. 3), Datenzugriff, Radierverbot | https://www.gesetze-im-internet.de/ao_1977/__147.html                                                                                                                 |
| 17  | § 24 UStG: Durchschnittssätze für land- und forstwirtschaftliche Betriebe (processData-Positionen 3 und 4)                                              | https://www.gesetze-im-internet.de/ustg_1980/__24.html                                                                                                                |
| 18  | Abschn. 10.1 Abs. 12 UStAE: 30/70-Pauschalierung für Kombinationsangebote (Kombi-Steuersatz)                                                            | https://www.bundesfinanzministerium.de/UStAE                                                                                                                          |
| 19  | Art. 5 Abs. 1 lit. c DSGVO (VO (EU) 2016/679): Datenminimierung (Begründung BEDIENER_NAME statt Klarname)                                               | https://eur-lex.europa.eu/legal-content/DE/TXT/?uri=CELEX:32016R0679                                                                                                  |
| 20  | GDPdU-Beschreibungsstandard (gdpdu-01-09-2004.dtd): DTD für die Datenträgerüberlassung im DSFinV-K-Export                                               | https://www.bzst.de/DE/Unternehmen/Aussenpruefungen/DigitaleSchnittstelleFinV/digitaleschnittstellefinv_node.html                                                     |
