package domain

import (
	"errors"
	"strings"
)

// ErrTaskNotFound is returned by [CompleteTaskByID] when no task matches the id.
var ErrTaskNotFound = errors.New("domain: task not found")

// ErrTaskAlreadyCompleted is returned when the matched task already has IsCompleted true.
var ErrTaskAlreadyCompleted = errors.New("domain: task already completed")

// CompleteTaskByID returns a new slice with the matching task's IsCompleted set to true.
// The id is trimmed of surrounding ASCII whitespace; an empty id yields [ErrTaskNotFound].
func CompleteTaskByID(tasks []Task, id string) ([]Task, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, ErrTaskNotFound
	}
	out := make([]Task, len(tasks))
	copy(out, tasks)
	for i := range out {
		if out[i].ID != id {
			continue
		}
		if out[i].IsCompleted {
			return nil, ErrTaskAlreadyCompleted
		}
		out[i].IsCompleted = true
		return out, nil
	}
	return nil, ErrTaskNotFound
}
