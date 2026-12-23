package bootstrap_test

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/nicograef/jotti/backend/bootstrap"
	"github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/domain/user"
	"github.com/nicograef/jotti/backend/internal/logging"
)

var sixDigits = regexp.MustCompile(`^\d{6}$`)

type fakeRepo struct {
	users  map[int]user.User
	nextID int
}

func newFakeRepo(users ...user.User) *fakeRepo {
	r := &fakeRepo{users: make(map[int]user.User)}
	for _, u := range users {
		r.nextID++
		u.ID = r.nextID
		r.users[u.ID] = u
	}
	return r
}

func (r *fakeRepo) CountUsers(ctx context.Context) (int, error) {
	return len(r.users), nil
}

func (r *fakeRepo) GetAllUsers(ctx context.Context) ([]user.User, error) {
	users := make([]user.User, 0, len(r.users))
	for id := 1; id <= r.nextID; id++ {
		users = append(users, r.users[id])
	}
	return users, nil
}

func (r *fakeRepo) GetUserByUsername(ctx context.Context, username string) (user.User, error) {
	for _, u := range r.users {
		if u.Username == username {
			return u, nil
		}
	}
	return user.User{}, db.ErrNotFound
}

func (r *fakeRepo) CreateUser(ctx context.Context, u user.User) (int, error) {
	r.nextID++
	u.ID = r.nextID
	r.users[u.ID] = u
	return u.ID, nil
}

func (r *fakeRepo) UpdateUser(ctx context.Context, u user.User) error {
	r.users[u.ID] = u
	return nil
}

func (r *fakeRepo) byUsername(t *testing.T, username string) user.User {
	t.Helper()
	for _, u := range r.users {
		if u.Username == username {
			return u
		}
	}
	t.Fatalf("expected user %q to exist in fake repo", username)
	return user.User{}
}

func newAdminWithoutPassword(t *testing.T) user.User {
	t.Helper()
	u, _, err := user.NewUser("Administrator", bootstrap.AdminUsername, user.AdminRole)
	if err != nil {
		t.Fatalf("failed to build admin: %v", err)
	}
	u.Activate()
	return u
}

func TestEnsureInitialAdmin(t *testing.T) {
	tests := []struct {
		name       string
		setup      func(t *testing.T) *fakeRepo
		wantAction bootstrap.Action
		check      func(t *testing.T, repo *fakeRepo, res bootstrap.Result)
	}{
		{
			name:       "empty repo creates active admin",
			setup:      func(t *testing.T) *fakeRepo { return newFakeRepo() },
			wantAction: bootstrap.ActionCreate,
			check: func(t *testing.T, repo *fakeRepo, res bootstrap.Result) {
				if !sixDigits.MatchString(res.OnetimePassword) {
					t.Errorf("expected 6-digit OTP, got %q", res.OnetimePassword)
				}
				admin := repo.byUsername(t, bootstrap.AdminUsername)
				if admin.Role != user.AdminRole {
					t.Errorf("expected AdminRole, got %q", admin.Role)
				}
				if admin.Status != user.ActiveStatus {
					t.Errorf("expected active admin, got %q", admin.Status)
				}
				if admin.PasswordHash != "" {
					t.Errorf("expected empty PasswordHash, got %q", admin.PasswordHash)
				}
				if admin.OnetimePasswordHash == "" {
					t.Error("expected non-empty OnetimePasswordHash after create")
				}
			},
		},
		{
			name: "single admin without password rotates OTP",
			setup: func(t *testing.T) *fakeRepo {
				return newFakeRepo(newAdminWithoutPassword(t))
			},
			wantAction: bootstrap.ActionRotate,
			check: func(t *testing.T, repo *fakeRepo, res bootstrap.Result) {
				if !sixDigits.MatchString(res.OnetimePassword) {
					t.Errorf("expected 6-digit OTP, got %q", res.OnetimePassword)
				}
				admin := repo.byUsername(t, bootstrap.AdminUsername)
				if admin.OnetimePasswordHash == "" {
					t.Error("expected fresh non-empty OnetimePasswordHash after rotate")
				}
				if admin.OnetimePasswordAttempts != 0 {
					t.Errorf("expected attempts reset to 0, got %d", admin.OnetimePasswordAttempts)
				}
				if admin.PasswordHash != "" {
					t.Errorf("expected PasswordHash to stay empty, got %q", admin.PasswordHash)
				}
				if admin.Status != user.ActiveStatus {
					t.Errorf("expected status unchanged (active), got %q", admin.Status)
				}
			},
		},
		{
			name: "single locked admin (empty OTP hash) rotates to fresh OTP",
			setup: func(t *testing.T) *fakeRepo {
				admin := newAdminWithoutPassword(t)
				admin.OnetimePasswordHash = ""
				admin.OnetimePasswordAttempts = 0
				return newFakeRepo(admin)
			},
			wantAction: bootstrap.ActionRotate,
			check: func(t *testing.T, repo *fakeRepo, res bootstrap.Result) {
				if !sixDigits.MatchString(res.OnetimePassword) {
					t.Errorf("expected 6-digit OTP, got %q", res.OnetimePassword)
				}
				admin := repo.byUsername(t, bootstrap.AdminUsername)
				if admin.OnetimePasswordHash == "" {
					t.Error("expected fresh non-empty OnetimePasswordHash after self-healing rotate")
				}
				if admin.OnetimePasswordAttempts != 0 {
					t.Errorf("expected attempts 0, got %d", admin.OnetimePasswordAttempts)
				}
			},
		},
		{
			name: "single admin with password is skipped",
			setup: func(t *testing.T) *fakeRepo {
				admin := newAdminWithoutPassword(t)
				admin.PasswordHash = "existing-password-hash"
				admin.OnetimePasswordHash = ""
				return newFakeRepo(admin)
			},
			wantAction: bootstrap.ActionSkip,
			check: func(t *testing.T, repo *fakeRepo, res bootstrap.Result) {
				if res.OnetimePassword != "" {
					t.Errorf("expected empty OTP on skip, got %q", res.OnetimePassword)
				}
				admin := repo.byUsername(t, bootstrap.AdminUsername)
				if admin.PasswordHash != "existing-password-hash" {
					t.Errorf("expected PasswordHash unchanged, got %q", admin.PasswordHash)
				}
				if admin.OnetimePasswordHash != "" {
					t.Errorf("expected OnetimePasswordHash untouched (empty), got %q", admin.OnetimePasswordHash)
				}
			},
		},
		{
			name: "multiple users leaves open service OTP untouched",
			setup: func(t *testing.T) *fakeRepo {
				admin := newAdminWithoutPassword(t)
				service, _, err := user.NewUser("Service Kraft", "service1", user.ServiceRole)
				if err != nil {
					t.Fatalf("failed to build service user: %v", err)
				}
				return newFakeRepo(admin, service)
			},
			wantAction: bootstrap.ActionSkip,
			check: func(t *testing.T, repo *fakeRepo, res bootstrap.Result) {
				if res.OnetimePassword != "" {
					t.Errorf("expected empty OTP on skip, got %q", res.OnetimePassword)
				}
				service := repo.byUsername(t, "service1")
				if service.OnetimePasswordHash == "" {
					t.Error("expected the service user's open OTP hash to stay intact")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := tt.setup(t)

			var oldAdminOTPHash string
			if before, err := repo.GetUserByUsername(context.Background(), bootstrap.AdminUsername); err == nil {
				oldAdminOTPHash = before.OnetimePasswordHash
			}

			res, err := bootstrap.EnsureInitialAdmin(context.Background(), repo)
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if res.Action != tt.wantAction {
				t.Fatalf("expected action %q, got %q", tt.wantAction, res.Action)
			}

			if tt.wantAction == bootstrap.ActionRotate {
				admin := repo.byUsername(t, bootstrap.AdminUsername)
				if admin.OnetimePasswordHash == oldAdminOTPHash {
					t.Error("expected the OTP hash to change on rotate")
				}
			}

			tt.check(t, repo, res)
		})
	}
}

func TestResetAdmin(t *testing.T) {
	benutzer := func(username string, role user.Role, status user.Status) user.User {
		return user.User{Name: "Test", Username: username, Role: role, Status: status, PasswordHash: "alt"}
	}
	anna := benutzer("anna", user.AdminRole, user.ActiveStatus)
	bernd := benutzer("bernd", user.AdminRole, user.ActiveStatus)
	inaktiv := benutzer("inge", user.AdminRole, user.InactiveStatus)
	service := benutzer("sara", user.ServiceRole, user.ActiveStatus)

	tests := []struct {
		name     string
		users    []user.User
		username string
		want     string
		wantErr  string
	}{
		{name: "only active admin without a name", users: []user.User{service, inaktiv, anna}, want: "anna"},
		{name: "named admin of two", users: []user.User{anna, bernd}, username: "bernd", want: "bernd"},
		{name: "two admins without a name", users: []user.User{anna, bernd}, wantErr: "mehrere aktive Admins, bitte einen Benutzernamen angeben: anna, bernd"},
		{name: "named user is no admin", users: []user.User{anna, service}, username: "sara", wantErr: `"sara" ist kein aktiver Admin; aktive Admins: anna`},
		{name: "named admin is inactive", users: []user.User{anna, inaktiv}, username: "inge", wantErr: `"inge" ist kein aktiver Admin; aktive Admins: anna`},
		{name: "no active admin", users: []user.User{service, inaktiv}, wantErr: "kein aktiver Admin vorhanden"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newFakeRepo(tt.users...)

			name, code, err := bootstrap.ResetAdmin(context.Background(), repo, tt.username)

			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("expected error %q, got %v", tt.wantErr, err)
				}
			} else if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if name != tt.want {
				t.Errorf("expected name %q, got %q", tt.want, name)
			}
			for _, vorher := range tt.users {
				u := repo.byUsername(t, vorher.Username)
				if u.Username != tt.want {
					vorher.ID = u.ID
					if u != vorher {
						t.Errorf("expected %q untouched, got %+v", u.Username, u)
					}
					continue
				}
				if u.PasswordHash != "" || u.SitzungenGueltigAb.IsZero() {
					t.Errorf("expected password cleared and sessions ended, got %+v", u)
				}
				if err := u.SetPassword(code, "neues-passwort"); err != nil {
					t.Errorf("expected the returned code to set a password, got %v", err)
				}
			}
		})
	}
}

func TestResultLog_MarkerSurvivesJSONHandler(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(&buf)

	bootstrap.Result{Action: bootstrap.ActionCreate, OnetimePassword: "123456"}.Log(logger)

	out := buf.String()
	if !strings.Contains(out, "ADMIN-EINMALPASSWORT") {
		t.Errorf("expected grep-stable marker prefix in log output, got: %s", out)
	}
	if !strings.Contains(out, "123456") {
		t.Errorf("expected plaintext OTP in log output, got: %s", out)
	}
}

func TestResultLog_SkipWritesNothing(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(&buf)

	bootstrap.Result{Action: bootstrap.ActionSkip}.Log(logger)

	if buf.Len() != 0 {
		t.Errorf("expected no log output on skip, got: %s", buf.String())
	}
}
