package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nicograef/jotti/backend/api/stammdaten/user/application"
	"github.com/nicograef/jotti/backend/repository/repotest"
)

// newHandler runs the real Command over an empty fake: a rejected body that still
// reached it would create or miss a user instead of answering 400 validation_error.
func newHandler() *CommandHandler {
	return &CommandHandler{Command: application.Command{UserRepo: repotest.NewUserRepo(nil, nil)}}
}

func TestCreateUserHandler_InvalidInput(t *testing.T) {
	handler := newHandler()

	body := `{"name":"ab","username":"INVALID","role":"admin"}`
	req := httptest.NewRequest(http.MethodPost, "/admin/create-user", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.CreateUserHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestUpdateUserHandler_InvalidInput(t *testing.T) {
	handler := newHandler()

	body := `{"id":0,"name":"ab","username":"INVALID","role":"admin"}`
	req := httptest.NewRequest(http.MethodPost, "/admin/update-user", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.UpdateUserHandler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}
