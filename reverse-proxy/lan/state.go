package lan

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
)

// subdomainPattern erlaubt nur ein DNS-Label: Die Subdomain steht in der Site-Adresse, die sich nicht quoten
// lässt. Ein Leerzeichen oder eine geschweifte Klammer ergäbe dort eine zusätzliche Caddy-Direktive.
var subdomainPattern = regexp.MustCompile(`^[a-z0-9-]{1,63}$`)

// InstallState hält die acme-dns-Credentials, keine personenbezogenen Daten. Die Subdomain ist zugleich die
// Install-ID im Hostnamen und in der Challenge-Delegation.
type InstallState struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	Subdomain string `json:"subdomain"`
}

func (s InstallState) validate() error {
	if s.Username == "" || s.Password == "" {
		return errors.New("unvollständige Credentials")
	}
	if !subdomainPattern.MatchString(s.Subdomain) {
		return fmt.Errorf("die Subdomain %q ist kein einzelnes DNS-Label", s.Subdomain)
	}
	return nil
}

type stateDeps struct {
	path      string
	readFile  func(string) ([]byte, error)
	writeFile func(string, []byte, fs.FileMode) error
	register  func() (InstallState, error)
}

// ensureState registriert genau einmal bei acme-dns. Ein beschädigter State ist ein Fehler und wird nicht
// überschrieben: Sonst gingen gültige Credentials und das daran hängende Zertifikat verloren.
func ensureState(deps stateDeps) (InstallState, error) {
	data, err := deps.readFile(deps.path)
	switch {
	case err == nil:
		state, perr := parseState(data)
		if perr != nil {
			return InstallState{}, fmt.Errorf("vorhandener State unter %s ist ungültig und wird nicht überschrieben: %w", deps.path, perr)
		}
		return state, nil
	case !errors.Is(err, fs.ErrNotExist):
		return InstallState{}, fmt.Errorf("state lesen: %w", err)
	}

	state, err := deps.register()
	if err != nil {
		return InstallState{}, fmt.Errorf("acme-dns-Registrierung: %w", err)
	}
	if err := state.validate(); err != nil {
		return InstallState{}, fmt.Errorf("acme-dns lieferte einen unbrauchbaren State: %w", err)
	}

	encoded, err := json.MarshalIndent(state, "", "  ") //nolint:gosec // the state file holds the acme-dns credentials by design
	if err != nil {
		return InstallState{}, fmt.Errorf("state serialisieren: %w", err)
	}
	if err := deps.writeFile(deps.path, encoded, 0o600); err != nil {
		return InstallState{}, fmt.Errorf("state schreiben: %w", err)
	}
	return state, nil
}

func parseState(data []byte) (InstallState, error) {
	var state InstallState
	if err := json.Unmarshal(data, &state); err != nil {
		return InstallState{}, fmt.Errorf("JSON-Decode: %w", err)
	}
	if err := state.validate(); err != nil {
		return InstallState{}, err
	}
	return state, nil
}
