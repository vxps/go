package security

import (
	"strconv"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"auth/internal/domain"
)

func TestBcryptHasher(t *testing.T) {
	hasher := NewBcryptHasher()

	hash, err := hasher.Hash("secret123")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "secret123" {
		t.Fatal("hash must differ from password")
	}
	if err := hasher.Compare(hash, "secret123"); err != nil {
		t.Fatalf("correct password rejected: %v", err)
	}
	if err := hasher.Compare(hash, "wrong"); err == nil {
		t.Fatal("wrong password accepted")
	}
}

func TestJWTIssuer(t *testing.T) {
	const secret = "test-secret-with-enough-length-123456"

	issuer, err := NewJWTIssuer(secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	token, err := issuer.Issue(domain.User{ID: 42, Login: "alice"})
	if err != nil {
		t.Fatal(err)
	}
	if token.ExpiresIn != time.Hour {
		t.Fatalf("ExpiresIn = %v, want 1h", token.ExpiresIn)
	}

	claims := &jwt.RegisteredClaims{}
	_, err = jwt.ParseWithClaims(token.AccessToken, claims, func(*jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithIssuer(Issuer))
	if err != nil {
		t.Fatalf("token is not valid: %v", err)
	}
	if claims.Subject != strconv.Itoa(42) {
		t.Fatalf("subject = %s, want 42", claims.Subject)
	}

	if _, err := NewJWTIssuer("", time.Hour); err == nil {
		t.Fatal("empty secret must be rejected")
	}
}
