package domain

import (
	"errors"
	"strings"
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/timezone"
)

// ErrEmptyCompleteByString is returned when the trimmed complete-by string is empty.
var ErrEmptyCompleteByString = errors.New("domain: complete-by is empty")

// ParseCompleteBy parses a --complete-by flag value: an RFC 3339 timestamp, or the sentinel
// "EOB" (case-insensitive; "end of business") meaning today at 17:00 IST (Asia/Kolkata).
func ParseCompleteBy(s string, now time.Time) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, ErrEmptyCompleteByString
	}
	if strings.EqualFold(s, "EOB") {
		ist := timezone.IST()
		y, m, d := now.In(ist).Date()
		return time.Date(y, m, d, 17, 0, 0, 0, ist), nil
	}
	return time.Parse(time.RFC3339, s)
}
