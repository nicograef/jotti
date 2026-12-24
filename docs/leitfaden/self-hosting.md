---
title: Eigener Server (Ersteinrichtung)
description: 'So betreibt ihr jotti auf einem eigenen Server mit Domain und HTTPS: was ihr dafür braucht und wie ihr ihn Schritt für Schritt einrichtet.'
---

> Dieser Abschnitt ist nur für den Betrieb über das Internet gedacht und setzt
> Grundkenntnisse mit Linux und Kommandozeile voraus. Wer alle Helfer beim Fest vor
> Ort im selben WLAN hat, bleibt beim [Standardweg](installation.md).

Ein eigener kleiner Server (VPS) trägt den Betrieb über das Internet, an mehreren
Standorten oder ohne Rechner vor Ort. Alle Helfer erreichen jotti dann über eine
Domain mit HTTPS.

jotti ist genügsam. Schon ein kleiner VPS (2 vCPU, 2 GB RAM, 20 GB SSD, Linux)
reicht für ein durchschnittliches Vereinsfest.

Der Prozessor muss x86-64 sein (amd64). Die veröffentlichten Images gibt es nur
für diese Architektur; auf ARM-Servern (etwa Raspberry Pi oder ARM-VPS) laufen sie
nicht. Typisches Angebot: netcup VPS 500 G12.5 oder vergleichbar (ca. 10 €/Monat).

Zusätzlich braucht ihr eine Domain, die per DNS auf den Server zeigt, sowie ein
TLS-Zertifikat. Das Zertifikat holt jotti automatisch.

Die Produktions-Konfiguration (`docker-compose.prod.yml`) bringt dafür einen
Caddy-Reverse-Proxy mit. Er fordert das Zertifikat beim ersten Start selbst bei
Let's Encrypt an und erneuert es danach.

Ein gemieteter Server bedeutet auch: Der Hoster verarbeitet personenbezogene Daten
für euren Verein. Denn jotti speichert unter anderem die Namen der Helfer.

Schließt deshalb mit dem Hoster eine Vereinbarung zur Auftragsverarbeitung ab (AVV,
Art. 28 DSGVO). Die üblichen Anbieter stellen dafür kostenlos einen Generator im
Kundenportal bereit, ausgefüllt ist er in wenigen Minuten.

Beim Standardweg im lokalen WLAN stellt sich die Frage nicht, dort ist kein Hoster
beteiligt.

> [!WARNING]
> **Kein Betrieb ohne HTTPS.** Ohne HTTPS dürft ihr jotti nicht über das offene
> Internet betreiben: Anmeldedaten und Bestellungen würden sonst unverschlüsselt
> übertragen.

## Ersteinrichtung

1. **Docker und Werkzeuge installieren.** Auf dem Server Docker Engine samt
   Compose-Plugin einrichten (<https://docs.docker.com/engine/install/>). Dazu die
   Hilfsprogramme: `apt install make git openssl dnsutils`.
2. **Projektdateien holen.** Das Repository nach `/opt/jotti` klonen. Alternativ
   das Quellcode-Archiv des Releases („Source code (zip)" auf der Releases-Seite)
   dorthin entpacken. Wechselt dann in diesen Ordner. `jotti.exe` von derselben Seite
   ist nur für Windows.
3. **`.env` anlegen** mit `make init` (erzeugt sichere Zufallswerte für die
   Geheimnisse).
4. **Domain, E-Mail und Version eintragen** in der `.env`:

   ```bash
   JOTTI_DOMAIN=kasse-musterverein.de
   LETSENCRYPT_EMAIL=vorstand@musterverein.de
   JOTTI_VERSION=v0.20.0
   ```

   Die aktuelle Versionsnummer übernehmt ihr von der
   [GitHub-Releases-Seite](https://github.com/nicograef/jotti/releases) — ein
   nicht existierendes Tag lässt den Image-Download fehlschlagen.

5. **DNS auf den Server zeigen lassen.** Beim Domain-Anbieter einen A-Record (und
   bei IPv6 einen AAAA-Record) auf die öffentliche IP des Servers setzen. Erst wenn
   die Domain auf den Server zeigt, kann Let's Encrypt ein Zertifikat ausstellen.
6. **Stack starten** mit `make prod-init`. Das Skript prüft Docker und die
   DNS-Auflösung und zieht die gepinnten Images. Dann startet es den Stack und
   wartet, bis Backend und Reverse-Proxy gesund sind. Das Zertifikat kann etwas
   länger dauern.
7. **Eigenen Benutzer mit SSH-Schlüssel anlegen.** Der nächste Schritt sperrt die
   Anmeldung als `root`. Legt deshalb vorher einen Benutzer mit sudo-Rechten an:

   ```bash
   adduser verein
   usermod -aG sudo,docker verein
   chown -R verein: /opt/jotti
   ```

   Danach führt ihr alle `make`-Befehle als `verein` aus.

   Kopiert dann von eurem Rechner aus euren SSH-Schlüssel auf den Server, etwa mit
   `ssh-copy-id verein@<eure-domain>`. Prüft, dass die Anmeldung als `verein` per
   Schlüssel klappt.

8. **Server absichern** mit `make prod-harden`. Die Firewall lässt dann nur SSH
   und die jotti-Ports 80 und 443 durch und bremst wiederholte SSH-Anmeldeversuche.
   Das Skript richtet automatische Sicherheitsupdates ein. Die SSH-Anmeldung klappt
   danach nur noch per Schlüssel und nicht mehr als `root`. Fehlt der Benutzer aus
   Schritt 7, bricht das Skript ab, ohne etwas zu ändern. Prüft vor dem Abmelden in
   einer zweiten SSH-Sitzung, dass ihr noch hineinkommt.

Danach ist jotti unter `https://<eure-domain>` erreichbar; HTTP leitet automatisch
auf HTTPS um.

## Bondruck

Der Server erreicht eure Drucker nicht selbst. Startet deshalb `jotti-relay.exe`
auf einem Windows-Rechner im selben Netz wie die Drucker. Ihr findet das Programm
auf der [GitHub-Releases-Seite](https://github.com/nicograef/jotti/releases/latest).
Legt daneben eine Datei `.env` mit zwei Zeilen an:

```bash
RELAY_BACKEND_URL=https://<eure-domain>/api
RELAY_AUTH_TOKEN=<Wert aus der .env des Servers>
```

Die Druckstationen richtet ihr ein wie unter
[Bondruck einrichten](installation.md#bondruck-einrichten). Nach einem Druckertausch
schließt ihr das Fenster von `jotti-relay.exe` und startet das Programm neu.

> [!WARNING]
> **`jotti-relay.exe` nur einmal starten, und nie neben `jotti.exe`.** `jotti.exe` druckt
> selbst. Laufen zwei Programme für dieselbe Kasse, kommt jeder Bon doppelt.

## Erster Login

`make prod-init` gibt beim ersten Start einen einmaligen, 6-stelligen
Anmelde-Code aus. Öffnet `https://<eure-domain>` und wählt „Neues Passwort festlegen".
Der Benutzername ist `admin`, das Einmalpasswort ist der Code.

## Admin-Passwort vergessen

Kommt kein Admin mehr hinein, erzeugt ihr auf dem Server ein neues Einmalpasswort:

```bash
make prod-admin-zuruecksetzen
```

Bei mehreren aktiven Admins nennt die Meldung ihre Namen. Wiederholt den Befehl dann
mit einem davon, etwa `make prod-admin-zuruecksetzen BENUTZER=anna`.

Der Befehl zeigt Benutzername und Einmalpasswort an. Wählt damit auf der Anmeldeseite
„Neues Passwort festlegen". Das alte Passwort gilt nicht mehr, und alle Geräte dieses
Admins sind abgemeldet.

Nutzt das Einmalpasswort, bevor ihr den Stack neu startet. Sonst führt den Befehl noch
einmal aus.
