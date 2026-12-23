---
title: TSE-Sonderfälle
description: 'Hilfe, wenn die TSE-Einrichtung hakt: nach einem Abbruch weitermachen, eine vorhandene TSS übernehmen oder die PIN mit der PUK zurücksetzen.'
---

Die folgenden Fälle braucht ihr nur, wenn etwas vom Normalfall abweicht.

**Vorhandene TSS übernehmen.** Findet jotti im Konto bereits eine TSS, bietet es
„TSE übernehmen" an, statt eine zweite anzulegen.

Das schützt vor versehentlicher Doppel-Anlage. Außerdem nimmt es ein abgebrochenes
Setup dort wieder auf, wo es stehen geblieben ist.

Ist die TSS bereits personalisiert und noch nicht einsatzbereit, fragt jotti nach
der verwahrten Admin-PIN. Nicht einsatzbereit heißt: nicht initialisiert oder
diese Kasse dort nicht angemeldet.

**Wiederaufnahme nach Abbruch.** Bricht die Einrichtung ab (Netzfehler, Browser
geschlossen), startet ihr den Assistenten einfach erneut. jotti erkennt den
tatsächlichen Zustand bei fiskaly und holt nur die fehlenden Schritte nach.

Scheitert ein Schritt, nachdem fiskaly die TSS angelegt hat, zeigt jotti Admin-PUK
und Admin-PIN trotzdem einmalig an. Notiert sie und klickt „TSE erneut prüfen".
jotti bietet die angelegte TSS dann zur Übernahme an.

Es entsteht keine zweite TSS. Nur ein seltener Fall ist anders: ein Abbruch genau
zwischen dem Setzen der Admin-PIN und der Ergebnis-Anzeige. Dann fragt die
Wiederaufnahme nach einer Admin-PIN, die euch nie angezeigt wurde.

In TEST hilft dann „Stattdessen neue TSE anlegen", in LIVE der fiskaly-Support.

**PIN per PUK zurücksetzen.** Verlangt jotti die Admin-PIN und habt ihr sie
nicht, bietet der Assistent „Ich habe den Admin-PUK" an. Dasselbe gilt, wenn
fiskaly die PIN nach fünf Fehlversuchen gesperrt hat.

Gebt dort den verwahrten Admin-PUK ein und klickt „PIN zurücksetzen und
übernehmen". jotti setzt eine neue Admin-PIN und schließt die Übernahme ab. Eine
neue, kostenpflichtige TSS entsteht dabei nicht.

Danach zeigt jotti die neue Admin-PIN einmalig an. Sofort notieren, die alte
Notiz ersetzen und das Häkchen „Ich habe die neue Admin-PIN sicher verwahrt."
setzen. Der Admin-PUK bleibt unverändert gültig.

Das funktioniert in TEST und LIVE. Sind PUK und PIN beide verloren, hilft nur
der fiskaly-Support.

**Test-Limit und Selbstreinigung.** Die Test-Umgebung erlaubt höchstens fünf aktive
TSE. Habt ihr beim Üben fünf erreicht, übernehmt eine vorhandene oder wartet die
automatische Bereinigung ab.

fiskaly löscht stillgelegte oder länger als 14 Tage ungenutzte Test-TSE
regelmäßig.

Liegt die PIN einer vorhandenen Test-TSE nicht mehr vor, gibt es nur in TEST einen
Ausweg. jotti bietet dort die Sekundäraktion „Stattdessen neue TSE anlegen" an.

In LIVE gibt es diesen Ausweg nicht; dort helfen der PUK-Reset, die verwahrte PIN
oder der fiskaly-Support.

<!-- Settled: this v0.14.0 block stays. -->

**TSE unter v0.14.0 eingerichtet?** jotti v0.14.0 hat beim Einrichten eine leere
TSE-Seriennummer gespeichert. Im DSFinV-K-Export bliebe dadurch das Pflichtfeld
`TSE_SERIAL` leer (die Exportprüfung meldet das als Verstoß).

Nach dem Update lauft ihr vor dem ersten DSFinV-K-Export einmal den
TSE-Assistenten erneut durch („TSE übernehmen", siehe oben). Dabei zieht jotti
die Seriennummer nach; es entsteht keine zweite TSS.

**Manuelle Konfiguration (Experten).** Habt ihr eine TSS samt Client bereits
außerhalb von jotti angelegt, geht ihr so vor:

1. Öffnet im Admin-Bereich „Finanzamt & TSE" den Assistenten über „TSE
   einrichten".
2. Klappt den Kasten „Manuelle Konfiguration (Experten)" auf und tragt API-Key,
   API-Secret, TSS-ID und Client-ID direkt ein. Alle vier sind Pflicht.
3. Speichert und klickt „Verbindung testen".

Der Client muss bei fiskaly mit der Kassen-Seriennummer aus jottis
Kassenidentität registriert sein, sonst meldet der Test einen Fehler.

Für einen neuen API-Schlüssel tragt ihr die neuen Werte ein und speichert; leert
die Felder dafür nicht. „Alle Felder leeren" entfernt die TSE ganz. Noch wartende
Vorgänge signiert jotti danach nie mehr.

Ändern und leeren könnt ihr die TSE nur ohne offene Kassensitzung (siehe
[TSE einrichten](tse-einrichten.md#schritt-2-geführter-assistent-in-jotti)).
