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
- Direktverkauf ohne Tisch: bestellen und kassieren in einem Schritt, mit Historie und Storno.
- Wer im Direktverkauf oder bei der Pfandrückgabe einen Stornobeleg druckt, liest danach „Stornobeleg“ statt „Kassenbeleg“.
- Pfandrückgabe: Pfandgut bar auszahlen oder beim Kassieren und im Direktverkauf verrechnen. Admins kennzeichnen Pfand-Produkte, die Serviceleitung storniert Rückgaben positionsgenau.
- Auto-Pfand: Admins verknüpfen eine Variante mit einem Pfand gleichen Steuersatzes. Beim Bestellen kommt das Pfand mit, am Tisch und im Direktverkauf. Abholbons lassen Pfand-Positionen weg.

### Küche

- Automatischer Bon-Druck von Bestell- und Küchenbons an zugeordnete Bondrucker, pro Warenkategorie konfigurierbar.
- Abholbons beim Direktverkauf in drei Modi: ein Bon pro Position, ein Sammelbon pro Bestellung oder ein Bon je Stück. Mit „Kein Bon“ druckt der Direktverkauf gar nicht.
- Zusatzdrucker: Admins legen weitere Bondrucker an und ordnen ihnen einzelne Produkte zu. Deren Arbeitsbons drucken dort statt an der Station ihrer Kategorie.
- Drucker-IP und Druckername speichert jotti nur nach einer Eingabe. Wer ein Feld nur antippt, überschreibt keine Änderung von einem anderen Gerät.
- Bondrucker drucken Umlaute in der Codepage PC437, auch auf Epson-Druckern; der Testbon zeigt dazu eine Umlautzeile.
- Arbeitsbons piepen nicht mehr. Steuerzeichen in Namen und Kommentaren erreichen den Drucker nicht.
- Arbeitsbons an Druckstation und Zusatzdrucker lassen Pfand-Positionen weg, wie schon der Abholbon.

### Kassenführung

- Fortlaufend nummerierte Kassensitzungen eröffnen und schließen.
- Beim Eröffnen des Kassentags warnt jotti immer, wenn die TSE in der Test-Umgebung läuft oder ihr Status nicht abrufbar ist.
- Anfangsbestand (Wechselgeld) zu Veranstaltungsbeginn erfassen.
- Soll-Kassenbestand jederzeit einsehen, aufgeschlüsselt nach Komponenten.
- Einlagen und Entnahmen (Geldtransit) buchen.
- Anfangsbestand, Einlage, Entnahme und gezählter Betrag sind je Eingabe auf 999.999,99 € begrenzt. Bisher konnte ein Tippfehler in Milliardenhöhe den Kassenabschluss dauerhaft sperren.
- Kassensturz: Ist-Bestand eingeben, Differenz berechnen und die Abweichung automatisch verbuchen; die Differenz wird durchgängig als Ist minus Soll ausgewiesen.
- Tagesabschluss (Z-Bon) mit fortlaufender, nie zurücksetzbarer Nummer.
- Ein Tisch mit offenem Saldo lässt sich auch während des Kassenabschlusses nicht löschen oder deaktivieren. Bisher konnte er danach jeden Abschluss sperren.
- Reißt beim Kassenabschluss die Verbindung ab, könnt ihr danach weiter buchen. Bisher konnte die Kasse gesperrt bleiben, bis jemand den Abschluss wiederholte.

### Abrechnung und Reporting

- Tagesabrechnung über alle Umsätze und Zahlungen, nach Steuersatz aufgeschlüsselt; die offenen Beträge zeigt die Übersicht-Seite live.
- Abrechnung je Servicekraft.
- Die eigene Übersicht zeigt auch während des Kassenabschlusses den Betrag, den ihr abgeben müsst. Bisher standen dort Nullen.
- Produktumsatz-Reporting: meistverkaufte Varianten, Mengen und Umsatz je Produkt.
- DSFinV-K-Export als ZIP-Archiv (Version 2.4) für die Finanzverwaltung.
- Pfandrückgaben mindern Soll-Kassenbestand und Umsatz am Steuersatz des Pfand-Produkts. Kassenbericht und Abrechnung je Servicekraft weisen sie aus, der Export führt sie als „PfandRueckzahlung“. Verkaufte Pfand-Positionen führt der Export als „Pfand“.

### Verwaltung, Sicherheit und Compliance

- Admin-Bereich für Produkte (mit Varianten und Steuersätzen), Tische, Benutzer und Betreiber-Stammdaten.
- Laden Produkte, Tische oder Helfer nicht, sagt der Admin-Bereich das. Er behauptet nicht mehr, es gebe keine.
- Eine Variante bearbeiten geht vom zuletzt geladenen Stand aus.
- Anzeigereihenfolge der Produkte und Varianten im Admin-Bereich festlegen; die Bestellliste im Service folgt ihr.
- Rollenmodell mit den Rollen Admin, Serviceleitung und Service.
- Sicheres Onboarding per Einmalpasswort, Passwort-Hashing mit Argon2id und Anmeldung über JWT.
- Anmelden bei schlechtem WLAN: Nach 10 Sekunden ohne Antwort meldet jotti das, statt endlos zu laden.
- Event-Sourcing für eine lückenlose, unveränderliche Bestellhistorie (GoBD-konform durch ein Append-only-Kassenjournal).
- Anbindung einer BSI-zertifizierten Cloud-TSE von fiskaly, die jeden Vorgang signiert.
- Eingaben im Admin-Bereich bleiben stehen, wenn das Nachladen in einem Funkloch scheitert.
- Die TSE-Einrichtung bleibt gesperrt, solange eine Kassensitzung aktiv ist.
- Fehlgeschlagene TSE-Signaturen meldet die Finanzamt-Seite vor dem Signatur-Rückstand.
- Ein neues oder zurückgesetztes Passwort meldet alle Sitzungen der Person ab.
- Eine TSE in der fiskaly-TEST-Umgebung zeigt jotti als nicht gesetzeskonform an.
- Ist der Status der TSE nicht abrufbar, sagt jotti das. Bisher stand dort „nicht eingerichtet“ oder „signiert normal“.
- Eine defekte oder gelöschte TSE lässt sich im Einrichtungs-Wizard durch eine neue ersetzen.
- Ein falscher Admin-PIN oder PUK zählt bei fiskaly nur noch als ein Fehlversuch.
- Gesetzeskonforme Belegausgabe mit TSE-Signatur, QR-Code, Steuersatz und Betreiberadresse.
- Alle Zeitstempel auf Kassenbelegen und Bons in deutscher Ortszeit.
- Betreiber-Stammdaten in den amtlichen DSFinV-K-Feldlängen, nach Zeichen gezählt: Umlaute zählen einfach.
- Lässt sich die Seriennummer für die ELSTER-Meldung nicht kopieren, sagt jotti das. Bisher passierte beim Tippen nichts.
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
- Server-Stack: Ein Update, ein Start oder ein Wiederherstellen meldet nur noch Erfolg, wenn auch der Reverse-Proxy läuft. Bisher galt ein Update als geglückt, obwohl kein Handy jotti erreichte, und der Rückweg war vergessen.
- Server-Stack: `make prod-backup-verify` erkennt ein abgeschnittenes Backup. Bisher hieß es „wiederherstellbar“, und erst `make prod-restore` lehnte es ab.
- Server-Stack: `BACKUP_KEEP=08` behält acht Backups. Bisher räumte eine Zahl mit führender Null keine alten Backups weg oder zu viele.
- Server-Stack: Scheitert bei `make prod-init` die DNS-Abfrage der Domain, sagt das Skript das. Bisher brach es ohne Meldung ab.
- `make prod-harden` sperrt die root-Anmeldung per SSH. Vorher einen sudo-Benutzer mit SSH-Schlüssel anlegen.
- `make prod-harden` bricht auch ab, wenn der SSH-Schlüssel des sudo-Benutzers nur auskommentiert ist. Bisher konntet ihr euch damit aussperren.
- Fehlt das WLAN beim Start, zeigt die Status-Seite die Adresse von selbst, sobald es da ist. Bisher war dafür ein Neuladen nötig.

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
