# Changelog

Die für Anwenderinnen und Anwender wichtigen Änderungen an jotti, von Hand gepflegt. Das Format orientiert sich an [Keep a Changelog](https://keepachangelog.com/de/1.1.0/), die Versionierung an [Semantic Versioning](https://semver.org/lang/de/).

Die technischen Release-Notes je Version werden automatisch aus den Commits erzeugt und erscheinen bei den GitHub-Releases.

## [1.0.0]

Erste stabile Version von jotti, dem kostenlosen Kassensystem für Vereinsfeste.

### Kassenbetrieb

- Bestellungen pro Tisch aufnehmen, mit Produkten, Varianten, Steuersätzen und Kommentaren.
- Kommentar je Position: Am Tisch und im Direktverkauf trägt jede Position einen eigenen Kommentar. Er druckt nur auf dem Arbeits- oder Abholbon ihrer Station und steht in der Historie unter seiner Position.
- Zahlungen kassieren, inklusive Teilzahlungen und Rückgeldberechnung.
- Bestellungen stornieren mit Pflichtkommentar; vorbehalten für Admin und Serviceleitung.
- Bestellungen auf einen anderen Tisch umbuchen.
- Tisch-Übersicht mit offenem Saldo, Positionen und Bestellhistorie.
- „Meine Tische“: Favoriten als große Tischkarten auf dem Dashboard, Schnellsuche nach Name oder Nummer.
- Direktverkauf ohne Tisch: bestellen und kassieren in einem Schritt, mit Historie und Storno.
- Pfandrückgabe: Pfandgut bar auszahlen oder beim Kassieren und im Direktverkauf verrechnen. Admins kennzeichnen Pfand-Produkte, die Serviceleitung storniert Rückgaben positionsgenau.
- Auto-Pfand: Admins verknüpfen eine Variante mit einem Pfand gleichen Steuersatzes. Beim Bestellen kommt das Pfand mit, am Tisch und im Direktverkauf. Abholbons lassen Pfand-Positionen weg.

### Küche

- Automatischer Bon-Druck von Bestell- und Küchenbons an zugeordnete Bondrucker, pro Warenkategorie konfigurierbar.
- Abholbons beim Direktverkauf in drei Modi: ein Bon pro Position, ein Sammelbon pro Bestellung oder ein Bon je Stück. Mit „Kein Bon“ druckt der Direktverkauf gar nicht.
- Zusatzdrucker: Admins legen weitere Bondrucker an und ordnen ihnen einzelne Produkte zu. Deren Arbeitsbons drucken dort statt an der Station ihrer Kategorie.
- Bondrucker drucken Umlaute in der Codepage PC437, auch auf Epson-Druckern; der Testbon zeigt dazu eine Umlautzeile.
- Arbeitsbons piepen nicht mehr. Steuerzeichen in Namen und Kommentaren erreichen den Drucker nicht.
- Arbeitsbons an Druckstation und Zusatzdrucker lassen Pfand-Positionen weg, wie schon der Abholbon.

### Kassenführung

- Fortlaufend nummerierte Kassensitzungen eröffnen und schließen.
- Anfangsbestand (Wechselgeld) zu Veranstaltungsbeginn erfassen.
- Soll-Kassenbestand jederzeit einsehen, aufgeschlüsselt nach Komponenten.
- Einlagen und Entnahmen (Geldtransit) buchen.
- Kassensturz: Ist-Bestand eingeben, Differenz berechnen und die Abweichung automatisch verbuchen; die Differenz wird durchgängig als Ist minus Soll ausgewiesen.
- Tagesabschluss (Z-Bon) mit fortlaufender, nie zurücksetzbarer Nummer.
- Bleibt ein Kassenabschluss unterwegs stehen, zeigt die Kassentag-Seite „Abschluss unterbrochen“ und bietet den erneuten Abschluss an.
- Wurde seit dem Kassensturz Geld bewegt, bricht der erneute Abschluss ab und verweist an den Administrator.

### Abrechnung und Reporting

- Tagesabrechnung über alle Umsätze und Zahlungen, nach Steuersatz aufgeschlüsselt; die offenen Beträge zeigt die Übersicht-Seite live.
- Abrechnung je Servicekraft.
- Produktumsatz-Reporting: meistverkaufte Varianten, Mengen und Umsatz je Produkt.
- DSFinV-K-Export als ZIP-Archiv (Version 2.4) für die Finanzverwaltung.
- Pfandrückgaben mindern Soll-Kassenbestand und Umsatz am Steuersatz des Pfand-Produkts. Kassenbericht und Abrechnung je Servicekraft weisen sie aus, der Export führt sie als „PfandRueckzahlung“. Verkaufte Pfand-Positionen führt der Export als „Pfand“.

### Verwaltung, Sicherheit und Compliance

- Admin-Bereich für Produkte (mit Varianten und Steuersätzen), Tische, Benutzer und Betreiber-Stammdaten.
- Anzeigereihenfolge der Produkte und Varianten im Admin-Bereich festlegen; die Bestellliste im Service folgt ihr.
- Rollenmodell mit den Rollen Admin, Serviceleitung und Service.
- Sicheres Onboarding per Einmalpasswort, Passwort-Hashing mit Argon2id und Anmeldung über JWT.
- Event-Sourcing für eine lückenlose, unveränderliche Bestellhistorie (GoBD-konform durch ein Append-only-Kassenjournal).
- Anbindung einer BSI-zertifizierten Cloud-TSE von fiskaly, die jeden Vorgang signiert.
- Die TSE-Einrichtung bleibt gesperrt, solange eine Kassensitzung aktiv ist.
- Fehlgeschlagene TSE-Signaturen meldet die Finanzamt-Seite vor dem Signatur-Rückstand.
- Ein neues oder zurückgesetztes Passwort meldet alle Sitzungen der Person ab.
- Eine TSE in der fiskaly-TEST-Umgebung zeigt jotti als nicht gesetzeskonform an.
- Eine defekte oder gelöschte TSE lässt sich im Einrichtungs-Wizard durch eine neue ersetzen.
- Ein falscher Admin-PIN oder PUK zählt bei fiskaly nur noch als ein Fehlversuch.
- Gesetzeskonforme Belegausgabe mit TSE-Signatur, QR-Code, Steuersatz und Betreiberadresse.
- Alle Zeitstempel auf Kassenbelegen und Bons in deutscher Ortszeit.
- Betreiber-Stammdaten in den amtlichen DSFinV-K-Feldlängen, nach Zeichen gezählt: Umlaute zählen einfach.
- Das ELSTER-Meldedatum folgt dem deutschen Kalendertag.
- Der DSFinV-K-Export führt je Signatur die Stammdaten ihrer TSS.
- Der DSFinV-K-Export weist bei einer Umbuchung die abgehende Position mit negativer Menge aus.

### Betrieb

- Windows: `jotti-restore.cmd` und `jotti-repair.cmd` enden nach der Datenbankarbeit; gestartet wird jotti danach mit `jotti-start.exe`.
- Server-Stack unter eigener Domain: `JOTTI_DOMAIN` ist Pflicht, ohne die Variable bricht jeder Befehl des Stacks ab.
- Der Reverse-Proxy liefert die App selbst aus, den eigenen Frontend-Container gibt es nicht mehr. Server-Stack: vor `make prod-update` einmal die Projektdateien der neuen Version holen, denn die alte Compose-Datei verlangt das nicht mehr veröffentlichte Image `jotti-frontend`.
- Der Weg zurück nach einem Update klappt auch dann, wenn die neue Version die Datenbank erweitert hat. Das Backup spielt immer das Skript der neuen Version ein: unter Windows `jotti-restore.cmd` aus dem neuen Ordner, auf dem Server `./scripts/prod-restore.sh --no-start`.
- Server-Stack: `make prod-update` sichert die Datenbank auch nach `make prod-down`. `make prod-up` startet keine neuere Version als die zuletzt gelaufene, sondern verweist auf `make prod-update`.
- Server-Stack: Schlägt ein Update wiederholt fehl, bleibt das Backup von vor dem ersten Versuch der Rückweg.
- Server-Stack: Backups aus dem automatischen Lauf (cron, systemd) gehören dem Besitzer des Projektordners. Lesen, Einspielen und Kopieren klappen ohne root.
- `make prod-harden` sperrt die root-Anmeldung per SSH. Vorher einen sudo-Benutzer mit SSH-Schlüssel anlegen.
