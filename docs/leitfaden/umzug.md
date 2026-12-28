---
title: Umzug von Docker zu jotti.exe
description: 'So zieht ihr mit jotti von Docker auf die eine Datei jotti.exe um: Schritt für Schritt, mit allen Daten und mit einem Weg zurück.'
---

jotti besteht unter Windows aus einer einzigen Datei: `jotti.exe`.
Docker Desktop braucht ihr dafür nicht mehr. Produkte, Tische, Helfer, Passwörter,
TSE-Einrichtung und alle Verkäufe ziehen mit um.

Startet ihr jotti noch mit `jotti-start.exe`, ist diese Seite für euch. Sie nennt das die
**alte Installation**.

`jotti.exe` kopiert eure Daten nur. Die alte Installation bleibt unverändert liegen,
und wenn beim Umzug etwas scheitert, läuft sie weiter.

## Vorher

- [ ] Nehmt euch zehn Minuten Zeit. Zieht zuhause um, nicht am Festtag.
- [ ] Der Rechner hat Windows 10 (Version 22H2) oder Windows 11, Internet und
      Administratorrechte.
- [ ] Die Kasse ist abgeschlossen (siehe
      [Kasse abschließen](veranstaltungstag.md#nach-dem-fest-kasse-abschließen)).
      Mit offenem Kassentag beginnt `jotti.exe` den Umzug nicht.
- [ ] Der [DSFinV-K-Export](datenaufbewahrung.md) aller Kassentage ist gesichert.
- [ ] Docker Desktop läuft. Unten rechts neben der Uhr seht ihr dann den Wal, oft
      erst nach einem Klick auf den kleinen Pfeil.
- [ ] Das Fenster von `jotti-relay.exe` ist geschlossen. `jotti.exe` druckt selbst.

Behaltet ihr den Laptop, nehmt ihr [Weg A](#weg-a-derselbe-laptop). Soll jotti auf
einen anderen, nehmt ihr [Weg B](#weg-b-ein-neuer-laptop).

## Weg A: derselbe Laptop

1. **Herunterladen.** Ladet am Kassenrechner
   [jotti.exe](https://github.com/nicograef/jotti/releases/latest/download/jotti.exe).
   Die Datei liegt danach im Ordner „Downloads". Warnt der Browser vor der Datei, wählt
   in seiner Download-Liste, dass ihr sie behalten wollt.
2. **Doppelklicken.** Öffnet den Ordner „Downloads" und doppelklickt `jotti.exe`.
3. **Den blauen Hinweis bestätigen.** Windows meldet „Der Computer wurde durch
   Windows geschützt". Klickt auf „Weitere Informationen" und dann auf „Trotzdem
   ausführen". Warum Windows warnt, steht unter
   [Installation und Start](installation.md#warum-windows-warnt).

   ![Klickt im blauen Fenster auf „Weitere Informationen".](bilder/smartscreen.png)

   ![Klickt danach unten auf „Trotzdem ausführen".](bilder/smartscreen-trotzdem.png)

4. **Die Nachfrage bestätigen.** Windows fragt, ob diese App Änderungen an eurem Gerät
   vornehmen darf. Klickt auf „Ja".

   ![Klickt bei der Nachfrage von Windows auf „Ja".](bilder/uac.png)

5. **Den Umzug beginnen.** Es öffnet sich ein schwarzes Fenster. Darin steht:

   ```text
   Daten aus der Docker-Installation uebernehmen? (j/n)
   ```

   Tippt `j` und drückt Enter.

   ![Tippt im schwarzen Fenster ein j und drückt Enter.](bilder/umzug-4.png)

6. **Das Paket von Microsoft bestätigen.** Dieser Schritt kommt nur, wenn auf dem
   Rechner ein Programmpaket von Microsoft fehlt:

   ```text
   Enter stimmt den Lizenzbedingungen zu und installiert. Fenster schliessen bricht ab.
   ```

   Drückt Enter. jotti holt das Paket bei Microsoft und installiert es.

   ![Drückt Enter, wenn das Fenster nach dem Paket von Microsoft fragt.](bilder/umzug-5.png)

7. **Warten.** Der Umzug dauert einige Minuten. Lasst das Fenster offen, bis dort
   steht:

   ```text
   Eure Daten sind uebernommen.
   ```

   ![Wartet, bis das Fenster meldet, dass eure Daten übernommen sind.](bilder/umzug-6.png)

   Außerdem öffnet sich im Browser die Status-Seite.

   ![Scannt auf der Status-Seite den QR-Code oder öffnet am Handy die grüne Adresse darunter.](bilder/umzug-7.png)

8. **Am Handy anmelden.** Öffnet jotti auf einem Handy wie gewohnt. Im Vereins-WLAN
   bleibt die Adresse dieselbe. Seid ihr in einem anderen WLAN, scannt den QR-Code auf
   der Status-Seite. Alle melden sich einmal neu an, mit ihrem alten Passwort.

Das schwarze Fenster dürft ihr jetzt schließen, jotti läuft weiter. Macht danach mit
[Prüfen](#prüfen) weiter.

> [!NOTE]
> **Eure alte Version war älter als 0.17.3?** Dann ladet die Seite auf jedem Gerät
> einmal von Hand neu. Ab 0.17.3 geschieht das von selbst.

## Weg B: ein neuer Laptop

Zuerst zieht jotti auf dem alten Laptop um, danach nehmt ihr die Daten mit. So prüft
`jotti.exe` vorher, dass nichts fehlt.

**Auf dem alten Laptop:**

1. Macht die Schritte 1 bis 7 aus [Weg A](#weg-a-derselbe-laptop).
2. Steckt einen USB-Stick ein. Im Explorer steht neben ihm sein Buchstabe, zum
   Beispiel `E:`.
3. Klickt in das schwarze Fenster. Tippt `5` und drückt Enter. Das ist der Menüpunkt
   `Daten sichern, etwa auf einen USB-Stick`.
4. Tippt den Buchstaben des Sticks mit Doppelpunkt und Schrägstrich, zum Beispiel
   `E:\`, und drückt Enter.
5. Wartet auf die Zeile `Gesichert:`. Dahinter steht der Name der Datei. Er beginnt
   mit `jotti-` und endet auf `.dump`.
6. Tippt `1` und drückt Enter. Das beendet jotti auf dem alten Laptop.
7. Zieht den USB-Stick ab.

**Auf dem neuen Laptop:**

1. Ladet
   [jotti.exe](https://github.com/nicograef/jotti/releases/latest/download/jotti.exe)
   und doppelklickt die Datei. Bestätigt die Hinweise von Windows wie in Weg A.
2. Wartet, bis die Status-Seite im Browser erscheint. Klickt dort **nicht** auf „jotti
   einrichten", denn eure Zugänge kommen gleich vom alten Laptop.
3. Steckt den USB-Stick ein und öffnet ihn im Explorer. Klickt die Datei
   `jotti-….dump` mit der rechten Maustaste an und wählt „Als Pfad kopieren". Fehlt
   der Eintrag, haltet beim Rechtsklick die Umschalttaste gedrückt.
4. Klickt in das schwarze Fenster. Tippt `3` und drückt Enter. Das ist der Menüpunkt
   `Backup zurueckspielen`.
5. Fügt mit `Strg` + `V` ein, was ihr kopiert habt, und drückt Enter.
6. jotti fragt `Jetzt zurueckspielen? (j/n)`. Tippt `j` und drückt Enter.
7. Wartet auf die Zeile `Das Backup ist zurueckgespielt.`
8. Der neue Laptop hat eine neue Adresse. Scannt mit jedem Handy den QR-Code auf der
   Status-Seite. Fehlt er noch, wartet einige Minuten. Die Passwörter sind dieselben.

> [!CAUTION]
> **Ab jetzt verkauft nur noch der neue Laptop.** Startet jotti auf dem alten nicht
> mehr. Sonst entstehen zwei Kassen mit derselben Seriennummer und derselben TSE.

### Der alte Laptop schafft den Umzug nicht

Dann nehmt ihr eine Sicherung der alten Installation:

1. Startet jotti auf dem alten Laptop mit `jotti-start.exe`.
2. Schließt die [Kasse ab](veranstaltungstag.md#nach-dem-fest-kasse-abschließen). Hier
   prüft das kein Programm für euch.
3. Folgt in der `KURZANLEITUNG` aus eurem alten jotti-Ordner dem Abschnitt „Daten nach
   dem Fest sichern". Erscheint dabei `Zugriff verweigert`, klickt die
   „Eingabeaufforderung" in der Windows-Suche mit der rechten Maustaste an. Wählt „Als
   Administrator ausführen" und wiederholt den Schritt.
4. Kopiert die neue Datei aus `C:\ProgramData\jotti\backups` auf den USB-Stick. Ihr Name
   beginnt mit `manuell-` und endet auf `.sql`.
5. Doppelklickt `jotti-stop.cmd` im alten jotti-Ordner. Sonst laufen zwei Kassen.
6. Spielt die Datei auf dem neuen Laptop zurück wie eine `.dump`-Datei.

## Prüfen

Meldet euch als Admin an und seht nach:

- [ ] Unter „Produkte" und „Tische" ist alles da.
- [ ] Unter „Berichte & Export" steht der letzte Kassentag mit dem richtigen Umsatz.
- [ ] Unter „Bondrucker" sendet ihr je Drucker einen „Testbon". Er kommt **einmal**
      aus dem Drucker.

Den Testbon prüft ihr, sobald Rechner und Drucker im selben Netz sind. Kommt er doppelt, läuft noch `jotti-relay.exe`. Schließt dessen Fenster.
Läuft es auf einem anderen Rechner, schließt es dort.

## Danach

- **`jotti-relay.exe` nicht mehr starten.** Mit beiden Programmen druckt jeder Bon
  doppelt.
- **`jotti-start.exe` nicht mehr starten.** Löscht Verknüpfungen dazu.
- **jotti startet ihr jetzt mit `jotti.exe`.** Nach jedem Hochfahren des Rechners
  doppelklickt ihr die Datei, tippt `1` und drückt Enter.
- **Docker Desktop erst nach dem nächsten Fest entfernen.** Sichert vorher eure Daten
  auf einen USB-Stick
  ([Daten sichern](datenaufbewahrung.md#daten-auf-einen-usb-stick-sichern)). Mit
  Docker Desktop verschwindet auch die alte Kopie eurer Daten.
- **Den Umzug aufschreiben.** Tragt ihn in die Änderungshistorie eurer
  Verfahrensdokumentation ein.

## Zurück zur alten Installation

**Der Umzug ist gescheitert:** jotti läuft in Docker weiter, wie vorher. Falls nicht,
doppelklickt `jotti-start.exe`.

**Der Umzug hat geklappt, ihr wollt trotzdem zurück:**

1. Doppelklickt `jotti.exe`, tippt `1` und drückt Enter. Wartet auf die Zeile
   `jotti ist beendet.`
2. Drückt `Windows` + `R`, tippt `C:\ProgramData\jotti` und drückt Enter. Fragt Windows
   nach einer Berechtigung, klickt auf „Fortsetzen".
3. Gebt der Datei `last-version` den Namen `last-version-alt`. Ändert sonst nichts in
   diesem Ordner. Ohne diesen Schritt meldet `jotti-start.exe`, es sei zu alt.
4. Startet `jotti-start.exe` und für die Bons `jotti-relay.exe`.

> [!WARNING]
> **Verkäufe aus `jotti.exe` fehlen dann in der alten Installation.** Kehrt deshalb nur
> zurück, wenn ihr mit `jotti.exe` noch nichts verkauft habt. Einen zweiten Umzug
> bietet `jotti.exe` danach nicht an.

**Ihr könnt gar nicht umziehen:** Bleibt bei
[Version 0.20.0](https://github.com/nicograef/jotti/releases/tag/v0.20.0). Das ist die
letzte Version mit Docker unter Windows. Korrekturen bekommt sie keine mehr.

## Wenn eine Meldung erscheint

Das schwarze Fenster schreibt `ae`, `oe`, `ue` und `ss` statt der Umlaute und des ß.
Sucht hier den Anfang eurer Meldung. Drei Punkte stehen für Text, der bei euch anders
lautet. Hinter `Ursache:` steht der technische Grund; den braucht nur, wer euch hilft.

Steht am Ende `Enter schliesst dieses Fenster.`, lest zuerst die Meldung darüber. Nach
jeder Lösung doppelklickt ihr `jotti.exe` noch einmal.

> [!CAUTION]
> **Habt ihr mit `jotti.exe` schon verkauft?** Dann benennt den Ordner
> `C:\ProgramData\jotti` nicht um und löscht ihn nicht. Darin liegen alle eure Buchungen.

### Bevor der Umzug beginnt

**Es öffnet sich gar kein schwarzes Fenster.**\
Windows sperrt die Datei vielleicht. Was hilft, steht in der
[Fehlersuche](fehlersuche.md#jottiexe-startet-nicht).

**`jotti ist schon in einem anderen Fenster offen.`**\
Sucht das andere schwarze Fenster in der Taskleiste und macht dort weiter.

**`WARNUNG: Auf diesem Rechner laeuft noch jotti-relay.exe.`**\
Schließt das Fenster von `jotti-relay.exe`. Den Umzug hält die Warnung nicht auf.

**`Auf diesem Rechner gibt es Docker Desktop oder einen Rest davon, aber es antwortet nicht.`**\
Mit `nie` legt jotti eine leere Kasse an. Tippt es nur in zwei Fällen: Auf diesem Rechner
lief noch nie jotti. Oder ihr habt Docker Desktop schon entfernt; dann spielt ihr danach mit
`3` ein Backup zurück. Sonst drückt Enter, das bricht ab. Startet Docker Desktop und wartet,
bis der Wal neben der Uhr ruhig steht.

**`Start verweigert: Docker Desktop ist installiert, antwortet aber nicht.`**\
Startet Docker Desktop und wartet, bis der Wal neben der Uhr ruhig steht. Läuft es
schon, klickt den Wal mit der rechten Maustaste an. Wählt „Switch to Linux containers",
falls der Eintrag da ist.

**`jotti lief auf diesem Rechner schon, aber seine Datenbank fehlt: …`**\
Mit `neu` legt jotti eine leere Kasse an. Tippt es nur, wenn ihr Docker Desktop schon
entfernt habt, und spielt danach mit `3` ein Backup zurück. Sonst drückt Enter, das bricht
ab. Meldet euch mit dem Windows-Benutzer an, der jotti sonst startet.

**`Docker Desktop antwortet nicht.`**\
Startet Docker Desktop neu. Hilft das nicht, startet den Rechner neu.

**`Die Docker-Installation startet gerade.`**\
Wartet zwei Minuten.

**`In der Docker-Installation ist noch ein Kassentag offen.`**\
Öffnet jotti wie gewohnt und schließt die Kasse ab.

**`Nichts geaendert.`**\
Ihr habt eine Frage nicht mit `j` beantwortet. Es ist nichts passiert, die alte
Installation läuft weiter.

**`Start verweigert: Diese Version (…) ist aelter als die zuletzt gestartete (…).`** oder
**`Start verweigert: Installiert ist Version …, diese Datei ist ….`**\
Eure `jotti.exe` ist zu alt. Ladet die
[neueste jotti.exe](https://github.com/nicograef/jotti/releases/latest/download/jotti.exe).
Kommt die Meldung von `jotti-start.exe`, lest
[Zurück zur alten Installation](#zurück-zur-alten-installation).

### Beim Einrichten

**`Programmordner nicht bereit: …`**, **`Programmdateien konnten nicht entpackt werden: …`**,
**`jotti.exe konnte nicht nach … kopiert werden: …`** oder
**`Version … liegt nicht vollstaendig in …`**\
Prüft, ob auf Laufwerk `C:` noch 2 GB frei sind. Ist genug Platz, hat vielleicht der
Virenschutz eine Datei gesperrt (siehe
[Fehlersuche](fehlersuche.md#der-virenschutz-hat-jottiexe-entfernt)).

**`Es fehlt Visual C++, ein Paket von Microsoft, …`**\
Das Paket ließ sich nicht laden oder nicht installieren. Prüft das Internet. Ohne Internet
hilft der Weg per USB-Stick (siehe
[Installation und Start](installation.md#das-paket-von-microsoft)).

**`Start verweigert: Der Ordner "C:\ProgramData\jotti" …`** oder
**`Start verweigert: Die Zugriffsrechte fuer "C:\ProgramData\jotti" …`**\
Steht darunter `In diesem Ordner liegen eure Buchungen.`, startet den Rechner neu und holt
euch sonst [Hilfe](#hilfe-holen). Benennt den Ordner dann **nicht** um.\
Fehlt dieser Satz, startet `jotti.exe` erneut und klickt bei der Nachfrage von Windows auf
„Ja". Bleibt die Meldung, drückt `Windows` + `R`, tippt `C:\ProgramData` und drückt Enter.
Gebt dem Ordner `jotti` den Namen `jotti-alt`. Löscht ihn nicht.

**`Eure alten Backups liegen jetzt in C:\ProgramData\jotti\backups-vorgefunden-….`**\
Ihr müsst nichts tun. jotti hat den Ordner mit euren alten Sicherungen umbenannt und legt
neue in `C:\ProgramData\jotti\backups` ab.

**`Start verweigert: Die Datenbank wurde nicht von jotti auf diesem Rechner angelegt.`**\
Gebt dem Ordner, den die Meldung nennt, den Namen `pgdata-alt`. Löscht ihn nicht.
Doppelklickt `jotti.exe`. Fragt sie nach `neu`, tippt `neu`. Spielt mit `3` euer neuestes
Backup zurück, bevor ihr etwas verkauft. Bietet sie die Daten aus Docker an, tippt `n` und
holt euch [Hilfe](#hilfe-holen).

**`In … lagen schon Dateien ohne Datenbank.`** oder
**`Der Installation fehlen Dateien. Sie wird repariert ...`**\
Ihr müsst nichts tun, jotti macht selbst weiter.

**`WARNUNG: Firewall-Regel konnte nicht automatisch gesetzt werden …`**\
jotti läuft, aber die Handys erreichen es vielleicht nicht. Wie ihr die Freigabe von
Hand anlegt, steht in der
[Fehlersuche](fehlersuche.md#kein-handy-erreicht-die-kasse).

### Während des Umzugs

Diese Meldungen brechen den Umzug ab. Danach folgt `Die Uebernahme wird zurueckgenommen ...`,
und jotti läuft wieder in Docker. Eure Daten sind unverändert.

**`Die Docker-Installation laesst sich nicht anhalten: …`**\
Startet den Rechner neu, dann Docker Desktop, dann `jotti-start.exe`. Versucht den Umzug
noch einmal.

**`Die Daten der Docker-Installation lassen sich nicht lesen: …`** oder
**`Die Kopie eurer Daten aus Docker ist nicht lesbar: …`**\
Prüft, ob auf Laufwerk `C:` noch 2 GB frei sind, und startet Docker Desktop neu.

**`Ein anderes Programm … benutzt Port …`** oder **`Ein Teil von Windows … benutzt Port …`**\
Beendet das Programm, das die Meldung nennt. Nennt sie keines, startet den Rechner neu. Mehr
dazu in der [Fehlersuche](fehlersuche.md#ein-port-ist-belegt).

**`jotti ist beim Start stehen geblieben: …`**\
Dahinter steht der Grund. Lest darin nach
`die Kopie stimmt nicht mit euren Daten in Docker ueberein`. Dann hat jotti die Kopie
verworfen, eure Daten sind sicher. Versucht es einmal neu. Kommt die Meldung wieder, holt
euch [Hilfe](#hilfe-holen).

**`Die Uebernahme ist gescheitert. Eure Daten liegen unveraendert in Docker, und dort laeuft alles wie vorher.`**\
Den Grund nennt die Meldung darüber. Ihr könnt mit der alten Installation verkaufen und den
Umzug später wiederholen.

### Nach einem Abbruch

**`Eine Uebernahme aus Docker wurde unterbrochen. Sie wird zurueckgenommen ...`**\
Das Fenster wurde zu früh geschlossen, oder der Strom fiel aus. `jotti.exe` räumt auf und
bietet den Umzug noch einmal an. Ihr müsst nichts tun.

**`Die Docker-Installation startet nicht.`**\
Startet Docker Desktop. `jotti.exe` bringt danach die alte Installation wieder zum Laufen.

**`die Docker-Installation wurde inzwischen mit jotti-stop.cmd beendet.`**\
Jemand hat die alte Installation während des Umzugs beendet. Eure Daten sind da. Zieht um
oder startet `jotti-start.exe`.

**`Die angefangene Uebernahme laesst sich nicht aufraeumen.`**\
Die alte Installation läuft, ihr könnt damit verkaufen. Doppelklickt `jotti.exe` erst nach
dem Fest wieder.

**`Hinweis: Diese Meldung erscheint beim naechsten Mal noch einmal …`**\
Der Umzug hat geklappt. Ihr müsst nichts tun.

### Im Menü, beim Sichern und Zurückspielen

**`Bitte zuerst jotti starten (1).`**\
Tippt `1` und drückt Enter. Wiederholt danach eure Auswahl.

**`Zuletzt beendet mit einem Fehler: …`**\
Tippt `1` und drückt Enter. Kommt die Zeile wieder, holt euch [Hilfe](#hilfe-holen).

**`jotti ist nicht eingerichtet.`**\
Doppelklickt `jotti.exe` noch einmal.

**`… steht nicht zur Auswahl.`**\
Tippt nur eine der Zahlen, die im Fenster stehen.

**`… ist kein Ordner auf diesem Rechner.`**\
Der Buchstabe des USB-Sticks stimmt nicht. Seht im Explorer nach und tippt ihn mit
Doppelpunkt und Schrägstrich, zum Beispiel `E:\`.

**`Die Daten lassen sich nicht sichern: …`** oder
**`Die Sicherung laesst sich nicht nach … kopieren.`**\
Prüft, ob auf dem Stick und auf Laufwerk `C:` genug Platz ist. Nehmt sonst einen anderen
Stick.

**`… ist kein vollstaendiger Pfad einer .dump- oder .sql-Datei.`**\
Kopiert den Pfad noch einmal mit „Als Pfad kopieren". Er beginnt mit dem Buchstaben des
Sticks.

**`… laesst sich nicht lesen.`** oder **`… laesst sich nicht einspielen.`**\
Die Datei auf dem Stick ist unvollständig oder beschädigt. Sichert auf dem alten Laptop
noch einmal. Steht dort `Es stammt aus einer neueren Version`, ladet auf dem neuen Laptop
die neueste `jotti.exe`.

**`Das Backup liess sich nicht einspielen. …`**\
Der neue Laptop hat wieder den Stand von vorher. Den Grund nennt die Meldung darüber.
Versucht es mit einer neuen Sicherung.

**`Das Zurueckspielen wurde unterbrochen, bevor es begann.`**\
Es ist nichts passiert. Tippt `1`, dann läuft jotti wieder. Oder beginnt mit `3` von vorn.

**`Ein angefangenes Einspielen von … ist noch offen.`**\
Tippt `1` und drückt Enter. jotti bringt das Zurückspielen dann zu Ende.

### Rechner neu starten

Bei diesen Meldungen startet ihr den Rechner neu und doppelklickt `jotti.exe` noch einmal.
Kommt die Meldung wieder, holt ihr euch [Hilfe](#hilfe-holen). Benennt nichts um und löscht
nichts.

| Meldung                                                                        |
| ------------------------------------------------------------------------------ |
| `Datenbank nicht erreichbar: …`                                                |
| `Datenverzeichnis … nicht lesbar: …`                                           |
| `Die installierte Version laesst sich nicht beenden: …`                        |
| `Ein angefangenes Zurueckspielen laesst sich nicht abbrechen: …`               |
| `jotti antwortet nicht`                                                        |
| `jotti laesst sich nicht aus Windows entfernen: …`                             |
| `jotti laesst sich nicht beenden: …`                                           |
| `jotti laesst sich nicht starten: …`                                           |
| `jotti laesst sich in Windows nicht einrichten: …`                             |
| `jotti.exe kann nicht feststellen, ob schon ein anderes Fenster offen ist: …`  |
| `Start verweigert: C:\ProgramData\jotti\… gehoert …`                           |
| `Start verweigert: C:\ProgramData\jotti\… laesst sich nicht umbenennen: …`     |
| `Start verweigert: In … liegt eine Datenbank, aber die Zugangsdaten … fehlen.` |
| `Windows sagt nicht, ob jotti laeuft: …`                                       |
| `Windows sagt nicht, ob Visual C++ von Microsoft installiert ist: …`           |
| `Zugangsdaten konnten nicht angelegt werden: …`                                |
| `zuletzt gestartete Version nicht lesbar: …`                                   |

### Hilfe holen

Schreibt an <graef.nico@gmail.com> und hängt die Protokolle an. Wo sie liegen, steht in der
[Fehlersuche](fehlersuche.md#protokolle-verschicken). Ein Foto vom schwarzen Fenster
hilft auch.
