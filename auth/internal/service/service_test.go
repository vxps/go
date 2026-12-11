package service

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"auth/internal/domain"
)

type memoryUsers struct {
	mu     sync.Mutex
	users  map[string]domain.User
	nextID int64
}

func newMemoryUsers() *memoryUsers {
	return &memoryUsers{users: make(map[string]domain.User)}
}

func (r *memoryUsers) Create(_ context.Context, login, hash string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.users[login]; ok {
		return domain.User{}, domain.ErrUserExists
	}
	r.nextID++
	user := domain.User{ID: r.nextID, Login: login, PasswordHash: hash}
	r.users[login] = user
	return user, nil
}

func (r *memoryUsers) GetByLogin(_ context.Context, login string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	user, ok := r.users[login]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return user, nil
}

type plainHasher struct{}

func (plainHasher) Hash(password string) (string, error) {
	return "hashed:" + password, nil
}

func (plainHasher) Compare(hash, password string) error {
	if hash != "hashed:"+password {
		return errors.New("mismatch")
	}
	return nil
}

type fakeIssuer struct{}

func (fakeIssuer) Issue(user domain.User) (domain.Token, error) {
	return domain.Token{AccessToken: "token-" + user.Login, ExpiresIn: time.Hour}, nil
}

func newTestService() (*AuthService, *memoryUsers) {
	users := newMemoryUsers()
	return New(users, plainHasher{}, fakeIssuer{}), users
}

func TestRegister(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name    string
		before  []domain.Credentials
		creds   domain.Credentials
		wantErr error
	}{
		{name: "new user", creds: domain.Credentials{Login: "alice", Password: "secret123"}},
		{name: "trims login", creds: domain.Credentials{Login: "  bob  ", Password: "secret123"}},
		{
			name:    "duplicate login",
			before:  []domain.Credentials{{Login: "alice", Password: "secret123"}},
			creds:   domain.Credentials{Login: "alice", Password: "another1"},
			wantErr: domain.ErrUserExists,
		},
		{name: "invalid password", creds: domain.Credentials{Login: "alice", Password: "1"}, wantErr: domain.ErrValidation},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, users := newTestService()
			for _, c := range tt.before {
				if _, err := svc.Register(ctx, c); err != nil {
					t.Fatal(err)
				}
			}

			user, err := svc.Register(ctx, tt.creds)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Register() error = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}

			if user.ID == 0 || user.Login != strings.TrimSpace(tt.creds.Login) {
				t.Fatalf("unexpected user %+v", user)
			}
			stored, _ := users.GetByLogin(ctx, user.Login)
			if stored.PasswordHash == tt.creds.Password {
				t.Fatal("password must be stored as hash")
			}
		})
	}
}

func TestLogin(t *testing.T) {
	ctx := context.Background()
	svc, _ := newTestService()
	if _, err := svc.Register(ctx, domain.Credentials{Login: "alice", Password: "secret123"}); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		creds   domain.Credentials
		wantErr error
	}{
		{name: "correct password", creds: domain.Credentials{Login: "alice", Password: "secret123"}},
		{name: "wrong password", creds: domain.Credentials{Login: "alice", Password: "wrong123"}, wantErr: domain.ErrInvalidCredentials},
		{name: "unknown user", creds: domain.Credentials{Login: "nobody", Password: "secret123"}, wantErr: domain.ErrInvalidCredentials},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := svc.Login(ctx, tt.creds)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Login() error = %v, want %v", err, tt.wantErr)
			}
			if err == nil && token.AccessToken == "" {
				t.Fatal("empty token")
			}
		})
	}
}
