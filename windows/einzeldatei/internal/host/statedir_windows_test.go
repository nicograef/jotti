package host

import (
	"encoding/binary"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"github.com/nicograef/jotti/windows/einzeldatei/internal/core"
)

const (
	aceTypeAllowed        = 0
	aceFlagsDirInherit    = 0x3  // OBJECT_INHERIT_ACE | CONTAINER_INHERIT_ACE
	aceFlagInherited      = 0x10 // INHERITED_ACE
	seDaclProtected       = 0x1000
	maskFullAccess        = 0x1f01ff
	maskModify            = 0x1301bf
	sidUsers              = "S-1-5-32-545"
	errorNotAllAssigned   = syscall.Errno(1300)
	sePrivilegeEnabled    = 0x2
	tokenPrivilegesLength = 16 // PrivilegeCount + ein LUID_AND_ATTRIBUTES
)

var (
	procGetSecurityDescriptorControl = advapi32.NewProc("GetSecurityDescriptorControl")
	procLookupPrivilegeValueW        = advapi32.NewProc("LookupPrivilegeValueW")
	procAdjustTokenPrivileges        = advapi32.NewProc("AdjustTokenPrivileges")
)

type ace struct {
	typ   byte
	flags byte
	mask  uint32
	sid   string
}

// TestPrepareStateDirACL prueft die Rechte, die Windows tatsaechlich setzt, unter
// ProgramData, dessen geerbte ACL jedem Benutzer Lesezugriff gaebe.
func TestPrepareStateDirACL(t *testing.T) {
	user, _, err := stateDirUsers()
	if err != nil {
		t.Fatalf("stateDirUsers: %v", err)
	}
	wantDir := []ace{
		{aceTypeAllowed, aceFlagsDirInherit, maskFullAccess, "S-1-5-18"},
		{aceTypeAllowed, aceFlagsDirInherit, maskFullAccess, "S-1-5-32-544"},
		{aceTypeAllowed, aceFlagsDirInherit, maskModify, user},
	}
	wantFile := []ace{
		{aceTypeAllowed, aceFlagInherited, maskFullAccess, "S-1-5-18"},
		{aceTypeAllowed, aceFlagInherited, maskFullAccess, "S-1-5-32-544"},
		{aceTypeAllowed, aceFlagInherited, maskModify, user},
	}

	tests := []struct {
		name  string
		setup func(t *testing.T, dir string)
	}{
		{"neuer Ordner", func(*testing.T, string) {}},
		{"vorhandener Ordner mit geerbter ACL und .env", func(t *testing.T, dir string) {
			if err := os.Mkdir(dir, 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("JWT_SECRET=x\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(programDataTempDir(t), "jotti")
			tt.setup(t, dir)

			// Zweimal wie bei jedem weiteren Start von jotti.exe.
			for range 2 {
				if err := PrepareStateDir(dir, "jotti.exe", ""); err != nil {
					t.Fatalf("PrepareStateDir: %v", err)
				}
			}

			protected, got := readDACL(t, dir)
			if !protected {
				t.Error("DACL des Ordners erbt noch von ProgramData")
			}
			assertACEs(t, dir, got, wantDir)

			env := filepath.Join(dir, ".env")
			if err := os.WriteFile(env, []byte("JWT_SECRET=y\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			_, got = readDACL(t, env)
			assertACEs(t, env, got, wantFile)
		})
	}
}

// TestPreparePrivateDirACL prueft die eigene DACL von pgdata unter dem Zustandsverzeichnis:
// Sie erbt nicht dessen Aenderungsrecht fuer den angemeldeten Benutzer, gibt aber dem
// Prozessbenutzer Vollzugriff, den Postgres mit eingeschraenktem Token braucht.
func TestPreparePrivateDirACL(t *testing.T) {
	process, err := processUserSID()
	if err != nil {
		t.Fatalf("processUserSID: %v", err)
	}
	wantDir := []ace{
		{aceTypeAllowed, aceFlagsDirInherit, maskFullAccess, "S-1-5-18"},
		{aceTypeAllowed, aceFlagsDirInherit, maskFullAccess, "S-1-5-32-544"},
		{aceTypeAllowed, aceFlagsDirInherit, maskFullAccess, process},
	}
	wantFile := []ace{
		{aceTypeAllowed, aceFlagInherited, maskFullAccess, "S-1-5-18"},
		{aceTypeAllowed, aceFlagInherited, maskFullAccess, "S-1-5-32-544"},
		{aceTypeAllowed, aceFlagInherited, maskFullAccess, process},
	}

	tests := []struct {
		name  string
		setup func(t *testing.T, dir string)
	}{
		{"neuer Ordner", func(*testing.T, string) {}},
		{"vorhandener Ordner mit der ACL des Zustandsverzeichnisses", func(t *testing.T, dir string) {
			if err := os.Mkdir(dir, 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "PG_VERSION"), []byte("17\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := filepath.Join(programDataTempDir(t), "jotti")
			if err := PrepareStateDir(state, "jotti.exe", ""); err != nil {
				t.Fatalf("PrepareStateDir: %v", err)
			}
			dir := filepath.Join(state, "pgdata")
			tt.setup(t, dir)

			for range 2 {
				if err := PreparePrivateDir(dir, ""); err != nil {
					t.Fatalf("PreparePrivateDir: %v", err)
				}
			}

			protected, got := readDACL(t, dir)
			if !protected {
				t.Error("DACL von pgdata erbt noch vom Zustandsverzeichnis")
			}
			assertACEs(t, dir, got, wantDir)

			conf := filepath.Join(dir, "postgresql.auto.conf")
			if err := os.WriteFile(conf, []byte("\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			_, got = readDACL(t, conf)
			assertACEs(t, conf, got, wantFile)
		})
	}
}

// TestPrivateDirUeberstehtRueckgabe: Nach einer abgebrochenen Uebernahme gehoert das Zustandsverzeichnis
// wieder dem angemeldeten Benutzer, samt den Backups, in die er mit der alten Installation sichert.
// Die Zugangsdaten der Einzeldatei darunter liest er trotzdem nicht.
func TestPrivateDirUeberstehtRueckgabe(t *testing.T) {
	state := filepath.Join(programDataTempDir(t), "jotti")
	if err := PrepareStateDir(state, "jotti.exe", testDienstSID); err != nil {
		t.Fatal(err)
	}
	zugang := filepath.Join(state, "zugang")
	if err := PreparePrivateDir(zugang, testDienstSID); err != nil {
		t.Fatal(err)
	}
	env := filepath.Join(zugang, "zugangsdaten.env")
	if err := os.WriteFile(env, []byte("POSTGRES_PASSWORD=x\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	backups := filepath.Join(state, "backups")
	if err := PreparePrivateDir(backups, testDienstSID); err != nil {
		t.Fatal(err)
	}
	dump := filepath.Join(backups, "manuell-20270102-030405.sql")
	if err := os.WriteFile(dump, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	user, _, err := stateDirUsers()
	if err != nil {
		t.Fatal(err)
	}

	if err := ReturnStateDir(state, "jotti.exe", backups, filepath.Join(state, "fehlt")); err != nil {
		t.Fatal(err)
	}

	for path, flags := range map[string]byte{backups: aceFlagsDirInherit, dump: aceFlagInherited} {
		_, got := readDACL(t, path)
		assertACEs(t, path, got, []ace{
			{aceTypeAllowed, flags, maskFullAccess, "S-1-5-18"},
			{aceTypeAllowed, flags, maskFullAccess, "S-1-5-32-544"},
			{aceTypeAllowed, flags, maskModify, user},
		})
	}
	for path, flags := range map[string]byte{zugang: aceFlagsDirInherit, env: aceFlagInherited} {
		_, got := readDACL(t, path)
		assertACEs(t, path, got, []ace{
			{aceTypeAllowed, flags, maskFullAccess, "S-1-5-18"},
			{aceTypeAllowed, flags, maskFullAccess, "S-1-5-32-544"},
			{aceTypeAllowed, flags, maskFullAccess, testDienstSID},
		})
	}
}

// prepareFuncs sind die Funktionen, die einen vorgefundenen Ordner nur pruefend uebernehmen.
var prepareFuncs = []struct {
	name    string
	prepare func(dir string) error
}{
	{"PrepareStateDir", func(dir string) error { return PrepareStateDir(dir, "jotti.exe", "") }},
	{"PreparePrivateDir", func(dir string) error { return PreparePrivateDir(dir, "") }},
	{"PrepareStateDir mit Dienstkonto", func(dir string) error { return PrepareStateDir(dir, "jotti.exe", testDienstSID) }},
	{"PreparePrivateDir mit Dienstkonto", func(dir string) error { return PreparePrivateDir(dir, testDienstSID) }},
}

// testDienstSID gehoert zu keinem registrierten Dienst; Windows nimmt sie trotzdem in eine DACL auf.
var testDienstSID = core.ServiceSID("jotti-acl-test")

// TestPrepareDirDienstkonto prueft die Ordner der Einzeldatei: Das Dienstkonto steht an der
// Stelle der Benutzer, und neue Ordner gehoeren den Administratoren.
func TestPrepareDirDienstkonto(t *testing.T) {
	const maskReadExecute = 0x1200a9
	system := ace{aceTypeAllowed, aceFlagsDirInherit, maskFullAccess, "S-1-5-18"}
	admins := ace{aceTypeAllowed, aceFlagsDirInherit, maskFullAccess, "S-1-5-32-544"}
	tests := []struct {
		name    string
		prepare func(dir string) error
		want    []ace
	}{
		{"Zustandsverzeichnis", func(dir string) error { return PrepareStateDir(dir, "jotti.exe", testDienstSID) },
			[]ace{system, admins, {aceTypeAllowed, aceFlagsDirInherit, maskModify, testDienstSID}}},
		{"privater Ordner", func(dir string) error { return PreparePrivateDir(dir, testDienstSID) },
			[]ace{system, admins, {aceTypeAllowed, aceFlagsDirInherit, maskFullAccess, testDienstSID}}},
		{"Programmordner", func(dir string) error { return PrepareProgramDir(dir, testDienstSID) },
			[]ace{system, admins, {aceTypeAllowed, aceFlagsDirInherit, maskReadExecute, sidUsers},
				{aceTypeAllowed, aceFlagsDirInherit, maskReadExecute, testDienstSID}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(programDataTempDir(t), "jotti")
			for range 2 {
				if err := tt.prepare(dir); err != nil {
					t.Fatal(err)
				}
			}
			protected, got := readDACL(t, dir)
			if !protected {
				t.Error("DACL erbt noch vom uebergeordneten Ordner")
			}
			assertACEs(t, dir, got, tt.want)
			owner, err := ownerSID(dir)
			if err != nil {
				t.Fatal(err)
			}
			if owner != core.SIDAdministrators {
				t.Errorf("Besitzer = %s, want %s", owner, core.SIDAdministrators)
			}
		})
	}
}

// TestAdoptData: Ein Ordner der Administratoren beweist nichts ueber die Dateien darin, erst
// eine Datenbank des Dienstkontos tut es.
func TestAdoptData(t *testing.T) {
	vorbereiten := func(t *testing.T) (dir, env string) {
		dir = filepath.Join(programDataTempDir(t), "jotti")
		if err := os.Mkdir(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		setOwner(t, dir, core.SIDAdministrators)
		env = filepath.Join(dir, ".env")
		if err := os.WriteFile(env, []byte("JWT_SECRET=fremd\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := PrepareStateDir(dir, "jotti.exe", testDienstSID); err != nil {
			t.Fatal(err)
		}
		return dir, env
	}

	t.Run("ohne Datenbank weicht die fremde .env", func(t *testing.T) {
		dir, env := vorbereiten(t)
		aside, err := AdoptData(dir, filepath.Join(dir, "pgdata"), testDienstSID, []string{".env", "last-version"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(env); !os.IsNotExist(err) {
			t.Fatalf("die fremde .env liegt noch da: %v", err)
		}
		if len(aside) != 1 {
			t.Fatalf("aside = %v, want genau die .env", aside)
		}
		if got, err := os.ReadFile(filepath.Join(dir, aside[0])); err != nil || string(got) != "JWT_SECRET=fremd\n" {
			t.Fatalf("%s = %q, %v; nichts darf verloren gehen", aside[0], got, err)
		}
	})
	for _, tt := range []struct {
		name, owner string
		ok          bool
	}{
		{"Datenbank der Administratoren", core.SIDAdministrators, false},
		{"Datenbank des Dienstkontos", testDienstSID, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir, env := vorbereiten(t)
			pgdata := filepath.Join(dir, "pgdata")
			if err := os.Mkdir(pgdata, 0o750); err != nil {
				t.Fatal(err)
			}
			setOwner(t, pgdata, tt.owner)
			if _, err := AdoptData(dir, pgdata, testDienstSID, []string{".env"}); (err == nil) != tt.ok {
				t.Fatalf("AdoptData = %v, want ok = %v", err, tt.ok)
			}
			if _, err := os.Stat(env); err != nil {
				t.Fatalf("die .env zu einer Datenbank bleibt liegen: %v", err)
			}
		})
	}
}

func TestPrepareDirRefusesForeignOwner(t *testing.T) {
	for _, f := range prepareFuncs {
		t.Run(f.name, func(t *testing.T) {
			dir := filepath.Join(programDataTempDir(t), "jotti")
			if err := os.Mkdir(dir, 0o750); err != nil {
				t.Fatal(err)
			}
			setOwner(t, dir, sidUsers)

			err := f.prepare(dir)
			if err == nil || !strings.Contains(err.Error(), "gehoert") {
				t.Fatalf("%s = %v, want refusal for the owner %s", f.name, err, sidUsers)
			}
			assertUntouched(t, dir)
		})
	}
}

// Die Anleitung der Docker-Installation legt den Backup-Ordner als der angemeldete Benutzer an. Er
// weicht mit seinem Inhalt, und kein schon beiseite gelegter wird ueberschrieben.
func TestPrepareBackupDirFremderBesitzer(t *testing.T) {
	dir := filepath.Join(programDataTempDir(t), "backups")
	asides := map[string]bool{}
	for _, inhalt := range []string{"eins", "zwei"} {
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "manuell.sql"), []byte(inhalt), 0o600); err != nil {
			t.Fatal(err)
		}
		setOwner(t, dir, sidUsers)

		aside, err := PrepareBackupDir(dir, testDienstSID)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(filepath.Join(aside, "manuell.sql")); err != nil || string(got) != inhalt {
			t.Fatalf("%s: %q, %v; want %q", aside, got, err, inhalt)
		}
		asides[aside] = true
		if rest, err := os.ReadDir(dir); err != nil || len(rest) != 0 {
			t.Fatalf("der neue Ordner haelt %v, %v", rest, err)
		}
	}
	if len(asides) != 2 {
		t.Fatalf("beiseite gelegt: %v, want zwei Ordner", asides)
	}
	if aside, err := PrepareBackupDir(dir, testDienstSID); err != nil || aside != "" {
		t.Fatalf("der eigene Ordner bleibt nicht liegen: %q, %v", aside, err)
	}
}

// Liegt in einem abgewiesenen Ordner die Datenbank, raet die Meldung nicht zum Umbenennen.
func TestPrepareStateDirSchuetztDatenbank(t *testing.T) {
	for _, datenbank := range []bool{false, true} {
		dir := filepath.Join(programDataTempDir(t), "jotti")
		if err := os.Mkdir(dir, 0o750); err != nil {
			t.Fatal(err)
		}
		if datenbank {
			if err := os.Mkdir(filepath.Join(dir, "pgdata"), 0o750); err != nil {
				t.Fatal(err)
			}
		}
		setOwner(t, dir, sidUsers)

		err := PrepareStateDir(dir, "jotti.exe", testDienstSID)
		if err == nil || strings.Contains(err.Error(), "im Explorer umbenennen") == datenbank {
			t.Errorf("mit Datenbank = %t: %v", datenbank, err)
		}
	}
}

func TestPrepareDirRefusesJunction(t *testing.T) {
	backups := prepareFuncs[0]
	backups.name = "PrepareBackupDir"
	backups.prepare = func(dir string) error { _, err := PrepareBackupDir(dir, testDienstSID); return err }
	for _, f := range append(slices.Clone(prepareFuncs), backups) {
		t.Run(f.name, func(t *testing.T) {
			base := programDataTempDir(t)
			target := filepath.Join(base, "ziel")
			if err := os.Mkdir(target, 0o750); err != nil {
				t.Fatal(err)
			}
			link := filepath.Join(base, "jotti")
			if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
				t.Fatalf("mklink /J: %v: %s", err, out)
			}

			err := f.prepare(link)
			if err == nil || !strings.Contains(err.Error(), "kein gewoehnlicher Ordner") {
				t.Fatalf("%s = %v, want refusal of the junction", f.name, err)
			}
			assertUntouched(t, target)
		})
	}
}

func programDataTempDir(t *testing.T) string {
	t.Helper()
	base, err := os.MkdirTemp(os.Getenv("PROGRAMDATA"), "jotti-acl-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(base); err != nil { //nolint:gosec // base comes from os.MkdirTemp
			t.Errorf("cleanup: %v", err)
		}
	})
	return base
}

// assertUntouched prueft, dass ein verweigerter Ordner noch die geerbte ACL traegt.
func assertUntouched(t *testing.T, path string) {
	t.Helper()
	protected, got := readDACL(t, path)
	if protected {
		t.Errorf("%s: DACL protected after the refusal", path)
	}
	for _, a := range got {
		if a.flags&aceFlagInherited == 0 {
			t.Errorf("%s: explicit ACE %+v after the refusal", path, a)
		}
	}
}

func assertACEs(t *testing.T, path string, got, want []ace) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: ACEs = %+v, want %+v", path, got, want)
	}
	for _, w := range want {
		found := false
		for _, g := range got {
			found = found || g == w
		}
		if !found {
			t.Errorf("%s: ACEs = %+v, missing %+v", path, got, w)
		}
	}
}

// readDACL liest die DACL ueber GetNamedSecurityInfoW und zerlegt sie nach dem
// dokumentierten ACL-/ACE-Layout.
func readDACL(t *testing.T, path string) (protected bool, aces []ace) {
	t.Helper()
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	var dacl *byte
	var sd uintptr
	r, _, _ := procGetNamedSecurityInfoW.Call(uintptr(unsafe.Pointer(p)), seFileObject, daclSecurityInformation,
		0, 0, uintptr(unsafe.Pointer(&dacl)), 0, uintptr(unsafe.Pointer(&sd)))
	if r != 0 {
		t.Fatalf("GetNamedSecurityInfoW(%s): %v", path, syscall.Errno(r))
	}
	defer localFree(sd)

	var control uint16
	var revision uint32
	r, _, e := procGetSecurityDescriptorControl.Call(sd, uintptr(unsafe.Pointer(&control)), uintptr(unsafe.Pointer(&revision)))
	if r == 0 {
		t.Fatalf("GetSecurityDescriptorControl(%s): %v", path, e)
	}
	if dacl == nil {
		t.Fatalf("%s: no DACL", path)
	}

	// ACL: Revision, Sbz1, AclSize uint16, AceCount uint16, Sbz2; danach die ACEs.
	header := unsafe.Slice(dacl, 8)
	acl := unsafe.Slice(dacl, binary.LittleEndian.Uint16(header[2:]))
	off := 8
	for range binary.LittleEndian.Uint16(header[4:]) {
		// ACE: AceType, AceFlags, AceSize uint16, Mask uint32, dann die SID.
		a := ace{typ: acl[off], flags: acl[off+1], mask: binary.LittleEndian.Uint32(acl[off+4:])}
		if a.typ == aceTypeAllowed {
			sid, err := (*syscall.SID)(unsafe.Pointer(&acl[off+8])).String()
			if err != nil {
				t.Fatal(err)
			}
			a.sid = sid
		}
		aces = append(aces, a)
		off += int(binary.LittleEndian.Uint16(acl[off+2:]))
	}
	return control&seDaclProtected != 0, aces
}

// setOwner setzt einen fremden Besitzer; dafuer braucht der Prozess
// SeRestorePrivilege, das ein elevierter Administrator besitzt.
func setOwner(t *testing.T, path, ownerSID string) {
	t.Helper()
	enableRestorePrivilege(t)
	sid, err := syscall.StringToSid(ownerSID)
	if err != nil {
		t.Fatal(err)
	}
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	r, _, _ := procSetNamedSecurityInfoW.Call(uintptr(unsafe.Pointer(p)), seFileObject, ownerSecurityInformation,
		uintptr(unsafe.Pointer(sid)), 0, 0, 0)
	if r != 0 {
		t.Fatalf("SetNamedSecurityInfoW(owner %s): %v", ownerSID, syscall.Errno(r))
	}
}

func enableRestorePrivilege(t *testing.T) {
	t.Helper()
	process, err := syscall.GetCurrentProcess()
	if err != nil {
		t.Fatal(err)
	}
	var token syscall.Token
	if err := syscall.OpenProcessToken(process, syscall.TOKEN_ADJUST_PRIVILEGES|syscall.TOKEN_QUERY, &token); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = token.Close() })

	name, err := syscall.UTF16PtrFromString("SeRestorePrivilege")
	if err != nil {
		t.Fatal(err)
	}
	// TOKEN_PRIVILEGES mit einem Eintrag: PrivilegeCount, LUID (8 Byte), Attributes.
	var privileges, previous [tokenPrivilegesLength / 4]uint32
	privileges[0] = 1
	r, _, e := procLookupPrivilegeValueW.Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(&privileges[1])))
	if r == 0 {
		t.Fatalf("LookupPrivilegeValueW: %v", e)
	}
	privileges[3] = sePrivilegeEnabled
	var returned uint32
	r, _, e = procAdjustTokenPrivileges.Call(uintptr(token), 0, uintptr(unsafe.Pointer(&privileges[0])),
		tokenPrivilegesLength, uintptr(unsafe.Pointer(&previous[0])), uintptr(unsafe.Pointer(&returned)))
	if r == 0 {
		t.Fatalf("AdjustTokenPrivileges: %v", e)
	}
	if errors.Is(e, errorNotAllAssigned) {
		t.Fatal("SeRestorePrivilege fehlt: den Test in einer elevierten Shell ausfuehren, wie jotti.exe")
	}
	t.Cleanup(func() {
		_, _, _ = procAdjustTokenPrivileges.Call(uintptr(token), 0, uintptr(unsafe.Pointer(&previous[0])), 0, 0, 0)
	})
}
