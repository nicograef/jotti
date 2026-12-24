---
title: Fehlersuche
description: 'jotti lädt auf den Handys nicht oder das Internet fällt aus? So findet ihr die Ursache und verkauft in der Zwischenzeit weiter.'
---

> Dieser Abschnitt hilft, wenn die grüne Adresse der lokalen jotti-Kasse auf den
> Handys nicht lädt, obwohl die Kasse läuft. Die Status-Seite
> (`http://localhost:8484`) verlinkt direkt hierher, wenn sie das Problem erkennt.
>
> Startet jotti am Kassenrechner gar nicht, lest bei
> [jotti.exe startet nicht](#jottiexe-startet-nicht) weiter.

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
der Kassentag nicht abgeschlossen ist, steht er unter „Läuft alles?" als
fehlgeschlagen.

Die Störung wird dabei automatisch dokumentiert; nachsignierte Belege tragen den
Vermerk „Nachsigniert am …".

Kurze Ausfälle heilen von selbst. Meldet „Finanzamt & TSE" unter „Läuft alles?"
weiter wartende oder fehlgeschlagene Vorgänge, behebt die Ursache unverzüglich.
Prüft Internet und Router (ggf. neu starten), eine Störung bei fiskaly und die TSE-Zugangsdaten.

## Kein Handy erreicht die Kasse

Lädt auf keinem Handy eine der beiden Adressen, geht diese Liste durch:

1. Zeigt die Status-Seite `http://localhost:8484` am Kassenrechner etwas an? Wenn nicht,
   läuft jotti nicht. Doppelklickt `jotti.exe`, tippt `1` und drückt Enter.
2. Sind Handys und Kassenrechner im selben WLAN, nicht im Gastnetz?
3. Sperrt die Firewall den Zugang? Die Firewall ist der Teil von Windows, der Zugriffe
   von anderen Geräten abweist.

`jotti.exe` trägt die Freigabe beim Einrichten selbst ein. Klappt das nicht, erscheint
`WARNUNG: Firewall-Regel konnte nicht automatisch gesetzt werden`. Dann legt ihr sie von
Hand an:

1. Sucht über die Windows-Suche nach „Eingabeaufforderung". Klickt den Treffer mit der
   rechten Maustaste an und wählt „Als Administrator ausführen".
2. Kopiert diese Zeile hinein und drückt Enter:

   ```bat
   netsh advfirewall firewall add rule name=jotti-einzeldatei dir=in action=allow protocol=TCP localport=80,443 remoteip=localsubnet profile=any
   ```

Die Freigabe gilt nur für Geräte in eurem WLAN. Habt ihr ein eigenes
Virenschutzprogramm mit Firewall, gebt dort `jotti.exe` frei.

> [!CAUTION]
> **jotti niemals ins Internet öffnen.** Richtet im Router keine Port-Weiterleitung auf den
> Kassenrechner ein.

## jotti.exe startet nicht

Ihr doppelklickt `jotti.exe`, und es öffnet sich kein schwarzes Fenster? Zeigt Windows den
blauen Hinweis „Der Computer wurde durch Windows geschützt", klickt auf „Weitere
Informationen" und „Trotzdem ausführen".

Meldet Windows dagegen, dass es die App blockiert hat, ist wahrscheinlich Smart App
Control eingeschaltet. Diese Funktion von Windows 11 sperrt Programme, die Microsoft nicht
kennt und die keine Signatur haben. Auch `jotti.exe` hat keine
([Warum Windows warnt](installation.md#warum-windows-warnt)).

**So seht ihr nach:**

1. Öffnet über die Windows-Suche die App „Windows-Sicherheit".
2. Klickt auf „App- & Browsersteuerung".
3. Öffnet dort die Einstellungen für Smart App Control. Auf manchen Rechnern heißt die
   Funktion „Intelligente App-Steuerung".

Steht der Schalter auf „Aus", ist Smart App Control nicht die Ursache. Seht dann beim
[Virenschutz](#der-virenschutz-hat-jottiexe-entfernt) nach.

**Was das Ausschalten bedeutet:** Windows sperrt dann auch andere unbekannte Programme
nicht mehr von vornherein. Der Virenschutz und der blaue Hinweis bleiben. Ist euch das
nicht recht, nehmt einen anderen Rechner als Kasse.

**So schaltet ihr es aus und wieder ein:**

1. Installiert zuerst alle Windows-Updates. Ein älteres Windows 11 lässt das
   Wiedereinschalten nur nach einer Neuinstallation zu.
2. Stellt den Schalter auf „Aus" und doppelklickt `jotti.exe` noch einmal.
3. Lasst Smart App Control aus, solange der Rechner eure Kasse ist. Sonst sperrt Windows
   jotti beim nächsten Start.
4. Braucht ihr jotti dort nicht mehr, stellt den Schalter wieder auf „Ein".

Fehlt der Schalter oder ist er grau, verwaltet vielleicht eine Firma oder Schule den
Rechner. Fragt dort nach.

## Der Virenschutz hat jotti.exe entfernt

Verschwindet `jotti.exe` nach dem Herunterladen, hat ein Virenschutz sie weggesperrt. Bei
unbekannten Programmen kommt das vor, auch wenn sie harmlos sind.

1. Öffnet „Windows-Sicherheit" und dort „Viren- & Bedrohungsschutz".
2. Klickt auf „Schutzverlauf". Steht `jotti.exe` nicht in der Liste, war es ein anderes
   Virenschutzprogramm. Seht dann dort nach.
3. Klickt den Eintrag an und wählt unter „Aktionen" das Wiederherstellen.
4. Vergleicht die [Prüfsumme](installation.md#warum-windows-warnt), bevor ihr die Datei
   startet. Stimmt sie nicht, löscht die Datei.

Schreibt uns danach an <graef.nico@gmail.com>, welches Programm die Datei gesperrt hat.

## Die Visual-C++-Laufzeit fehlt

Beginnt die Meldung mit `Visual-C++-Laufzeit fehlt:`, fehlt ein Paket von Microsoft, das die
Datenbank braucht. Verbindet den Rechner mit dem Internet und doppelklickt `jotti.exe` noch
einmal.

Ohne Internet hilft ein USB-Stick (siehe
[Das Paket von Microsoft](installation.md#das-paket-von-microsoft)). Meldet jotti
`ist nicht gueltig von Microsoft signiert`, ist die Datei beschädigt. Löscht
`VC_redist.x64.exe` und ladet sie neu.

## Ein Port ist belegt

Ein Port ist eine nummerierte Tür, durch die ein Programm Verbindungen annimmt. jotti
braucht einige davon für sich allein. Benutzt schon ein anderes Programm eine, nennt die
Meldung die Nummer und meist auch das Programm:

- **`Port 80 ist durch 'com.docker.backend.exe' … belegt.`** (oder `Port 443`): Die alte
  jotti-Installation mit Docker läuft noch. Beendet Docker Desktop.
- **`Port 80 ist durch einen Windows-Dienst belegt`**: Sucht in der Windows-Suche nach
  „Dienste". Klickt dort den „WWW-Publishingdienst" mit der rechten Maustaste an und
  beendet ihn.
- **`Port … ist durch '…' … belegt.`**: Beendet das genannte Programm. Häufig sind es
  VMware oder Skype.
- **`Port … ist bereits belegt, der Verursacher konnte nicht ermittelt werden`**: Startet
  den Rechner neu.

Doppelklickt danach `jotti.exe`, tippt `1` und drückt Enter.

## Protokolle verschicken

jotti schreibt auf, was es tut. Findet ihr einen Fehler nicht selbst, helfen uns diese
Protokolle:

1. Drückt `Windows` + `R`, tippt `C:\ProgramData\jotti` und drückt Enter. Fragt Windows nach
   einer Berechtigung, klickt auf „Fortsetzen".
2. Kopiert den Ordner `logs` auf den Desktop. Nehmt nur diesen Ordner, denn die anderen
   enthalten eure Buchungen und Zugänge.
3. Klickt die Kopie mit der rechten Maustaste an und packt sie in eine ZIP-Datei.
4. Schickt die ZIP-Datei an <graef.nico@gmail.com>. Schreibt dazu, was ihr getan habt und was
   im schwarzen Fenster stand.

## Nach einem Update startet jotti nicht mehr

Scheitert ein Update, kehrt `jotti.exe` von selbst zur vorigen Version zurück. Startet auch
sie nicht, sind eure Daten trotzdem nicht verloren:

1. Startet den Rechner neu. Doppelklickt `jotti.exe`, tippt `1` und drückt Enter.
2. Hilft das nicht, spielt das Backup von vor dem Update zurück (siehe
   [Ein Backup zurückspielen](aktualisieren.md#ein-backup-zurückspielen)).
3. Hilft auch das nicht, [schickt uns die Protokolle](#protokolle-verschicken). Löscht
   nichts im Ordner `C:\ProgramData\jotti`.

## Admin-Passwort vergessen

Gibt es noch einen anderen Admin, setzt er das Passwort im Admin-Bereich unter
„Helfer & Zugänge" zurück. Kommt kein Admin mehr hinein, erzeugt ihr auf dem
Kassenrechner ein neues Einmalpasswort:

1. Doppelklickt `jotti.exe`. Steht dort `gestoppt`, tippt erst `1` und drückt Enter.
2. Tippt `2` und drückt Enter. Das ist der Menüpunkt `Admin-Passwort zuruecksetzen`.
3. Gibt es mehrere Admins, zeigt das Fenster ihre Namen. Tippt die Nummer davor und drückt
   Enter.
4. Das Fenster zeigt Benutzername und Einmalpasswort. Wählt auf der Anmeldeseite „Neues
   Passwort festlegen" und gebt beides ein.

Nutzt das Einmalpasswort, bevor ihr jotti beendet. Sonst erzeugt ein neues.

Denselben Weg nehmt ihr, wenn die Status-Seite „Neuer Anmelde-Code nötig" meldet.

Das alte Passwort gilt danach nicht mehr, und alle Geräte dieses Admins sind
abgemeldet. Bestellungen, Zahlungen und Einstellungen bleiben unverändert.

Auf einem [eigenen Server](self-hosting.md#admin-passwort-vergessen) hilft ein
`make`-Befehl.
