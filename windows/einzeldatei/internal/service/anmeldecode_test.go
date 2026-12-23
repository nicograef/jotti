package service

import (
	"context"
	"testing"

	"github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/domain/user"
)

type repoMitAdmin struct {
	admin *user.User
}

func (r *repoMitAdmin) GetUserByUsername(context.Context, string) (user.User, error) {
	if r.admin == nil {
		return user.User{}, db.ErrNotFound
	}
	return *r.admin, nil
}

func TestAnmeldeCode(t *testing.T) {
	neu := user.User{Status: user.ActiveStatus, OnetimePasswordHash: "hash-1"}
	tests := []struct {
		name         string
		danach       func(u *user.User)
		wantCode     string
		wantGesperrt bool
	}{
		{"noch nicht eingerichtet", func(*user.User) {}, "482913", false},
		{"Passwort gesetzt", func(u *user.User) { u.PasswordHash, u.OnetimePasswordHash = "p", "" }, "", false},
		{"nach fünf Fehlversuchen", func(u *user.User) { u.OnetimePasswordHash = "" }, "", true},
		{"in der Konsole zurückgesetzt", func(u *user.User) { u.OnetimePasswordHash = "hash-2" }, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			admin := neu
			a := &anmeldeCode{repo: &repoMitAdmin{admin: &admin}}
			a.merken("482913")
			tt.danach(&admin)
			if code, gesperrt := a.zeigen(); code != tt.wantCode || gesperrt != tt.wantGesperrt {
				t.Errorf("zeigen() = %q, %v, want %q, %v", code, gesperrt, tt.wantCode, tt.wantGesperrt)
			}
		})
	}

	ohne := &anmeldeCode{repo: &repoMitAdmin{}}
	if code, gesperrt := ohne.zeigen(); code != "" || gesperrt {
		t.Errorf("ohne Benutzer admin: zeigen() = %q, %v", code, gesperrt)
	}
}
