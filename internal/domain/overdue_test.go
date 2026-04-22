package domain

import (
	"testing"
	"time"
)

func TestIsOverdue(t *testing.T) {
	deadline := time.Date(2026, 4, 20, 15, 0, 0, 0, time.UTC)
	open := Task{
		ID:          "a",
		Description: "x",
		CreatedAt:   deadline.Add(-time.Hour),
		CompleteBy:  deadline,
		IsCompleted: false,
	}
	completed := open
	completed.IsCompleted = true

	t.Parallel()
	tests := []struct {
		name string
		task Task
		now  time.Time
		want bool
	}{
		{
			name: "completed never overdue",
			task: completed,
			now:  deadline.Add(time.Hour),
			want: false,
		},
		{
			name: "zero complete_by not overdue",
			task: Task{CompleteBy: time.Time{}, IsCompleted: false},
			now:  deadline,
			want: false,
		},
		{
			name: "now before deadline",
			task: open,
			now:  deadline.Add(-time.Nanosecond),
			want: false,
		},
		{
			name: "now equal deadline not overdue",
			task: open,
			now:  deadline,
			want: false,
		},
		{
			name: "now after deadline",
			task: open,
			now:  deadline.Add(time.Nanosecond),
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsOverdue(tt.task, tt.now); got != tt.want {
				t.Fatalf("IsOverdue(%+v, %v) = %v, want %v", tt.task, tt.now, got, tt.want)
			}
		})
	}
}
