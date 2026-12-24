package event

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	z "github.com/Oudwins/zog"
)

// Validation errors of New.
var (
	ErrInvalidUserID = errors.New("user ID must be a positive integer")
	ErrEmptyUserName = errors.New("user name must be a non-empty string")
	ErrInvalidType   = errors.New("event type must be at least 5 characters long")
	ErrEmptySubject  = errors.New("event subject must be a non-empty string")
)

// Event is modelled on CNCF CloudEvents (id, type, subject, time) plus user fields; it has no source or specversion.
type Event struct {
	ID       int
	UserID   int
	UserName string
	// Event type incl. version, e.g. bestellung-aufgenommen:v1
	Type string
	Time time.Time
	// The entity the event belongs to, e.g. kassensitzung-1/tisch-42
	Subject string
	// The version of the event for optimistic concurrency control.
	Version int
	Data    json.RawMessage
}

// New sets Time; Version is NOT set here — the OCC mechanism in the application
// layer assigns it.
func New(userID int, userName string, eventType string, subject string, data any) (Event, error) {
	if userID <= 0 {
		return Event{}, ErrInvalidUserID
	}
	if len(strings.TrimSpace(userName)) == 0 {
		return Event{}, ErrEmptyUserName
	}
	if len(strings.TrimSpace(eventType)) < 5 {
		return Event{}, ErrInvalidType
	}
	if len(strings.TrimSpace(subject)) < 3 {
		return Event{}, ErrEmptySubject
	}

	dataJSON, err := json.Marshal(data)
	if err != nil {
		return Event{}, err
	}

	event := Event{
		UserID:   userID,
		UserName: userName,
		Type:     eventType,
		Time:     time.Now().UTC(),
		Subject:  subject,
		Data:     dataJSON,
	}

	return event, nil
}

// Decode unmarshals the event data into T without schema validation, for reading stored events.
func Decode[T any](e Event) (T, error) {
	var data T
	if err := json.Unmarshal(e.Data, &data); err != nil {
		return data, fmt.Errorf("decode %s (event %d): %w", e.Type, e.ID, err)
	}
	return data, nil
}

func ParseData[T any](e Event, dest *T, schema *z.StructSchema) error {
	if err := json.Unmarshal(e.Data, dest); err != nil {
		return err
	}

	if errs := schema.Validate(dest); errs != nil {
		issues := z.Issues.FlattenAndCollect(errs)
		return fmt.Errorf("validation failed: %v", issues)
	}

	return nil
}
