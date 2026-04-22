package format

import (
	"time"

	"github.com/simple-demo-app-for-bmad/todo/internal/timezone"
)

// FormatDisplayTime returns a single canonical string for showing an instant in CLI
// output. Values are shown in IST (Asia/Kolkata) as RFC 3339 (second precision).
// Epic 3 list columns for CREATED and DUE must use this helper so table cells match
// mutation feedback lines.
//
// The zero time yields an empty string (callers should not normally format a missing
// deadline — add always has complete-by).
func FormatDisplayTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(timezone.IST()).Format(time.RFC3339)
}
