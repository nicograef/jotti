package event

import (
	"errors"
	"testing"
	"time"
)

func TestNew_Success(t *testing.T) {
	data := map[string]any{"k": "v"}
	e, err := New(123, "TestUser", "com.example.event:v1", "table:123", data)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if e.UserID != 123 {
		t.Errorf("unexpected user ID: %d", e.UserID)
	}
	if e.UserName != "TestUser" {
		t.Errorf("unexpected user name: %s", e.UserName)
	}
	if e.Type != "com.example.event:v1" {
		t.Errorf("unexpected type: %s", e.Type)
	}
	if e.Subject != "table:123" {
		t.Errorf("unexpected subject: %s", e.Subject)
	}
	if e.Data == nil {
		t.Errorf("expected data to be set")
	}
	if time.Since(e.Time) > time.Minute {
		t.Errorf("unexpected event time: %v", e.Time)
	}
}

func TestNew_Errors(t *testing.T) {
	cases := []struct {
		name      string
		userID    int
		userName  string
		eventType string
		subject   string
		expected  error
	}{
		{"non-positive user ID", 0, "TestUser", "com.example.event:v1", "table:123", ErrInvalidUserID},
		{"empty user name", 123, "", "com.example.event:v1", "table:123", ErrEmptyUserName},
		{"whitespace user name", 123, "   ", "com.example.event:v1", "table:123", ErrEmptyUserName},
		{"short type", 123, "TestUser", "aaa", "table:123", ErrInvalidType},
		{"short subject", 123, "TestUser", "com.example.event:v1", "", ErrEmptySubject},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := New(tc.userID, tc.userName, tc.eventType, tc.subject, map[string]any{"k": "v"})
			if !errors.Is(err, tc.expected) {
				t.Errorf("expected error %v, got %v", tc.expected, err)
			}
		})
	}
}
