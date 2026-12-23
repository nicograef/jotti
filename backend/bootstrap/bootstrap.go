// Package bootstrap entscheidet beim Backend-Start, ob der Initial-Admin angelegt
// oder dessen Einmalpasswort rotiert werden muss, und setzt auf Befehl einen
// ausgesperrten Admin zurück.
package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/domain/user"
)

const AdminUsername = "admin"

// MarkerPrefix ist das feste ASCII-Literal am Anfang der maschinen-greifbaren
// Log-Zeile. windows/starter/core/adminmarker.go und scripts/prod-init.sh greifen
// exakt diesen String — er darf sich nicht ändern.
const MarkerPrefix = "ADMIN-EINMALPASSWORT"

type Action string

const (
	ActionCreate Action = "create"
	ActionRotate Action = "rotate"
	ActionSkip   Action = "skip"
)

// Result trägt die Bootstrap-Entscheidung. OnetimePassword ist der Klartext-Code
// (leer bei ActionSkip) und geht nur in den Log-Strom, nie über das Netz.
type Result struct {
	Action          Action
	OnetimePassword string
}

type Repository interface {
	CountUsers(ctx context.Context) (int, error)
	GetAllUsers(ctx context.Context) ([]user.User, error)
	GetUserByUsername(ctx context.Context, username string) (user.User, error)
	CreateUser(ctx context.Context, u user.User) (int, error)
	UpdateUser(ctx context.Context, u user.User) error
}

// EnsureInitialAdmin creates an active, password-less admin with a fresh 6-digit OTP in an empty repo, or rotates the OTP of a sole password-less admin.
// Any other state is skipped, so an open Service-OTP is never touched.
func EnsureInitialAdmin(ctx context.Context, repo Repository) (Result, error) {
	count, err := repo.CountUsers(ctx)
	if err != nil {
		return Result{}, err
	}

	if count == 0 {
		u, otp, err := user.NewUser("Administrator", AdminUsername, user.AdminRole)
		if err != nil {
			return Result{}, err
		}
		if _, err := repo.CreateUser(ctx, u); err != nil {
			return Result{}, err
		}
		return Result{Action: ActionCreate, OnetimePassword: otp}, nil
	}

	if count == 1 {
		admin, err := repo.GetUserByUsername(ctx, AdminUsername)
		if errors.Is(err, db.ErrNotFound) {
			return Result{Action: ActionSkip}, nil
		}
		if err != nil {
			return Result{}, err
		}

		if admin.Role == user.AdminRole && admin.PasswordHash == "" {
			// ResetPassword heilt auch die durch eine Aussperrung geleerte
			// OTP-Sackgasse (frisches OTP, Fehlversuchszähler zurück).
			otp, err := admin.ResetPassword()
			if err != nil {
				return Result{}, err
			}
			if err := repo.UpdateUser(ctx, admin); err != nil {
				return Result{}, err
			}
			return Result{Action: ActionRotate, OnetimePassword: otp}, nil
		}

		return Result{Action: ActionSkip}, nil
	}

	return Result{Action: ActionSkip}, nil
}

// ActiveAdmins lists the usernames ResetAdmin accepts.
func ActiveAdmins(ctx context.Context, repo Repository) ([]string, error) {
	users, err := repo.GetAllUsers(ctx)
	if err != nil {
		return nil, err
	}
	var admins []string
	for _, u := range users {
		if u.Role == user.AdminRole && u.Status == user.ActiveStatus {
			admins = append(admins, u.Username)
		}
	}
	return admins, nil
}

// ResetAdmin gives an active admin a fresh one-time password and ends their sessions.
// An empty username picks the only active admin; the returned name says which one that was.
func ResetAdmin(ctx context.Context, repo Repository, username string) (name, code string, err error) {
	admins, err := ActiveAdmins(ctx, repo)
	if err != nil {
		return "", "", err
	}
	name, err = waehleAdmin(admins, username)
	if err != nil {
		return "", "", err
	}

	admin, err := repo.GetUserByUsername(ctx, name)
	if err != nil {
		return "", "", err
	}
	code, err = admin.ResetPassword()
	if err != nil {
		return "", "", err
	}
	if err := repo.UpdateUser(ctx, admin); err != nil {
		return "", "", err
	}
	return name, code, nil
}

// The error texts reach the Windows console, so they stay free of umlauts.
func waehleAdmin(admins []string, username string) (string, error) {
	liste := strings.Join(admins, ", ")
	switch {
	case len(admins) == 0:
		return "", errors.New("kein aktiver Admin vorhanden")
	case username != "":
		if !slices.Contains(admins, username) {
			return "", fmt.Errorf("%q ist kein aktiver Admin; aktive Admins: %s", username, liste)
		}
		return username, nil
	case len(admins) > 1:
		return "", fmt.Errorf("mehrere aktive Admins, bitte einen Benutzernamen angeben: %s", liste)
	}
	return admins[0], nil
}

// Log schreibt bei create/rotate die maschinen-greifbare Markerzeile als MESSAGE
// — nur so steht sie unabhängig von der Feldformatierung verbatim in der
// JSON-Ausgabe — plus eine menschenlesbare Bannerzeile.
func (r Result) Log(logger *slog.Logger) {
	if r.Action == ActionSkip {
		return
	}

	logger.Info(MarkerPrefix + " benutzer=" + AdminUsername + " code=" + r.OnetimePassword)
	logger.Warn("Ersteinrichtung: Melde dich als Benutzer »" + AdminUsername + "« mit dem Einmalpasswort " + r.OnetimePassword + " an und lege ein eigenes Passwort fest.")
}
