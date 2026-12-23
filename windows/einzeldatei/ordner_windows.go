package main

import "golang.org/x/sys/windows"

// systemOrdner fragt Windows statt der Umgebung: Die Umgebungsvariablen eines Benutzers gelten auch
// in seinem Prozess mit Administratorrechten.
func systemOrdner() (programFiles, programData, windir string, err error) {
	if programFiles, err = windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0); err != nil {
		return "", "", "", err
	}
	if programData, err = windows.KnownFolderPath(windows.FOLDERID_ProgramData, 0); err != nil {
		return "", "", "", err
	}
	windir, err = windows.GetSystemWindowsDirectory()
	return programFiles, programData, windir, err
}
