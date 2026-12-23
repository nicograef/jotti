package postgres

import (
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
