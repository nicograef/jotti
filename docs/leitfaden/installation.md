---
title: Installation und Start
description: 'So macht ihr einen Windows-Rechner per Doppelklick zur Kasse und verbindet die Handys eurer Servicekräfte. Schritt für Schritt erklärt.'
---

Für fast alle Vereinsfeste ist das der richtige Weg: Ein vorhandener
Windows-Computer im Vereinsheim wird zum Kassenrechner. Die Servicekräfte bedienen jotti auf ihren eigenen Handys im selben WLAN. Kein Server, keine Domain, keine Servermiete; nur die gesetzlich vorgeschriebene TSE kostet laufend (siehe [Häufige Fragen](haeufige-fragen.md)).

## Voraussetzungen

- Ein Rechner mit Windows 10 (Version 22H2) oder Windows 11, 64 Bit
- Administratorrechte auf diesem Rechner
- Internet und WLAN im Vereinsheim

Läuft jotti bei euch schon mit Docker? Dann folgt dem
[Umzug von Docker zu jotti.exe](umzug.md).

## Installieren per Doppelklick

jotti ist eine einzige Datei. Sie bringt alles mit und richtet sich selbst ein.

> [!WARNING]
> **Erststart zuhause mit Internet, nicht auf dem Fest.** Beim ersten Start holt jotti
> das grüne Zertifikat und oft ein Paket von Microsoft. Beides braucht Internet.
> Erledigt auch spätere [Updates](aktualisieren.md) in Ruhe vorab.

1. **Herunterladen.** Ladet am Kassenrechner
   [jotti.exe](https://github.com/nicograef/jotti/releases/latest/download/jotti.exe).
   Warnt der Browser vor der Datei, wählt in seiner Download-Liste, dass ihr sie
   behalten wollt.
2. **Doppelklicken.** Öffnet den Ordner „Downloads" und doppelklickt `jotti.exe`.
3. **Den blauen Hinweis bestätigen.** Windows meldet „Der Computer wurde durch
   Windows geschützt". Klickt auf „Weitere Informationen" und dann auf „Trotzdem
   ausführen".

   ![Klickt im blauen Fenster auf „Weitere Informationen".](bilder/smartscreen.png)

   ![Klickt danach unten auf „Trotzdem ausführen".](bilder/smartscreen-trotzdem.png)

4. **Die Nachfrage bestätigen.** Windows fragt, ob diese App Änderungen an eurem Gerät
   vornehmen darf. Klickt auf „Ja".

   ![Klickt bei der Nachfrage von Windows auf „Ja".](bilder/uac.png)

5. **Das Paket von Microsoft bestätigen.** Es öffnet sich ein schwarzes Fenster. Steht
   dort `Enter stimmt den Lizenzbedingungen zu und installiert.`, drückt Enter. Mehr
   dazu unter [Das Paket von Microsoft](#das-paket-von-microsoft).
6. **Warten.** Das Einrichten dauert etwa eine Minute. Danach öffnet sich im Browser
   die Status-Seite, `http://localhost:8484`.
7. **Auf „jotti einrichten" klicken.** Weiter geht es unter
   [Erster Login](#erster-login).

   ![Klickt auf der Status-Seite auf „jotti einrichten". Die grüne Adresse darunter ist für die Handys.](bilder/status-seite.png)

Das schwarze Fenster dürft ihr danach schließen, jotti läuft weiter. Legt `jotti.exe`
an einen Ort, an dem ihr sie wiederfindet, zum Beispiel auf den Desktop.

> [!NOTE]
> **Grünes Schloss als Normalfall.** jotti holt automatisch ein echtes Zertifikat für
> die Adresse `…lokal.jotti.rocks`. Der Browser zeigt dann keine Warnung. jotti erneuert
> das Zertifikat selbst.
>
> Blockiert euer Router die Adresse, tragt ihr dort einmalig eine Ausnahme ein
> ([Anleitung je Router](fehlersuche.md#router-hinweise)). Bis dahin arbeitet ihr über
> die Fallback-Adresse normal weiter.

### Warum Windows warnt

In beiden Hinweisen steht „Unbekannter Herausgeber" oder „Herausgeber: Unbekannt".
Windows kennt nur Hersteller, die ihre Programme kostenpflichtig signieren lassen. Die
Datei `jotti.exe` hat keine solche Signatur. Über ihren Inhalt sagt die Warnung nichts.

Ladet `jotti.exe` deshalb nur über den Link auf dieser Seite. Ob die Datei unverändert
bei euch ankam, zeigt die Prüfsumme. Das ist eine lange Zahl, die nur zu genau dieser
Datei passt:

1. Öffnet über die Windows-Suche die „Eingabeaufforderung".
2. Gebt diese Zeile ein und drückt Enter:

   ```bat
   certutil -hashfile "%USERPROFILE%\Downloads\jotti.exe" SHA256
   ```

3. Vergleicht das Ergebnis mit der Zahl in
   [jotti.exe.sha256](https://github.com/nicograef/jotti/releases/latest/download/jotti.exe.sha256).
   Diese Datei öffnet ihr mit dem Editor von Windows.

Stimmen beide Zahlen nicht überein, löscht `jotti.exe` und ladet sie neu.

### Das Paket von Microsoft

Die Datenbank von jotti braucht eine Programmbibliothek von Microsoft, die
„Visual C++". Auf vielen Rechnern ist sie schon da. Fehlt sie, lädt `jotti.exe`
sie beim ersten Start von Microsoft und installiert sie. Dafür braucht der Rechner einmal
Internet.

Klappt das nicht, beginnt die Meldung mit `Es fehlt Visual C++`. So geht es ohne
Internet weiter:

1. Ladet an einem anderen Rechner
   [VC_redist.x64.exe von Microsoft](https://aka.ms/vc14/vc_redist.x64.exe).
2. Kopiert die Datei per USB-Stick in denselben Ordner wie `jotti.exe`. Sie muss
   `VC_redist.x64.exe` heißen.
3. Doppelklickt `jotti.exe` noch einmal.

### jotti.exe startet nicht

Öffnet sich nach dem Doppelklick kein schwarzes Fenster, sperrt Windows die Datei. Was
hilft, steht in der [Fehlersuche](fehlersuche.md#jottiexe-startet-nicht).

## Erster Login

Der Knopf „jotti einrichten" auf der Status-Seite öffnet jotti. Der Benutzername `admin`
und der Anmelde-Code sind schon eingetragen. Warnt der Browser vor der Adresse, bestätigt
die Warnung; das grüne Zertifikat ist dann noch unterwegs.

Wählt ein eigenes, sicheres Passwort und tippt auf „Passwort festlegen". Danach seid ihr
angemeldet, und der Code ist ungültig. Weitere Admins legt ihr später im Admin-Bereich
an.

Wollt ihr jotti lieber am Handy einrichten? Dann wählt dort auf der Anmeldeseite „Neues
Passwort festlegen". Gebt den Benutzernamen `admin` und als Einmalpasswort den Code von
der Status-Seite ein. Er hat 6 Ziffern.

Auf einem [eigenen Server](self-hosting.md#erster-login) steht der Code in der Ausgabe
des Startbefehls.

Die Übersicht zeigt nun eine Liste mit allem, was bis zum ersten Verkauf noch fehlt. Tippt eine Zeile nach der anderen an; Erledigtes hakt sich selbst ab. Zum Schluss öffnet ihr dort die Kasse.

Habt ihr das Passwort verloren, stellt das Menü von `jotti.exe` den Zugang wieder her
([Admin-Passwort vergessen](fehlersuche.md#admin-passwort-vergessen)).

## Handys der Servicekräfte verbinden

Das Handy ins Vereins-WLAN bringen. Dann den QR-Code von der Status-Seite scannen oder die grüne Adresse eintippen, dann anmelden.

Für die Theke verbindet ihr statt eines Handys ein Tablet oder einen Laptop. Das Gerät stellt ihr in den Direktverkauf ([Welcher Modus passt?](betriebsarten.md)).

Geht die grüne Adresse nicht, nennt die Status-Seite die Fallback-Adresse (z. B. `https://192.168.1.50`). Beim ersten Zugriff pro Gerät die einmalige Browserwarnung bestätigen, danach anmelden. Lädt die grüne Adresse auf den Handys gar nicht, blockiert vermutlich der Router (siehe [Fehlersuche](fehlersuche.md)).

## Zugänge für die Helfer anlegen

1. Im Admin-Bereich „Helfer & Zugänge" öffnen und „Neuer Helfer" wählen.
2. Name, Benutzername und Rolle eintragen. jotti zeigt danach einmalig
   Benutzername und Einmalpasswort.

   ![Gebt dem Helfer Benutzername und Einmalpasswort aus diesem Fenster, bevor ihr auf „Okay" tippt.](bilder/helfer-code.png)

3. Der Helfer wählt bei der ersten Anmeldung „Neues Passwort festlegen", gibt
   Benutzername und Einmalpasswort ein und ist danach angemeldet.

   ![Der Helfer trägt Benutzername, neues Passwort und Einmalpasswort ein und tippt auf „Passwort festlegen".](bilder/passwort-festlegen.png)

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

Legt die Drucker im Admin-Bereich unter „Bondrucker" an. Tragt je Produktkategorie die
„Drucker-IP" und den „Bonmodus" ein. Ohne konfigurierte Station wird nichts gedruckt.
Braucht der Direktverkauf keinen Bon, wählt ihr beim Abholbon den Bonmodus „Kein Bon".

![Tragt je Kategorie die Drucker-IP ein, wählt den Bonmodus und druckt einen Testbon.](bilder/bondrucker.png)

Mehr ist nicht nötig: `jotti.exe` schickt die Bons selbst an die Drucker.

> [!WARNING]
> **`jotti-relay.exe` ist nicht für euch.** Dieses Programm brauchen nur Vereine mit
> [eigenem Server](self-hosting.md#bondruck). Läuft es neben `jotti.exe`, kommt jeder
> Bon doppelt.

> [!WARNING]
> **Drucker getauscht?** Beendet jotti und startet es neu ([Beenden und
> starten](#beenden-und-starten)). Sonst kann jeder Bon an diesem Drucker fehlschlagen.

Danach je Station den „Testbon" senden. Seine letzte Zeile zeigt Umlaute und ß.
Sind sie unlesbar, kennt der Drucker PC437 nicht; dann taugt er nicht für jotti.

Hat ein Produkt einen eigenen Ausgabeort, legt ihr unter „Zusätzlicher Drucker"
einen weiteren Drucker an. Mit „Produkt hinzufügen" druckt das Produkt dort statt
an der Station seiner Kategorie.

Ordnet die Produkte vor dem Eröffnen des Kassentags ihren Kategorien zu.
Wer während des Kassentags umsortiert, findet das Produkt in der Statistik
unter zwei Kategorien.

## Aktualisieren

Ein Update ist ein Doppelklick auf die neue Datei, eure Daten bleiben erhalten.
Den genauen Ablauf beschreibt [Aktualisieren](aktualisieren.md).

## Beenden und starten

Doppelklickt `jotti.exe`. Das schwarze Fenster zeigt, ob jotti läuft, und ein Menü. Tippt
eine Zahl und drückt Enter:

| Zahl | Was passiert                                                                                                  |
| ---- | ------------------------------------------------------------------------------------------------------------- |
| `1`  | jotti beenden oder starten                                                                                    |
| `2`  | Admin-Passwort zurücksetzen ([Anleitung](fehlersuche.md#admin-passwort-vergessen))                            |
| `3`  | Backup zurückspielen ([Anleitung](aktualisieren.md#ein-backup-zurückspielen))                                 |
| `4`  | jotti vom Rechner entfernen, eure Daten bleiben                                                               |
| `5`  | Daten sichern, etwa auf einen USB-Stick ([Anleitung](datenaufbewahrung.md#daten-auf-einen-usb-stick-sichern)) |

Enter allein schließt nur das Fenster. jotti läuft weiter, auch wenn sich der
Windows-Benutzer abmeldet.

**Nach dem Hochfahren des Rechners startet jotti nicht von selbst.** Doppelklickt dann
`jotti.exe`, tippt `1` und drückt Enter.

Den Punkt `4` nehmt ihr nur, wenn der Rechner keine Kasse mehr ist. Eure Daten bleiben in
`C:\ProgramData\jotti`. Löscht diesen Ordner nicht, denn die Buchungen müsst ihr
[10 Jahre aufbewahren](datenaufbewahrung.md).
