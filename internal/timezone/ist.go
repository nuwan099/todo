package timezone

import (
	"sync"
	"time"
)

var (
	istOnce sync.Once
	istLoc  *time.Location
)

// IST returns Asia/Kolkata (Indian Standard Time). If the IANA database cannot load it,
// a fixed UTC+5:30 zone is used so CLI and JSON still behave consistently.
func IST() *time.Location {
	istOnce.Do(func() {
		loc, err := time.LoadLocation("Asia/Kolkata")
		if err != nil {
			istLoc = time.FixedZone("IST", 5*60*60+30*60)
			return
		}
		istLoc = loc
	})
	return istLoc
}
