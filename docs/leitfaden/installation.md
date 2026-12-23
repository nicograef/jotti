---
title: Installation und Start
description: 'So macht ihr einen Windows-Rechner per Doppelklick zur Kasse und verbindet die Handys eurer Servicekräfte. Schritt für Schritt erklärt.'
---

Für fast alle Vereinsfeste ist das der richtige Weg: Ein vorhandener
Windows-Computer im Vereinsheim wird zum Kassenrechner. Die Servicekräfte bedienen jotti auf ihren eigenen Handys im selben WLAN. Kein Server, keine Domain, keine Servermiete; nur die gesetzlich vorgeschriebene TSE kostet laufend (siehe [Häufige Fragen](haeufige-fragen.md)).

## Voraussetzungen

- Ein Windows-Rechner mit Administratorrechten
- Docker Desktop ist installiert: <https://www.docker.com/products/docker-desktop/>
- Internet und WLAN im Vereinsheim

## Start per Doppelklick

Für Windows gibt es einen Doppelklick-Starter, ganz ohne Kommandozeile. Er erzeugt die `.env`, fährt den Stack hoch und erledigt Docker-Start sowie Firewall-Freigabe selbst.

> ⚠️ **Erststart zuhause mit Internet, nicht auf dem Fest.** Beim ersten Start lädt jotti seine Programmteile herunter und holt das grüne Zertifikat — beides braucht Internet. Macht den Erststart (und spätere [Updates](aktualisieren.md)) in Ruhe vorab, nicht erst am Veranstaltungstag.

1. Das aktuelle Release-ZIP von der [GitHub-Releases-Seite](https://github.com/nicograef/jotti/releases) herunterladen und entpacken (alle Dateien bleiben im selben Ordner).
2. `jotti-start.exe` doppelklicken. Beim ersten Mal dauert der Start einige Minuten (Programmteile werden heruntergeladen).
   - SmartScreen mit „Weitere Informationen" → „Trotzdem ausführen" und UAC mit „Ja" bestätigen.
3. Wenn alles läuft, die Status-Seite `http://localhost:8484` am Kassenrechner im Browser öffnen. Dort stehen die Zugangsadresse und ein QR-Code.

Den vollständigen Windows-Ablauf (SmartScreen, UAC, Beenden) beschreibt auch die `KURZANLEITUNG.md` im ZIP.

> 🔒 **Grünes Schloss als Normalfall.** Für den lokalen Betrieb holt jotti automatisch ein echtes Zertifikat über die Adresse `…lokal.jotti.rocks` (grünes Schloss, keine Warnung). Es wird beim ersten Start ausgestellt und selbst erneuert. Blockiert euer Router den Namen (DNS-Rebind-Schutz), tragt ihr dafür einmalig eine Ausnahme am Router ein ([Anleitung je Router](fehlersuche.md#router-hinweise)). Bis dahin arbeitet ihr über die Fallback-Adresse ganz normal weiter.

## Erster Login

Beim ersten Start legt das Backend automatisch den Admin-Benutzer an und erzeugt einen einmaligen Anmelde-Code aus 6 Ziffern. Der Code steht in der Startkonsole (dem Fenster von `jotti-start.exe`); beim Serverbetrieb per `make prod-init` erscheint er in der Ausgabe des Befehls. Ist die Konsole schon geschlossen, jotti einfach neu starten, dann wird ein neuer Code erzeugt und angezeigt.

Öffnet die jotti-Oberfläche (die Zugangsadresse steht auf der Status-Seite `http://localhost:8484`) und meldet euch **nicht** normal an, sondern wählt „Neues Passwort festlegen":

- **Benutzername:** `admin`
- **Einmalpasswort:** der 6-stellige Code aus der Startkonsole
- **Neues Passwort:** ein eigenes, sicheres Passwort wählen

Nach dem Speichern seid ihr angemeldet, und das Einmalpasswort ist ungültig. Dieser Schritt ist einmalig; alle weiteren Admin-Konten legt ihr danach selbst im Admin-Bereich an.

Die Übersicht zeigt nun eine Liste mit allem, was bis zum ersten Verkauf noch fehlt. Tippt eine Zeile nach der anderen an; Erledigtes hakt sich selbst ab. Zum Schluss öffnet ihr dort die Kasse.

## Handys der Servicekräfte verbinden

Das Handy ins Vereins-WLAN bringen. Dann den QR-Code von der Status-Seite scannen oder die grüne Adresse eintippen, dann anmelden.

Für die Theke verbindet ihr statt eines Handys ein Tablet oder einen Laptop. Das Gerät stellt ihr in den Direktverkauf ([Welcher Modus passt?](betriebsarten.md)).

Geht die grüne Adresse nicht, nennt die Status-Seite die Fallback-Adresse (z. B. `https://192.168.1.50`). Beim ersten Zugriff pro Gerät die einmalige Browserwarnung bestätigen, danach anmelden. Lädt die grüne Adresse auf den Handys gar nicht, blockiert vermutlich der Router (siehe [Fehlersuche](fehlersuche.md)).

## Zugänge für die Helfer anlegen

1. Im Admin-Bereich „Helfer & Zugänge" öffnen und „Neuer Helfer" wählen.
2. Name, Benutzername und Rolle eintragen. jotti zeigt danach einmalig
   Benutzername und Code (Einmalpasswort).
3. Der Helfer wählt bei der ersten Anmeldung „Neues Passwort festlegen", gibt
   Benutzername und Code ein und ist danach angemeldet.

Hat jemand sein Passwort vergessen, erzeugt „Passwort zurücksetzen" ein neues
Einmalpasswort.

## Bondruck einrichten

Der Kassenbeleg braucht einen Drucker (siehe [Häufige Fragen](haeufige-fragen.md)).
Für gedruckte Bons braucht ihr einen ESC/POS-Bondrucker:

- 80 mm Papier
- im Netzwerk erreichbar (Ethernet oder WLAN), TCP-Port 9100
- feste IP-Adresse empfohlen

Der Drucker für den Kassenbeleg muss außerdem QR-Codes drucken; ältere Modelle wie
der Star TSP600 können das nicht. Drucker für Küche, Theke und Abholbons brauchen
keinen QR-Code.

Star-Drucker mit WLAN werden nicht unterstützt: Sie melden ihren Status in einem
eigenen Format. Mit der Netzwerkkarte IFBD-HE05/06 brauchen sie die Firmware 1.1.0
oder neuer.

Drucker mit 58 mm Papier und USB-Drucker werden nicht unterstützt — jotti druckt ausschließlich über das Netzwerk.

Im Feld bestätigt sind der **Epson TM-T20IV** per Ethernet und der
**Sam4s Hcube** per WLAN. jotti druckt im Zeichensatz PC437, den fast alle
ESC/POS-Drucker kennen.

Kaufempfehlung (Stand der Recherche: 07.09.2026):

- Epson TM-T20IV, Modell C31CL47102 (Ethernet), Preisklasse ca. 185–225 € brutto
- günstigere Alternative: Sam4s Hcube 102DB (Ethernet, ca. 119 € brutto; Port 9100 vom Hersteller nicht dokumentiert, vor dem Kauf prüfen)

Die Einrichtung hat zwei Teile:

1. **Druckstationen im Admin-Bereich anlegen.** Unter „Bondrucker" je
   Produktkategorie die „Drucker-IP" und den „Bonmodus" eintragen. Ohne
   konfigurierte Station wird nichts gedruckt. Braucht der Direktverkauf keinen
   Bon, wählt ihr beim Abholbon den Bonmodus „Kein Bon".
2. **Drucker-Programm starten.** Auf dem Kassenrechner zusätzlich `jotti-relay.exe`
   doppelklicken. Es läuft ohne Administratorrechte und nimmt seine Zugangsdaten aus
   der `.env`, die `jotti-start.exe` angelegt hat.

> ⚠️ **Drucker getauscht?** Schließt das Relay-Fenster und startet
> `jotti-relay.exe` neu. Sonst kann jeder Bon an diesem Drucker fehlschlagen.

Danach je Station den „Testbon" senden. Seine letzte Zeile zeigt Umlaute und ß.
Sind sie unlesbar, kennt der Drucker PC437 nicht; dann taugt er nicht für jotti.

Hat ein Produkt einen eigenen Ausgabeort, legt ihr unter „Zusätzlicher Drucker"
einen weiteren Drucker an. Mit „Produkt hinzufügen" druckt das Produkt dort statt
an der Station seiner Kategorie.

Ordnet die Produkte vor dem Eröffnen der Kassensitzung ihren Kategorien zu.
Wer während der Kassensitzung umsortiert, findet das Produkt in der Statistik
unter zwei Kategorien.

## Aktualisieren

Eine neue Version spielt ihr in drei Schritten ein, eure Daten bleiben erhalten.
Den genauen Ablauf beschreibt [Aktualisieren](aktualisieren.md).

## Beenden

`jotti-stop.cmd` doppelklicken (oder in Docker Desktop stoppen). Die Daten bleiben im Docker-Volume erhalten und stehen beim nächsten Start wieder bereit.
