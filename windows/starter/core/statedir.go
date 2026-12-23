package core

import (
	"crypto/sha1" //nolint:gosec // Windows leitet Dienst-SIDs aus SHA-1 ab
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
	"unicode/utf16"
)

// Wohlbekannte SIDs, denen das Zustandsverzeichnis gehoeren darf.
const (
	SIDSystem         = "S-1-5-18"
	SIDAdministrators = "S-1-5-32-544"
)

// ServiceSID ist die SID des virtuellen Kontos NT SERVICE\<name>, wie sie auch
// "sc showsid" nennt. Sie steht fest, bevor der Dienst registriert ist.
func ServiceSID(name string) string {
	var raw []byte
	for _, u := range utf16.Encode([]rune(strings.ToUpper(name))) {
		raw = binary.LittleEndian.AppendUint16(raw, u)
	}
	hash := sha1.Sum(raw) //nolint:gosec // siehe Import
	sid := "S-1-5-80"
	for i := 0; i < len(hash); i += 4 {
		sid += fmt.Sprintf("-%d", binary.LittleEndian.Uint32(hash[i:]))
	}
	return sid
}

// StateDirOwnerAllowed meldet, ob ein vorgefundenes Zustandsverzeichnis mit diesem
// Besitzer uebernommen werden darf: SYSTEM, Administratoren oder eines der zulaessigen
// Konten: im Starter die aktuellen Benutzer, in der Einzeldatei das Dienstkonto. Ein anderer Besitzer koennte eine .env mit ihm bekannten Secrets oder
// einen last-version-Marker untergeschoben haben.
func StateDirOwnerAllowed(owner string, accounts []string) bool {
	if owner == "" {
		return false
	}
	return owner == SIDSystem || owner == SIDAdministrators || slices.Contains(accounts, owner)
}

// StateDirSDDL ist die geschuetzte, nicht erbende DACL des Zustandsverzeichnisses:
// Vollzugriff fuer SYSTEM und Administratoren, Aendern (0x1301bf) fuer den angemeldeten
// Benutzer, als der das nicht-elevierte jotti-relay und die .cmd-Skripte laufen. In der
// Einzeldatei steht das Dienstkonto an seiner Stelle.
// Vollzugriff fuer die Administratoren haelt WRITE_DAC fuer den naechsten Start offen,
// auch wenn der Ordner einem anderen Konto gehoert.
func StateDirSDDL(accountSID string) string {
	return "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;0x1301bf;;;" + accountSID + ")"
}

// PrivateDirSDDL ist die geschuetzte DACL der Unterordner, deren Inhalt Code als
// Administrator ausfuehren koennte (pgdata, Caddys CA-Schluessel): Vollzugriff nur fuer
// SYSTEM, Administratoren und den Prozessbenutzer, nicht fuer den angemeldeten Benutzer.
// Postgres laeuft mit eingeschraenktem Token, in dem die Administratoren nur noch
// verweigern; es schreibt allein ueber die SID des Prozessbenutzers. In der Einzeldatei
// ist das das Dienstkonto.
func PrivateDirSDDL(accountSID string) string {
	return "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;FA;;;" + accountSID + ")"
}

// ProgramDirSDDL ist die geschuetzte DACL des Programmordners: Lesen und Ausfuehren
// (0x1200a9) fuer das Dienstkonto und die Benutzer, Schreiben nur fuer SYSTEM und Administratoren.
func ProgramDirSDDL(accountSID string) string {
	return "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;0x1200a9;;;BU)(A;OICI;0x1200a9;;;" + accountSID + ")"
}
