package domain

import "testing"

func TestNewIDGenerator_ProducesFixedLengthLowercaseBase32(t *testing.T) {
	t.Parallel()
	gen := NewIDGenerator()
	const allowed = "abcdefghijklmnopqrstuvwxyz234567"
	for i := 0; i < 32; i++ {
		id := gen()
		if len(id) != idLength {
			t.Fatalf("id %q: want length %d, got %d", id, idLength, len(id))
		}
		for _, r := range id {
			if !containsRune(allowed, r) {
				t.Fatalf("id %q contains disallowed rune %q (must be lowercase base32)", id, r)
			}
		}
	}
}

func TestNewIDGenerator_NoDuplicatesOver1000Calls(t *testing.T) {
	t.Parallel()
	gen := NewIDGenerator()
	seen := make(map[string]struct{}, 1000)
	for i := 0; i < 1000; i++ {
		id := gen()
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicate id %q at iteration %d", id, i)
		}
		seen[id] = struct{}{}
	}
}

func containsRune(s string, r rune) bool {
	for _, c := range s {
		if c == r {
			return true
		}
	}
	return false
}
