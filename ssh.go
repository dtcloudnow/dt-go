package dtgo

import (
	"context"
	"net/http"
	"time"
)

const sshKeysBasePath = "/openstack/sshkeys"

type SSHKeysService interface {
	List(context.Context, interface{}) (ListSshKeys, string, error)
	Create(context.Context, CreateSshKeyParams, interface{}) (*CreateSshKey, string, error)
	GetDetails(context.Context, string, interface{}) (*GetSshKeyDetails, string, error)
	Delete(context.Context, string, interface{}) (string, error)
	Generate(context.Context, interface{}) (*GenerateSshKey, string, error)
}

type SSHKeysServiceOp struct {
	client *Client
}

var _ SSHKeysService = &SSHKeysServiceOp{}

type ListSshKeys []struct {
	Name    string `json:"name"`
	Created string `json:"created"`
}

type CreateSshKeyParams struct {
	Name      string `json:"name"`
	PublicKey string `json:"publicKey"`
}

type CreateSshKey struct {
	Keypair struct {
		Name        string    `json:"name"`
		PublicKey   string    `json:"public_key"`
		Fingerprint string    `json:"fingerprint"`
		CreatedAt   time.Time `json:"created_at"`
		UserID      string    `json:"user_id"`
	} `json:"keypair"`
}

type GetSshKeyDetails struct {
	Keypair struct {
		Name        string    `json:"name"`
		PublicKey   string    `json:"public_key"`
		Fingerprint string    `json:"fingerprint"`
		CreatedAt   time.Time `json:"created_at"`
		UserID      string    `json:"user_id"`
		Deleted     bool      `json:"deleted"`
		DeletedAt   time.Time `json:"deleted_at"`
		Id          int       `json:"id"`
		UpdatedAt   time.Time `json:"updated_at"`
	} `json:"keypair"`
}

type GenerateSshKey struct {
	Base64PublicKey  string `json:"base64PublicKey"`
	Base64PrivateKey string `json:"base64PrivateKey"`
}

// List all SSH keys
func (s *SSHKeysServiceOp) List(ctx context.Context, opt interface{}) (ListSshKeys, string, error) {
	path := sshKeysBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}

	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}

	resp, err := s.client.Do(ctx, req, nil)

	jsonResp, _ := UnmarshalJSON[ListSshKeys](resp)
	if err != nil {
		return nil, resp, err
	}

	return jsonResp, resp, err
}

func (s *SSHKeysServiceOp) Create(ctx context.Context, createRequest CreateSshKeyParams, opt interface{}) (*CreateSshKey, string, error) {
	path := sshKeysBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}

	req, err := s.client.NewRequest(ctx, http.MethodPost, path, createRequest)
	if err != nil {
		return nil, "", err
	}
	resp, err := s.client.Do(ctx, req, nil)

	jsonResp, _ := UnmarshalJSON[*CreateSshKey](resp)
	return jsonResp, resp, err
}

func (s *SSHKeysServiceOp) GetDetails(ctx context.Context, keyName string, opt interface{}) (*GetSshKeyDetails, string, error) {
	path := sshKeysBasePath + "/" + keyName + "/details"
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := s.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*GetSshKeyDetails](resp)

	return jsonResp, resp, err
}

func (s *SSHKeysServiceOp) Delete(ctx context.Context, keyName string, opt interface{}) (string, error) {
	path := sshKeysBasePath + "/" + keyName
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := s.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := s.client.Do(ctx, req, nil)

	return resp, err
}

func (s *SSHKeysServiceOp) Generate(ctx context.Context, opt interface{}) (*GenerateSshKey, string, error) {
	path := sshKeysBasePath + "/generate"
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := s.client.NewRequest(ctx, http.MethodPost, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := s.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*GenerateSshKey](resp)
	return jsonResp, resp, err
}
