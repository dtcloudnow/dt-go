package dtgo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

const limitsBasePath = "/openstack/limits"

type LimitsService interface {
	ListProjectQuotas(context.Context, string, interface{}) (*ListProjectQuotas, string, error)
}

type LimitsServiceOp struct {
	client *Client
}

var _ LimitsService = &LimitsServiceOp{}

type ListProjectQuotas struct {
	ID     string                 `json:"id"`
	Quotas map[string]interface{} `json:"quotas"`
}

// ListProjectQuotas retrieves the project quotas for a given project ID.
func (l *LimitsServiceOp) ListProjectQuotas(ctx context.Context, pid string, opt interface{}) (*ListProjectQuotas, string, error) {
	path := fmt.Sprintf("%s/%s", limitsBasePath, pid)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := l.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := l.client.Do(ctx, req, nil)
	if err != nil {
		return nil, "", err
	}
	var rawResponse map[string]interface{}
	if err := json.Unmarshal([]byte(resp), &rawResponse); err != nil {
		return nil, "", err
	}
	id, ok := rawResponse["id"].(string)
	if !ok {
		return nil, "", fmt.Errorf("missing or invalid 'id' field")
	}
	quotas := make(map[string]interface{})
	for key, value := range rawResponse {
		if key != "id" {
			value := value.(float64)
			if value == -1 {
				quotas[key] = "Unlimited"
			} else {
				quotas[key] = value
			}
		}
	}
	quotasResponse := &ListProjectQuotas{
		ID:     id,
		Quotas: quotas,
	}
	return quotasResponse, resp, nil
}
