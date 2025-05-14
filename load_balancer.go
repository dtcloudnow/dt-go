package dtgo

import (
	"context"
	"fmt"
	"net/http"
)

const loadBalancersBasePath = "/openstack/loadbalancers"

type LoadBalancersService interface {
	ListLoadBalancers(context.Context, interface{}) (ListLoadBalancers, string, error)
	GetLoadBalancerDetails(context.Context, string, interface{}) (GetLoadBalancerDetails, string, error)
	DeleteLoadBalancer(context.Context, string, interface{}) (string, error)
	UpdateLoadBalancer(context.Context, string, UpdateLoadBalancerParams, interface{}) (string, error)
	ListLoadBalancerListeners(context.Context, string, interface{}) (ListLoadBalancerListeners, string, error)
	GetLoadBalancerListenerStats(context.Context, string, string, interface{}) (GetLoadBalancerListenerStats, string, error)
	CreateListener(context.Context, string, CreateListenerParams, interface{}) (string, error)
	DeleteLoadBalancerListener(context.Context, string, string, interface{}) (string, error)
	ListLoadBalancerPools(context.Context, string, interface{}) (ListLoadBalancerPools, string, error)
	CreateLoadBalancerPool(context.Context, string, CreateLoadBalancerPoolParams, interface{}) (string, error)
	UpdateLoadBalancerPool(context.Context, string, string, UpdateLoadBalancerPoolParams, interface{}) (string, error)
}

type LoadBalancersServiceOp struct {
	client *Client
}

var _ LoadBalancersService = &LoadBalancersServiceOp{}

type LoadBalancerNetwork struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	IP   string `json:"ip"`
}

type ListLoadBalancers []struct {
	ID           string              `json:"id"`
	Name         string              `json:"name"`
	Status       string              `json:"status"`
	IPAddress    string              `json:"ipAddress"`
	FloatingIP   string              `json:"floatingIp"`
	MembersTotal int                 `json:"membersTotal"`
	MembersState []string            `json:"membersState"`
	PortID       string              `json:"portId"`
	Network      LoadBalancerNetwork `json:"network"`
	FlavorName   string              `json:"flavorName"`
}

type GetLoadBalancerDetails struct {
	ID               string              `json:"id"`
	Name             string              `json:"name"`
	Status           string              `json:"status"`
	FloatingIP       string              `json:"floatingIp"`
	Description      string              `json:"description"`
	BalancingPools   int                 `json:"balancingPools"`
	HighAvailability string              `json:"highAvailability"`
	Network          LoadBalancerNetwork `json:"network"`
	CreatedOn        string              `json:"createdOn"`
	MembersState     []string            `json:"membersState"`
	MembersTotal     int                 `json:"membersTotal"`
	FlavorName       string              `json:"flavorName"`
}

type UpdateLoadBalancerParams struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	Enabled     *bool  `json:"enabled,omitempty"`
}

type ListLoadBalancerListeners []struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	Description        string `json:"description"`
	ProvisioningStatus string `json:"provisioning_status"`
	OperatingStatus    string `json:"operating_status"`
	AdminStateUp       bool   `json:"admin_state_up"`
	Protocol           string `json:"protocol"`
	ProtocolPort       int    `json:"protocol_port"`
	ConnectionLimit    int    `json:"connection_limit"`
	ProjectID          string `json:"project_id"`
	DefaultPoolID      string `json:"default_pool_id"`
	InsertHeaders      struct {
		XForwardedProto string `json:"X-Forwarded-Proto"`
		XForwardedFor   string `json:"X-Forwarded-For"`
		XForwardedPort  string `json:"X-Forwarded-Port"`
	} `json:"insert_headers"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
	LoadBalancers []struct {
		ID string `json:"id"`
	} `json:"loadbalancers"`
	TimeoutClientData    int      `json:"timeout_client_data"`
	TimeoutMemberConnect int      `json:"timeout_member_connect"`
	TimeoutMemberData    int      `json:"timeout_member_data"`
	TimeoutTCPInspect    int      `json:"timeout_tcp_inspect"`
	ClientAuthentication string   `json:"client_authentication"`
	AllowedCidrs         []string `json:"allowed_cidrs"`
}

type GetLoadBalancerListenerStats struct {
	Stats struct {
		ListenerID        string `json:"listener_id"`
		BytesIn           int    `json:"bytes_in"`
		BytesOut          int    `json:"bytes_out"`
		ActiveConnections int    `json:"active_connections"`
		TotalConnections  int    `json:"total_connections"`
		RequestErrors     int    `json:"request_errors"`
	} `json:"stats"`
}

type CreateListenerParams struct {
	Name           string `json:"name,omitempty"`
	Description    string `json:"description,omitempty"`
	LBProtocol     string `json:"lb_protocol"`
	LBProtocolPort int    `json:"lb_protocol_port"`
}

type ListLoadBalancerPools []struct {
	ID                  string `json:"id"`
	Name                string `json:"name"`
	Description         string `json:"description"`
	ProvisioningStatus  string `json:"provisioning_status"`
	OperatingStatus     string `json:"operating_status"`
	AdminStateUp        bool   `json:"admin_state_up"`
	Protocol            string `json:"protocol"`
	DefaultProtocolPort int    `json:"default_protocol_port"`
	LbAlgorithm         string `json:"lb_algorithm"`
	ProjectID           string `json:"project_id"`
	LoadBalancers       []struct {
		ID string `json:"id"`
	} `json:"loadbalancers"`
	Listeners []struct {
		ID string `json:"id"`
	} `json:"listeners"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
	HealthMonitorID string `json:"healthmonitor_id"`
	Members         []struct {
		ID string `json:"id"`
	} `json:"members"`
	TLSEnabled bool `json:"tls_enabled"`
}

type CreateLoadBalancerPoolParams struct {
	LBAlgorithm         string `json:"lb_algorithm"`
	BackendProtocol     string `json:"backend_protocol"`
	BackendProtocolPort int    `json:"backend_protocol_port"`
	ListenerID          string `json:"listener_id"`
}

type UpdateLoadBalancerPoolParams struct {
	LBAlgorithm   string `json:"lb_algorithm,omitempty"`
	StickySession *bool  `json:"sticky_session,omitempty"`
}

// ListLoadBalancers retrieves a list of load balancers
func (lb *LoadBalancersServiceOp) ListLoadBalancers(ctx context.Context, opt interface{}) (ListLoadBalancers, string, error) {
	path := loadBalancersBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return ListLoadBalancers{}, "", err
	}
	req, err := lb.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListLoadBalancers{}, "", err
	}
	resp, err := lb.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListLoadBalancers](resp)
	if err != nil {
		return ListLoadBalancers{}, resp, err
	}
	return jsonResp, resp, err
}

// GetLoadBalancerDetails retrieves details of a load balancer
func (lb *LoadBalancersServiceOp) GetLoadBalancerDetails(ctx context.Context, id string, opt interface{}) (GetLoadBalancerDetails, string, error) {
	path := fmt.Sprintf("%s/%s/details", loadBalancersBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetLoadBalancerDetails{}, "", err
	}
	req, err := lb.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetLoadBalancerDetails{}, "", err
	}
	resp, err := lb.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetLoadBalancerDetails](resp)
	if err != nil {
		return GetLoadBalancerDetails{}, resp, err
	}
	return jsonResp, resp, err
}

// DeleteLoadBalancer deletes a load balancer
func (lb *LoadBalancersServiceOp) DeleteLoadBalancer(ctx context.Context, id string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s", loadBalancersBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := lb.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := lb.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// UpdateLoadBalancer updates a load balancer
func (lb *LoadBalancersServiceOp) UpdateLoadBalancer(ctx context.Context, id string, params UpdateLoadBalancerParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s", loadBalancersBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := lb.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return "", err
	}
	resp, err := lb.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// ListLoadBalancerListeners retrieves a list of load balancer listeners
func (lb *LoadBalancersServiceOp) ListLoadBalancerListeners(ctx context.Context, id string, opt interface{}) (ListLoadBalancerListeners, string, error) {
	path := fmt.Sprintf("%s/%s/listeners", loadBalancersBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return ListLoadBalancerListeners{}, "", err
	}
	req, err := lb.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListLoadBalancerListeners{}, "", err
	}
	resp, err := lb.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListLoadBalancerListeners](resp)
	if err != nil {
		return ListLoadBalancerListeners{}, resp, err
	}
	return jsonResp, resp, err
}

// GetLoadBalancerListenerStats retrieves stats of a load balancer listener
func (lb *LoadBalancersServiceOp) GetLoadBalancerListenerStats(ctx context.Context, id string, listenerID string, opt interface{}) (GetLoadBalancerListenerStats, string, error) {
	path := fmt.Sprintf("%s/%s/listeners/%s/stats", loadBalancersBasePath, id, listenerID)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetLoadBalancerListenerStats{}, "", err
	}
	req, err := lb.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetLoadBalancerListenerStats{}, "", err
	}
	resp, err := lb.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetLoadBalancerListenerStats](resp)
	if err != nil {
		return GetLoadBalancerListenerStats{}, resp, err
	}
	return jsonResp, resp, err
}

// CreateListener creates a new load balancer listener
func (lb *LoadBalancersServiceOp) CreateListener(ctx context.Context, id string, params CreateListenerParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/listeners", loadBalancersBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := lb.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return "", err
	}
	resp, err := lb.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// DeleteLoadBalancerListener deletes a load balancer listener
func (lb *LoadBalancersServiceOp) DeleteLoadBalancerListener(ctx context.Context, id string, listenerID string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/listeners/%s", loadBalancersBasePath, id, listenerID)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := lb.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := lb.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// ListLoadBalancerPools retrieves a list of load balancer pools
func (lb *LoadBalancersServiceOp) ListLoadBalancerPools(ctx context.Context, id string, opt interface{}) (ListLoadBalancerPools, string, error) {
	path := fmt.Sprintf("%s/%s/pools", loadBalancersBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return ListLoadBalancerPools{}, "", err
	}
	req, err := lb.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListLoadBalancerPools{}, "", err
	}
	resp, err := lb.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListLoadBalancerPools](resp)
	if err != nil {
		return ListLoadBalancerPools{}, resp, err
	}
	return jsonResp, resp, err
}

// CreateLoadBalancerPool creates a new load balancer pool
func (lb *LoadBalancersServiceOp) CreateLoadBalancerPool(ctx context.Context, id string, params CreateLoadBalancerPoolParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/pools", loadBalancersBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := lb.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return "", err
	}
	resp, err := lb.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// UpdateLoadBalancerPool updates a load balancer pool
func (lb *LoadBalancersServiceOp) UpdateLoadBalancerPool(ctx context.Context, id string, poolId string, params UpdateLoadBalancerPoolParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/pools/%s", loadBalancersBasePath, id, poolId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := lb.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return "", err
	}
	resp, err := lb.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}
