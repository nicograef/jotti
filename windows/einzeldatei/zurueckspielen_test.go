package main

import "testing"

// Die Konsole prüft ein Backup mit ihren eigenen Migrationen. Nur eine Version, die der Name des Backups
// als alt genug ausweist, darf es statt ihrer einspielen.
func TestZielVersion(t *testing.T) {
	for name, tc := range map[string]struct {
		quelle, installiert, eigene string
		imOrdner                    []string
		want                        string
	}{
		"von der installierten Version":           {"jotti-20270102-030405-v1.0.0.dump", "v1.0.0", "v1.0.0", []string{"v1.0.0"}, "v1.0.0"},
		"von der vorigen, noch im Programmordner": {"jotti-20270102-030405-v1.0.0.dump", "v1.1.0", "v1.1.0", []string{"v1.0.0", "v1.1.0"}, "v1.0.0"},
		"von einer alten, die nicht mehr da ist":  {"jotti-20270102-030405-v0.9.0.dump", "v1.0.0", "v1.0.0", []string{"v1.0.0"}, "v1.0.0"},
		"Update abgelehnt, Backup der alten":      {"jotti-20270102-030405-v1.0.0.dump", "v1.0.0", "v1.1.0", []string{"v1.0.0"}, "v1.0.0"},
		"Update abgelehnt, Backup noch aelter":    {"jotti-20270102-030405-v0.9.0.dump", "v1.0.0", "v1.1.0", []string{"v1.0.0"}, "v1.0.0"},
		"Update abgelehnt, Backup der neuen":      {"jotti-20270102-030405-v1.1.0.dump", "v1.0.0", "v1.1.0", []string{"v1.0.0"}, "v1.1.0"},
		"Update abgelehnt, Backup dazwischen":     {"jotti-20270102-030405-v1.1.0.dump", "v1.0.0", "v1.2.0", []string{"v1.0.0"}, "v1.2.0"},
		"Update abgelehnt, Name ohne Version":     {"von-hand.sql", "v1.0.0", "v1.1.0", []string{"v1.0.0"}, "v1.1.0"},
		"Update abgelehnt, Dump einer Uebernahme": {"uebernahme-20270102-030405-v0.20.0.dump", "v1.0.0", "v1.1.0", []string{"v1.0.0"}, "v1.0.0"},
		"kein Update offen, Name ohne Version":    {"von-hand.sql", "v1.0.0", "v1.0.0", []string{"v1.0.0"}, "v1.0.0"},
	} {
		t.Run(name, func(t *testing.T) {
			liegt := func(v string) bool {
				for _, da := range tc.imOrdner {
					if v == da {
						return true
					}
				}
				return false
			}
			if got := zielVersion(tc.quelle, tc.installiert, tc.eigene, liegt); got != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}
