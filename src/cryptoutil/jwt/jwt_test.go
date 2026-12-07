package jwt

import (
	"testing"
	"time"

	jwtpkg "github.com/golang-jwt/jwt/v5"
)

func TestJWTEncDecRoundTrip(t *testing.T) {
	ed := NewJWTEncDec("test-secret")
	token, err := ed.ToToken(map[string]string{
		"uid":  "42",
		"user": "alice",
		"role": "admin",
	}, time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("ToToken failed: %v", err)
	}

	claims, err := ed.FromToken(token, map[string]string{"uid": "", "user": "", "role": ""})
	if err != nil {
		t.Fatalf("FromToken failed: %v", err)
	}
	if claims["uid"] != "42" || claims["user"] != "alice" || claims["role"] != "admin" {
		t.Fatalf("unexpected claims: %#v", claims)
	}
}

func TestJWTEncDecRejectsExpiredToken(t *testing.T) {
	ed := NewJWTEncDec("test-secret")
	token, err := ed.ToToken(map[string]string{"uid": "1", "user": "a", "role": "user"}, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("ToToken failed: %v", err)
	}

	if _, err := ed.FromToken(token, map[string]string{"uid": "", "user": "", "role": ""}); err == nil {
		t.Fatal("expected expired token to be rejected")
	}
}

func TestJWTEncDecRejectsWrongAlgorithm(t *testing.T) {
	ed := NewJWTEncDec("test-secret")
	claims := &Claims{
		RegisteredClaims: jwtpkg.RegisteredClaims{ExpiresAt: jwtpkg.NewNumericDate(time.Now().Add(time.Hour))},
		UID:              "1",
		User:             "a",
		Role:             "user",
	}
	token, err := jwtpkg.NewWithClaims(jwtpkg.SigningMethodHS384, claims).SignedString([]byte("test-secret"))
	if err != nil {
		t.Fatalf("sign failed: %v", err)
	}

	if _, err := ed.FromToken(token, map[string]string{"uid": "", "user": "", "role": ""}); err == nil {
		t.Fatal("expected HS384 token to be rejected")
	}
}

func TestJWTEncDecRejectsEmptySecret(t *testing.T) {
	ed := NewJWTEncDec("")
	if _, err := ed.ToToken(map[string]string{"uid": "1", "user": "a", "role": "user"}, time.Now().Add(time.Hour)); err != ErrEmptySecret {
		t.Fatalf("expected ErrEmptySecret, got %v", err)
	}
}
