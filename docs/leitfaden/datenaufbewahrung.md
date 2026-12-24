---
title: Kassendaten 10 Jahre aufbewahren
description: 'So bewahrt ihr eure Kassendaten sicher auf: den Export nach jedem Festtag ablegen und das Backup als Sicherheitsnetz behalten.'
---

Alle Kassendaten müssen 10 Jahre vollständig, lesbar und unveränderbar aufbewahrt
werden (§§ 146, 147 AO). jotti stellt sie in offenen, ohne Spezialsoftware lesbaren
Formaten bereit.

Die sichere Aufbewahrung selbst ist eure Aufgabe als Betreiber. Zwei Dinge gehören
ins Archiv.

**DSFinV-K-Export je Kassentag (das Wichtigste).** Das ist die vom Finanzamt
erwartete Standardform eurer Kassendaten, lesbar mit jeder Tabellenkalkulation. So
sichert ihr ihn nach jedem Veranstaltungstag:

1. Im Admin-Bereich unter „Berichte & Export" den abgeschlossenen Kassentag
   auswählen.
2. Auf „Archiv herunterladen (ZIP)" klicken. jotti lädt eine ZIP-Datei in den
   Download-Ordner.
3. Prüfen: die ZIP-Datei öffnen. Darin liegen mehrere CSV-Dateien, eine `index.xml`
   und eine `.dtd`. Lässt sie sich öffnen und sind die CSV-Dateien nicht leer, ist
   der Export in Ordnung.
4. An zwei getrennte Orte kopieren, etwa auf einen USB-Stick und zusätzlich in einen
   Cloud-Speicher. Ein einzelner Speicherort genügt nicht.

Maßgeblich ist der Export, den ihr direkt nach dem Veranstaltungstag archiviert.
Ein späterer Export nimmt die dann aktuellen Betreiberdaten, Tischnamen und die
jotti-Version.

Ändert ihr Betreiberdaten oder Tischnamen, exportiert und archiviert vorher alle
abgeschlossenen Kassentage.

**Datenbank-Backup als Sicherheitsnetz.** Es enthält das vollständige Kassenjournal
im Rohformat samt TSE-Signaturen und Stammdaten.

Auf dem Kassenrechner zieht jotti vor jedem Update automatisch ein Backup. Geht ein
Update schief, spielt ihr es
[über das Menü zurück](aktualisieren.md#ein-backup-zurückspielen).

Diese Backups liegen auf demselben Rechner und gehen mit ihm verloren. Sichert die Daten
deshalb nach jedem Fest zusätzlich auf einen USB-Stick.

### Daten auf einen USB-Stick sichern

1. Steckt den USB-Stick ein. Im Explorer steht neben ihm sein Buchstabe, zum Beispiel
   `E:`.
2. Doppelklickt `jotti.exe`. jotti muss laufen; steht dort `gestoppt`, tippt erst `1` und
   drückt Enter.
3. Tippt `5` und drückt Enter. Das ist der Menüpunkt
   `Daten sichern, etwa auf einen USB-Stick`.
4. Tippt den Buchstaben des Sticks mit Doppelpunkt und Schrägstrich, zum Beispiel `E:\`,
   und drückt Enter.
5. Wartet auf die Zeile `Gesichert:`. Dahinter steht der Name der Datei.

Die Datei enthält alle Buchungen und Zugänge. Bewahrt den Stick so sicher auf wie die
Vereinskasse. Auch auf einem neuen Rechner
[spielt ihr sie zurück](aktualisieren.md#vom-usb-stick-auf-einen-neuen-rechner).

Den DSFinV-K-Export oben ersetzt diese Datei nicht, denn das Finanzamt erwartet den Export.

Wer die Rohdaten laufend automatisch außer Haus sichern will, betreibt jotti auf
einem Server (siehe [Backups](aktualisieren-backups.md#backups) im Experten-Weg).

### Was sonst noch ins Archiv gehört

Ebenfalls aufbewahren: die Z-Bons (Tagesabschlüsse, im DSFinV-K-Export enthalten)
und die Zählprotokolle vom Kassensturz. Sorgt dafür, dass nur berechtigte Personen
Zugriff auf Rechner und Daten haben.

**TSE-Export vor Stilllegung oder Vertragsende.** jotti speichert die Signaturen,
aber nicht die vollständigen Protokolle der TSE. Auch diese müsst ihr 10 Jahre
aufbewahren (§ 146a Abs. 1 Satz 4 AO).

Lasst euch deshalb vor der Stilllegung der TSS und vor dem Ende des
fiskaly-Vertrags den TSE-Export (TAR-Datei) bei fiskaly erstellen. Legt ihn wie
den DSFinV-K-Export an zwei getrennten Orten ab.
