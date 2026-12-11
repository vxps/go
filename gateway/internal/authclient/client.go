package authclient

import (
	"context"

	"google.golang.org/grpc"

	authv1 "gateway/auth/v1"
	"gateway/internal/models"
)

type Client struct {
	api authv1.AuthServiceClient
}

func New(conn grpc.ClientConnInterface) *Client {
	return &Client{api: authv1.NewAuthServiceClient(conn)}
}

func (c *Client) Register(ctx context.Context, creds models.Credentials) (models.User, error) {
	resp, err := c.api.Register(ctx, &authv1.RegisterRequest{Login: creds.Login, Password: creds.Password})
	if err != nil {
		return models.User{}, err
	}
	return models.User{ID: resp.GetId(), Login: resp.GetLogin()}, nil
}

func (c *Client) Login(ctx context.Context, creds models.Credentials) (models.Token, error) {
	resp, err := c.api.Login(ctx, &authv1.LoginRequest{Login: creds.Login, Password: creds.Password})
	if err != nil {
		return models.Token{}, err
	}
	return models.Token{
		AccessToken: resp.GetAccessToken(),
		TokenType:   resp.GetTokenType(),
		ExpiresIn:   resp.GetExpiresIn(),
	}, nil
}
