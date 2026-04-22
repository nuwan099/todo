package format

import (
	"testing"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/timezone"
)

func TestFormatDisplayTime_Zero(t *testing.T) {
	if s := FormatDisplayTime(time.Time{}); s != "" {
		t.Fatalf("zero time: want empty, got %q", s)
	}
}

func TestFormatDisplayTime_ISTRFC3339(t *testing.T) {
	tt := time.Date(2026, 4, 25, 17, 0, 0, 0, time.UTC)
	want := tt.In(timezone.IST()).Format(time.RFC3339)
	if got := FormatDisplayTime(tt); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFormatDisplayTime_InstantShownInIST(t *testing.T) {
	// 12:00 UTC-5 = 17:00 UTC = 22:30 IST
	loc := time.FixedZone("EST", -5*3600)
	tt := time.Date(2026, 4, 25, 12, 0, 0, 0, loc)
	want := tt.In(timezone.IST()).Format(time.RFC3339)
	if got := FormatDisplayTime(tt); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
