package core

import (
	"crypto/sha1" //nolint:gosec // Windows leitet Dienst-SIDs aus SHA-1 ab
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
	"unicode/utf16"
)

// Wohlbekannte SIDs, denen das Zustandsverzeichnis gehören darf.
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
// Besitzer übernommen werden darf: SYSTEM, Administratoren oder eines der zulässigen
// Konten: das Dienstkonto oder, bei der Rückgabe an die Docker-Installation, die aktuellen
// Benutzer. Ein anderer Besitzer könnte eine .env mit ihm bekannten Secrets oder einen
// last-version-Marker untergeschoben haben.
func StateDirOwnerAllowed(owner string, accounts []string) bool {
	if owner == "" {
		return false
	}
	return owner == SIDSystem || owner == SIDAdministrators || slices.Contains(accounts, owner)
}

// StateDirSDDL ist die geschützte, nicht erbende DACL des Zustandsverzeichnisses:
// Vollzugriff für SYSTEM und Administratoren, Ändern (0x1301bf) für das Dienstkonto. In einer
// Docker-Installation steht dort der angemeldete Benutzer, als der jotti-relay.exe die .env liest.
// Vollzugriff für die Administratoren hält WRITE_DAC für den nächsten Start offen,
// auch wenn der Ordner einem anderen Konto gehört.
func StateDirSDDL(accountSID string) string {
	return "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;0x1301bf;;;" + accountSID + ")"
}

// PrivateDirSDDL ist die geschützte DACL der Unterordner, deren Inhalt Code als
// Administrator ausführen könnte (pgdata, Caddys CA-Schlüssel): Vollzugriff nur für
// SYSTEM, Administratoren und den Prozessbenutzer, nicht für den angemeldeten Benutzer.
// Postgres läuft mit eingeschränktem Token, in dem die Administratoren nur noch
// verweigern; es schreibt allein über die SID des Prozessbenutzers. In der Einzeldatei
// ist das das Dienstkonto.
func PrivateDirSDDL(accountSID string) string {
	return "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;FA;;;" + accountSID + ")"
}

// ProgramDirSDDL ist die geschützte DACL des Programmordners: Lesen und Ausführen
// (0x1200a9) für das Dienstkonto und die Benutzer, Schreiben nur für SYSTEM und Administratoren.
func ProgramDirSDDL(accountSID string) string {
	return "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)(A;OICI;0x1200a9;;;BU)(A;OICI;0x1200a9;;;" + accountSID + ")"
}
