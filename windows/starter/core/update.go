package core

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
)

// ParseLatestRelease zieht den tag_name aus der GitHub-Releases-Antwort. Ein leerer
// oder fehlender tag_name gilt als Fehler, damit der Aufrufer nicht auf einen leeren
// Versions-String hin "neue Version" meldet.
func ParseLatestRelease(data []byte) (string, error) {
	var release struct {
		TagName string `json:"tag_name"`
	}
	if err := json.Unmarshal(data, &release); err != nil {
		return "", err
	}
	if strings.TrimSpace(release.TagName) == "" {
		return "", errors.New("kein tag_name im Release")
	}
	return release.TagName, nil
}

// IsNewerVersion meldet, ob latest hoeher als current ist (vMAJOR.MINOR.PATCH, "v"
// optional). Eine Vorabversion ist aelter als ihr Release, ein +-Suffix zaehlt nicht. Ist eine Seite kein Semver — etwa der Dev-Build
// "dev" —, wird bewusst nichts gemeldet.
func IsNewerVersion(current, latest string) bool {
	c, okc := parseSemver(current)
	l, okl := parseSemver(latest)
	if !okc || !okl {
		return false
	}
	for i := range 3 {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return comparePrerelease(prerelease(current), prerelease(latest)) < 0
}

func prerelease(version string) string {
	version, _, _ = strings.Cut(strings.TrimSpace(version), "+")
	_, suffix, _ := strings.Cut(version, "-")
	return suffix
}

// comparePrerelease ordnet nach Semver: Kein Suffix steht ueber jedem, Zahlen unter Text.
func comparePrerelease(a, b string) int {
	switch {
	case a == b:
		return 0
	case a == "":
		return 1
	case b == "":
		return -1
	}
	return slices.CompareFunc(strings.Split(a, "."), strings.Split(b, "."), func(x, y string) int {
		nx, errX := strconv.Atoi(x)
		ny, errY := strconv.Atoi(y)
		switch {
		case errX == nil && errY == nil:
			return cmp.Compare(nx, ny)
		case errX == nil:
			return -1
		case errY == nil:
			return 1
		}
		return cmp.Compare(x, y)
	})
}

const (
	releasesPage = "https://github.com/nicograef/jotti/releases/latest"
	umzugPage    = "https://jotti.rocks/docs/leitfaden/umzug/"
)

// UpdateHinweis liefert den Hinweis auf eine neuere Version, sonst "". Ab 1.0 gibt es
// kein ZIP zum Aktualisieren; der Hinweis nennt dann den Umzug.
func UpdateHinweis(current, latest string) string {
	if !IsNewerVersion(current, latest) {
		return ""
	}
	if v, _ := parseSemver(latest); v[0] >= 1 {
		return "Neue Version " + latest + " verfuegbar.\n" +
			"  jotti 1.0 laeuft ohne Docker. Eure Daten ziehen mit um. Anleitung: " + umzugPage
	}
	return "Neue Version " + latest + " verfuegbar: " + releasesPage + "\n" +
		"  Zum Aktualisieren: jotti beenden, neues ZIP herunterladen und jotti erneut starten."
}

// IsDowngrade meldet, ob exeVersion streng aelter als dataVersion ist. Ohne Semver
// auf einer Seite ("dev", "latest", leer beim Erststart) greift die Sperre nicht —
// die Reihenfolge ist dann unbekannt. is_older aus scripts/lib.sh kennt keine Vorabversionen.
func IsDowngrade(exeVersion, dataVersion string) bool {
	return IsNewerVersion(exeVersion, dataVersion)
}

func parseSemver(s string) ([3]int, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "v")
	if i := strings.IndexAny(s, "-+"); i >= 0 {
		s = s[:i]
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return [3]int{}, false
	}
	var v [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return [3]int{}, false
		}
		v[i] = n
	}
	return v, true
}
