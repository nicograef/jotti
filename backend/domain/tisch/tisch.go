package tisch

import (
	"errors"
	"math"
	"time"

	z "github.com/Oudwins/zog"
	"github.com/nicograef/jotti/backend/internal/zeichen"
)

type Status string

const (
	ActiveStatus   Status = "active"
	InactiveStatus Status = "inactive"
	DeletedStatus  Status = "deleted"
)

type Tisch struct {
	ID        int
	Name      string
	Status    Status
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ErrOffenerSaldo refuses deactivating or deleting a Tisch whose open saldo would become unreachable.
var ErrOffenerSaldo = errors.New("tisch has open saldo")

// TischIDSchema bounds a Tisch ID at both ends. The upper bound is the largest
// value the int4 column holds: a request carrying more can only be wrong, and
// the schema answers 400 instead of letting it fail inside the driver.
var TischIDSchema = z.Int().
	GTE(1, z.Message("Ungültige Tisch-ID")).
	LTE(math.MaxInt32, z.Message("Ungültige Tisch-ID")).
	Required()

// TischNameSchema is required: without Required zog skips the length tests on "".
var TischNameSchema = z.String().Trim().TestFunc(zeichen.Min(3), z.Message("Name zu kurz")).TestFunc(zeichen.Max(100), z.Message("Name zu lang")).Required()

func NewTisch(name string) (Tisch, error) {
	if issue := TischNameSchema.Validate(&name); issue != nil {
		return Tisch{}, errors.New("invalid name")
	}

	tisch := Tisch{
		Name:      name,
		Status:    ActiveStatus,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	return tisch, nil
}

func (t *Tisch) Activate() {
	t.Status = ActiveStatus
	t.UpdatedAt = time.Now().UTC()
}

func (t *Tisch) Deactivate() {
	t.Status = InactiveStatus
	t.UpdatedAt = time.Now().UTC()
}

func (t *Tisch) Delete() {
	t.Status = DeletedStatus
	t.UpdatedAt = time.Now().UTC()
}

func (t *Tisch) Rename(newName string) error {
	if issue := TischNameSchema.Validate(&newName); issue != nil {
		return errors.New("invalid name")
	}
	t.Name = newName
	t.UpdatedAt = time.Now().UTC()
	return nil
}
