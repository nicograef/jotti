---
title: 'Kasse am Festtag: öffnen, zählen, abschließen'
description: 'So läuft die Kasse am Festtag: morgens den Anfangsbestand eingeben, Wechselgeld buchen, abends zählen und den Tagesabschluss erstellen.'
---

Am Veranstaltungstag arbeitet ihr mit einem Kassentag, in den Finanzamt-Unterlagen
Kassensitzung genannt. Er beginnt mit dem gezählten Anfangsbestand, hält alle
Verkäufe und Bargeldbewegungen zusammen und endet mit dem Tagesabschluss.

Die Servicekräfte nehmen währenddessen ganz normal auf ihren Handys Bestellungen
auf, geben aus und kassieren. Die folgenden Schritte macht ein Admin im
Admin-Bereich unter „Kassentag".

An der Theke läuft der Verkauf statt über Tische im Direktverkauf; wann welcher
Arbeitsmodus passt, steht unter [Welcher Modus passt?](betriebsarten.md).

## Vor dem ersten Verkauf: Kassentag eröffnen

Zählt das Wechselgeld in der Kasse und öffnet im Admin-Bereich unter „Kassentag"
den Tag über „Kassentag eröffnen". Tragt den gezählten Betrag als
Anfangsbestand ein.

![Tragt den Anfangsbestand ein und tippt auf „Kassentag eröffnen".](bilder/kasse-eroeffnen.png)

Vorher müssen die Vereinsdaten unter „Finanzamt & TSE" vollständig sein. Fehlt
etwas, lehnt jotti das Eröffnen ab.

Ohne offenen Kassentag nimmt jotti weder Bestellungen noch Zahlungen an, eröffnet ihn
also vor dem ersten Verkauf. Ab jetzt rechnet jotti alle Ein- und Auszahlungen gegen
diesen Startwert.

## Während des Fests: Wechselgeld und Entnahmen buchen

Braucht die Kasse zwischendurch mehr Wechselgeld oder nehmt ihr Bargeld heraus?
Dann bucht ihr das über die Buttons „Geld einlegen" und „Geld entnehmen":

- zusätzliches Wechselgeld als Einlage
- herausgenommenes Bargeld als Entnahme

So bleibt der erwartete Kassenbestand (Soll-Bestand) korrekt, und der
Kassensturz am Abend geht auf.

> [!TIP]
> **Trinkgeld gehört nicht in die Kasse.** jotti zeigt Trinkgeld beim Kassieren
> nur zur Info an und bucht es nicht. Landet es trotzdem in der Kassenlade, geht
> der Kassensturz am Abend nicht auf.

> [!TIP]
> **Kassenbeleg nach jedem Verkauf.** Ohne bewilligte Befreiung tippt die Servicekraft
> nach jedem Kassieren, Direktverkauf und jeder Pfandrückgabe auf „Kassenbeleg drucken".
>
> Nach einem Storno druckt sie den Stornobeleg über das Drucker-Symbol neben dem Storno.
> Den Beleg bietet sie dem Gast an (siehe [Belege und Steuersätze](belege-steuersaetze.md)).

## Nach dem Fest: Kasse abschließen

Zählt am Ende das gesamte Bargeld in der Kasse und öffnet unter „Kassentag" den
Bereich „Kasse abschließen". Tragt den gezählten Ist-Bestand ein.

Solange Tische offen sind, bleibt der Knopf gesperrt. jotti listet diese Tische auf;
ein Tipp führt direkt zum Tisch.

jotti zeigt vorab, ob Soll- und Ist-Bestand übereinstimmen. Dann erstellt jotti
Kassensturz und Tagesabschluss (Z-Bon) in einem Schritt. Eine Differenz ist kein
Fehler, sondern wird als Kassendifferenz festgehalten. Ab 20 € rät jotti, noch einmal
zu zählen.

![Tragt den gezählten Ist-Bestand ein, prüft die Differenz und tippt auf „Kasse endgültig abschließen…".](bilder/kasse-abschliessen.png)

Meldet jotti „Der Abschluss wartet", holt die TSE noch Signaturen nach. Wartet eine
Minute und schließt erneut ab. Steht dort „Abschluss unterbrochen", wiederholt den
Abschluss; es wird nichts doppelt gebucht.

Meldet jotti „Seit der Zählung wurde noch gebucht", kam ein Verkauf dazwischen. Zählt
das Bargeld neu und tragt den neuen Betrag ein.

Danach sichert ihr die Daten des Tages. Nach jedem Veranstaltungstag erzeugt ihr
den DSFinV-K-Export des abgeschlossenen Kassentags. Den legt ihr an zwei
getrennten Orten ab. Die Details stehen unter [Datenaufbewahrung](datenaufbewahrung.md).

## Mehrtägiges Fest

Jeder Festtag bekommt einen eigenen Kassentag. Am Abend schließt ihr die Kasse
wie oben ab, am nächsten Morgen eröffnet ihr einen neuen.

Vor dem Abschluss müssen alle Tische kassiert oder storniert sein. Offene Beträge
lassen sich nicht in den nächsten Tag mitnehmen.

War der Kassenrechner über Nacht aus, doppelklickt ihr am Morgen `jotti.exe`, tippt `1`
und drückt Enter. Zählt das Wechselgeld neu und tragt es beim Eröffnen als
Anfangsbestand ein.

Eine Anmeldung gilt 24 Stunden. An jedem Festtag melden sich die Helfer einmal neu an.
Produkte, Tische und Benutzer bleiben über alle Tage erhalten.
