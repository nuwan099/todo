package domain

import (
	"testing"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/timezone"
)

func TestParseCompleteBy_EOB_IST1700(t *testing.T) {
	ist := timezone.IST()
	ref := time.Date(2026, 4, 21, 9, 30, 0, 0, time.UTC)
	got, err := ParseCompleteBy("EOB", ref)
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 4, 21, 17, 0, 0, 0, ist)
	if !got.Equal(want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestParseCompleteBy_EOB_CaseInsensitive(t *testing.T) {
	ref := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	for _, in := range []string{"eob", "EOB", " Eob "} {
		got, err := ParseCompleteBy(in, ref)
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}
		if h, m, s := got.Clock(); h != 17 || m != 0 || s != 0 {
			t.Fatalf("%q: got time %02d:%02d:%02d", in, h, m, s)
		}
	}
}

func TestParseCompleteBy_RFC3339(t *testing.T) {
	got, err := ParseCompleteBy("2026-04-25T17:00:00Z", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if got.UTC().Format(time.RFC3339) != "2026-04-25T17:00:00Z" {
		t.Fatalf("got %v", got)
	}
}

func TestParseCompleteBy_Empty(t *testing.T) {
	_, err := ParseCompleteBy("   ", time.Now())
	if err == nil {
		t.Fatal("want error")
	}
}
