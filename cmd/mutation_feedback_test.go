package cmd

import (
	"strings"
	"testing"
)

func TestMutationFeedbackWriters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		write func(*strings.Builder) (int, error)
		want  string
	}{
		{
			name: "add",
			write: func(b *strings.Builder) (int, error) {
				return WriteAddSuccess(b, "abcd1234", "Apr 20, 2026 12:00 UTC", "Apr 25, 2026 17:00 UTC")
			},
			want: "Added task abcd1234. Created: Apr 20, 2026 12:00 UTC. Due: Apr 25, 2026 17:00 UTC.\n",
		},
		{
			name: "done",
			write: func(b *strings.Builder) (int, error) {
				return WriteDoneSuccess(b, "open1111")
			},
			want: "Marked task open1111 done.\n",
		},
		{
			name: "purge_success",
			write: func(b *strings.Builder) (int, error) {
				return WritePurgeSuccess(b)
			},
			want: "Purged all tasks.\n",
		},
		{
			name: "purge_empty",
			write: func(b *strings.Builder) (int, error) {
				return WritePurgeEmpty(b)
			},
			want: "No tasks to purge.\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var b strings.Builder
			n, err := tt.write(&b)
			if err != nil {
				t.Fatalf("write: %v", err)
			}
			if got := b.String(); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
			if n != len(tt.want) {
				t.Fatalf("returned byte count: got %d, want %d", n, len(tt.want))
			}
		})
	}
}
