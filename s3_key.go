package dtgo

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
)

const s3KeysBasePath = "/cms/client/s3-keys"

// S3KeyService manages the access keys of an S3 object storage service bought
// in the console. Keys are reached through the service's id (serviceId).
type S3KeyService interface {
	List(ctx context.Context, serviceID int) (*ListS3Keys, string, error)
	Create(ctx context.Context, serviceID int) (*CreateS3Key, string, error)
	Delete(ctx context.Context, serviceID int, keyID string) (string, error)
}

type S3KeyServiceOp struct {
	client *Client
}

var _ S3KeyService = &S3KeyServiceOp{}

// ListS3Keys describes the service and its endpoint. It names one key, not
// every key, and no secret: a secret is only returned when a key is created.
type ListS3Keys struct {
	Result  string `json:"result"`
	Message string `json:"message"`
	Data    struct {
		Server struct {
			Settings struct {
				PanelLoginURL string `json:"panelLoginUrl"`
				APIEndpoint   string `json:"apiEndpoint"`
			} `json:"settings"`
		} `json:"server"`
		// S3User is the service's storage user, named by its first key's id.
		S3User []struct {
			ID string `json:"id"`
		} `json:"s3User"`
		KeysCount int `json:"keysCount"`
	} `json:"data"`
}

type CreateS3Key struct {
	Result  string `json:"result"`
	Message string `json:"message"`
	Data    struct {
		// KeyID is the access key id; SecretKey is shown only here.
		KeyID     string `json:"keyId"`
		SecretKey string `json:"secretKey"`
		KeysCount int    `json:"keysCount"`
	} `json:"data"`
}

// List returns the service's endpoint.
func (s *S3KeyServiceOp) List(ctx context.Context, serviceID int) (*ListS3Keys, string, error) {
	path := fmt.Sprintf("%s?serviceId=%d", s3KeysBasePath, serviceID)

	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}

	resp, err := s.client.Do(ctx, req, nil)
	if err != nil {
		return nil, resp, err
	}
	jsonResp, err := UnmarshalJSON[ListS3Keys](resp)
	if err != nil {
		return nil, resp, err
	}
	return &jsonResp, resp, nil
}

// Create adds a key to the service and returns it with its secret.
func (s *S3KeyServiceOp) Create(ctx context.Context, serviceID int) (*CreateS3Key, string, error) {
	body := struct {
		ServiceID int `json:"serviceId"`
	}{serviceID}

	req, err := s.client.NewRequest(ctx, http.MethodPost, s3KeysBasePath, body)
	if err != nil {
		return nil, "", err
	}

	resp, err := s.client.Do(ctx, req, nil)
	if err != nil {
		return nil, resp, err
	}
	jsonResp, err := UnmarshalJSON[CreateS3Key](resp)
	if err != nil {
		return nil, resp, err
	}
	return &jsonResp, resp, nil
}

// Delete removes a key from the service.
func (s *S3KeyServiceOp) Delete(ctx context.Context, serviceID int, keyID string) (string, error) {
	path := fmt.Sprintf("%s/%s?serviceId=%d", s3KeysBasePath, url.PathEscape(keyID), serviceID)

	req, err := s.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}

	return s.client.Do(ctx, req, nil)
}
