---
title: Server aktualisieren und Backups
description: 'Den selbst gehosteten jotti-Server (Experten-Weg) sicher aktualisieren und regelmäßige Datenbank-Backups einrichten. Für den Windows-Standardweg gilt die Seite „Aktualisieren".'
---

## Aktualisieren

> ℹ️ **Dieser Weg gilt für den eigenen Server.** Betreibt ihr jotti per
> Windows-Doppelklick, folgt stattdessen [Aktualisieren (Standardweg)](aktualisieren.md).

Die aktuelle Versionsnummer steht auf der
[GitHub-Releases-Seite](https://github.com/nicograef/jotti/releases).

1. **Projektdateien der neuen Version holen.** Compose-Datei, `Makefile` und
   Skripte gehören zur Version. Im geklonten Repository: `git fetch --tags` und
   `git checkout <version>`. Mit dem Quellcode-Archiv entpackt ihr das neue Archiv
   und kopiert `.env` und `backups/` aus dem alten Ordner hinüber.
2. **Version eintragen.** In der `.env` unter `JOTTI_VERSION` dieselbe Version
   eintragen.
3. **`make prod-update` ausführen.**

Das Skript sichert die Datenbank automatisch, bevor es die neuen Images zieht und
die Migrationen ausführt, auch bei gestopptem jotti. Container von Diensten, die
die neue Compose-Datei nicht mehr kennt, entfernt es.

Danach prüft es die Gesundheit. Bleibt der Stack ungesund, bricht es ab und zeigt,
wie ihr mit dem eben erstellten Backup zurückkehrt.

> 🔁 **Nur vorwärts, kein Downgrade.** Updates verändern die Datenbank und lassen
> sich nicht zurücknehmen; eine ältere Version kann mit den neuen Daten nicht mehr
> starten.
>
> Der Weg zurück ist ein Backup von vor dem Update. Alles, was danach erfasst
> wurde, geht dabei verloren.

So kehrt ihr zur alten Version zurück. Die Reihenfolge zählt: Nur das Skript der
neuen Version kann das alte Backup über die neue Datenbank einspielen.

1. **Backup einspielen,** noch mit den Projektdateien der neuen Version:
   `./scripts/prod-restore.sh --no-start <datei>`. jotti bleibt danach gestoppt.
2. **Projektdateien der alten Version holen:** `git checkout <version>` oder zurück
   in den alten Ordner wechseln.
3. **Alte Version eintragen:** in der `.env` unter `JOTTI_VERSION`.
4. **jotti starten** mit `make prod-up`.

## Backups

jotti speichert alle Daten in einem Docker-Volume. Macht regelmäßige Backups, schon
wegen der gesetzlichen 10-Jahre-Aufbewahrung.

- **Sichern:** `make prod-backup` zieht einen komprimierten `pg_dump` in den Ordner
  `BACKUP_DIR` (Standard `./backups`) und behält die neuesten `BACKUP_KEEP` Stück.
- **Wiederherstellen:** `make prod-restore` fragt eine Bestätigung ab und spielt das
  neueste Backup zurück. Das überschreibt die aktuelle Datenbank. Einen bestimmten
  Dump stellt ihr per Argument wieder her: `./scripts/prod-restore.sh <datei>`.
- **Prüfen (gelegentlich):** `make prod-backup-verify` spielt das neueste Backup
  in einen Wegwerf-Postgres ein und meldet die Zahl der Kassenjournal-Einträge.
  Ein leeres Kassenjournal gilt als Fehler. So wisst ihr, dass
  ein Backup wirklich wiederherstellbar ist, ohne den laufenden Betrieb
  anzufassen. Einen bestimmten Dump prüft ihr per Argument:
  `./scripts/prod-backup-verify.sh <datei>`.
- **Täglich automatisch:** Für einen täglichen Dump liegen Vorlagen im Repository
  (systemd-Timer unter `packaging/systemd/` oder cron unter `packaging/cron/`). Die
  Installationsschritte stehen als Kommentar in den Dateien.
- **Überwachung (optional):** Tragt unter `BACKUP_PING_URL` die URL eines
  Überwachungsdienstes ein (z. B. healthchecks.io). Nach jedem erfolgreichen Backup
  ruft das Skript sie einmal auf. Bleibt der Aufruf aus, schlägt der Dienst Alarm
  (Dead-Man-Switch). So merkt ihr, wenn ein automatischer Lauf still ausfällt.
  Welchen Dienst ihr nutzt, ist frei wählbar; ein Fehlschlag des Aufrufs gefährdet
  das Backup nicht.
- **Extern kopieren:** Holt die Dumps auf einen anderen Rechner, damit sie einen
  Serverausfall überstehen. Ein Einzeiler dafür, vom Zielrechner aus (Pfad und
  Zugang anpassen):

  ```sh
  rsync -avz admin@SERVER:/pfad/zu/jotti/backups/ ./jotti-backups/
  ```

> 💾 **Backups außer Haus kopieren.** Ein Backup, das nur auf demselben Server
> liegt, hilft bei dessen Ausfall nicht. Kopiert die Dumps regelmäßig weg.

## Laufender Betrieb

- **Erreichbarkeit:** Lasst einen Überwachungsdienst (z. B. Better Stack oder
  UptimeRobot) `https://<eure-domain>/api/health` abrufen. Er schlägt Alarm, wenn
  jotti nicht antwortet. Schaltet dort auch die Warnung vor dem Ablauf des
  Zertifikats ein.
- **Speicherplatz:** Prüft vor jeder Veranstaltung mit `df -h`, dass die Platte
  nicht vollläuft. Alte jotti-Images räumt `make prod-update` nach jedem
  erfolgreichen Update selbst weg. Es behält nur die neue und die vorherige
  Version, die ihr für ein Zurückrollen braucht.
- **Neustart nach Kernel-Updates:** Die automatischen Updates starten den Server
  nicht neu. Liegt die Datei `/var/run/reboot-required` vor, startet ihn außerhalb
  einer Veranstaltung mit `sudo reboot` neu. jotti läuft danach von selbst wieder an.
