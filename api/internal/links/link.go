package links

import (
	"errors"
	"time"
)

// Link is the API shape. Nullable columns collapse to zero values.
type Link struct {
	ID          int64
	UserID      int64
	Slug        string
	Destination string
	Title       string
	ClickCount  int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Disabled    bool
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
