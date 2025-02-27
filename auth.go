package godo

import (
	"context"
	"net/http"
)

const authBasePath = "/auth/login"

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	Root         bool   `json:"root"`
}

type AuthService interface {
	Login(context.Context, LoginRequest) (*LoginResponse, *Response, error)
}

type AuthServiceOp struct {
	client *Client
}

var _ AuthService = &AuthServiceOp{}

// Login to CMP
func (a *AuthServiceOp) Login(ctx context.Context, opt LoginRequest) (*LoginResponse, *Response, error) {
	path := authBasePath
	path, err := addOptions(path, nil)
	if err != nil {
		return nil, nil, err
	}

	req, err := a.client.NewRequest(ctx, http.MethodPost, path, opt)
	if err != nil {
		return nil, nil, err
	}

	resp, err := a.client.Do(ctx, req, nil)
	if err != nil {
		return nil, resp, err
	}

	return nil, resp, err
}
