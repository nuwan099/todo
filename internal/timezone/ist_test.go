package timezone

import (
	"testing"
	"time"
)

func TestIST_NotNil(t *testing.T) {
	loc := IST()
	if loc == nil {
		t.Fatal("nil location")
	}
	_, offset := time.Date(2026, 6, 1, 12, 0, 0, 0, loc).Zone()
	if offset != 5*60*60+30*60 {
		t.Fatalf("want +5:30 offset, got %d", offset)
	}
}
