---
title: Aktualisieren (Standardweg)
description: 'So bringt ihr jotti auf dem Windows-Rechner per Doppelklick auf die neueste Version. Eure Daten bleiben erhalten, und es gibt einen Weg zurück.'
---

Gibt es eine neue Version, zeigt das schwarze Fenster nach dem Start
`Neue Version … verfuegbar` und einen Link. Dann bringt ihr jotti in vier Schritten auf den
neuen Stand. Eure Daten bleiben dabei erhalten.

> [!WARNING]
> **Zuhause aktualisieren, nicht auf dem Fest.** Zum Herunterladen braucht ihr Internet,
> und die Kasse steht währenddessen kurz still.

Läuft jotti bei euch noch mit Docker, folgt dem [Umzug von Docker zu jotti.exe](umzug.md).

## In vier Schritten

1. **Herunterladen.** Ladet die neue
   [jotti.exe](https://github.com/nicograef/jotti/releases/latest/download/jotti.exe).
   Heißt sie im Ordner „Downloads" etwa `jotti (1).exe`, ist das in Ordnung.
2. **Doppelklicken.** Bestätigt die beiden Hinweise von Windows wie bei der
   [Installation](installation.md#installieren-per-doppelklick). Ihr müsst jotti vorher
   nicht beenden.
3. **Zustimmen.** jotti fragt, ob es aktualisieren soll. Tippt `j` und drückt Enter.
4. **Warten.** Fertig ist das Update mit der Zeile `jotti ist jetzt auf Version …`.

Scheitert das Update, stellt jotti die vorige Version mit allen Daten selbst wieder her.

> [!CAUTION]
> **Während eines Updates keine TSE-Einrichtung starten.** Die Einrichtung legt
> bei fiskaly eine TSE an: in LIVE eine kostenpflichtige, in TEST eine kostenlose.
> Das Update bricht sie mittendrin ab.
>
> Meist setzt der Assistent danach dort fort, wo er stand. In einem schmalen
> Zeitfenster fragt er aber nach einer Admin-PIN, die euch nie angezeigt wurde
> (siehe [TSE-Sonderfälle](tse-sonderfaelle.md)).
>
> Richtet die TSE also vor dem Update ein oder danach, nie währenddessen. Läuft
> der Assistent gerade, wartet mit dem Update, bis „Verbindung bestätigt" steht.

## Reihenfolge, wenn ihr mitten im Fest aktualisieren müsst

Aktualisiert nach Möglichkeit zuhause (siehe Kasten oben). Muss es doch während
des laufenden Betriebs sein, haltet euch an diese Reihenfolge.

1. **Ansagen, bevor ihr etwas anfasst.** „Zwei Minuten Pause, bitte keine neue
   Bestellung anfangen." Wer gerade tippt, schickt die Bestellung vorher ab. Wer
   gerade kassiert, macht das fertig.
2. **Der Kassentag bleibt offen.** Für ein Update braucht es keinen
   Tagesabschluss. Er liegt in der Datenbank und übersteht das Update
   unverändert.
3. **Die vier Schritte von oben ausführen.** Ladet die neue Datei schon vor der Pause
   herunter. Während des Updates erreicht kein Handy die Kasse.
4. **Warten auf die Zeile `jotti ist jetzt auf Version …`.** Erst dann ist der neue
   Stand wirklich da.
5. **Kurz warten, dann den [Rauchtest](#rauchtest-fünf-abläufe-vor-dem-weitermachen)
   machen.** Die Bedienoberfläche am Rechner lädt sich von selbst neu, sobald jotti
   wieder läuft. Rechnet mit einer halben Minute (siehe nächster Abschnitt).
6. **Erst danach dem Team Bescheid geben**, dass es weitergeht. Die Handys laden
   sich von selbst neu.

## Danach: die Geräte laden sich von selbst neu

Handys und Rechner behalten die alte Bedienoberfläche im Speicher, bis die Seite
einmal neu geladen wird. **jotti erledigt das automatisch.**

Jedes geöffnete jotti fragt alle halbe Minute nach der Version auf dem Rechner,
ebenso beim Hervorholen eines weggelegten Handys. Weicht sie ab, lädt sich die
Seite selbst neu, im Browser wie in der als App installierten jotti.

**Ihr müsst das Neuladen also nicht ansagen**, und niemand muss eine App wegwischen.

**Wer gerade mitten in etwas steckt, verliert nichts.** Solange ein angefangener
Vorgang offen ist, wartet das Neuladen. Offen ist ein Vorgang bei:

- einem gefüllten Bestellkorb,
- einer getroffenen Auswahl beim Kassieren oder Stornieren,
- einem halb ausgefüllten Formular.

Statt neu zu laden, zeigt das Gerät dann ein farbiges Band mit diesem Text:

> Der Server läuft mit einer anderen Version als diese Seite. Bitte den laufenden
> Vorgang abschließen oder verwerfen — danach lädt sich die Seite von selbst neu.

Mit „Server" ist der Windows-Rechner gemeint, auf dem jotti läuft. Der offene
Vorgang muss also weg, und zwar wirklich weg. Dafür gibt es drei Wege:

- die angefangene Bestellung abschicken,
- das Kassieren zu Ende führen,
- die gewählten Mengen mit den Minus-Knöpfen wieder auf null stellen.

Steht dort „Letzter Versuch ohne Antwort. Erst nochmal tippen.", sind die Mengen
gesperrt. Tippt dann noch einmal auf den Knopf zum Buchen; jotti bucht nicht doppelt.

**Beim Bestellen und Kassieren genügt „Abbrechen" nicht.** Das blendet nur die
Eingabe aus; der Korb bleibt gefüllt und das Band steht weiter. Nur nach
„Alles kassieren" hebt „Abbrechen" auch die Auswahl auf.

Bedienen lässt sich in der Zwischenzeit alles wie gewohnt. Wegklicken lässt sich
das Band nicht — es verschwindet von selbst.

**Der Ausnahmefall: „Jetzt neu laden".** Steht auf dem Band stattdessen dieser
Text, und daneben eine Schaltfläche, ist das automatische Neuladen nicht
durchgekommen:

> Der Server läuft mit einer anderen Version als diese Seite. Das automatische
> Neuladen hat nicht geklappt — bitte von Hand neu laden.

Dann genügt ein Antippen von **„Jetzt neu laden"**. Das kommt selten vor; ansagen
müsst ihr dafür nichts. Kommt das Band danach noch einmal, wartet einen Moment und
tippt erneut.

## Rauchtest: fünf Abläufe vor dem Weitermachen

Bevor der Betrieb wieder anläuft, einmal komplett durchspielen. Dauert zwei
Minuten und deckt alles ab, worauf sich das Fest verlässt:

- [ ] An einem Tisch eine **Bestellung aufnehmen**
- [ ] Denselben Tisch **kassieren**
- [ ] Aus dem Vorgang eine Position **stornieren** (geht nur mit der Rolle
      Serviceleitung oder als Admin)
- [ ] Einen **Direktverkauf** buchen (im Service-Bereich über das Benutzermenü
      oben rechts „Zu Direktverkauf wechseln", siehe
      [Modus wechseln](betriebsarten.md#modus-wechseln))
- [ ] Im Admin-Bereich **„Übersicht"** öffnen und prüfen, dass die Stornierung
      dort einer Servicekraft **zugeordnet** ist. Im Block „Team" trägt die
      Servicekraft, die kassiert hatte, die rote Markierung „1 Storno". In der
      Storno-Zeile darunter steht „Betroffen: " und dahinter ihr Name mit der
      Anzahl. „Details" klappt den einzelnen Eintrag auf.

Fällt einer der fünf Punkte durch, macht **nicht** weiter, sondern schaut in
[Fehlersuche](fehlersuche.md); der Weg zurück steht weiter unten.

## Warum eure Daten erhalten bleiben

Bestellungen, Benutzer, Produkte und das grüne Zertifikat liegen nicht in der Datei
`jotti.exe`. Sie liegen im Ordner `C:\ProgramData\jotti`, und den lässt das Update stehen.

**Automatisches Backup vor dem Update.** Bevor die neue Version die Daten anfasst, sichert
jotti sie in den Ordner `C:\ProgramData\jotti\backups`. Dort bleiben die letzten fünf
Backups liegen.

Der Name nennt Datum, Uhrzeit und die Version von vor dem Update, zum Beispiel
`jotti-20270612-181500-v1.0.0.dump`.

> [!NOTE]
> **Nur vorwärts.** Eine ältere `jotti.exe` startet nicht mit neueren Daten. Sie meldet
> dann `Start verweigert:` und nennt den Link zur neuen Version. Zurück führt nur ein
> Backup.

## Ein Backup zurückspielen

So holt ihr einen älteren Stand zurück, etwa wenn die neue Version bei euch Ärger macht.
Derselbe Weg bringt eure Daten auf einen neuen Rechner.

> [!WARNING]
> **Alles seit dem Backup fehlt danach in der Kasse.** Aktualisiert ihr mitten im Fest und
> geht zurück, fehlt jede Bestellung und jede Zahlung aus der Zeit nach dem Update.
>
> Nehmt diesen Weg nur, wenn jotti wirklich nicht mehr arbeitsfähig ist. Sagt vorher im
> Team an, was fehlen wird.

1. Doppelklickt `jotti.exe`. Fragt sie nach einem Update, tippt `n` und drückt Enter. Ein
   neueres Backup oder eine `.sql`-Datei aktualisiert jotti trotzdem; das steht im Fenster,
   bevor es fragt.
2. Tippt `3` und drückt Enter. Das ist der Menüpunkt `Backup zurueckspielen`.
3. jotti zeigt die Backups auf diesem Rechner, das neueste mit der Nummer 1. Tippt die
   Nummer und drückt Enter. Liegt das Backup auf einem USB-Stick, gebt stattdessen den
   Pfad der Datei ein (siehe [unten](#vom-usb-stick-auf-einen-neuen-rechner)).
4. jotti nennt das Backup und die Version, mit der es danach läuft. Tippt `j` und drückt
   Enter.
5. Wartet auf die Zeile `Das Backup ist zurueckgespielt.`

Nach einem Update liegt die vorige Version noch auf dem Rechner. Ein Backup von vor dem
Update bringt sie deshalb wieder mit.

Die abgelöste Datenbank löscht jotti nicht. Sie bleibt im Ordner `C:\ProgramData\jotti`
liegen, ihr Name beginnt mit `pgdata-verworfen-`.

### Vom USB-Stick auf einen neuen Rechner

1. [Installiert](installation.md#installieren-per-doppelklick) jotti auf dem neuen Rechner.
   Das Passwort für `admin` braucht ihr nicht festzulegen, denn eure Zugänge stehen im
   Backup.
2. Öffnet den USB-Stick im Explorer. Klickt das Backup mit der rechten Maustaste an und
   wählt „Als Pfad kopieren". Fehlt der Eintrag, haltet beim Rechtsklick die
   Umschalttaste gedrückt.
3. Tippt im schwarzen Fenster `3` und drückt Enter.
4. Fügt den Pfad mit `Strg` + `V` ein, drückt Enter und bestätigt mit `j`.
5. Scannt mit den Handys den QR-Code auf der Status-Seite. Fehlt er noch, wartet einige Minuten. Der neue Rechner hat eine
   eigene Adresse, die Passwörter bleiben.

Startet jotti auf dem alten Rechner danach nicht mehr. Sonst entstehen zwei Kassen mit
derselben Seriennummer und derselben TSE.

## Wenn das Update nicht klappt

Meldet jotti `Das Update auf … ist gescheitert.`, läuft die vorige Version wieder, mit
allen Daten. Ihr könnt weiter verkaufen und das Update später noch einmal versuchen.

Startet auch die vorige Version nicht, hilft die
[Fehlersuche](fehlersuche.md#nach-einem-update-startet-jotti-nicht-mehr).
