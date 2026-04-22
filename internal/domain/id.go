package domain

import (
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"strings"
)

// idLength is the rendered length of a task id: 5 random bytes encoded with
// base32 (no padding) yields exactly 8 ASCII characters. At MVP scale (~500
// tasks per NFR-P1) the birthday-bound collision probability is roughly
// 500^2 / (2 * 32^8) ≈ 1 / 8.6e9 — negligible. The constructor still retries
// on collisions defensively (see NewTask).
const idLength = 8

// IDGenerator produces opaque, URL-safe, copy-pastable task identifiers.
// Implementations must return non-empty strings; collisions are tolerated by
// callers (NewTask retries) but should be vanishingly rare for production
// generators backed by a CSPRNG.
type IDGenerator func() string

// NewIDGenerator returns an [IDGenerator] backed by crypto/rand. It panics
// only if the OS CSPRNG is unavailable, which crypto/rand documents as a
// fatal-class condition; production callers do not need to recover from it.
func NewIDGenerator() IDGenerator {
	enc := base32.StdEncoding.WithPadding(base32.NoPadding)
	return func() string {
		var b [5]byte
		if _, err := rand.Read(b[:]); err != nil {
			panic(fmt.Errorf("domain: crypto/rand failed: %w", err))
		}
		return strings.ToLower(enc.EncodeToString(b[:]))
	}
}
