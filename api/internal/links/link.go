package links

import "errors"

// Link is the minimum a redirect needs. Richer fields stay in sqlcgen.Link.
type Link struct {
	ID          int64
	Slug        string
	Destination string
}

var ErrNotFound = errors.New("link: not found")

var reserved = map[string]struct{}{
	"api": {}, "admin": {}, "dashboard": {}, "login": {}, "signup": {},
	"logout": {}, "report": {}, "health": {}, "static": {},
	"favicon.ico": {}, "robots.txt": {},
}

// IsReserved reports whether a slug would collide with a route the app owns.
func IsReserved(slug string) bool {
	_, ok := reserved[slug]
	return ok
}
