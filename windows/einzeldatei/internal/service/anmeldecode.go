package service

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/nicograef/jotti/backend/bootstrap"
	"github.com/nicograef/jotti/backend/domain/user"
)

type benutzerRepo interface {
	GetUserByUsername(ctx context.Context, username string) (user.User, error)
}

// anmeldeCode hält den Code des Initial-Admins nur im Speicher. Der Hash dazu entscheidet, ob der
// Code noch gilt: Nach einem Zurücksetzen gehört der Hash in der Datenbank zu einem anderen Code.
type anmeldeCode struct {
	repo benutzerRepo

	mu   sync.Mutex
	code string
	hash string
}

const anmeldeCodeTimeout = 3 * time.Second

// merken bekommt den Code vom Backend, bevor es Anfragen annimmt.
func (a *anmeldeCode) merken(code string) {
	admin, err := a.lesen()
	if err != nil {
		slog.Error("Anmelde-Code nicht verfügbar", "error", err)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.code, a.hash = code, admin.OnetimePasswordHash
}

// zeigen ist lan.Options.AnmeldeCode.
func (a *anmeldeCode) zeigen() (code string, gesperrt bool) {
	admin, err := a.lesen()
	if err != nil || admin.PasswordHash != "" || admin.Status != user.ActiveStatus {
		return "", false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.hash == "" || admin.OnetimePasswordHash != a.hash {
		return "", true
	}
	return a.code, false
}

func (a *anmeldeCode) lesen() (user.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), anmeldeCodeTimeout)
	defer cancel()
	return a.repo.GetUserByUsername(ctx, bootstrap.AdminUsername)
}
