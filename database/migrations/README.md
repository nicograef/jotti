# Datenbank-Migrationen

golang-migrate (v4) läuft im `jotti-migrate`-Image (`../migrate/Dockerfile`) und als Bibliothek in `windows/einzeldatei/internal/schema`. Beide führen ausschließlich `up` aus und nutzen dieselbe Tabelle `schema_migrations`.

## Forward-only: keine Down-Migrationen

Es gibt bewusst **keine** `.down.sql`:

- Das Kassenjournal ist fiskalisch append-only (Radierverbot, 10 Jahre Aufbewahrung). Ein `down`, das Spalten oder Tabellen mit Belegdaten droppt, zerstört aufbewahrungspflichtige Daten.
- Das echte Rollback ist der Backup-Restore. `make prod-update` zieht vor jeder Migration ein Backup und gibt bei einem Fehlschlag den Restore-Befehl dafür aus.

## Regeln für neue Migrationen

1. Dateiname `NN_<kurzname>.up.sql`, `NN` = nächste freie Nummer nach der höchsten bereits vorhandenen Migration in diesem Verzeichnis.
2. Additiv und vorwärtskompatibel. Bestehende Migrationen (insb. `01_initial.up.sql`) werden **nicht** editiert.
3. In eine Transaktion klammern (`BEGIN; … COMMIT;`): So rollt ein Fehlschlag das **Schema** sauber zurück, aber **nicht** die Versionsbuchführung. golang-migrate committet die Zielversion mit `dirty = true` in einer eigenen Transaktion, **bevor** es die Migration ausführt. Scheitert sie, steht das Schema noch auf der Vorversion, `schema_migrations` dagegen auf der Zielversion. Jeder weitere `migrate … up` bricht dann sofort mit `ErrDirty` ab („Dirty database version N. Fix and force version."). Der Backend-Container startet erst nach erfolgreichem `migrate` (`depends_on: … service_completed_successfully`). Der Stack fährt also nicht mehr hoch.

   **Wiederanlauf nach einem Fehlschlag:**

   - `migrate … force <vorherige Version>` — die Version, auf der das Schema tatsächlich steht, **nicht** die fehlgeschlagene Zielversion. Das löscht das `dirty`-Flag; danach die Migration korrigieren und `up` wiederholen. `force` fasst nur `schema_migrations` an, nie das Schema.
   - Ist das Schema in einem unklaren Zustand (Migration ohne `BEGIN/COMMIT`, die teilweise durchlief), ist der Rückweg der Backup-Restore statt `force`. `jotti.exe` stellt nach einem gescheiterten Update selbst den Stand davor wieder her; von Hand geht es über den Menüpunkt „Backup zurückspielen". Im Repo und auf dem Server ist es `make prod-restore`.

4. Nach jeder Migration muss der Backend-Start fehlerfrei durchlaufen. Er baut die Projektionen aus den Events neu auf und bricht bei einem Fehler ab.

## ENUM vs. TEXT+CHECK

Neue Status- und Kategorie-Spalten sind TEXT+CHECK, kein PostgreSQL-ENUM:

- Ein neuer ENUM-Wert (`ALTER TYPE ... ADD VALUE`) muss committet sein, bevor er benutzbar ist. Er bräuchte also zwei Migrationen und bräche Regel 3.
- Einen CHECK erweitert eine einzige transaktionale Migration: `ALTER TABLE ... DROP CONSTRAINT ..., ADD CONSTRAINT ... CHECK (... IN (..., 'neu'))`.
- Die ENUMs `UserRole`, `EntityStatus`, `ProduktKategorie`, `Steuersatz` und `DruckstationKategorie` stammen aus `01_initial.up.sql` und bleiben.

## Testen

- **Frischinstallation:** `scripts/test-integration.sh` migriert eine leere DB.
- **Upgrade-Pfad:** Der CI-Job `upgrade-path` ist das Pflicht-Gate für Schema-Änderungen. Er beweist, dass eine befüllte Bestandsinstanz das Upgrade, den Rückweg per Backup-Restore und ein zweites Upgrade übersteht.
  - Er läuft auf `docker-compose.prod.yml` mit den Skripten des Betreibers, nur ohne Reverse-Proxy.
  - Die Vorversion ist das jüngste veröffentlichte GitHub-Release. Nach einem Release rückt sie ohne Handgriff nach.
