// Package version carries build information injected at compile time.
//
// The variables are overridden by build.sh through -ldflags "-X"; when the
// binary is built without them (go build, go run, tests) the defaults below
// are used.
package version

import "fmt"

// Build information, set at link time.
var (
	// Version is the release version: an exact git tag if HEAD is tagged,
	// otherwise the content of the VERSION file, otherwise "dev".
	Version = "dev"
	// Commit is the short git hash of the built revision.
	Commit = "unknown"
	// Date is the UTC build date (YYYY-MM-DD).
	Date = "unknown"
)

// String returns a one-line summary, e.g.
// "1.0.0 (commit bd975db, 2026-12-28)".
func String() string {
	return fmt.Sprintf("%s (commit %s, %s)", Version, Commit, Date)
}
