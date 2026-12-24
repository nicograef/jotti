---
title: TSE einrichten (fiskaly)
description: 'So bindet ihr die gesetzlich vorgeschriebene TSE von fiskaly an: vom Konto über den Assistenten bis zum Wechsel von TEST zu LIVE.'
---

Die TSE (Technische Sicherheitseinrichtung) signiert jeden Kassenvorgang fälschungssicher. Das Gesetz schreibt sie zwingend vor. jotti nutzt die Cloud-TSE von fiskaly: Ihr bucht sie als Online-Dienst und gebt jotti die Zugangsschlüssel. Den Rest erledigt ein Assistent in jotti Schritt für Schritt.

> [!TIP]
> **Übt zuerst in TEST, auf einem anderen Rechner.** fiskaly bietet eine
> kostenlose Test-Umgebung. Installiert jotti zum Üben auf einem anderen Rechner
> als dem Kassenrechner und spielt dort Einrichtung und Verkauf einmal durch.
>
> Jeder Übungsverkauf bleibt für immer im Kassenjournal seiner Installation und
> in jedem Datenbank-Backup. Auf dem Kassenrechner, der auf LIVE geht, liegt
> deshalb kein Übungs-Kassentag.

## Schritt 1: fiskaly-Konto und API-Key

1. Auf [hub.fiskaly.com](https://hub.fiskaly.com) registrieren und das
   Konto bestätigen.
2. Im HUB einen API-Key erstellen. Ihr erhaltet zwei Werte: den **API-Key** (eine Art Benutzername) und das **API-Secret** (das Passwort, wird nur einmal angezeigt).
3. Beide Werte sicher notieren. Das Secret könnt ihr später nicht erneut einsehen, nur neu erzeugen.

Mehr ist im HUB nicht nötig. Die TSS (so heißt eure TSE im fiskaly-Konto) anlegen, initialisieren und den Client registrieren übernimmt jottis Assistent.

> [!NOTE]
> **API-Key und Secret sind geheim.** Sie gehören nicht in Chats, E-Mails oder
> öffentliche Dokumente.
>
> Ihr tragt sie nur einmal im Assistenten ein; jotti speichert sie in seiner
> Datenbank und zeigt sie nie wieder an. Schützt deshalb den Server und die
> Backups vor fremdem Zugriff.

## Schritt 2: Geführter Assistent in jotti

> [!WARNING]
> **Erst die TSE, dann der erste Verkauf.** jotti lässt euch auch ohne TSE
> verkaufen. Vorgänge, die ihr ohne eingerichtete TSE bucht, signiert jotti aber
> nie nach.

Einrichten, übernehmen, ändern oder leeren könnt ihr die TSE nur ohne offenen
Kassentag. Ist einer offen oder der Abschluss unterbrochen, führt zuerst den
Kassenabschluss durch.

1. Im Admin-Bereich „Finanzamt & TSE" öffnen, in der Schrittkarte „2 · TSE aktiv" auf „TSE einrichten" klicken.
2. API-Key und API-Secret eingeben und auf „fiskaly-Konto prüfen" klicken. Die Prüfung legt nichts an, sie liest nur. jotti zeigt danach die Umgebung an (TEST grau, LIVE rot) und listet die gefundenen TSS auf.

   ![Tragt API-Key und API-Secret ein und klickt auf „fiskaly-Konto prüfen".](bilder/tse-assistent.png)

3. Ist das Konto leer, bietet jotti „TSE einrichten" an. Dabei legt jotti eine neue TSS an, initialisiert sie und registriert diese Kasse als Client. In LIVE müsst ihr erst das Wort „LIVE" eintippen.
4. jotti zeigt danach genau einmal den **Admin-PUK** und die **Admin-PIN** an. Notiert beide sofort und verwahrt sie außerhalb von jotti (siehe unten). Erst nach dem Häkchen „Ich habe Admin-PUK und Admin-PIN sicher verwahrt" geht es weiter.
5. „Verbindung testen & abschließen" klicken. Steht „Verbindung bestätigt", ist die TSE einsatzbereit.

## Admin-PUK und Admin-PIN verwahren

fiskaly vergibt beim Anlegen einer TSS einen Admin-PUK, mit dem jotti eine
zufällige Admin-PIN setzt. Beide gehören zur TSS, nicht zu jotti.

Im normalen Kassenbetrieb braucht ihr sie nicht, denn jotti signiert über API-Key
und Secret. Ihr braucht sie aber für spätere Verwaltungsaufgaben, etwa wenn ihr
die TSS auf einer neuen Installation übernehmt.

So verwahrt ihr richtig:

- An einem sicheren, dauerhaften Ort, getrennt vom Server (Passwort-Manager des
  Vorstands, versiegelter Ausdruck im Vereinssafe).
- Nicht nur auf dem Gerät, das ihr für die Einrichtung benutzt habt.
- So, dass die Nachfolge im Vorstand sie wiederfindet.

> [!WARNING]
> **Verlust hat Folgen.** Ist nur die Admin-PIN verloren oder gesperrt, hilft der verwahrte Admin-PUK. jotti setzt die PIN darüber zurück (siehe [TSE-Sonderfälle](tse-sonderfaelle.md)). Sind PUK und PIN verloren, könnt ihr eine personalisierte TSS nur noch übernehmen, wenn sie für diese Kasse einsatzbereit ist. Der Admin-PUK ist deshalb euer wichtigstes Geheimnis.

## Von TEST zu LIVE wechseln (inkl. Kosten)

Für den Echtbetrieb richtet ihr auf dem Kassenrechner eine LIVE-TSS ein:

1. Im fiskaly-HUB einen API-Key für die LIVE-Umgebung erstellen. TEST- und
   LIVE-Schlüssel sind getrennt.
2. Im Assistenten diese LIVE-Zugangsdaten eingeben und prüfen. jotti zeigt jetzt
   die rote LIVE-Markierung.
3. Vor der Anlage das Wort „LIVE" eintippen und die Einrichtung wie in TEST
   durchlaufen.

> [!WARNING]
> **LIVE kostet und ist endgültig.** Eine LIVE-TSS verursacht laufende Kosten
> und kann nicht gelöscht, nur stillgelegt werden. Legt sie erst an, wenn ihr in
> den Echtbetrieb geht.

**Kosten:** fiskaly veröffentlicht für SIGN DE keine feste Preisliste. Holt für die Budgetplanung ein aktuelles Angebot direkt bei fiskaly ein und klärt dabei Mindestlaufzeit und Mindestabnahme. Größenordnung und Stand der Recherche: [Häufige Fragen](haeufige-fragen.md). Eine TSS genügt für eine jotti-Instanz.
