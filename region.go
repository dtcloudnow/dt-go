package dtgo

import (
	"context"
	"net/http"
	"strconv"
)

const regionBasePath = "/openstack/regions"

type ListRegionsResponse struct {
	Regions []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"regions"`
}

type RegionService interface {
	ListRegions(context.Context) (ListRegionsResponse, string, error)
}

type RegionServiceOp struct {
	client *Client
}

var _ RegionService = &RegionServiceOp{}

// ListRegions => List all regions
func (r *RegionServiceOp) ListRegions(ctx context.Context) (ListRegionsResponse, string, error) {
	path := regionBasePath

	req, err := r.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListRegionsResponse{}, "", err
	}

	resp, err := r.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListRegionsResponse](resp)
	if err != nil {
		return ListRegionsResponse{}, resp, err
	}
	if len(jsonResp.Regions) != 0 {
		r.client.ServerId = strconv.Itoa(jsonResp.Regions[0].ID)
	}
	return jsonResp, resp, nil
}
