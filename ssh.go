package godo

import (
	"context"
	"net/http"
)

const sshKeysBasePath = "/openstack/sshkeys"

type List []struct {
	Name    string `json:"name"`
	Created string `json:"created"`
}

type SSHKeysService interface {
	List(context.Context, interface{}) (List, *Response, error)
}

type SSHKeysServiceOp struct {
	client *Client
}

var _ SSHKeysService = &SSHKeysServiceOp{}

// List all SSH keys
func (s *SSHKeysServiceOp) List(ctx context.Context, opt interface{}) (List, *Response, error) {
	path := sshKeysBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, nil, err
	}

	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, nil, err
	}

	resp, err := s.client.Do(ctx, req, nil)
	if err != nil {
		return nil, resp, err
	}

	return nil, resp, err
}
