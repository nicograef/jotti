package core

import (
	"cmp"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
)

// ParseLatestRelease verlangt einen nicht leeren tag_name, damit der Aufrufer keine neue Version ohne Namen meldet.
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

// IsNewerVersion vergleicht vMAJOR.MINOR.PATCH, "v" optional; eine Vorabversion ist älter als ihr Release, ein
// +-Suffix zählt nicht. Ist eine Seite kein Semver, etwa der Dev-Build "dev", meldet es bewusst nichts.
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

// comparePrerelease ordnet nach Semver: Kein Suffix steht über jedem, Zahlen unter Text.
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

// IsDowngrade meldet, ob exeVersion streng älter als dataVersion ist; ohne Semver auf einer Seite ("dev", "latest",
// leer beim Erststart) greift die Sperre nicht. is_older aus scripts/lib.sh kennt keine Vorabversionen.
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
