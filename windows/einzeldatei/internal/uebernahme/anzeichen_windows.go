package uebernahme

import (
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const deinstallation = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\Docker Desktop`

// anzeichen sucht in den Einträgen des Rechners und aller angemeldeten Benutzer: Bestätigt ein anderes
// Konto die UAC-Abfrage, ist der eigene Benutzer nicht der, der Docker Desktop installiert hat.
func anzeichen() (profile string, registriert bool) {
	profile, _ = windows.KnownFolderPath(windows.FOLDERID_UserProfiles, 0)
	if schluesselDa(registry.LOCAL_MACHINE, deinstallation) {
		return profile, true
	}
	benutzer, err := registry.USERS.ReadSubKeyNames(-1)
	if err != nil {
		return profile, false
	}
	for _, sid := range benutzer {
		if schluesselDa(registry.USERS, sid+`\`+deinstallation) {
			return profile, true
		}
	}
	return profile, false
}

func schluesselDa(wurzel registry.Key, pfad string) bool {
	key, err := registry.OpenKey(wurzel, pfad, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return false
	}
	_ = key.Close()
	return true
}
