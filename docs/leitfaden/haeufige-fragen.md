---
title: Häufige Fragen
description: 'Antworten für euer Fest mit jotti: Was kostet der Betrieb, was passiert ohne Internet, wozu braucht ihr einen Bondrucker?'
---

**Brauchen wir beim Fest Internet?** Ja, durch die TSE braucht jotti eine Internetverbindung. Fällt sie kurzzeitig aus, läuft der Verkauf trotzdem weiter (siehe nächste Frage).

Ohne Internet kann auch die grüne Adresse ausfallen. Die Handys arbeiten dann
über die [Fallback-Adresse](fehlersuche.md#fallback-adresse) weiter.

**Was, wenn das Internet oder die TSE ausfällt?** Weiterverkaufen ist erlaubt.
jotti bucht normal weiter und signiert die Vorgänge nach, sobald die Verbindung
zurück ist. Die Ursache behebt ihr selbst, siehe [Fehlersuche](fehlersuche.md#internet-oder-tse-fällt-aus).

**Was, wenn die grüne Adresse nicht lädt?** Mit der Fallback-Adresse weiterarbeiten
und die [Fehlersuche](fehlersuche.md) durchgehen. Der Verkauf muss nie warten.

**Was, wenn das WLAN am Fest schwach ist?** Jedes Handy braucht WLAN-Verbindung
zum Kassenrechner. Ohne sie bucht es nichts; einen Offline-Modus gibt es nicht.

Meldet jotti beim Buchen „Keine Verbindung zur Kasse" oder „Keine Antwort von der
Kasse", tippt noch einmal auf denselben Knopf. jotti bucht dabei nicht doppelt, auch
nicht beim Kassieren.

Bis der Versuch geklärt ist, lassen sich die Mengen nicht ändern. Dort steht dann
„Letzter Versuch ohne Antwort. Erst nochmal tippen."

Reicht das WLAN nicht über das ganze Gelände, erreichen die Handys jotti auch
über Mobilfunk. Das geht nur mit eigenem Server (siehe [Self-Hosting](self-hosting.md)).

**Was passiert bei einem Stromausfall?** Der Kassenrechner geht aus, eure Daten
bleiben erhalten. Der Kassentag bleibt offen, ihr macht danach einfach weiter.

Kommt der Strom zurück, doppelklickt ihr `jotti.exe`, tippt `1` und drückt Enter. Die
Status-Seite zeigt danach die dann gültige Adresse.

Eine noch nicht abgeschickte Bestellung bleibt bis zu 12 Stunden im Korb, auch wenn
die Seite neu lädt. Nur schließen dürft ihr die Seite nicht. Schickt die Bestellung
ab, sobald jotti wieder läuft.

Eine USV für den Kassenrechner und den Router überbrückt kurze Ausfälle. Der
Router kann notfalls auch an einer Powerbank hängen. Für einen Stundenbetrieb
reicht das nicht.

**Brauchen wir wirklich eine TSE, obwohl wir gemeinnützig sind?** Ja. Die
Kassenpflichten gelten unabhängig von der Gemeinnützigkeit, sobald ihr Speisen oder
Getränke gegen Geld verkauft.

**Dürfen Vereine aus Österreich oder der Schweiz jotti nutzen?** Ja, die Nutzung
ist erlaubt. jotti setzt aber nur das deutsche Kassenrecht um, mit einer deutschen
Cloud-TSE.

Für die österreichische Registrierkassenpflicht (RKSV) und die Schweiz gibt es
keine Anbindung. jotti rechnet in Euro und nur mit den deutschen Steuersätzen.
Ob jotti das dort geltende Recht erfüllt, prüft ihr selbst.

**Wie viele Handys können gleichzeitig mitmachen?** Jede Servicekraft nutzt ihr
eigenes Handy (BYOD). jotti ist für Teams bis 30 Helfer ausgelegt — die übliche
Größe bei einem Vereinsfest.

Jeder Tisch bucht für sich, viele Handys bremsen sich also nicht gegenseitig.

Die TSE signiert die Vorgänge der Reihe nach, rund 0,3 Sekunden je Vorgang. Bei
Andrang wartet ein Kassenbeleg deshalb einige Sekunden. Bestellen und Kassieren
laufen ohne Pause weiter.

**Was passiert mit Trinkgeld?** jotti bucht es nicht; es gehört nicht in die
Kassenlade (siehe [Der Veranstaltungstag](veranstaltungstag.md)). Trinkgeld direkt
an die Servicekraft ist in der Regel steuerfrei.

**Wie erfassen wir den Verzehr unserer Helfer?** Über einen eigenen Tisch pro
Helfer. Bestellungen laufen normal darüber, am Abend kassiert ihr diese Tische.

Storniert sie nicht: Eine Stornierung erklärt ausgegebene Ware zur Fehlbuchung.
Storniert nur echte Fehlbuchungen. Bekommen Helfer Essen und Getränke gratis,
klärt die Erfassung mit eurem Steuerberater.

**Gibt es eine Demo oder ein Testsystem?** Eine Demo zum Durchklicken
gibt es nicht. Probiert jotti zuhause auf einem anderen Rechner als dem späteren
Kassenrechner aus.

Die TSE richtet ihr dafür in der kostenlosen TEST-Umgebung von fiskaly ein (siehe
nächste Frage).

**Können wir die TSE erst testen?** Ja, in der kostenlosen TEST-Umgebung von
fiskaly auf dieser Übungsinstallation. Warum der Kassenrechner keine Übungsverkäufe
enthalten darf, steht unter [TSE einrichten](tse-einrichten.md).

**Brauchen wir einen Bondrucker?** Ja. Auch eine bewilligte Befreiung von der
Aushändigung (siehe [Belege und Steuersätze](belege-steuersaetze.md)) erspart nur
das ungefragte Aushändigen. Verlangt ein Gast einen Bon, müsst ihr ihn drucken können.

Einen Bon per E-Mail gibt es nicht; das ist bewusst kein Ziel von jotti
(siehe [Nicht-Ziele](../anforderungen.md#nicht-ziele)). Passende Drucker nennt
[Bondruck einrichten](installation.md#bondruck-einrichten).

**Wo stehen die Anmeldedaten für den ersten Login?** Auf der Status-Seite, die sich nach
der Installation öffnet. Ein Klick auf „jotti einrichten" trägt sie gleich ein (siehe
[Erster Login](installation.md#erster-login)).

**Warum warnt Windows vor jotti.exe?** Die Datei hat keine kostenpflichtige Signatur,
deshalb kennt Windows den Herausgeber nicht. Was ihr dann anklickt, steht unter
[Installation und Start](installation.md#warum-windows-warnt).

**Startet jotti mit dem Rechner?** Nein. Nach dem Hochfahren doppelklickt ihr `jotti.exe`,
tippt `1` und drückt Enter. Danach läuft jotti im Hintergrund, bis ihr es beendet oder den
Rechner herunterfahrt.

**Wo bekommen wir Zugangsdaten, Freigabecode oder Lizenzschlüssel?** Nirgends,
jotti braucht nichts davon. Die Nutzungsvereinbarung schließt ihr mit einer
einzigen E-Mail ab (siehe [Nutzungsbedingungen](../../TERMS.md)).

Danach dürft ihr sofort installieren; auf eine Antwort müsst ihr nicht warten.
jotti läuft auf eurem Rechner, ein Konto braucht ihr nur bei fiskaly für die TSE.

Antwortet der Autor doch, landet die E-Mail manchmal im Spam-Ordner. Schaut dort
nach, wenn ihr eine Antwort erwartet.

**Wir nutzen jotti unter Windows noch mit Docker. Müssen wir etwas tun?** Zieht in Ruhe vor
dem nächsten Fest um: `jotti.exe` übernimmt Daten, Zugänge und Adresse. Die Anleitung steht
unter [Umzug von Docker zu jotti.exe](umzug.md).

[Version 0.20.0](https://github.com/nicograef/jotti/releases/tag/v0.20.0) ist die letzte mit
Docker unter Windows. Der Betrieb auf einem eigenen Server bleibt bei Docker.

**Welche Rechtsform gibt eine Ortsgruppe eines Verbands an?** Wählt im Formular
„Untergliederung eines eingetragenen Verbands". Eine eigene Eintragung braucht die
Ortsgruppe nicht (siehe [Nutzungsbedingungen § 2](../../TERMS.md)).

Die Ortsgruppe schließt die Vereinbarung im eigenen Namen. Als Namen nennt ihr
Ortsgruppe und Verband, etwa: Ortsgruppe Musterhausen im Landesverband Musterland e.V.

**Darf ein Partnerverein unsere Installation mitnutzen?** Nein. Jeder Verein schließt
seine eigene Nutzungsvereinbarung und betreibt eine eigene Installation.

Jeder Beleg, der Z-Bon und der Export für das Finanzamt tragen Namen und Steuernummer
genau eines Betreibers. Verkäufe eines anderen Vereins stünden sonst unter eurem Namen.

**Wie läuft ein mehrtägiges Fest?** Jeder Festtag bekommt einen eigenen
Kassentag. Den Ablauf beschreibt [Mehrtägiges Fest](veranstaltungstag.md#mehrtägiges-fest).

**Was kostet der Betrieb?** jotti ist für euch kostenlos. Laufende Kosten entstehen
nur für die Cloud-TSE von fiskaly und, beim Experten-Weg, für den VPS
(ca. 10 €/Monat). Der Standardweg kommt ohne Servermiete aus.

fiskaly veröffentlicht für die TSE keinen Preis. Ein Wiederverkäufer (HKSoftware)
nennt rund 13 €/Monat oder 143 €/Jahr netto je Kasse. Er bündelt die TSE mit
eigener Kassensoftware; der Preis ist nur eine Orientierung.

Den Vertrag schließt ihr direkt mit fiskaly; holt dort ein Angebot ein.
Mindestlaufzeit und Mindestabnahme nennt fiskaly nicht öffentlich; ein Verein
berichtet von beidem — fragt vor Vertragsschluss danach.

Stand der Recherche: 07.09.2026.
