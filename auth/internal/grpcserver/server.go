package grpcserver

import (
	"context"
	"errors"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	authv1 "auth/auth/v1"
	"auth/internal/domain"
	"auth/internal/service"
)

type Server struct {
	authv1.UnimplementedAuthServiceServer
	svc service.Service
}

func New(svc service.Service) *Server {
	return &Server{svc: svc}
}

func (s *Server) Register(ctx context.Context, req *authv1.RegisterRequest) (*authv1.User, error) {
	user, err := s.svc.Register(ctx, domain.Credentials{Login: req.GetLogin(), Password: req.GetPassword()})
	if err != nil {
		return nil, toStatusError(err)
	}
	return &authv1.User{Id: user.ID, Login: user.Login}, nil
}

func (s *Server) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	token, err := s.svc.Login(ctx, domain.Credentials{Login: req.GetLogin(), Password: req.GetPassword()})
	if err != nil {
		return nil, toStatusError(err)
	}
	return &authv1.LoginResponse{
		AccessToken: token.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int64(token.ExpiresIn.Seconds()),
	}, nil
}

func toStatusError(err error) error {
	switch {
	case errors.Is(err, domain.ErrValidation):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, domain.ErrUserExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, domain.ErrInvalidCredentials):
		return status.Error(codes.Unauthenticated, err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "request timed out")
	default:
		log.Printf("internal error: %v", err)
		return status.Error(codes.Internal, "internal error")
	}
}
