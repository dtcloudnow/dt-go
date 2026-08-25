package dtgo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

const projectBasePath = "/openstack/projects"

type ProjectService interface {
	ListProjects(context.Context, interface{}) (ListProjectsResponse, string, error)
	ChangeProject(context.Context, string, interface{}) (string, error)
	GetProjectQuotas(context.Context, string, string, interface{}) (*ProjectQuotasResponse, string, error)
}

// QuotaUsage is a used/allowed pair. A quota of -1 means unlimited. RAM is
// reported in GiB (the API divides the OpenStack MiB value), everything else in
// whole units.
type QuotaUsage struct {
	Usage float64 `json:"usage"`
	Quota float64 `json:"quota"`
}

// StorageSpaceUsage is per storage type (one entry per volume type).
type StorageSpaceUsage struct {
	Name  string  `json:"name"`
	Usage float64 `json:"usage"`
	Quota float64 `json:"quota"`
}

// VMStatusSummary counts the project's VMs by state. InProgress covers any VM
// with a pending OpenStack task, regardless of its nominal status.
type VMStatusSummary struct {
	Count      int `json:"count"`
	Error      int `json:"error"`
	InProgress int `json:"inProgress"`
	Running    int `json:"running"`
	Stopped    int `json:"stopped"`
}

type ProjectQuotasResponse struct {
	Data struct {
		CPU          QuotaUsage          `json:"cpu"`
		RAM          QuotaUsage          `json:"ram"`
		FloatingIPs  QuotaUsage          `json:"floatingIPs"`
		StorageSpace []StorageSpaceUsage `json:"storageSpace"`
		VMStatus     VMStatusSummary     `json:"vmStatus"`

		// TopVms ranks the project's busiest VMs per metric. The entry shape is
		// assembled from Prometheus queries and is not pinned down by the API,
		// so it is left raw rather than guessed at — decode it yourself, or read
		// the raw response body that every method returns as its second value.
		TopVms struct {
			VCPU    json.RawMessage `json:"vcpu"`
			RAM     json.RawMessage `json:"ram"`
			Storage json.RawMessage `json:"storage"`
		} `json:"topVms"`
	} `json:"data"`
}

type ProjectServiceOp struct {
	client *Client
}

var _ ProjectService = &ProjectServiceOp{}

type Project struct {
	Name     string `json:"name"`
	ID       string `json:"id"`
	DomainID string `json:"domainId"`
}

type ListProjectsResponse struct {
	LastServerID  int       `json:"lastServerId"`
	LastProjectID string    `json:"lastProjectId"`
	LastProject   string    `json:"lastProject"`
	Projects      []Project `json:"projects"`
}

// ListProjects => List all projects
func (p *ProjectServiceOp) ListProjects(ctx context.Context, opt interface{}) (ListProjectsResponse, string, error) {
	path := projectBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return ListProjectsResponse{}, "", err
	}
	req, err := p.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListProjectsResponse{}, "", err
	}
	resp, err := p.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListProjectsResponse](resp)
	if err != nil {
		return ListProjectsResponse{}, resp, err
	}
	return jsonResp, resp, err
}

// ChangeProject => Change the current initialized project
func (p *ProjectServiceOp) ChangeProject(ctx context.Context, projectID string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s", projectBasePath, projectID)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := p.client.NewRequest(ctx, http.MethodPost, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := p.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// GetProjectQuotas => Quota usage for a project: CPU, RAM, floating IPs,
// per-type storage, a VM state breakdown and the top VMs per metric.
//
// Unlike most calls, serverId is part of the path here rather than the query
// string, so it is taken explicitly instead of being read from client.ServerId.
func (p *ProjectServiceOp) GetProjectQuotas(ctx context.Context, serverID string, projectID string, opt interface{}) (*ProjectQuotasResponse, string, error) {
	path := fmt.Sprintf("%s/quota/%s/%s", projectBasePath, serverID, projectID)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}

	req, err := p.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}

	resp, err := p.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*ProjectQuotasResponse](resp)
	if err != nil {
		return nil, resp, err
	}

	return jsonResp, resp, err
}
