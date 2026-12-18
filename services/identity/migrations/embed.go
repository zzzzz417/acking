package migrations

import (
	"embed"
	"fmt"
	"strconv"
	"strings"
)

// SQL is embedded for the golang-migrate command; the API main never alters schema.
// It contains the versioned up and down scripts packaged with this binary.
//
//go:embed *.sql
var SQL embed.FS

// LatestVersion returns the highest numeric prefix among the embedded *.up.sql files.
// It returns an error for an invalid version prefix or when no positive up version exists.
func LatestVersion() (uint, error) {
	entries, err := SQL.ReadDir(".")
	if err != nil {
		return 0, fmt.Errorf("read embedded migrations: %w", err)
	}
	var latest uint64
	for _, entry := range entries {
		prefix, ok := strings.CutSuffix(entry.Name(), ".up.sql")
		if !ok {
			continue
		}
		digits, _, _ := strings.Cut(prefix, "_")
		version, err := strconv.ParseUint(digits, 10, 32)
		if err != nil {
			return 0, fmt.Errorf("parse migration version from %q: %w", entry.Name(), err)
		}
		latest = max(latest, version)
	}
	if latest == 0 {
		return 0, fmt.Errorf("no embedded up migrations found")
	}
	return uint(latest), nil
}
