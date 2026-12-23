package core

import "testing"

func TestIsDowngrade(t *testing.T) {
	cases := []struct {
		name        string
		exeVersion  string
		dataVersion string
		want        bool
	}{
		{"Downgrade Patch", "v1.2.3", "v1.2.4", true},
		{"Downgrade Minor", "v1.2.0", "v1.3.0", true},
		{"Downgrade Major", "v1.0.0", "v2.0.0", true},
		{"gleiche Version erlaubt", "v1.2.3", "v1.2.3", false},
		{"Upgrade erlaubt", "v1.2.4", "v1.2.3", false},
		{"Dev-Build nie gesperrt", "dev", "v1.2.3", false},
		{"leere Datenbankversion erlaubt (Erststart)", "v1.2.3", "", false},
		{"kein Semver auf Exe-Seite erlaubt", "latest", "v1.2.3", false},
		{"Vorabversion auf Daten des Release", "v1.0.0-rc1", "v1.0.0", true},
		{"Release auf Daten der Vorabversion", "v1.0.0", "v1.0.0-rc1", false},
		{"aeltere Vorabversion", "v1.0.0-rc.2", "v1.0.0-rc.10", true},
		{"Build-Angabe zaehlt nicht", "v1.0.0+abc", "v1.0.0", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsDowngrade(tc.exeVersion, tc.dataVersion); got != tc.want {
				t.Fatalf("IsDowngrade(%q, %q): got %v, want %v",
					tc.exeVersion, tc.dataVersion, got, tc.want)
			}
		})
	}
}

func TestIsNewerVersion(t *testing.T) {
	cases := []struct {
		name    string
		current string
		latest  string
		want    bool
	}{
		{"neuer Patch", "v1.2.3", "v1.2.4", true},
		{"neuer Minor", "v1.2.3", "v1.3.0", true},
		{"neuer Major", "v1.2.3", "v2.0.0", true},
		{"gleiche Version", "v1.2.3", "v1.2.3", false},
		{"aeltere Version", "v1.3.0", "v1.2.9", false},
		{"ohne v-Praefix", "1.2.3", "1.2.4", true},
		{"gemischtes Praefix", "1.2.3", "v1.2.4", true},
		{"latest mit Vorabversion", "v1.2.3", "v1.2.4-rc1", true},
		{"Dev-Build wird nie gemeldet", "dev", "v1.2.3", false},
		{"Dev-mit-Sha wird nie gemeldet", "dev-abc1234", "v1.2.3", false},
		{"unlesbares latest meldet nicht", "v1.2.3", "latest", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsNewerVersion(tc.current, tc.latest); got != tc.want {
				t.Fatalf("IsNewerVersion(%q, %q): got %v, want %v",
					tc.current, tc.latest, got, tc.want)
			}
		})
	}
}

func TestUpdateHinweis(t *testing.T) {
	const umzug = "  jotti 1.0 laeuft ohne Docker. Eure Daten ziehen mit um. Anleitung: https://jotti.rocks/docs/leitfaden/umzug/"
	const zip = ": https://github.com/nicograef/jotti/releases/latest\n" +
		"  Zum Aktualisieren: jotti beenden, neues ZIP herunterladen und jotti erneut starten."
	cases := []struct {
		name    string
		current string
		latest  string
		want    string
	}{
		{"0.x nennt das ZIP", "v0.20.0", "v0.20.1", "Neue Version v0.20.1 verfuegbar" + zip},
		{"1.0 nennt den Umzug", "v0.20.0", "v1.0.0", "Neue Version v1.0.0 verfuegbar.\n" + umzug},
		{"spaetere 1.x nennt den Umzug", "v0.20.0", "v1.3.2", "Neue Version v1.3.2 verfuegbar.\n" + umzug},
		{"gleiche Version schweigt", "v0.20.0", "v0.20.0", ""},
		{"Dev-Build schweigt", "dev", "v1.0.0", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := UpdateHinweis(tc.current, tc.latest); got != tc.want {
				t.Fatalf("UpdateHinweis(%q, %q): got %q, want %q",
					tc.current, tc.latest, got, tc.want)
			}
		})
	}
}

func TestParseLatestRelease(t *testing.T) {
	tag, err := ParseLatestRelease([]byte(`{"tag_name":"v1.4.0","name":"Release 1.4.0"}`))
	if err != nil {
		t.Fatalf("unerwarteter Fehler: %v", err)
	}
	if tag != "v1.4.0" {
		t.Fatalf("tag_name falsch geparst: got %q, want %q", tag, "v1.4.0")
	}
}

func TestParseLatestReleaseRejectsEmptyTag(t *testing.T) {
	if _, err := ParseLatestRelease([]byte(`{"name":"ohne tag"}`)); err == nil {
		t.Fatal("fehlender tag_name muss einen Fehler liefern")
	}
}

func TestParseLatestReleaseRejectsInvalidJSON(t *testing.T) {
	if _, err := ParseLatestRelease([]byte(`kein json`)); err == nil {
		t.Fatal("ungueltiges JSON muss einen Fehler liefern")
	}
}
