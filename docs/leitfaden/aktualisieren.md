---
title: Aktualisieren (Standardweg)
description: 'So bringt ihr jotti auf dem Windows-Rechner in drei Schritten auf die neueste Version. Eure Daten bleiben erhalten, und es gibt einen Weg zurück.'
---

Manchmal meldet der Starter beim Hochfahren „Neue Version verfügbar" mit einem
Download-Link. Dann bringt ihr jotti in drei Schritten auf den neuen Stand. Eure
Daten bleiben dabei erhalten.

> ⚠️ **Zuhause mit Internet aktualisieren, nicht auf dem Fest.** Wie beim
> Erststart lädt jotti dabei neue Programmteile herunter. Erledigt das Update in
> Ruhe vorab, nicht erst am Veranstaltungstag.

> ℹ️ **v0.20.0 ist die letzte Version mit Docker unter Windows.** Ab 1.0 ist jotti
> eine einzige Datei ohne Docker. Der Starter nennt dann statt des ZIP den Umzug und
> den Link zur Anleitung. Folgt in dem Fall der Anleitung, nicht den drei Schritten.

## In drei Schritten

1. **`jotti-stop.cmd`** doppelklicken, um das laufende jotti sauber zu beenden.
2. Das **neue Release-ZIP entpacken**. Der Ort ist egal: Es muss nicht derselbe
   Ordner wie vorher sein, ein frischer Ordner ist völlig in Ordnung.
3. **`jotti-start.exe`** im neuen Ordner doppelklicken und die UAC-Abfrage mit
   „Ja" bestätigen.

Den alten Programmordner erst löschen, wenn das nächste Fest gelaufen ist. Bis
dahin liegt darin die `jotti-start.exe` des vorherigen Release. Sie ist der Rückweg,
falls das Update Ärger macht (siehe [Der Weg zurück](#der-weg-zurück-wenn-das-update-schiefgeht)).

> ⛔ **Während eines Updates keine TSE-Einrichtung starten.** Die Einrichtung legt
> bei fiskaly eine TSE an: in LIVE eine kostenpflichtige, in TEST eine kostenlose.
> `jotti-stop.cmd` bricht sie mittendrin ab.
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
3. **Die drei Schritte von oben ausführen:** `jotti-stop.cmd`, neues ZIP
   entpacken, `jotti-start.exe`. In dieser Zeit erreicht kein Handy die Kasse.
4. **Warten, bis der Starter „jotti laeuft" meldet.** Erst dann ist der neue
   Stand wirklich da.
5. **Kurz warten, dann den [Rauchtest](#rauchtest-fünf-abläufe-vor-dem-weitermachen)
   machen.** Die Bedienoberfläche am Rechner lädt sich von selbst neu, sobald jotti
   wieder läuft. Rechnet mit einer halben Minute (siehe nächster Abschnitt).
6. **Erst danach dem Team Bescheid geben**, dass es weitergeht. Die Handys laden
   sich von selbst neu; nur beim Update von einer Version vor 0.17.3 nicht (siehe
   nächster Abschnitt).

## Danach: die Geräte laden sich von selbst neu

Handys und Rechner behalten die alte Bedienoberfläche im Speicher, bis die Seite
einmal neu geladen wird. **jotti erledigt das automatisch.**

Jedes geöffnete jotti fragt alle halbe Minute nach der Version auf dem Rechner,
ebenso beim Hervorholen eines weggelegten Handys. Weicht sie ab, lädt sich die
Seite selbst neu, im Browser wie in der als App installierten jotti.

**Ihr müsst das Neuladen also nicht ansagen**, und niemand muss eine App wegwischen.

> ⚠️ **Beim Update von einer Version vor 0.17.3 noch ein letztes Mal von Hand neu
> laden.** Das automatische Neuladen steckt in der Bedienoberfläche selbst.
>
> Eine Bedienoberfläche älter als 0.17.3, die auf den Geräten noch im Speicher
> liegt, kennt es nicht. Bei diesem Update erneuert sich deshalb kein Gerät von
> allein.
>
> Das gilt auch für den Rechner, an dem ihr gleich den Rauchtest macht. Ladet
> einmal überall von Hand neu:
>
> - **Handy im Browser:** die Seite von ganz oben nach unten ziehen.
> - **Rechner:** `Strg` + `F5`.
> - **Als App auf dem Startbildschirm installiert:** Dort gibt es weder Adresszeile
>   noch Neu-laden-Pfeil. Die App **ganz schließen** und aus der Übersicht der
>   laufenden Apps wegwischen, dann neu öffnen.
>
> Jedes Update, das von 0.17.3 oder neuer aus startet, erledigt jotti allein.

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

## Das Print-Relay beim Update

Das Print-Relay ist das Fenster, das die Bons an die Drucker schickt
(`jotti-relay.exe`). `jotti-stop.cmd` beendet es nicht, und jedes Release-ZIP
bringt eine eigene `jotti-relay.exe` mit.

Schließt beim Update erst das alte Relay-Fenster. Startet dann die
`jotti-relay.exe` aus dem neuen Ordner.

> ⚠️ **Nie zwei Relays gleichzeitig.** Laufen zwei Relays, druckt jedes jeden Bon
> — also alles doppelt.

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

Bestellungen, Benutzer, Produkte, der Installations-Schlüssel und das grüne
Zertifikat liegen nicht im Programmordner. Sie liegen geschützt außerhalb (in
Docker-Volumes und unter `C:\ProgramData\jotti`).

Egal wohin ihr das neue ZIP entpackt: jotti findet die Daten beim Start wieder.

**Automatisches Backup vor dem Update.** Erkennt der Starter eine neue Version,
sichert er die Datenbank automatisch, bevor er die Aktualisierung ausführt.

Diese Sicherung landet im geschützten Datenbereich und zusätzlich im Ordner
`C:\ProgramData\jotti\backups` (die letzten fünf werden vorgehalten).

Geht beim Update etwas schief, ist dieses Backup euer Rückweg. Wie ihr es
einspielt, steht unter [Der Weg zurück](#der-weg-zurück-wenn-das-update-schiefgeht).

> 🔁 **Nur vorwärts, kein Downgrade.** Spielt keine ältere Version über eine
> neuere Datenbank. Updates verändern die Datenbank; eine alte Version kann mit
> den neuen Daten nicht mehr starten.
>
> Der Starter verweigert einen solchen Rückschritt selbst. Nach einer
> Wiederherstellung steht die Datenbank selbst wieder auf dem alten Stand;
> verweigert der Starter trotzdem, siehe [Der Weg zurück](#der-weg-zurück-wenn-das-update-schiefgeht).

> ⛔ **Niemals `docker compose down -v` ausführen.** Das `-v` löscht alle
> Docker-Volumes und damit Daten, Installations-Schlüssel und Zertifikat
> unwiderruflich — auch ein Update bringt sie dann nicht zurück.
>
> Zum Beenden immer `jotti-stop.cmd` verwenden.

## Der Weg zurück, wenn das Update schiefgeht

Der Rückweg ist **nicht**, einfach das alte ZIP wieder auszupacken: die Daten
bleiben dabei auf dem neuen Stand. Updates verändern die Datenbank, und diese
Änderung wird nicht zurückgenommen.

Der Rückweg ist das automatische Backup von vor dem Update:

1. **`jotti-restore.cmd`** aus dem **neuen** Release-Ordner doppelklicken. Das
   Skript der alten Version scheitert, wenn das Update neue Tabellen angelegt hat.
2. Die Rückfrage **`Fortfahren? (j/N)`** mit **`j`** beantworten.
3. Das Skript startet die Datenbank, hält die Anwendung währenddessen an und
   spielt das neueste automatische Backup ein. Am Ende meldet es
   „Wiederherstellung abgeschlossen." — jotti läuft dann noch nicht.
4. **`jotti-start.exe`** des **vorherigen** Release doppelklicken — aus dem alten
   Programmordner, oder aus dem erneut geladenen ZIP
   (<https://github.com/nicograef/jotti/releases>). Nur der Starter gibt dem
   Reverse-Proxy die Netzwerk-Adresse des Rechners mit. Zur zurückgespielten
   Datenbank passt die Version von vor dem Update.

> ℹ️ **Verweigert der Starter den Start** („Diese Version … ist aelter als die
> zuletzt gestartete …"), lief die neue Version schon einmal vollständig.
>
> Nehmt dann `jotti-start.exe` aus dem **neuen** ZIP; es aktualisiert die
> zurückgespielte Datenbank wieder auf seinen Stand.

> ⚠️ **Alles seit dem Backup ist danach weg.** Das Backup entsteht unmittelbar
> vor dem Update. Aktualisiert ihr mitten im Fest, verliert ihr also jede
> Bestellung und jede Zahlung aus der Zeit nach dem Update.
>
> Nehmt diesen Weg nur, wenn jotti wirklich nicht mehr arbeitsfähig ist — und
> sagt vorher im Team an, was verloren geht.

## Wenn nach dem Update niemand mehr hineinkommt

Bricht der Starter nach dem Update mit einer Fehlermeldung ab, sind eure Daten
nicht verloren. Den Weg zurück beschreibt
[Nach einem Update startet jotti nicht mehr](fehlersuche.md#nach-einem-update-startet-jotti-nicht-mehr).
