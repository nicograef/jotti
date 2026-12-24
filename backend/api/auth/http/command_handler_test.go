package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nicograef/jotti/backend/api/auth/application"
	"github.com/nicograef/jotti/backend/api/auth/throttle"
	"github.com/nicograef/jotti/backend/db"
	"github.com/nicograef/jotti/backend/domain/user"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

// testUserHash is the Argon2id hash of "testpassword".
const testUserHash = "$argon2id$v=19$m=64,t=2,p=4$QzFPUlMxVUd2Wm51a09BNA$WC7jqeO84JjhcPYJKIN6Ep71DLRc0wog7vjIwYq+EEk"

func newHandler(users []user.User, repoErr error) *CommandHandler {
	return &CommandHandler{Command: application.Command{
		UserRepo:  repotest.NewUserRepo(users, repoErr),
		JWTSecret: "test-secret",
		Throttle:  throttle.NewLoginThrottle(),
	}}
}

// post returns the status and the error code; the code is empty on success.
func post(t *testing.T, handler http.HandlerFunc, body string) (status int, code string) {
	t.Helper()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))

	var resp struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return rec.Code, resp.Code
}

func TestLoginHandler(t *testing.T) {
	aktiv := user.User{ID: 1, Username: "testuser", Role: user.ServiceRole, Status: user.ActiveStatus, PasswordHash: testUserHash}
	inaktiv := aktiv
	inaktiv.Status = user.InactiveStatus
	ohnePasswort := aktiv
	ohnePasswort.PasswordHash = ""

	tests := []struct {
		name         string
		user         user.User
		fehlversuche int
		repoErr      error
		body         string
		wantStatus   int
		wantCode     string
	}{
		{"success", aktiv, 0, nil, `{"username":"testuser","password":"testpassword"}`, http.StatusOK, ""},
		// PasswordSchema trims on setting, so the login must reach the same secret.
		{"padded password", aktiv, 0, nil, `{"username":"testuser","password":"  testpassword  "}`, http.StatusOK, ""},
		{"empty input", aktiv, 0, nil, `{"username":"","password":""}`, http.StatusBadRequest, "validation_error"},
		{"wrong password", aktiv, 0, nil, `{"username":"testuser","password":"wrongpassword"}`, http.StatusBadRequest, "invalid_credentials"},
		{"unknown user", aktiv, 0, nil, `{"username":"nobody","password":"testpassword"}`, http.StatusBadRequest, "invalid_credentials"},
		{"inactive user", inaktiv, 0, nil, `{"username":"testuser","password":"testpassword"}`, http.StatusBadRequest, "user_inactive"},
		{"no password yet", ohnePasswort, 0, nil, `{"username":"testuser","password":"testpassword"}`, http.StatusBadRequest, "no_password_set"},
		{"throttled after five failures", aktiv, 5, nil, `{"username":"testuser","password":"testpassword"}`, http.StatusTooManyRequests, "login_throttled"},
		{"database error", aktiv, 0, db.ErrDatabase, `{"username":"testuser","password":"testpassword"}`, http.StatusInternalServerError, "internal_server_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newHandler([]user.User{tt.user}, tt.repoErr).LoginHandler()
			for range tt.fehlversuche {
				post(t, handler, `{"username":"testuser","password":"wrongpassword"}`)
			}

			status, code := post(t, handler, tt.body)
			if status != tt.wantStatus || code != tt.wantCode {
				t.Errorf("expected %d %q, got %d %q", tt.wantStatus, tt.wantCode, status, code)
			}
		})
	}
}

func TestSetPasswordHandler(t *testing.T) {
	mitEinmalpasswort := user.User{ID: 1, Username: "testuser", Role: user.ServiceRole, Status: user.ActiveStatus}
	onetimePassword, err := mitEinmalpasswort.ResetPassword()
	if err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}
	falsch := "000000"
	if onetimePassword == falsch {
		falsch = "111111"
	}
	vorSperre := mitEinmalpasswort
	vorSperre.OnetimePasswordAttempts = user.MaxOnetimePasswordAttempts - 1
	mitPasswort := user.User{ID: 1, Username: "testuser", Role: user.ServiceRole, Status: user.ActiveStatus, PasswordHash: testUserHash}

	tests := []struct {
		name            string
		user            user.User
		repoErr         error
		username        string
		password        string
		onetimePassword string
		wantStatus      int
		wantCode        string
	}{
		{"success", mitEinmalpasswort, nil, "testuser", "newSecurePass123", onetimePassword, http.StatusOK, ""},
		{"malformed one-time password", mitEinmalpasswort, nil, "testuser", "newSecurePass123", "12ab56", http.StatusBadRequest, "validation_error"},
		{"empty one-time password", mitEinmalpasswort, nil, "testuser", "newSecurePass123", "", http.StatusBadRequest, "validation_error"},
		{"invalid username", mitEinmalpasswort, nil, "INVALID", "newSecurePass123", onetimePassword, http.StatusBadRequest, "validation_error"},
		{"password too short", mitEinmalpasswort, nil, "testuser", "123", onetimePassword, http.StatusBadRequest, "validation_error"},
		{"unknown user", mitEinmalpasswort, nil, "nobody", "newSecurePass123", onetimePassword, http.StatusBadRequest, "invalid_credentials"},
		{"wrong one-time password", mitEinmalpasswort, nil, "testuser", "newSecurePass123", falsch, http.StatusBadRequest, "invalid_credentials"},
		{"last attempt locks", vorSperre, nil, "testuser", "newSecurePass123", falsch, http.StatusBadRequest, "onetime_password_locked"},
		{"password already set", mitPasswort, nil, "testuser", "newSecurePass123", onetimePassword, http.StatusBadRequest, "already_has_password"},
		{"database error", mitEinmalpasswort, db.ErrDatabase, "testuser", "newSecurePass123", onetimePassword, http.StatusInternalServerError, "internal_server_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := newHandler([]user.User{tt.user}, tt.repoErr).SetPasswordHandler()
			body := `{"username":"` + tt.username + `","password":"` + tt.password + `","onetimePassword":"` + tt.onetimePassword + `"}`

			status, code := post(t, handler, body)
			if status != tt.wantStatus || code != tt.wantCode {
				t.Errorf("expected %d %q, got %d %q", tt.wantStatus, tt.wantCode, status, code)
			}
		})
	}
}
