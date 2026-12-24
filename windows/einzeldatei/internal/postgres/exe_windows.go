package postgres

import (
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

const exeSuffix = ".exe"

// umgebung ist alles, was die Programme von Postgres brauchen: Variablen wie OPENSSL_CONF oder
// PGOPTIONS eines Benutzers wirkten sonst in Prozessen mit den Rechten des Dienstes und der Konsole.
func umgebung(bin, temp string) []string {
	windir, err := windows.GetSystemWindowsDirectory()
	if err != nil {
		windir = `C:\Windows`
	}
	system32 := filepath.Join(windir, "System32")
	return []string{
		"SystemRoot=" + windir,
		"SystemDrive=" + filepath.VolumeName(windir),
		"windir=" + windir,
		"ComSpec=" + filepath.Join(system32, "cmd.exe"), // pg_ctl startet den Postmaster darüber
		"PATH=" + bin + ";" + system32,
		"TEMP=" + temp,
		"TMP=" + temp,
	}
}

// fremd meldet, dass pid sicher kein Postgres von jotti ist: Nach einem Stromausfall gibt Windows die PID
// aus postmaster.pid neu aus. bin liegt in <Programmordner>\<version>\postgres\bin; jede Version zählt.
func fremd(pid int, bin string) bool {
	process, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return errors.Is(err, windows.ERROR_INVALID_PARAMETER) // Diese PID gibt es nicht.
	}
	defer windows.CloseHandle(process) //nolint:errcheck // nur ein Handle
	name := make([]uint16, windows.MAX_LONG_PATH)
	size := uint32(len(name))
	if err := windows.QueryFullProcessImageName(process, 0, &name[0], &size); err != nil {
		return false
	}
	// Als Dateien verglichen: Der Programmordner kann hinter einer Verknüpfung liegen.
	eigene, errEigene := os.Stat(filepath.Join(bin, "..", "..", ".."))
	seine, errSeine := os.Stat(filepath.Join(filepath.Dir(windows.UTF16ToString(name[:size])), "..", "..", ".."))
	return errEigene == nil && errSeine == nil && !os.SameFile(eigene, seine)
}

// watchProcess hält ein Handle auf den Prozess; so täuscht eine neu vergebene PID keinen Postmaster vor.
func watchProcess(pid int) (<-chan struct{}, error) {
	process, err := os.FindProcess(pid)
	if err != nil {
		return nil, err
	}
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		_, _ = process.Wait()
	}()
	return ended, nil
}
