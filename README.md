# jotti — Das kostenlose Kassensystem für Vereinsfeste.

Ein kostenloses **Gastronomie-Kassensystem (mPOS)** mit einsehbarem Quellcode (Source-Available) für Vereine und gemeinnützige Organisationen — Vereinsfeste, Weihnachtsmärkte, Konzerte, Maihocks, Sommerfeste.

Servicekräfte nehmen auf ihren eigenen Smartphones Bestellungen auf, kassieren und stornieren — alles pro Tisch, alles im Browser. Admins verwalten Produkte, Tische und Benutzer, führen den Kassenbestand und erstellen den Tagesabschluss.

> **Kostenlos. Self-hosted. Auf die KassenSichV ausgelegt.**
> Keine Softwarekosten, kein Cloud-Abo für jotti selbst. Einmalig braucht ihr einen Bondrucker. Laufend kosten allein die gesetzlich vorgeschriebene Cloud-TSE von fiskaly und optional ein Server. jotti bringt die fiskalischen Bausteine mit: TSE-Anbindung, Belegausgabe nach § 146a AO, ein append-only Kassenjournal (GoBD) und den DSFinV-K-Export (v2.4). Den konformen Betrieb (TSE-Vertrag, Kassenmeldung, Aufbewahrung) verantwortet der Betreiber.

## Was jotti kann

- **Kassenbetrieb:** Bestellungen auf Tische buchen (Produkte, Varianten, Steuersätze, Kommentare). Zahlungen kassieren (Teilzahlungen, Rückgeldberechnung). Stornieren (Admin und Serviceleitung, mit Pflichtkommentar) und auf einen anderen Tisch umbuchen. Tisch-Übersicht mit offenem Saldo, Positionen und Bestellhistorie. Alle Tische auf einen Blick, eigene offene zuerst. Direktverkauf ohne Tisch, Pfandrückgabe und automatisches Pfand.
- **Küche:** Bestell- und Küchenbons automatisch an zugeordnete Bondrucker, pro Kategorie und für einzelne Produkte konfigurierbar.
- **Kassenführung:** fortlaufend nummerierte Kassensitzungen, Anfangsbestand, Soll-Bestand nach Komponenten, Einlagen und Entnahmen (Geldtransit). Kassensturz mit automatisch gebuchter Differenz. Tagesabschluss (Z-Bon) mit fortlaufender Nummer und Umsatzaggregation.
- **Abrechnung und Reporting:** Tagesabrechnung nach Steuersatz, Abrechnung je Servicekraft, Produktumsatz-Reporting, DSFinV-K-Export als ZIP-Archiv (v2.4).
- **Verwaltung und Sicherheit:** Admin-Bereich für Produkte (mit Varianten und Steuersätzen), Tische, Benutzer und Betreiber-Stammdaten; Rollen `admin`, `serviceleitung`, `service`; Onboarding per Einmalpasswort, Argon2id-Hashing, JWT-Auth.
- **Fiskal:** Event-Sourcing für eine lückenlose, unveränderliche Bestellhistorie; TSE-Signatur jedes Vorgangs; Belegausgabe mit TSE-Signatur, QR-Code, Steuersatz und Betreiberadresse.

## Installation für Vereine

Für den Einsatz beim Vereinsfest braucht ihr die Kommandozeile nicht. Ladet [jotti.exe](https://github.com/nicograef/jotti/releases/latest/download/jotti.exe) auf einen Windows-Rechner und doppelklickt die Datei. Läuft jotti bei euch schon mit Docker, hilft die [Umzugsanleitung](docs/leitfaden/umzug.md). Die vollständige Anleitung steht im [Leitfaden für Vereine](https://jotti.rocks) und unter [docs/leitfaden/installation.md](docs/leitfaden/installation.md).

## Schnellstart (Entwicklung)

```bash
make init
make up
# Frontend: http://localhost | API: http://localhost/api
```

### Print-Relay

Das Print-Relay verbindet den jotti-Server mit den ESC/POS-Bondruckern (80 mm Papier). Die Drucker sind im Netzwerk erreichbar (Ethernet oder WLAN, TCP-Port 9100, feste IP-Adresse empfohlen). `jotti.exe` enthält das Relay; daneben gestartet, druckt ein zweites jeden Bon doppelt. Zu einem eigenen Server gehört ein Relay auf einem Rechner im Drucker-Netzwerk:

```bash
make build-relay
RELAY_AUTH_TOKEN="<Token aus .env des Servers>" \
RELAY_BACKEND_URL="https://jotti.meinverein.de/api" \
./windows/relay/relay
```

Optionale Umgebungsvariablen:

- `RELAY_POLL_SECONDS` — Abfrageintervall, Standard `2`.
- `RELAY_TLS_SKIP_VERIFY=1` — Zertifikatsprüfung überspringen. Ohne `RELAY_BACKEND_URL` nutzt das Relay `https://localhost/api` und überspringt die Zertifikatsprüfung automatisch (lokales, selbstsigniertes Setup); bei gültigem Zertifikat **nicht** setzen.

Bei nicht erreichbarem oder hängendem Drucker:

- Pro Zyklus genau ein Zustellversuch: 2 s für die Verbindung, bis zu 10 s für die Bestätigung des Bons. Den Fehlversuch meldet das Relay ans Backend.
- Wartezeiten und Fehlversuchs-Grenze setzt das Backend ([Handbuch §4.5](docs/handbuch.md#45-bondruck-arbeitsbon-und-kassenbeleg-k-12)).
- Fehlgeschlagene Aufträge stehen im Admin unter »Bondrucker«, dort erneut einreihbar oder verwerfbar.

Schnelltest gegen den laufenden Stack:

```bash
curl -X POST http://localhost/api/relay/poll -H "Content-Type: application/json" -d '{"token":"<RELAY_AUTH_TOKEN>"}'
# 200 mit `auftraege` bei gültigem Token, 400 mit {"code":"unauthorized"} bei ungültigem
```

## Erster Login (Admin-Zugang)

Beim ersten Start legt das Backend den Benutzer `admin` an und gibt einen sechsstelligen Einmal-Code aus. `jotti.exe` zeigt den Code auf der Status-Seite, `make prod-init` am Ende seiner Ausgabe. Sonst steht er im Backend-Log:

```bash
# Dev-Stack (make up)
docker compose logs backend-dev | grep ADMIN-EINMALPASSWORT
# Self-Hosting (make prod-init / make prod-up)
docker compose -f docker-compose.prod.yml logs backend | grep ADMIN-EINMALPASSWORT
```

Ablauf mit dem Code: [docs/leitfaden/installation.md](docs/leitfaden/installation.md#erster-login).

## Architektur

Alle Kasse-Operationen (Bestellung, Zahlung, Stornierung, Umbuchung, Direktverkauf, Pfandrückgabe, Kassenführung) werden via **Event Sourcing** im Kassenjournal (append-only) persistiert. Stammdaten nutzen klassisches CRUD.

Bounded Contexts, Aggregate, Invarianten und Design-Entscheidungen: [docs/handbuch.md](docs/handbuch.md).

## Für wen ist jotti?

Zielgruppe, Einsatz und was jotti bewusst nicht ist: [docs/produktbeschreibung.md](docs/produktbeschreibung.md).

> **Compliance-Hinweis:** Eine geprüfte Konformität wird nicht zugesichert. TSE-Pflicht, TSE-Anbieter und Betreiberpflichten: [docs/compliance.md](docs/compliance.md) und der [Leitfaden für Vereine](docs/leitfaden/was-ist-jotti.md).

## Lizenz & Urheberrecht

**Copyright (c) 2025-2026 Nico Gräf. Alle Rechte vorbehalten.**

jotti steht unter einer proprietären Source-Available-Lizenz. Der Quellcode ist öffentlich einsehbar. Jede Nutzung (Installation, Deployment, Betrieb) setzt eine vorherige Nutzungsvereinbarung in Textform (E-Mail) mit dem Autor voraus. Gewerbliche Nutzung braucht eine separate kommerzielle Lizenz (graef.nico@gmail.com).

Lizenztext: [LICENSE](LICENSE) · Lizenzmodell: [docs/lizenzmodell.md](docs/lizenzmodell.md) · Nutzungsbedingungen & Prozess: [TERMS.md](TERMS.md)
