package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/timezone"
)

// ErrEmptyDescription is returned by [NewTask] when the trimmed description is empty.
// Callers (e.g. cmd/add) translate this into a user-facing validation error.
var ErrEmptyDescription = errors.New("domain: description must not be empty")

// ErrZeroCompleteBy is returned by [NewTask] when the supplied complete-by is the zero
// time. Story 2.1 requires every newly created task to carry a deadline; later stories
// that opt back into "no deadline" tasks simply skip this validation.
var ErrZeroCompleteBy = errors.New("domain: complete-by must be provided")

// idCollisionRetries caps how many times [NewTask] re-rolls a task id when it collides
// with one already in the supplied slice. Bounded so a pathological generator cannot
// loop forever.
const idCollisionRetries = 8

// JSON key names shared with the persistence layer (top-level envelope uses SchemaVersionKey in store).
const (
	// SchemaVersionKey is the JSON field name for the file-level schema version. Parsing and rejection
	// of unknown versions belong in internal/store, not here.
	SchemaVersionKey = "schema_version"
	// TasksKey is the JSON field name for the task collection on the top-level store document.
	TasksKey = "tasks"
)

// Task is one task row inside the store file's tasks collection (not the outer envelope).
// CompleteBy may be omitted when there is no deadline; omitted or null unmarshals to zero [time.Time].
type Task struct {
	ID          string    `json:"id"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	CompleteBy  time.Time `json:"complete_by,omitempty"`
	IsCompleted bool      `json:"is_completed"`
}

type taskJSON struct {
	ID          string     `json:"id"`
	Description string     `json:"description"`
	CreatedAt   time.Time  `json:"created_at"`
	CompleteBy  *time.Time `json:"complete_by,omitempty"`
	IsCompleted bool       `json:"is_completed"`
}

// NewTask builds a [Task] from validated user input.
//
// gen produces a candidate id; on collision against any task in existing it is invoked
// up to idCollisionRetries additional times before returning an error. description is
// trimmed of leading/trailing whitespace; an empty result yields [ErrEmptyDescription].
// completeBy.IsZero() yields [ErrZeroCompleteBy]. Both timestamps are normalized to UTC
// for storage; the underlying instant is preserved.
//
// NewTask never panics on user input; the only failure modes are validation errors and
// the bounded id-collision case.
func NewTask(gen IDGenerator, description string, completeBy time.Time, now time.Time, existing []Task) (Task, error) {
	desc := strings.TrimSpace(description)
	if desc == "" {
		return Task{}, ErrEmptyDescription
	}
	if completeBy.IsZero() {
		return Task{}, ErrZeroCompleteBy
	}

	taken := make(map[string]struct{}, len(existing))
	for _, t := range existing {
		taken[t.ID] = struct{}{}
	}

	var id string
	for attempt := 0; attempt <= idCollisionRetries; attempt++ {
		candidate := gen()
		if candidate == "" {
			return Task{}, fmt.Errorf("domain: id generator returned empty id")
		}
		if _, clash := taken[candidate]; !clash {
			id = candidate
			break
		}
	}
	if id == "" {
		return Task{}, fmt.Errorf("domain: id collision after %d retries", idCollisionRetries)
	}

	return Task{
		ID:          id,
		Description: desc,
		CreatedAt:   now.UTC(),
		CompleteBy:  completeBy.UTC(),
		IsCompleted: false,
	}, nil
}

// MarshalTaskJSON encodes a task to JSON using snake_case keys and RFC 3339 timestamps
// in IST (Asia/Kolkata) for created_at and complete_by.
// When CompleteBy is zero, complete_by is omitted (optional deadline).
func MarshalTaskJSON(t Task) ([]byte, error) {
	ist := timezone.IST()
	tj := taskJSON{
		ID:          t.ID,
		Description: t.Description,
		CreatedAt:   t.CreatedAt.In(ist),
		IsCompleted: t.IsCompleted,
	}
	if !t.CompleteBy.IsZero() {
		cb := t.CompleteBy.In(ist)
		tj.CompleteBy = &cb
	}
	b, err := json.Marshal(&tj)
	if err != nil {
		return nil, fmt.Errorf("domain: marshal task: %w", err)
	}
	return b, nil
}

// ParseTaskJSON decodes one task JSON object. Errors wrap [json.Unmarshal] failures (syntax, types).
// Missing or null complete_by yields zero [time.Time] for CompleteBy.
func ParseTaskJSON(data []byte) (Task, error) {
	var tj taskJSON
	if err := json.Unmarshal(data, &tj); err != nil {
		return Task{}, fmt.Errorf("domain: parse task: %w", err)
	}
	out := Task{
		ID:          tj.ID,
		Description: tj.Description,
		CreatedAt:   tj.CreatedAt,
		IsCompleted: tj.IsCompleted,
	}
	if tj.CompleteBy != nil {
		out.CompleteBy = *tj.CompleteBy
	}
	return out, nil
}
