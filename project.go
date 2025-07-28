package dtgo

import (
	"context"
	"fmt"
	"net/http"
)

const projectBasePath = "/openstack/projects"

type ProjectService interface {
	ListProjects(context.Context, interface{}) (ListProjectsResponse, string, error)
	ChangeProject(context.Context, string, interface{}) (string, error)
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
