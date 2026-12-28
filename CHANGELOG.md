# Changelog

Die für Anwenderinnen und Anwender wichtigen Änderungen an jotti, von Hand gepflegt. Das Format orientiert sich an [Keep a Changelog](https://keepachangelog.com/de/1.1.0/), die Versionierung an [Semantic Versioning](https://semver.org/lang/de/).

Die technischen Release-Notes je Version werden automatisch aus den Commits erzeugt und erscheinen bei den GitHub-Releases.

## [1.0.0]

Erste stabile Version von jotti, dem kostenlosen Kassensystem für Vereinsfeste. Unter Windows ist jotti eine einzige Datei: `jotti.exe`. Wer jotti schon mit Docker nutzt, liest zuerst „Umzug von 0.x“.

### Umzug von 0.x

- Windows: Ladet `jotti.exe` und doppelklickt sie. Sie übernimmt Produkte, Tische, Helfer, Passwörter, die TSE-Einrichtung und alle Verkäufe aus Docker. Die Adresse für die Handys bleibt dieselbe. Schritt für Schritt: [Umzug von Docker zu jotti.exe](https://jotti.rocks/docs/leitfaden/umzug/).
- Die Übernahme kopiert eure Daten und vergleicht sie mit dem Original. Scheitert etwas, läuft die Kasse in Docker weiter wie vorher.
- `jotti.exe` druckt die Bons selbst. Startet `jotti-relay.exe` auf dem Kassenrechner nicht mehr, sonst druckt jeder Bon doppelt.
- v0.20.0 bleibt die letzte Version mit Docker unter Windows. Korrekturen gibt es nur für `jotti.exe`.
- Eigener Server: Holt vor `make prod-update` einmal die Projektdateien der neuen Version. Der Reverse-Proxy liefert die App jetzt selbst aus, das Image `jotti-frontend` gibt es nicht mehr.
- Eigener Server: `JOTTI_DOMAIN` ist Pflicht. `make prod-harden` sperrt die root-Anmeldung per SSH; legt vorher einen sudo-Benutzer mit SSH-Schlüssel an.

Diese Fehler aus 0.20.0 sind behoben:

- Riss beim Kassenabschluss die Verbindung ab, konnte die Kasse gesperrt bleiben. Jetzt bucht ihr danach weiter.
- Ein Tippfehler in Milliardenhöhe beim Zählen oder bei einer Einlage konnte den Kassenabschluss dauerhaft sperren. Beträge sind jetzt auf 999.999,99 € begrenzt.
- Ein Tisch mit offenem Saldo ließ sich während des Kassenabschlusses löschen und sperrte danach jeden Abschluss.
- Die eigene Übersicht zeigte während des Kassenabschlusses Nullen statt des Betrags, den ihr abgeben müsst.
- War der Status der TSE nicht abrufbar, stand dort „nicht eingerichtet“ oder „signiert normal“. Beim Eröffnen fehlte die Warnung.
- Luden Produkte, Tische oder Helfer nicht, behauptete der Admin-Bereich, es gebe keine.
- Im Admin-Bereich verschwanden Eingaben, wenn das Nachladen in einem Funkloch scheiterte. Ein angetipptes Druckerfeld konnte die Änderung eines anderen Geräts überschreiben.
- Die Anmeldung lud bei schlechtem WLAN endlos.
- Eigener Server: Ein Update galt als geglückt, obwohl kein Handy jotti erreichte. `make prod-backup-verify` hielt ein abgeschnittenes Backup für brauchbar.
- Eigener Server: `BACKUP_KEEP` mit führender Null räumte zu viele oder keine Backups weg. `make prod-harden` nahm auch einen auskommentierten SSH-Schlüssel an.

### Windows

- Eine Datei ohne Docker Desktop: `jotti.exe` herunterladen, doppelklicken, fertig. Sie läuft unter Windows 10 (22H2) und Windows 11 mit 64 Bit.
- jotti läuft im Hintergrund weiter, auch wenn das Fenster zu ist oder sich der Windows-Benutzer abmeldet.
- Ein Doppelklick zeigt das Menü: jotti starten oder beenden, Admin-Passwort zurücksetzen, Backup zurückspielen, Daten auf einen USB-Stick sichern, jotti entfernen.
- Ein Update ist ein Doppelklick auf die neue Datei. jotti sichert vorher die Daten. Startet die neue Version nicht, läuft die vorige mit allen Daten wieder.
- Ein Backup lässt sich auch auf einem neuen Rechner zurückspielen.
- Fehlt das WLAN beim Start, zeigt die Status-Seite die Adresse von selbst, sobald es da ist.

### Kassenbetrieb

- Bestellungen pro Tisch aufnehmen, mit Produkten, Varianten, Steuersätzen und Kommentaren.
- Kommentar je Position: Am Tisch und im Direktverkauf trägt jede Position einen eigenen Kommentar. Er druckt auf dem Arbeits- oder Abholbon ihrer Station und steht in der Historie unter seiner Position.
- Zahlungen kassieren, inklusive Teilzahlungen und Rückgeldberechnung.
- Bestellungen stornieren mit Pflichtkommentar; vorbehalten für Admin und Serviceleitung.
- Bestellungen auf einen anderen Tisch umbuchen.
- Tisch-Übersicht mit offenem Saldo, Positionen und Bestellhistorie.
- Direktverkauf ohne Tisch: bestellen und kassieren in einem Schritt, mit Historie, Storno und Stornobeleg.
- Pfandrückgabe: Pfandgut bar auszahlen oder beim Kassieren und im Direktverkauf verrechnen. Admins kennzeichnen Pfand-Produkte, die Serviceleitung storniert Rückgaben positionsgenau.
- Auto-Pfand: Admins verknüpfen eine Variante mit einem Pfand gleichen Steuersatzes. Beim Bestellen kommt das Pfand mit, am Tisch und im Direktverkauf.

### Küche

- Automatischer Bon-Druck von Bestell- und Küchenbons an zugeordnete Bondrucker, pro Warenkategorie konfigurierbar.
- Abholbons beim Direktverkauf in drei Modi: ein Bon pro Position, ein Sammelbon pro Bestellung oder ein Bon je Stück. Mit „Kein Bon“ druckt der Direktverkauf gar nicht.
- Zusatzdrucker: Admins legen weitere Bondrucker an und ordnen ihnen einzelne Produkte zu. Deren Arbeitsbons drucken dort statt an der Station ihrer Kategorie.
- Bondrucker drucken Umlaute in der Codepage PC437, auch auf Epson-Druckern; der Testbon zeigt dazu eine Umlautzeile.
- Arbeits- und Abholbons lassen Pfand-Positionen weg.

### Kassenführung

- Fortlaufend nummerierte Kassensitzungen eröffnen und schließen.
- Beim Eröffnen des Kassentags warnt jotti, wenn die TSE in der Test-Umgebung läuft oder ihr Status nicht abrufbar ist.
- Anfangsbestand (Wechselgeld) zu Veranstaltungsbeginn erfassen.
- Soll-Kassenbestand jederzeit einsehen, aufgeschlüsselt nach Komponenten.
- Einlagen und Entnahmen (Geldtransit) buchen.
- Kassensturz: Ist-Bestand eingeben, Differenz berechnen und die Abweichung automatisch verbuchen; die Differenz wird durchgängig als Ist minus Soll ausgewiesen.
- Tagesabschluss (Z-Bon) mit fortlaufender, nie zurücksetzbarer Nummer.
- Ein Tisch mit offenem Saldo lässt sich weder löschen noch deaktivieren.

### Abrechnung und Reporting

- Tagesabrechnung über alle Umsätze und Zahlungen, nach Steuersatz aufgeschlüsselt; die offenen Beträge zeigt die Übersicht-Seite live.
- Abrechnung je Servicekraft; die eigene Übersicht zeigt den Betrag, den ihr abgeben müsst.
- Produktumsatz-Reporting: meistverkaufte Varianten, Mengen und Umsatz je Produkt.
- DSFinV-K-Export als ZIP-Archiv (Version 2.4) für die Finanzverwaltung.
- Pfandrückgaben mindern Soll-Kassenbestand und Umsatz am Steuersatz des Pfand-Produkts. Kassenbericht und Abrechnung je Servicekraft weisen sie aus, der Export führt sie als „PfandRueckzahlung“. Verkaufte Pfand-Positionen führt der Export als „Pfand“.

### Verwaltung, Sicherheit und Compliance

- Admin-Bereich für Produkte (mit Varianten und Steuersätzen), Tische, Benutzer und Betreiber-Stammdaten.
- Anzeigereihenfolge der Produkte und Varianten im Admin-Bereich festlegen; die Bestellliste im Service folgt ihr.
- Rollenmodell mit den Rollen Admin, Serviceleitung und Service.
- Sicheres Onboarding per Einmalpasswort, Passwort-Hashing mit Argon2id und Anmeldung über JWT.
- Ein neues oder zurückgesetztes Passwort meldet alle Sitzungen der Person ab.
- Lückenlose Bestellhistorie: Das Kassenjournal nimmt nur Einträge auf; geändert oder gelöscht wird keiner.
- Anbindung einer BSI-zertifizierten Cloud-TSE von fiskaly, die jeden fiskalischen Vorgang signiert.
- Die TSE-Einrichtung bleibt gesperrt, solange eine Kassensitzung aktiv ist.
- Fehlgeschlagene TSE-Signaturen meldet die Finanzamt-Seite vor dem Signatur-Rückstand.
- Eine TSE in der fiskaly-TEST-Umgebung zeigt jotti als nicht gesetzeskonform an.
- Eine defekte oder gelöschte TSE lässt sich im Einrichtungs-Wizard durch eine neue ersetzen.
- Belegausgabe mit TSE-Signatur, QR-Code, Steuersatz und Betreiberadresse.
- Alle Zeitstempel auf Kassenbelegen und Bons in deutscher Ortszeit; auch das ELSTER-Meldedatum folgt dem deutschen Kalendertag.
- Betreiber-Stammdaten in den amtlichen DSFinV-K-Feldlängen, nach Zeichen gezählt: Umlaute zählen einfach.
- Der DSFinV-K-Export führt je Signatur die Stammdaten ihrer TSS. Bei einer Umbuchung weist er die abgehende Position mit negativer Menge aus.

### Eigener Server

- Betrieb mit Docker Compose unter eigener Domain, mit Zertifikat von Let's Encrypt.
- `make prod-update` sichert die Datenbank vor jedem Update, auch nach `make prod-down`. Schlägt ein Update wiederholt fehl, bleibt das Backup von vor dem ersten Versuch der Rückweg.
- Das Zurückspielen klappt auch dann, wenn die neue Version die Datenbank erweitert hat: `./scripts/prod-restore.sh --no-start` aus der neuen Version.
- `make prod-up` startet keine neuere Version als die zuletzt gelaufene, sondern verweist auf `make prod-update`.
- Start, Update und Wiederherstellen melden Erfolg, wenn auch der Reverse-Proxy läuft.
- Backups aus dem automatischen Lauf (cron, systemd) gehören dem Besitzer des Projektordners. Lesen, Einspielen und Kopieren klappen ohne root.

## [0.20.0]

**Das ist die letzte Version mit Docker unter Windows.** Ab 1.0 ist jotti dort eine einzige Datei ohne Docker, und eure Daten ziehen mit um. Der Starter zeigt euch dann den Link zur Anleitung. Auf einem eigenen Server bleibt es bei Docker.

Wer schon mit jotti arbeitet, sollte aktualisieren: Diese Version behebt Fehler, durch die Buchungen verloren gehen oder Bons abreißen konnten.

### War fehlerhaft, ist jetzt sicher

- Verlorene Stornos: Ging die Antwort auf ein Storno im WLAN verloren, buchte jotti ein zweites, gleiches Storno nicht. Es meldete trotzdem Erfolg. Jetzt bucht jotti beide. Dasselbe gilt für Umbuchungen.
- Buchen bei schlechtem WLAN: Kommt keine Antwort, hält jotti Bestellung, Zahlung, Pfandrückgabe und Direktverkauf fest. Erst nochmal tippen, dann geht es weiter; doppelt gebucht wird nicht.
- Neu laden: Auswahl und Kommentare bleiben nach dem Neuladen der Seite erhalten, bis zu 12 Stunden. Auch danach bucht ein zweiter Versuch nicht doppelt.
- Deaktivierte Artikel: War eine Bestellung schon gebucht und der Artikel danach deaktiviert, meldete der zweite Versuch einen Fehler. Jetzt meldet er richtig, dass gebucht ist.
- Pfand beim Kassieren: Hatte ein anderes Handy die Auswahl schon kassiert, konnte aus der Zahlung eine Pfandauszahlung werden. jotti sagt jetzt, dass die Auswahl nicht mehr offen ist.
- Kassenabschluss: Ein Verkauf während des Abschlusses konnte im Tagesabschluss fehlen oder als Fehlbetrag erscheinen. jotti bricht dann ab und bittet um eine neue Zählung.
- Kassenabschluss: Wurde nach einem unterbrochenen Abschluss noch gebucht, ging es nicht weiter. Jetzt zählt ihr neu und schließt ab.
- Kassenabschluss: Ohne eingetragene Zählung ließ sich die Kasse mit 0,00 € abschließen. Das Feld ist jetzt leer und muss ausgefüllt werden.
- Kassenbericht: Bei mehreren Zählungen an einem Tag summiert der Bericht alle Differenzen.
- Kassenbericht: Der gedruckte Tagesbericht enthält alle Produkte. Bisher schnitt der Druck die Tabelle ab.
- Abgerissene Bons: Blieb ein Drucker mitten im Bon stehen, galt der Bon als gedruckt. Jetzt fragt jotti nach dem Bon beim Drucker nach und druckt ihn sonst erneut. Dabei kann ein Bon doppelt kommen.
- Abgeschnittene Bons: Antwortete ein Drucker verspätet, konnte jotti den laufenden Bon abschneiden. Das passiert nur noch bei sehr langsamen Druckern.
- Stumme Drucker: Meldet sich ein Drucker offline oder antwortet er nicht mehr, steht das im Admin-Bereich beim Bon. Drucker, die nie eine Rückmeldung geben, kann jotti nicht prüfen.
- Schmale Drucker: Bons passen auch auf Drucker mit 42 Zeichen je Zeile, samt QR-Code. Lange Namen und große Beträge brechen um, statt abzureißen.
- Kurze Ausfälle: Hing die Festplatte einige Sekunden, startete die Datenbank neu, und alle Handys zeigten Fehler. Das passiert nicht mehr, weder unter Windows noch auf dem Server.

### Service

- Die Tischübersicht zeigt alle Tische auf einen Blick, eure eigenen offenen zuerst. Favoriten entfallen; die Suche erscheint ab 21 Tischen.
- „Alles kassieren“ wählt mit einem Tipp den ganzen Tisch und öffnet das Zahlungsblatt. Schließt ihr das Blatt ohne Zahlung, ist auch die Auswahl wieder weg.
- Offene Positionen anderer Helfer stehen gleich mit in der Liste, unter dem Namen des Helfers.
- Beim Kassieren stehen Betrag und Rückgeld groß oben. „Passend“ und runde Beträge wie 20 € oder 50 € wählt ihr mit einem Tipp.
- Trinkgeld, Pfand und Kommentar klappt ihr beim Kassieren am Tisch bei Bedarf auf. Das Blatt bleibt beim schnellen Tippen ruhig stehen.
- Knöpfe und Felder sind groß genug für den Daumen. Ein Tipp irgendwo auf die Produktzeile legt ein Stück dazu.
- Ein versehentlicher Doppeltipp bucht nicht: Der Knopf zum Buchen reagiert erst kurz nach dem Öffnen des Blatts.
- Nach jeder Buchung lädt jotti den Tisch sofort neu. Kassieren lässt sich immer nur der aktuelle Stand.
- Klappt eine Buchung nicht, steht der Grund direkt über dem Knopf und sagt, was zu tun ist. Nach 10 Sekunden ohne Antwort wartet jotti nicht länger.
- Bei einem Funkloch bleibt der Bildschirm stehen, und ein Band nennt das Alter der Daten. Ein Tipp lädt neu.
- Ist die Kasse noch geschlossen oder wird sie gerade abgeschlossen, steht das auf jeder Service-Seite.
- Texte und Beträge haben mehr Kontrast, hell wie dunkel, und Vorleseprogramme kommen besser zurecht. Das Bestellen klappt auch im Querformat und mit großer Schrift.

### Anmelden

- Eine Anmeldung gilt 24 statt 12 Stunden. Danach landet ihr wieder auf der Seite, auf der ihr wart.
- Wer sein eigenes Passwort festlegt, ist sofort angemeldet. Wer noch keins hat, kommt von der Anmeldung direkt dorthin.
- Letzter Admin ausgesperrt: Unter Windows hilft ein Doppelklick auf `jotti-passwort.cmd`, auf dem Server `make prod-admin-zuruecksetzen`.

### Einrichten und verwalten

- Überall steht jetzt dasselbe Wort: „Kassentag“ statt Kassensitzung und „Einmalpasswort“ statt Code.
- Nach der Installation zeigt die Übersicht, was bis zum ersten Verkauf noch fehlt. Erledigtes hakt sich selbst ab.
- Neue Helfer, Tische und Varianten sind sofort aktiv.
- Ein neues Produkt bekommt seinen Preis gleich beim Anlegen.
- Mehrere Tische legt ihr auf einmal an, fortlaufend nummeriert und bis zu 50 Stück.
- Beim Kassenabschluss führt ein Tipp zu jedem noch offenen Tisch. Ab 20 € Differenz rät jotti, noch einmal zu zählen.
- Beträge ab tausend Euro tragen einen Punkt: 1.290,00 €.
- Die Übersicht sagt „Drucker bereit“ nur noch, wenn ein Drucker eingerichtet ist.
- Die Seiten im Admin-Bereich passen auf ein Handy. Auf mittelgroßen Bildschirmen schneiden die Umsatz-Kacheln das „€“ nicht mehr ab.
- „Finanzamt & TSE“ steht im Menü jetzt unter „Vorbereitung“.

### TSE und Finanzamt

- Admin-PUK und Admin-PIN der TSE lassen sich kopieren oder als Blatt für den Vereinsordner drucken.
- Die Einrichtung der TSE bricht an langsamen Tagen nicht mehr so leicht ab.
- Der DSFinV-K-Export kennzeichnet einen Beleg als storniert, wenn ihr ihn mit einem Storno ganz zurücknehmt.
- Die Datenbank verhindert, dass TSE-Aufträge und das Störungsprotokoll gelöscht werden.
