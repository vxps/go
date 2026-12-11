package jwtauth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "test-secret-with-enough-length-123456"

func signToken(t *testing.T, secret string, method jwt.SigningMethod, claims jwt.RegisteredClaims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestVerify(t *testing.T) {
	verifier, err := NewVerifier(testSecret)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	valid := jwt.RegisteredClaims{
		Subject:   "42",
		Issuer:    Issuer,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
	}

	expired := valid
	expired.ExpiresAt = jwt.NewNumericDate(now.Add(-time.Minute))

	wrongIssuer := valid
	wrongIssuer.Issuer = "someone-else"

	badSubject := valid
	badSubject.Subject = "alice"

	noExpiry := valid
	noExpiry.ExpiresAt = nil

	tests := []struct {
		name    string
		token   string
		wantID  int64
		wantErr bool
	}{
		{name: "valid", token: signToken(t, testSecret, jwt.SigningMethodHS256, valid), wantID: 42},
		{name: "expired", token: signToken(t, testSecret, jwt.SigningMethodHS256, expired), wantErr: true},
		{name: "wrong secret", token: signToken(t, "another-secret-another-secret-12345", jwt.SigningMethodHS256, valid), wantErr: true},
		{name: "wrong issuer", token: signToken(t, testSecret, jwt.SigningMethodHS256, wrongIssuer), wantErr: true},
		{name: "wrong algorithm", token: signToken(t, testSecret, jwt.SigningMethodHS512, valid), wantErr: true},
		{name: "subject is not id", token: signToken(t, testSecret, jwt.SigningMethodHS256, badSubject), wantErr: true},
		{name: "no expiry", token: signToken(t, testSecret, jwt.SigningMethodHS256, noExpiry), wantErr: true},
		{name: "garbage", token: "not-a-token", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID, err := verifier.Verify(tt.token)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Verify() error = %v, wantErr %v", err, tt.wantErr)
			}
			if userID != tt.wantID {
				t.Fatalf("Verify() userID = %d, want %d", userID, tt.wantID)
			}
		})
	}
}
