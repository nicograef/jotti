package core

import "sort"

// devVersion ist der Default von main.version; ein Dev-Build löst nie ein Backup aus.
const devVersion = "dev"

// ShouldBackup verlangt vor den Migrationen ein Backup, wenn Daten existieren und die laufende Version nicht
// nachweislich die zuletzt gesund gestartete ist; ein fehlender last-version-Marker zählt als Abweichung.
func ShouldBackup(lastVersion, currentVersion string, postgresDataExists bool) bool {
	if !postgresDataExists || currentVersion == devVersion {
		return false
	}
	return lastVersion != currentVersion
}

// DumpsToDelete liefert alle außer den neuesten keep Dumps; die Namen jotti-YYYYMMDD-HHMMSS-<version>.dump
// sortieren wie ihr Datum. Bei keep <= 0 liefert es nichts: Eine Fehlkonfiguration darf nie alle Backups entfernen.
func DumpsToDelete(names []string, keep int) []string {
	if keep <= 0 || len(names) <= keep {
		return nil
	}
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	return sorted[:len(sorted)-keep]
}
