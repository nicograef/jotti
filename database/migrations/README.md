# Datenbank-Migrationen

golang-migrate (v4) läuft im `jotti-migrate`-Image (`../migrate/Dockerfile`) und als Bibliothek in `windows/einzeldatei/internal/schema`. Beide führen ausschließlich `up` aus und nutzen dieselbe Tabelle `schema_migrations`.

## Forward-only: keine Down-Migrationen

Neue Änderungen kommen als `NN_<name>.up.sql`, fortlaufend nummeriert, additiv und vorwärtskompatibel. Es gibt bewusst **keine** `.down.sql`.

**Warum kein down:**

- Das Kassenjournal ist fiskalisch append-only (Radierverbot, 10 Jahre Aufbewahrung). Ein `down`, das Spalten oder Tabellen mit Belegdaten droppt, zerstört aufbewahrungspflichtige Daten — auf Produktion ein Footgun.
- Das echte Rollback ist der Backup-Restore. `make prod-update` zieht vor jeder Migration ein Backup. Schlägt die Migration oder der Health-Check fehl, bricht das Skript ab. Es gibt dann den Restore-Befehl für dieses Backup aus. `migrate down` wird auf Produktion nie ausgeführt.
- `down`-Migrationen, die Daten verwandeln, sind ohnehin nicht ehrlich umkehrbar (die verworfenen Daten kommen nicht zurück). Forward-only gibt vor, was zutrifft.

## Regeln für neue Migrationen

1. Dateiname `NN_<kurzname>.up.sql`, `NN` = nächste freie Nummer nach der höchsten bereits vorhandenen Migration in diesem Verzeichnis.
2. Additiv und vorwärtskompatibel. Bestehende Migrationen (insb. `01_initial.up.sql`) werden **nicht** editiert.
3. In eine Transaktion klammern (`BEGIN; … COMMIT;`) — Postgres-DDL ist transaktional, so rollt ein Fehlschlag das **Schema** sauber zurück. Die Klammer schützt aber **nicht** die Versionsbuchführung. golang-migrate (v4.20.1) schreibt `SetVersion(<Zielversion>, dirty=true)` in einer **eigenen**, sofort committeten Transaktion. Das geschieht, **bevor** es die Migration ausführt. Scheitert die Migration, steht das Schema also noch auf der Vorversion, `schema_migrations` dagegen committet auf der Zielversion mit `dirty = true`. Jeder weitere `migrate … up` bricht dann sofort mit `ErrDirty` ab („Dirty database version N. Fix and force version."). Der Backend-Container startet erst nach erfolgreichem `migrate` (`depends_on: … service_completed_successfully`). Deshalb fährt der Stack gar nicht mehr hoch.

   **Wiederanlauf nach einem Fehlschlag:**

   - `migrate … force <vorherige Version>` — die Version, auf der das Schema tatsächlich steht, **nicht** die fehlgeschlagene Zielversion. Das löscht das `dirty`-Flag; danach die Migration korrigieren und `up` wiederholen. `force` fasst nur `schema_migrations` an, nie das Schema.
   - Ist das Schema in einem unklaren Zustand (Migration ohne `BEGIN/COMMIT`, die teilweise durchlief), ist der Rückweg der Backup-Restore statt `force`. Beim Betreiber ist das `jotti-restore.cmd`: Ein Doppelklick spielt das automatische Backup von vor dem Update zurück. Im Repo ist es `make prod-restore`. Für die Windows-Einzeldatei gibt es noch keinen Restore-Weg; [`plan-windows-einzeldatei.md`](../../docs/plans/plan-windows-einzeldatei.md) plant ihn.

4. Nach jeder Migration muss der Backend-Start fehlerfrei durchlaufen. Er baut die Projektionen aus den Events neu auf und bricht bei einem Fehler ab.

## ENUM vs. TEXT+CHECK

jotti verwendet für Status- und Kategorie-Spalten TEXT+CHECK statt PostgreSQL-ENUMs. Begründung:

- **ENUMs sind DDL-Objekte.** Eine neue Ausprägung erfordert `ALTER TYPE ... ADD VALUE`, das in PostgreSQL nur außerhalb einer Transaktion oder mit bestimmten Einschränkungen läuft. Damit ist eine rein transaktionale Migration nicht möglich (verstößt gegen Regel 3).
- **Zwei-Migrations-Muster für ENUM-Erweiterungen** wäre nötig. Eine erste Migration fügt den neuen Wert zum Typ hinzu und muss committen, bevor er benutzbar ist. Eine zweite transaktionale Migration nutzt ihn. Das erhöht die Migrations-Komplexität und die Fehleranfälligkeit erheblich.
- **TEXT+CHECK ist einfacher erweiterbar:** Neuer Wert = `ALTER TABLE ... DROP CONSTRAINT ..., ADD CONSTRAINT ... CHECK (... IN (..., 'neu'))` — vollständig transaktional in einer Migration.
- **Ausnahmen** (`UserRole`, `EntityStatus`, `ProduktKategorie`, `Steuersatz`, `DruckstationKategorie`): Diese ENUMs stammen aus der Schema-Erstellung, oder sqlc erzeugt für sie typsichere Go-Typen (Compile-Zeit-Prüfung statt Laufzeit-String). Neue Status-/Kategorie-Spalten werden als TEXT+CHECK angelegt.

## Testen

- **Frischinstallation:** `migrate ... up` auf leerer DB (deckt der Integrationstest `scripts/test-integration.sh` ab).
- **Upgrade-Pfad:** `up` auf einer mit Vorversions-Daten befüllten DB, danach der Boot samt Projektions-Neuaufbau. Das ist der Pfad, der auf echten Instanzen läuft, und der wichtigste Migrations-Test. Automatisiert im CI-Job `upgrade-path` (`.github/workflows/ci.yml`): Migrationen und Seed-Daten kommen mit den Release-Images der Vorversion. Danach laufen Migration und Boot mit den Images des aktuellen Checkouts.

## Vorversion und Restore-Drill (CI-Job `upgrade-path`)

- Die Vorversion ist das jüngste veröffentlichte GitHub-Release; `release.yml` veröffentlicht es erst, wenn die Images auf `ghcr.io/nicograef` liegen (`jotti-migrate`, `jotti-backend`). Nach einem Release rückt sie ohne Handgriff nach.
- Der Job läuft auf `docker-compose.prod.yml` mit den Skripten des Betreibers, nur ohne Reverse-Proxy:
  1. Die Vorversion migriert und füllt die Datenbank, `scripts/prod-backup.sh` sichert sie.
  2. Migrate- und Backend-Image des Checkouts übernehmen die Daten, das Backend wird gesund.
  3. `scripts/prod-restore.sh --no-start` spielt das Backup zurück. Schema-Version und Event-Zahl müssen wieder stimmen.
  4. Das Backend der Vorversion wird auf den alten Daten gesund, danach gelingt das Update erneut.
  5. `scripts/prod-backup.sh` sichert die aktualisierten Daten, `scripts/prod-backup-verify.sh` spielt sie in ein Wegwerf-Postgres ein.
- Der Job ist das Pflicht-Gate für Schema-Änderungen: Er beweist, dass eine befüllte Bestandsinstanz das Upgrade übersteht.
