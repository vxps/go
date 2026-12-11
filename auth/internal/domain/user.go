package domain

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrValidation         = errors.New("validation error")
	ErrUserExists         = errors.New("user already exists")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid login or password")
)

var (
	ErrInvalidLogin    = fmt.Errorf("%w: login must be 3-64 characters without spaces", ErrValidation)
	ErrInvalidPassword = fmt.Errorf("%w: password must be 6-72 characters", ErrValidation)
)

type User struct {
	ID           int64
	Login        string
	PasswordHash string
}

type Credentials struct {
	Login    string
	Password string
}

func (c Credentials) Validate() error {
	login := strings.TrimSpace(c.Login)
	if len(login) < 3 || len(login) > 64 || strings.ContainsAny(login, " \t\n") {
		return ErrInvalidLogin
	}
	if len(c.Password) < 6 || len(c.Password) > 72 {
		return ErrInvalidPassword
	}
	return nil
}

type Token struct {
	AccessToken string
	ExpiresIn   time.Duration
}

type UserRepository interface {
	Create(ctx context.Context, login, passwordHash string) (User, error)
	GetByLogin(ctx context.Context, login string) (User, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) error
}

type TokenIssuer interface {
	Issue(user User) (Token, error)
}
