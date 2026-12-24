package core

import "testing"

func TestStateDirOwnerAllowed(t *testing.T) {
	const user = "S-1-5-21-1-2-3-1001"
	const admin = "S-1-5-21-1-2-3-500"
	const dienst = "S-1-5-80-1-2-3-4-5"
	tests := []struct {
		name  string
		owner string
		users []string
		want  bool
	}{
		{"SYSTEM", "S-1-5-18", []string{user}, true},
		{"Administratoren", "S-1-5-32-544", []string{user}, true},
		{"angemeldeter Benutzer", user, []string{user, admin}, true},
		{"Prozessbenutzer nach fremder UAC-Abfrage", admin, []string{user, admin}, true},
		{"anderer lokaler Benutzer", "S-1-5-21-1-2-3-1002", []string{user, admin}, false},
		{"Dienstkonto", dienst, []string{dienst}, true},
		{"angemeldeter Benutzer in der Einzeldatei", user, []string{dienst}, false},
		{"Gruppe Benutzer", "S-1-5-32-545", []string{user}, false},
		{"Jeder", "S-1-1-0", []string{user}, false},
		{"leerer Besitzer trifft keinen leeren Benutzer", "", []string{""}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StateDirOwnerAllowed(tt.owner, tt.users); got != tt.want {
				t.Errorf("StateDirOwnerAllowed(%q, %q) = %v, want %v", tt.owner, tt.users, got, tt.want)
			}
		})
	}
}

func TestStateDirSDDL(t *testing.T) {
	// Die SID von TrustedInstaller ist auf jedem Windows gleich und bekannt.
	if got := ServiceSID("TrustedInstaller"); got != "S-1-5-80-956008885-3418522649-1831038044-1853292631-2271478464" {
		t.Fatalf("ServiceSID(TrustedInstaller) = %s", got)
	}

	const user = "S-1-5-21-1-2-3-1001"
	const dienst = "S-1-5-80-1-2-3-4-5"
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"Zustandsverzeichnis, angemeldeter Benutzer", StateDirSDDL(user),
			"D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;0x1301bf;;;S-1-5-21-1-2-3-1001)"},
		{"Zustandsverzeichnis, Dienstkonto", StateDirSDDL(dienst),
			"D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;0x1301bf;;;S-1-5-80-1-2-3-4-5)"},
		{"privater Ordner, Prozessbenutzer", PrivateDirSDDL(user),
			"D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;FA;;;S-1-5-21-1-2-3-1001)"},
		{"privater Ordner, Dienstkonto", PrivateDirSDDL(dienst),
			"D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;FA;;;S-1-5-80-1-2-3-4-5)"},
		{"Programmordner", ProgramDirSDDL(dienst),
			"D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;0x1200a9;;;BU)(A;OICI;0x1200a9;;;S-1-5-80-1-2-3-4-5)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("SDDL = %q, want %q", tt.got, tt.want)
			}
		})
	}
}
