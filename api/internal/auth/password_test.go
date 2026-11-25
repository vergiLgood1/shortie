package auth_test

import (
	"testing"

	"github.com/vergiLgood1/shortie/api/internal/auth"
)

func TestArgon2idRoundTrip(t *testing.T) {
	encoded, err := auth.HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	if !auth.VerifyPassword(encoded, "correct horse battery staple") {
		t.Fatal("VerifyPassword() = false, want true for the same password")
	}
	if auth.VerifyPassword(encoded, "wrong password") {
		t.Fatal("VerifyPassword() = true, want false for a wrong password")
	}

	second, err := auth.HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword() second error = %v", err)
	}
	if encoded == second {
		t.Fatal("two hashes are identical, want a unique salt per hash")
	}
}
