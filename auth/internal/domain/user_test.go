package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestCredentialsValidate(t *testing.T) {
	tests := []struct {
		name    string
		creds   Credentials
		wantErr error
	}{
		{name: "valid", creds: Credentials{Login: "alice", Password: "secret123"}},
		{name: "short login", creds: Credentials{Login: "al", Password: "secret123"}, wantErr: ErrInvalidLogin},
		{name: "login with space", creds: Credentials{Login: "al ice", Password: "secret123"}, wantErr: ErrInvalidLogin},
		{name: "long login", creds: Credentials{Login: strings.Repeat("a", 65), Password: "secret123"}, wantErr: ErrInvalidLogin},
		{name: "short password", creds: Credentials{Login: "alice", Password: "12345"}, wantErr: ErrInvalidPassword},
		{name: "long password", creds: Credentials{Login: "alice", Password: strings.Repeat("p", 73)}, wantErr: ErrInvalidPassword},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.creds.Validate(); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Validate() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
