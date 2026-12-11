package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"auth/internal/domain"
)

type Service interface {
	Register(ctx context.Context, creds domain.Credentials) (domain.User, error)
	Login(ctx context.Context, creds domain.Credentials) (domain.Token, error)
}

type AuthService struct {
	users  domain.UserRepository
	hasher domain.PasswordHasher
	tokens domain.TokenIssuer
}

func New(users domain.UserRepository, hasher domain.PasswordHasher, tokens domain.TokenIssuer) *AuthService {
	return &AuthService{users: users, hasher: hasher, tokens: tokens}
}

func (s *AuthService) Register(ctx context.Context, creds domain.Credentials) (domain.User, error) {
	creds.Login = strings.TrimSpace(creds.Login)
	if err := creds.Validate(); err != nil {
		return domain.User{}, err
	}

	hash, err := s.hasher.Hash(creds.Password)
	if err != nil {
		return domain.User{}, fmt.Errorf("hash password: %w", err)
	}

	user, err := s.users.Create(ctx, creds.Login, hash)
	if err != nil {
		if errors.Is(err, domain.ErrUserExists) {
			return domain.User{}, err
		}
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}
	return user, nil
}

func (s *AuthService) Login(ctx context.Context, creds domain.Credentials) (domain.Token, error) {
	creds.Login = strings.TrimSpace(creds.Login)

	user, err := s.users.GetByLogin(ctx, creds.Login)
	if errors.Is(err, domain.ErrUserNotFound) {
		return domain.Token{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return domain.Token{}, fmt.Errorf("get user: %w", err)
	}

	if err := s.hasher.Compare(user.PasswordHash, creds.Password); err != nil {
		return domain.Token{}, domain.ErrInvalidCredentials
	}

	token, err := s.tokens.Issue(user)
	if err != nil {
		return domain.Token{}, fmt.Errorf("issue token: %w", err)
	}
	return token, nil
}
