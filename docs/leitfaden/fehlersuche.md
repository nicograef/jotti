---
title: Fehlersuche
description: 'jotti lädt auf den Handys nicht oder das Internet fällt aus? So findet ihr die Ursache und verkauft in der Zwischenzeit weiter.'
---

> Dieser Abschnitt hilft, wenn die grüne Adresse der lokalen jotti-Kasse auf den
> Handys nicht lädt, obwohl die Kasse läuft. Die Status-Seite
> (`http://localhost:8484`) verlinkt direkt hierher, wenn sie das Problem erkennt.

## Grüne Adresse lädt nicht (DNS-Rebind-Schutz)

jotti holt für den lokalen Betrieb ein echtes Let's-Encrypt-Zertifikat. Es lautet
auf einen Namen, der eure private LAN-IP enthält (z. B.
`192-168-1-50.<id>.lokal.jotti.rocks` → `192.168.1.50`).

Das ist gewollt und sicher. Viele Router haben aber einen DNS-Rebind-Schutz. Er
stuft genau diese Kombination („öffentlicher Name zeigt auf eine private IP") als
möglichen Angriff ein und blockiert sie.

Die Antwort kommt dann im WLAN leer an, und das Handy kann die grüne Adresse nicht
öffnen.

DNS-Rebind-Schutz ist die wahrscheinliche Ursache, wenn die Fallback-Adresse
`https://<LAN-IP>` funktioniert, die grüne Adresse aber nicht. Dasselbe gilt, wenn
es „auf Handy A geht, auf Handy B aber nicht".

Bis die Ausnahme eingetragen ist, könnt ihr jederzeit mit der Fallback-Adresse
weiterarbeiten. Der Verkauf muss nicht warten.

Die im Standardweg genannte Router-Ausnahme behebt das: `lokal.jotti.rocks` einmalig
von der Prüfung ausnehmen. Danach funktioniert die grüne Adresse im gesamten
Vereins-WLAN.

Die Ausnahme erlaubt private IPs nur für diese eine Domain; der Rebind-Schutz für
alle anderen Domains bleibt aktiv.

## Router-Hinweise

**Fritz!Box** (häufigster Router im Vereinsumfeld):

1. `http://fritz.box` öffnen und anmelden.
2. Heimnetz → Netzwerk → Netzwerkeinstellungen → „Weitere Einstellungen" →
   Abschnitt „DNS-Rebind-Schutz" aufrufen.
3. Im Feld „Diese Domain(s) ausnehmen" genau `lokal.jotti.rocks` eintragen und mit
   „Übernehmen" speichern.

Falls die grüne Adresse danach weiterhin blockiert wird, zusätzlich den
vollständigen Hostnamen aus der Status-Seite eintragen.

Andere Router, gleiches Prinzip (`lokal.jotti.rocks` ausnehmen), andere
Bezeichnungen:

- **Pi-hole v6:** Settings → All settings → Miscellaneous → `misc.dnsmasq_lines`:
  `rebind-domain-ok=/lokal.jotti.rocks/`
- **dnsmasq:** in der Konfigurationsdatei `rebind-domain-ok=/lokal.jotti.rocks/`
- **OpenWrt (LuCI):** Network → DNS → Filter → Domain whitelist (bis 24.10:
  Network → DHCP and DNS → Filter) → `lokal.jotti.rocks`
- **Speedport (Telekom):** Netzwerk → DNS-Rebind-Schutz → Domain zur Liste
  hinzufügen → `lokal.jotti.rocks`

Nach jeder Änderung den DNS-Dienst des Routers neu laden bzw. neu starten. Hat euer
Router keinen Rebind-Schutz, blockiert er auch nichts, dann liegt die Ursache
woanders (siehe unten).

Nach einem vollständigen Router-Neustart (z. B. nach einem Stromausfall) gilt
für die Fritz!Box eine Besonderheit. Sie wendet die eingetragene Ausnahme erst an,
wenn der Router wieder Internet hat.

Ohne Internet bleibt die grüne Adresse so lange blockiert, obwohl die Ausnahme
eingetragen ist. Solange mit der [Fallback-Adresse](#fallback-adresse)
weiterarbeiten — der Verkauf muss nicht warten.

## Weitere Stolpersteine

Die grüne Adresse funktioniert nur, wenn das Handy die private LAN-IP des
Kassenrechners erreichen kann:

- **Vereins-WLAN, nicht Mobilfunk.** Der Name löst zwar auch im Mobilfunknetz auf,
  aber die private IP ist von außerhalb des WLAN nicht erreichbar. Das Handy muss im
  selben WLAN wie der Kassenrechner sein.
- **Kein Gastnetz.** Gastnetze isolieren ihre Geräte und blockieren sowohl die grüne
  als auch die Fallback-Adresse. Alle Handys ins normale Vereins-WLAN.
- **Privates DNS (DoH/DoT).** Handys mit aktiviertem privatem DNS fragen nicht den
  Router, sondern direkt einen Internet-DNS-Dienst. Dann greift die Router-Ausnahme
  nicht, und das einzelne Handy bleibt blockiert, während andere funktionieren.
  Abhilfe: privates DNS auf dem Handy vorübergehend auf „Automatisch"/„Aus" stellen
  oder die Fallback-Adresse verwenden.

## Fallback-Adresse

Die Fallback-Adresse `https://<LAN-IP>` funktioniert unabhängig vom
DNS-Rebind-Schutz und auch ohne Internet.

Sie zeigt beim ersten Zugriff pro Gerät eine einmalige Browserwarnung
(selbstsigniertes Zertifikat), die bestätigt werden muss. Danach ist der Verkauf
normal möglich.

## Internet oder TSE fällt aus

Weiterverkaufen ist erlaubt, ihr müsst den Verkauf nicht stoppen. jotti bucht
ganz normal weiter. Die in der Ausfallzeit gebuchten Vorgänge signiert es
automatisch nach, sobald die Verbindung zur TSE zurück ist.

Lehnt die TSE einen einzelnen Vorgang wiederholt ab, bleibt er unsigniert. Solange
die Kassensitzung nicht abgeschlossen ist, steht er unter „Läuft alles?" als
fehlgeschlagen.

Die Störung wird dabei automatisch dokumentiert; nachsignierte Belege tragen den
Vermerk „Nachsigniert am …".

Kurze Ausfälle heilen von selbst. Meldet „Finanzamt & TSE" unter „Läuft alles?"
weiter wartende oder fehlgeschlagene Vorgänge, behebt die Ursache unverzüglich.
Prüft Internet und Router (ggf. neu starten), eine Störung bei fiskaly und die TSE-Zugangsdaten.

## Nach einem Update startet jotti nicht mehr

Sehr selten passt nach einem Update das in der Datenbank gespeicherte Passwort
nicht mehr zum Installations-Schlüssel. Meist betrifft das Updates von einer sehr
alten Version.

jotti startet dann gar nicht mehr; der Starter bricht mit einer Fehlermeldung ab.
Eure Daten sind dabei nicht verloren. Es gibt zwei datenerhaltende Wege zurück:

1. **`jotti-repair.cmd`** doppelklicken und die Rückfrage `Fortfahren? (j/N)` mit
   `j` beantworten. Es gleicht das Datenbank-Passwort an den aktuellen
   Installations-Schlüssel an, ohne eure Daten zu verändern. Danach
   `jotti-start.exe` doppelklicken und einmal neu anmelden. Mehrfaches Ausführen
   schadet nicht.
2. Habt ihr noch die **`.env` aus der alten Installation**, kopiert ihr sie nach
   `C:\ProgramData\jotti\.env` und startet `jotti-start.exe` erneut. Dann verwendet
   jotti wieder den ursprünglichen Schlüssel.

## Admin-Passwort vergessen

Gibt es noch einen anderen Admin, setzt er das Passwort im Admin-Bereich unter
„Helfer & Zugänge" zurück. Kommt kein Admin mehr hinein, erzeugt ihr auf dem
Kassenrechner ein neues Einmalpasswort. jotti muss dazu laufen:

1. **`jotti-passwort.cmd`** im jotti-Ordner doppelklicken.
2. Den Benutzernamen eingeben. Gibt es nur einen aktiven Admin, reicht Enter.
3. Das Fenster zeigt Benutzername und Einmalpasswort. Auf der Anmeldeseite „Neues
   Passwort festlegen" wählen und beides eingeben.

Nutzt das Einmalpasswort, bevor ihr jotti neu startet. Sonst führt das Skript noch
einmal aus.

Das alte Passwort gilt danach nicht mehr, und alle Geräte dieses Admins sind
abgemeldet. Bestellungen, Zahlungen und Einstellungen bleiben unverändert.

Auf einem [eigenen Server](self-hosting.md#admin-passwort-vergessen) hilft ein
`make`-Befehl.
