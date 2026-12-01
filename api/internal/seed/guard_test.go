package seed_test

import (
	"testing"

	"github.com/vergiLgood1/shortie/api/internal/seed"
)

func TestCheckDatabaseURL(t *testing.T) {
	cases := []struct {
		name     string
		url      string
		allow    bool
		wantLoop bool
		wantErr  bool
	}{
		{"loopback ipv4", "postgres://postgres@127.0.0.1:55432/shortie", false, true, false},
		{"localhost", "postgres://postgres@localhost:5432/shortie", false, true, false},
		{"ipv6", "postgres://postgres@[::1]:5432/shortie", false, true, false},
		{"remote refused", "postgres://user:pw@db.example.com:5432/shortie", false, false, true},
		{"remote allowed", "postgres://user:pw@db.example.com:5432/shortie", true, false, false},
		{"not a url", "://bad", false, false, true},
		{"query host override", "postgres://postgres@127.0.0.1:55432/shortie?host=db.example.com", false, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			loopback, err := seed.CheckDatabaseURL(tc.url, tc.allow)
			if (err != nil) != tc.wantErr {
				t.Fatalf("CheckDatabaseURL() error = %v, wantErr %v", err, tc.wantErr)
			}
			if loopback != tc.wantLoop {
				t.Fatalf("CheckDatabaseURL() loopback = %v, want %v", loopback, tc.wantLoop)
			}
		})
	}
}
