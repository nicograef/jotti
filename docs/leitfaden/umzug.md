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
- [ ] Docker Desktop läuft. Unten rechts neben der Uhr seht ihr dann den Wal, oft
      erst nach einem Klick auf den kleinen Pfeil.
- [ ] Das Fenster von `jotti-relay.exe` ist geschlossen. `jotti.exe` druckt selbst.

Behaltet ihr den Laptop, nehmt ihr [Weg A](#weg-a-derselbe-laptop). Soll jotti auf
einen anderen, nehmt ihr [Weg B](#weg-b-ein-neuer-laptop).

## Weg A: derselbe Laptop

1. **Herunterladen.** Ladet am Kassenrechner
   [jotti.exe](https://github.com/nicograef/jotti/releases/latest/download/jotti.exe).
   Die Datei liegt danach im Ordner „Downloads".
2. **Doppelklicken.** Öffnet den Ordner „Downloads" und doppelklickt `jotti.exe`.
3. **Den blauen Hinweis bestätigen.** Windows meldet „Der Computer wurde durch
   Windows geschützt". Klickt auf „Weitere Informationen" und dann auf „Trotzdem
   ausführen". Warum Windows warnt, steht unter
   [Installation und Start](installation.md#warum-windows-warnt).
4. **Die Nachfrage bestätigen.** Windows fragt, ob diese App Änderungen an eurem Gerät
   vornehmen darf. Klickt auf „Ja".
5. **Den Umzug beginnen.** Es öffnet sich ein schwarzes Fenster. Darin steht:

   ```text
   Daten aus der Docker-Installation uebernehmen? (j/n)
   ```

   Tippt `j` und drückt Enter.

6. **Das Paket von Microsoft bestätigen.** Dieser Schritt kommt nur, wenn auf dem
   Rechner ein Programmpaket von Microsoft fehlt:

   ```text
   Enter stimmt den Lizenzbedingungen zu und installiert. Fenster schliessen bricht ab.
   ```

   Drückt Enter. jotti holt das Paket bei Microsoft und installiert es.

7. **Warten.** Der Umzug dauert einige Minuten. Lasst das Fenster offen, bis dort
   steht:

   ```text
   Eure Daten sind uebernommen.
   ```

   Außerdem öffnet sich im Browser die Status-Seite.

8. **Am Handy anmelden.** Öffnet auf einem Handy im Vereins-WLAN jotti wie gewohnt.
   Die Adresse ist dieselbe. Alle melden sich einmal neu an, mit ihrem alten
   Passwort.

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
   Status-Seite. Die Passwörter sind dieselben.

> [!CAUTION]
> **Ab jetzt verkauft nur noch der neue Laptop.** Startet jotti auf dem alten nicht
> mehr. Sonst entstehen zwei Kassen mit derselben Seriennummer und derselben TSE.

### Der alte Laptop schafft den Umzug nicht

Dann nehmt ihr eine Sicherung der alten Installation. Startet jotti dort mit
`jotti-start.exe`. Folgt in der `KURZANLEITUNG.md` aus eurem alten jotti-Ordner dem
Abschnitt „Daten nach dem Fest sichern".

Ihr bekommt eine Datei, deren Name mit `manuell-` beginnt und auf `.sql` endet. Kopiert
sie aus `C:\ProgramData\jotti\backups` auf den USB-Stick. Auf dem neuen Laptop spielt
ihr sie genauso zurück wie eine `.dump`-Datei.

## Prüfen

Meldet euch als Admin an und seht nach:

- [ ] Unter „Produkte" und „Tische" ist alles da.
- [ ] Unter „Berichte & Export" steht der letzte Kassentag mit dem richtigen Umsatz.
- [ ] Unter „Bondrucker" sendet ihr je Drucker einen „Testbon". Er kommt **einmal**
      aus dem Drucker.

Kommt der Testbon doppelt, läuft noch `jotti-relay.exe`. Schließt dessen Fenster.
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

## Zurück zur alten Installation

**Der Umzug ist gescheitert:** jotti läuft in Docker weiter, wie vorher. Falls nicht,
doppelklickt `jotti-start.exe`.

**Der Umzug hat geklappt, ihr wollt trotzdem zurück:** Doppelklickt `jotti.exe`, tippt
`1` und drückt Enter. Steht dort `jotti ist beendet.`, startet ihr `jotti-start.exe`
und für die Bons `jotti-relay.exe`.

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
lautet.

Steht am Ende `Enter schliesst dieses Fenster.`, lest zuerst die Meldung darüber. Nach
jeder Lösung doppelklickt ihr `jotti.exe` noch einmal.

### Bevor der Umzug beginnt

**Es öffnet sich gar kein schwarzes Fenster.**\
Windows sperrt die Datei vielleicht. Was hilft, steht in der
[Fehlersuche](fehlersuche.md#jottiexe-startet-nicht).

**`jotti ist schon in einem anderen Fenster offen.`**\
Sucht das andere schwarze Fenster in der Taskleiste und macht dort weiter.

**`WARNUNG: Auf diesem Rechner laeuft noch jotti-relay.exe.`**\
Schließt das Fenster von `jotti-relay.exe`. Den Umzug hält die Warnung nicht auf.

**`Auf diesem Rechner gibt es Docker Desktop oder einen Rest davon, aber es antwortet nicht.`**\
Drückt Enter, das bricht ab. Startet Docker Desktop und wartet, bis der Wal neben der Uhr
ruhig steht. Tippt nur dann `nie`, wenn auf diesem Rechner noch nie jotti lief.

**`Start verweigert: Docker Desktop ist installiert, antwortet aber nicht.`**\
Startet Docker Desktop und wartet, bis der Wal neben der Uhr ruhig steht. Läuft es
schon, klickt den Wal mit der rechten Maustaste an. Wählt „Switch to Linux containers",
falls der Eintrag da ist.

**`jotti lief auf diesem Rechner schon, aber seine Datenbank fehlt: …`**\
Drückt Enter, das bricht ab. Vielleicht gehört das alte jotti zu einem anderen
Windows-Benutzer. Meldet euch dann mit dem Benutzer an, der jotti sonst startet.
Habt ihr Docker Desktop schon entfernt, tippt `neu`. Spielt danach mit
`3` ein Backup zurück, wie in [Weg B](#weg-b-ein-neuer-laptop).

**`Docker Desktop antwortet nicht: …`**\
Startet den Rechner neu und danach Docker Desktop.

**`Die Docker-Installation startet gerade.`**\
Wartet zwei Minuten.

**`In der Docker-Installation ist noch eine Kassensitzung offen.`**\
Der letzte Kassentag ist nicht abgeschlossen. Öffnet jotti wie gewohnt und schließt die
Kasse ab.

**`Nichts geaendert.`**\
Ihr habt die Frage nach der Übernahme nicht mit `j` beantwortet. Es ist nichts passiert,
die alte Installation läuft weiter.

**`Start verweigert: Diese Version (…) ist aelter als die zuletzt gestartete (…).`**\
Eure `jotti.exe` ist zu alt. Ladet die
[neueste jotti.exe](https://github.com/nicograef/jotti/releases/latest/download/jotti.exe).

### Beim Einrichten

**`Programmordner nicht bereit: …`**, **`Programmdateien konnten nicht entpackt werden: …`**,
**`jotti.exe konnte nicht nach … kopiert werden: …`** oder
**`Version … liegt nicht vollstaendig in …`**\
Prüft, ob auf Laufwerk `C:` noch 2 GB frei sind. Ist genug Platz, hat vielleicht der
Virenschutz eine Datei gesperrt (siehe
[Fehlersuche](fehlersuche.md#der-virenschutz-hat-jottiexe-entfernt)).

**`Visual-C++-Laufzeit fehlt: …`**\
Das Paket von Microsoft ließ sich nicht laden oder nicht installieren. Prüft das
Internet. Ohne Internet hilft der Weg per USB-Stick (siehe
[Installation und Start](installation.md#das-paket-von-microsoft)).

**`Start verweigert: Der Ordner "C:\ProgramData\jotti" …`** oder
**`Start verweigert: Die Zugriffsrechte fuer "C:\ProgramData\jotti" …`**\
Startet `jotti.exe` erneut und klickt bei der Nachfrage von Windows auf „Ja". Bleibt die
Meldung, nennt den Ordner um: Drückt `Windows` + `R`, tippt `C:\ProgramData` und drückt
Enter. Gebt dem Ordner `jotti` den Namen `jotti-alt`. Löscht ihn nicht, darin liegen
eure Backups.

**`Start verweigert: Die Datenbank wurde nicht von jotti auf diesem Rechner angelegt: …`**\
Nennt den Ordner um, den die Meldung nennt, zum Beispiel in `pgdata-alt`. Löscht ihn
nicht. Gibt es den Ordner nicht, startet den Rechner neu.

**`In … lagen schon Dateien ohne Datenbank.`**\
Das sind Reste eines abgebrochenen Versuchs. jotti hat sie umbenannt, ihr müsst nichts tun.

**`Start verweigert: C:\ProgramData\jotti\… gehoert …`**,
**`Datenverzeichnis … nicht lesbar: …`**, **`Zugangsdaten konnten nicht angelegt werden: …`**
oder **`Der Windows-Dienst jotti laesst sich nicht einrichten: …`**\
Startet den Rechner neu. Hilft das nicht, holt euch [Hilfe](#hilfe-holen).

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
**`Der Dump der Docker-Installation ist nicht lesbar: …`**\
Prüft, ob auf Laufwerk `C:` noch 2 GB frei sind, und startet Docker Desktop neu. „Dump"
heißt die Kopie, die `jotti.exe` von euren Daten zieht.

**`Port … ist durch … belegt.`** oder **`Port … ist bereits belegt, …`**\
Ein anderes Programm benutzt eine Verbindung, die jotti braucht. Beendet das Programm,
das die Meldung nennt. Nennt sie keines, startet den Rechner neu. Mehr dazu in der
[Fehlersuche](fehlersuche.md#ein-port-ist-belegt).

**`Der Windows-Dienst jotti startet nicht: …`** oder **`jotti antwortet nicht`**\
Startet den Rechner und Docker Desktop neu und versucht den Umzug noch einmal.

**`jotti ist beim Start stehen geblieben: …`**\
Dahinter steht der Grund. Lest darin nach `die uebernommenen Daten weichen ab`: Dann hat
jotti gemerkt, dass die Kopie nicht genau stimmt, und sie verworfen. Versucht es einmal
neu. Kommt die Meldung wieder, holt euch [Hilfe](#hilfe-holen).

**`Die Uebernahme ist gescheitert. Eure Daten liegen unveraendert in Docker, und dort laeuft alles wie vorher.`**\
Den Grund nennt die Meldung darüber. Ihr könnt mit der alten Installation verkaufen und den
Umzug später wiederholen.

### Nach einem Abbruch

**`Eine Uebernahme aus Docker wurde unterbrochen. Sie wird zurueckgenommen ...`**\
Das Fenster wurde zu früh geschlossen, oder der Strom fiel aus. `jotti.exe` räumt auf und
bietet den Umzug noch einmal an. Ihr müsst nichts tun.

**`Die Docker-Installation startet nicht: …`**\
Startet Docker Desktop. `jotti.exe` bringt danach die alte Installation wieder zum Laufen.

**`die Docker-Installation wurde inzwischen mit jotti-stop.cmd beendet.`**\
Jemand hat die alte Installation während des Umzugs beendet. Eure Daten sind da. Zieht um
oder startet `jotti-start.exe`.

**`Die angefangene Uebernahme laesst sich nicht aufraeumen: …`**\
Die alte Installation läuft, ihr könnt damit verkaufen. Doppelklickt `jotti.exe` erst nach
dem Fest wieder.

**`Der Zustand von jotti ist nicht lesbar: …`**, **`Die Konsole laesst sich nicht sperren: …`**
oder **`jotti laesst sich nicht beenden: …`**\
Startet den Rechner neu.

**`Hinweis: Diese Meldung erscheint beim naechsten Mal noch einmal …`**\
Der Umzug hat geklappt. Ihr müsst nichts tun.

### Beim Sichern und Zurückspielen

**`… ist kein Ordner auf diesem Rechner`**\
Der Buchstabe des USB-Sticks stimmt nicht. Seht im Explorer nach und tippt ihn mit
Doppelpunkt und Schrägstrich, zum Beispiel `E:\`.

**`backup: …`** oder **`kopieren nach …`**\
Prüft, ob auf dem Stick und auf Laufwerk `C:` genug Platz ist. Nehmt sonst einen anderen
Stick.

**`… ist kein vollstaendiger Pfad einer .dump- oder .sql-Datei`**\
Kopiert den Pfad noch einmal mit „Als Pfad kopieren". Er beginnt mit dem Buchstaben des
Sticks.

**`… laesst sich nicht lesen: …`** oder **`… laesst sich nicht einspielen: …`**\
Die Datei auf dem Stick ist unvollständig oder beschädigt. Sichert auf dem alten Laptop
noch einmal. Steht dort `sie stammt aus einer neueren Version`, ladet auf dem neuen Laptop
die neueste `jotti.exe`.

**`Das Backup liess sich nicht einspielen. …`**\
Der neue Laptop hat wieder den Stand von vorher. Den Grund nennt die Meldung darüber.
Versucht es mit einer neuen Sicherung.

**`Das Zurueckspielen wurde unterbrochen, bevor es begann.`**\
Es ist nichts passiert. Tippt noch einmal `3`.

**`Ein angefangenes Einspielen von … ist noch offen.`**\
Tippt `1` und drückt Enter. jotti bringt das Zurückspielen dann zu Ende.

### Hilfe holen

Schreibt an <graef.nico@gmail.com> und hängt die Protokolle an. Wo sie liegen, steht in der
[Fehlersuche](fehlersuche.md#protokolle-verschicken). Ein Foto vom schwarzen Fenster
hilft auch.
