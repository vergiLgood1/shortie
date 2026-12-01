package seed

import (
	"fmt"
	"net/url"
	"strings"
)

// CheckDatabaseURL decides whether a seed may touch this database. Loopback is
// always fine; anything else needs SEED_ALLOW_REMOTE=1, because the demo
// fixture writes rows in global tables.
func CheckDatabaseURL(raw string, allowRemote bool) (loopback bool, err error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return false, fmt.Errorf("seed: parse DATABASE_URL: %w", err)
	}
	host := strings.ToLower(parsed.Hostname())
	if host == "" {
		return false, fmt.Errorf("seed: DATABASE_URL has no host")
	}

	loopback = host == "localhost" || host == "127.0.0.1" || host == "::1"
	if !loopback && !allowRemote {
		return false, fmt.Errorf("refusing to seed non-loopback database %q (set SEED_ALLOW_REMOTE=1)", host)
	}
	return loopback, nil
}
