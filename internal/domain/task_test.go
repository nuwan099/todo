package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestMarshalTaskJSON_roundTrip(t *testing.T) {
	created := time.Date(2026, 4, 19, 10, 0, 0, 0, time.UTC)
	deadline := time.Date(2026, 4, 20, 15, 30, 0, 0, time.UTC)
	orig := Task{
		ID:          "a1",
		Description: "buy milk",
		CreatedAt:   created,
		CompleteBy:  deadline,
		IsCompleted: false,
	}
	data, err := MarshalTaskJSON(orig)
	if err != nil {
		t.Fatalf("MarshalTaskJSON: %v", err)
	}
	got, err := ParseTaskJSON(data)
	if err != nil {
		t.Fatalf("ParseTaskJSON: %v", err)
	}
	if got.ID != orig.ID || got.Description != orig.Description || got.IsCompleted != orig.IsCompleted {
		t.Fatalf("round-trip mismatch:\n got %+v\nwant %+v", got, orig)
	}
	if !got.CreatedAt.Equal(orig.CreatedAt) || !got.CompleteBy.Equal(orig.CompleteBy) {
		t.Fatalf("round-trip time mismatch:\n got CreatedAt=%v CompleteBy=%v\nwant CreatedAt=%v CompleteBy=%v",
			got.CreatedAt, got.CompleteBy, orig.CreatedAt, orig.CompleteBy)
	}
	// RFC 3339: encoding/json uses a valid RFC 3339 profile for time.Time.
	if !strings.Contains(string(data), `"created_at"`) || !strings.Contains(string(data), `"complete_by"`) {
		t.Fatalf("expected snake_case keys in JSON: %s", data)
	}
}

func TestMarshalTaskJSON_omitsZeroCompleteBy(t *testing.T) {
	created := time.Date(2026, 4, 19, 12, 0, 0, 0, time.UTC)
	orig := Task{
		ID:          "b2",
		Description: "no deadline",
		CreatedAt:   created,
		CompleteBy:  time.Time{},
		IsCompleted: false,
	}
	data, err := MarshalTaskJSON(orig)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), `"complete_by"`) {
		t.Fatalf("expected complete_by omitted when zero, got %s", data)
	}
	got, err := ParseTaskJSON(data)
	if err != nil {
		t.Fatal(err)
	}
	if !got.CompleteBy.IsZero() {
		t.Fatalf("CompleteBy: got %v want zero", got.CompleteBy)
	}
}

func TestParseTaskJSON_errors(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		wantSub string
	}{
		{
			name:    "invalid syntax",
			json:    `{`,
			wantSub: "domain: parse task",
		},
		{
			name:    "id wrong type",
			json:    `{"id":1,"description":"x","created_at":"2026-04-19T12:00:00Z","is_completed":false}`,
			wantSub: "domain: parse task",
		},
		{
			name:    "bad timestamp",
			json:    `{"id":"x","description":"y","created_at":"not-a-time","is_completed":false}`,
			wantSub: "domain: parse task",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseTaskJSON([]byte(tt.json))
			if err == nil {
				t.Fatal("expected error")
			}
			if !strings.Contains(err.Error(), tt.wantSub) {
				t.Fatalf("error %q should contain %q", err.Error(), tt.wantSub)
			}
		})
	}
}

func TestNewTask_HappyPath(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 4, 20, 9, 0, 0, 0, time.UTC)
	deadline := time.Date(2026, 4, 25, 17, 0, 0, 0, time.UTC)
	gen := func() string { return "id1" }

	got, err := NewTask(gen, "  hello  ", deadline, now, nil)
	if err != nil {
		t.Fatalf("NewTask: %v", err)
	}
	want := Task{
		ID:          "id1",
		Description: "hello",
		CreatedAt:   now,
		CompleteBy:  deadline,
		IsCompleted: false,
	}
	if got != want {
		t.Fatalf("NewTask mismatch:\n got %+v\nwant %+v", got, want)
	}
}

func TestNewTask_EmptyDescription_Error(t *testing.T) {
	t.Parallel()
	deadline := time.Date(2026, 4, 25, 17, 0, 0, 0, time.UTC)
	gen := func() string { return "id1" }

	for _, in := range []string{"", "   ", "\t\n  "} {
		if _, err := NewTask(gen, in, deadline, time.Now(), nil); !errors.Is(err, ErrEmptyDescription) {
			t.Fatalf("input %q: want ErrEmptyDescription, got %v", in, err)
		}
	}
}

func TestNewTask_ZeroCompleteBy_Error(t *testing.T) {
	t.Parallel()
	gen := func() string { return "id1" }
	if _, err := NewTask(gen, "buy milk", time.Time{}, time.Now(), nil); !errors.Is(err, ErrZeroCompleteBy) {
		t.Fatalf("want ErrZeroCompleteBy, got %v", err)
	}
}

func TestNewTask_IDCollisionRetries(t *testing.T) {
	t.Parallel()
	calls := 0
	gen := func() string {
		calls++
		if calls <= 3 {
			return "dup"
		}
		return "new"
	}
	existing := []Task{{ID: "dup"}}
	now := time.Date(2026, 4, 20, 9, 0, 0, 0, time.UTC)
	deadline := time.Date(2026, 4, 25, 17, 0, 0, 0, time.UTC)

	got, err := NewTask(gen, "x", deadline, now, existing)
	if err != nil {
		t.Fatalf("NewTask: %v", err)
	}
	if got.ID != "new" {
		t.Fatalf("ID: want %q, got %q", "new", got.ID)
	}
	if calls < 4 {
		t.Fatalf("expected at least 4 generator invocations, got %d", calls)
	}
}

func TestNewTask_EmptyGeneratorID_Error(t *testing.T) {
	t.Parallel()
	gen := func() string { return "" }
	deadline := time.Date(2026, 4, 25, 17, 0, 0, 0, time.UTC)
	_, err := NewTask(gen, "x", deadline, time.Now(), nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "empty id") {
		t.Fatalf("error %q should mention empty id", err.Error())
	}
}

func TestNewTask_IDCollisionExhausted_Error(t *testing.T) {
	t.Parallel()
	gen := func() string { return "dup" }
	existing := []Task{{ID: "dup"}}
	deadline := time.Date(2026, 4, 25, 17, 0, 0, 0, time.UTC)

	_, err := NewTask(gen, "x", deadline, time.Now(), existing)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "id collision") {
		t.Fatalf("error %q should mention 'id collision'", err.Error())
	}
}

func TestNewTask_TimestampsForcedToUTC(t *testing.T) {
	t.Parallel()
	est := time.FixedZone("EST", -5*3600)
	now := time.Date(2026, 4, 20, 9, 0, 0, 0, est)
	deadline := time.Date(2026, 4, 25, 17, 0, 0, 0, est)
	gen := func() string { return "id1" }

	got, err := NewTask(gen, "x", deadline, now, nil)
	if err != nil {
		t.Fatalf("NewTask: %v", err)
	}
	if !got.CreatedAt.Equal(now) {
		t.Fatalf("CreatedAt instant changed: got %v want equal to %v", got.CreatedAt, now)
	}
	if got.CreatedAt.Location() != time.UTC {
		t.Fatalf("CreatedAt location: want UTC, got %v", got.CreatedAt.Location())
	}
	if !got.CompleteBy.Equal(deadline) {
		t.Fatalf("CompleteBy instant changed")
	}
	if got.CompleteBy.Location() != time.UTC {
		t.Fatalf("CompleteBy location: want UTC, got %v", got.CompleteBy.Location())
	}
}

func TestParseTaskJSON_emptyObject(t *testing.T) {
	got, err := ParseTaskJSON([]byte(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "" || got.Description != "" || !got.CreatedAt.IsZero() || !got.CompleteBy.IsZero() || got.IsCompleted {
		t.Fatalf("unexpected: %+v", got)
	}
}
