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
	Login(context.Context, LoginRequest) (*LoginResponse, string, error)
}

type AuthServiceOp struct {
	client *Client
}

var _ AuthService = &AuthServiceOp{}

// Login to CMP
func (a *AuthServiceOp) Login(ctx context.Context, opt LoginRequest) (*LoginResponse, string, error) {
	path := authBasePath
	path, err := addOptions(path, nil)
	if err != nil {
		return nil, "", err
	}

	req, err := a.client.NewRequest(ctx, http.MethodPost, path, opt)
	if err != nil {
		return nil, "", err
	}

	resp, err := a.client.Do(ctx, req, nil)
	if err != nil {
		return nil, resp, err
	}

	jsonData := StringToJSON(resp)
	data := &LoginResponse{
		AccessToken:  jsonData["accessToken"].(string),
		RefreshToken: jsonData["refreshToken"].(string),
		Root:         jsonData["root"].(bool),
	}

	return data, resp, err
}
