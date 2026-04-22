package domain

import "strings"

// RemoveTaskByID returns a new slice with the task matching id removed. Remaining tasks
// keep their relative order. If id is empty or no task matches, it returns [ErrTaskNotFound].
func RemoveTaskByID(tasks []Task, id string) ([]Task, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, ErrTaskNotFound
	}
	out := make([]Task, 0, len(tasks))
	found := false
	for _, t := range tasks {
		if t.ID == id {
			found = true
			continue
		}
		out = append(out, t)
	}
	if !found {
		return nil, ErrTaskNotFound
	}
	return out, nil
}
