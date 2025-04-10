package dtgo

import (
	"context"
	"net/http"
)

const flavorsBasePath = "/openstack/flavors"

type FlavorsService interface {
	ListFlavors(context.Context, interface{}) (ListFlavors, string, error)
	ListLoadBalancerFlavors(context.Context, interface{}) (ListLoadBalancerFlavors, string, error)
}

type FlavorsServiceOp struct {
	client *Client
}

var _ FlavorsService = &FlavorsServiceOp{}

type ListFlavors []struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	VCPUs int    `json:"vcpus"`
	RAM   string `json:"ram"`
}

type ListLoadBalancerFlavors []struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	RAM   string `json:"ram"`
	VCPUs int    `json:"vcpus"`
	HA    bool   `json:"ha"`
}

// ListFlavors that retrieves the list of available flavors
func (f *FlavorsServiceOp) ListFlavors(ctx context.Context, opt interface{}) (ListFlavors, string, error) {
	path := flavorsBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := f.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := f.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListFlavors](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// ListLoadBalancerFlavors that retrieves the list of available flavors for load balancers
func (f *FlavorsServiceOp) ListLoadBalancerFlavors(ctx context.Context, opt interface{}) (ListLoadBalancerFlavors, string, error) {
	path := flavorsBasePath + "/loadbalancer"
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := f.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := f.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListLoadBalancerFlavors](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}
