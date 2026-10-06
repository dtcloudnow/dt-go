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
	DeleteLoadBalancerPool(context.Context, string, string, interface{}) (string, error)
	ListLoadBalancerBalancingPools(context.Context, string, interface{}) (ListLoadBalancerBalancingPools, string, error)
	GetLoadBalancerBalancingPoolDetails(context.Context, string, string, interface{}) (GetLoadBalancerBalancingPoolDetails, string, error)
	DeleteLoadBalancerBalancingPool(context.Context, string, string, interface{}) (string, error)
	ListLoadBalancerMembers(context.Context, string, string, interface{}) (ListLoadBalancerMembers, string, error)
	DeleteLoadBalancerMember(context.Context, string, string, string, interface{}) (string, error)
	ListLoadBalancerHealthMonitors(context.Context, string, interface{}) (ListLoadBalancerHealthMonitors, string, error)
	CreateLoadBalancerHealthMonitor(context.Context, string, CreateLoadBalancerHealthMonitorParams, interface{}) (string, error)
	UpdateLoadBalancerHealthMonitor(context.Context, string, string, UpdateLoadBalancerHealthMonitorParams, interface{}) (string, error)
	DeleteLoadBalancerHealthMonitor(context.Context, string, string, interface{}) (string, error)
	CreateLoadBalancer(context.Context, CreateLoadBalancerParams, interface{}) (string, error)
	UpdateLoadBalancerListener(context.Context, string, string, UpdateLoadBalancerListenerParams, interface{}) (string, error)
	CreateLoadBalancerBalancingPool(context.Context, string, CreateLoadBalancerBalancingPoolParams, interface{}) (string, error)
	CreateLoadBalancerMember(context.Context, string, string, CreateLoadBalancerMemberParams, interface{}) (string, error)
	UpdateLoadBalancerMember(context.Context, string, string, string, UpdateLoadBalancerMemberParams, interface{}) (string, error)
	GetLoadBalancerListenerDetails(context.Context, string, string, interface{}) (string, error)
	GetLoadBalancerPoolDetails(context.Context, string, string, interface{}) (string, error)
	GetLoadBalancerHealthMonitorDetails(context.Context, string, string, interface{}) (string, error)
	BatchUpdateLoadBalancerMembers(context.Context, string, string, BatchUpdateLoadBalancerMembersParams, interface{}) (string, error)
	ListLoadBalancerVmsByNetwork(context.Context, string, interface{}) (string, error)
}

// BatchUpdateLoadBalancerMembersParams is the body for batch member updates
// (PUT .../:poolId/members), used to add/replace multiple members at once.
type BatchUpdateLoadBalancerMembersParams struct {
	Members []CreateLoadBalancerMemberParams `json:"members"`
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

type InsertHeaders struct {
	XForwardedFor       string `json:"X-Forwarded-For,omitempty"`
	XForwardedPort      string `json:"X-Forwarded-Port,omitempty"`
	XForwardedProto     string `json:"X-Forwarded-Proto,omitempty"`
	XSSLClientCN        string `json:"X-SSL-Client-CN,omitempty"`
	XSSLClientDN        string `json:"X-SSL-Client-DN,omitempty"`
	XSSLClientHasCert   string `json:"X-SSL-Client-Has-Cert,omitempty"`
	XSSLClientVerify    string `json:"X-SSL-Client-Verify,omitempty"`
	XSSLClientNotAfter  string `json:"X-SSL-Client-Not-After,omitempty"`
	XSSLClientNotBefore string `json:"X-SSL-Client-Not-Before,omitempty"`
	XSSLClientSHA1      string `json:"X-SSL-Client-SHA1,omitempty"`
	XSSLIssuer          string `json:"X-SSL-Issuer,omitempty"`
}

type ListLoadBalancerListeners []struct {
	ID                 string        `json:"id"`
	Name               string        `json:"name"`
	Description        string        `json:"description"`
	ProvisioningStatus string        `json:"provisioning_status"`
	OperatingStatus    string        `json:"operating_status"`
	AdminStateUp       bool          `json:"admin_state_up"`
	Protocol           string        `json:"protocol"`
	ProtocolPort       int           `json:"protocol_port"`
	ConnectionLimit    int           `json:"connection_limit"`
	ProjectID          string        `json:"project_id"`
	DefaultPoolID      string        `json:"default_pool_id"`
	InsertHeaders      InsertHeaders `json:"insert_headers"`
	CreatedAt          string        `json:"created_at"`
	UpdatedAt          string        `json:"updated_at"`
	LoadBalancers      []struct {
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

type ListLoadBalancerBalancingPools []struct {
	ListenerID          string   `json:"listenerId"`
	ID                  string   `json:"id"`
	HealthMonitorID     string   `json:"healthMonitorId"`
	LbProtocol          string   `json:"lbProtocol"`
	LbProtocolPort      int      `json:"lbProtocolPort"`
	BackEndProtocol     string   `json:"backEndProtocol"`
	BackEndProtocolPort int      `json:"backEndProtocolPort"`
	Status              string   `json:"status"`
	MembersState        []string `json:"membersState"`
	MembersTotal        int      `json:"membersTotal"`
}

type GetLoadBalancerBalancingPoolDetails struct {
	ID                   string        `json:"id"`
	Status               string        `json:"status"`
	BalancingAlgorithm   string        `json:"balancingAlgorithm"`
	StickySession        string        `json:"stickySession"`
	HealthMonitorID      string        `json:"healthMonitorId"`
	Protocol             string        `json:"protocol"`
	URLPath              string        `json:"urlPath"`
	Interval             int           `json:"interval"`
	Timeout              int           `json:"timeout"`
	HealthyThreshold     int           `json:"healthyThreshold"`
	UnHealthyThreshold   int           `json:"unHealthyThreshold"`
	MembersTotal         int           `json:"membersTotal"`
	ListenerID           string        `json:"listenerId"`
	LbProtocol           string        `json:"lbProtocol"`
	BackEndProtocol      string        `json:"backEndProtocol"`
	LbProtocolPort       int           `json:"lbProtocolPort"`
	BackEndProtocolPort  int           `json:"backEndProtocolPort"`
	MembersState         []string      `json:"membersState"`
	ConnectionLimit      int           `json:"connectionLimit"`
	AllowedCidrs         []string      `json:"allowedCidrs"`
	InsertHeaders        InsertHeaders `json:"insertHeaders"`
	TimeoutClientData    int           `json:"timeoutClientData"`
	TimeoutMemberConnect int           `json:"timeoutMemberConnect"`
	TimeoutMemberData    int           `json:"timeoutMemberData"`
}

type ListLoadBalancerMembers []struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	State     string `json:"state"`
	IPAddress string `json:"ipAddress"`
}

type ListLoadBalancerHealthMonitors struct {
	HealthMonitors []struct {
		ID             string `json:"id"`
		Name           string `json:"name"`
		Type           string `json:"type"`
		Delay          int    `json:"delay"`
		Timeout        int    `json:"timeout"`
		MaxRetries     int    `json:"max_retries"`
		MaxRetriesDown int    `json:"max_retries_down"`
		HTTPMethod     string `json:"http_method"`
		URLPath        string `json:"url_path"`
		ExpectedCodes  string `json:"expected_codes"`
		AdminStateUp   bool   `json:"admin_state_up"`
		ProjectID      string `json:"project_id"`
		Pools          []struct {
			ID string `json:"id"`
		} `json:"pools"`
		ProvisioningStatus string `json:"provisioning_status"`
		OperatingStatus    string `json:"operating_status"`
		CreatedAt          string `json:"created_at"`
		UpdatedAt          string `json:"updated_at"`
	} `json:"healthmonitors"`
}

type CreateLoadBalancerHealthMonitorParams struct {
	PoolID             string  `json:"pool_id"`
	Interval           int     `json:"interval"`
	Timeout            int     `json:"timeout"`
	HealthyThreshold   int     `json:"healthy_threshold"`
	UnhealthyThreshold int     `json:"unhealthy_threshold"`
	Type               string  `json:"type"`
	URLPath            *string `json:"url_path,omitempty"`
}

type UpdateLoadBalancerHealthMonitorParams struct {
	Interval           *int    `json:"interval,omitempty"`
	Timeout            *int    `json:"timeout,omitempty"`
	HealthyThreshold   *int    `json:"healthy_threshold,omitempty"`
	UnhealthyThreshold *int    `json:"unhealthy_threshold,omitempty"`
	URLPath            *string `json:"url_path,omitempty"`
}

// CreateLoadBalancerParams is the create body. FloatingIP is "NEW" to allocate
// an address on ExternalNetworkID, or an existing elastic IP address to attach;
// the API reads it as floatingIP and drops any other spelling without an error.
type CreateLoadBalancerParams struct {
	Name              string `json:"name"`
	Description       string `json:"description,omitempty"`
	VipAddress        string `json:"vip_address,omitempty"`
	VipNetworkID      string `json:"vip_network_id,omitempty"`
	VipSubnetID       string `json:"vip_subnet_id,omitempty"`
	VipPortID         string `json:"vip_port_id,omitempty"`
	FloatingIP        string `json:"floatingIP,omitempty"`
	FlavorID          string `json:"flavorId"`
	ExternalNetworkID string `json:"external_network_id,omitempty"`
	NetworkType       string `json:"networkType"`
}

type UpdateLoadBalancerListenerParams struct {
	Description          string        `json:"description,omitempty"`
	AdminStateUp         *bool         `json:"admin_state_up,omitempty"`
	ConnectionLimit      *int          `json:"connection_limit,omitempty"`
	Name                 string        `json:"name,omitempty"`
	DefaultPoolID        string        `json:"default_pool_id,omitempty"`
	AllowedCIDRs         []string      `json:"allowed_cidrs,omitempty"`
	InsertHeaders        InsertHeaders `json:"insert_headers,omitempty"`
	TimeoutClientData    *int          `json:"timeout_client_data,omitempty"`
	TimeoutMemberConnect *int          `json:"timeout_member_connect,omitempty"`
	TimeoutMemberData    *int          `json:"timeout_member_data,omitempty"`
}

type Member struct {
	Address         string `json:"address"`
	ComputeServerID string `json:"compute_server_id"`
	ProtocolPort    int    `json:"protocol_port"`
}

type CreateLoadBalancerBalancingPoolParams struct {
	StickySession        bool          `json:"sticky_session"`
	Certificate          string        `json:"certificate,omitempty"`
	PrivateKey           string        `json:"private_key,omitempty"`
	Interval             int           `json:"interval"`
	Timeout              int           `json:"timeout"`
	HealthyThreshold     int           `json:"healthy_threshold"`
	UnhealthyThreshold   int           `json:"unhealthy_threshold"`
	Type                 string        `json:"type"`
	URLPath              string        `json:"url_path,omitempty"`
	BackendProtocol      string        `json:"backend_protocol"`
	BackendPort          int           `json:"backend_protocol_port"`
	LBAlgorithm          string        `json:"lb_algorithm"`
	LBProtocol           string        `json:"lb_protocol"`
	LBPort               int           `json:"lb_port"`
	ConnectionLimit      *int          `json:"connection_limit,omitempty"`
	AllowedCIDRs         []string      `json:"allowed_cidrs,omitempty"`
	InsertHeaders        InsertHeaders `json:"insert_headers,omitempty"`
	TimeoutClientData    *int          `json:"timeout_client_data,omitempty"`
	TimeoutMemberConnect *int          `json:"timeout_member_connect,omitempty"`
	TimeoutMemberData    *int          `json:"timeout_member_data,omitempty"`
	Members              []Member      `json:"members"`
}

type CreateLoadBalancerMemberParams struct {
	Name            string  `json:"name,omitempty"`
	Weight          *int    `json:"weight,omitempty"`
	AdminStateUp    *bool   `json:"admin_state_up,omitempty"`
	MonitorPort     *int    `json:"monitor_port,omitempty"`
	MonitorAddress  *string `json:"monitor_address,omitempty"`
	Backup          *bool   `json:"backup,omitempty"`
	Address         string  `json:"address"`
	ComputeServerID string  `json:"compute_server_id"`
	ProtocolPort    *int    `json:"protocol_port,omitempty"`
}

type UpdateLoadBalancerMemberParams struct {
	Name           string `json:"name,omitempty"`
	Weight         *int   `json:"weight,omitempty"`
	Enabled        *bool  `json:"enabled,omitempty"`
	MonitorPort    *int   `json:"monitor_port,omitempty"`
	MonitorAddress string `json:"monitor_address,omitempty"`
	Backup         *bool  `json:"backup,omitempty"`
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

// DeleteLoadBalancerPool deletes a load balancer pool
func (lb *LoadBalancersServiceOp) DeleteLoadBalancerPool(ctx context.Context, id string, poolId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/pools/%s", loadBalancersBasePath, id, poolId)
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

// ListLoadBalancerBalancingPools retrieves a list of load balancer balancing pools
func (lb *LoadBalancersServiceOp) ListLoadBalancerBalancingPools(ctx context.Context, id string, opt interface{}) (ListLoadBalancerBalancingPools, string, error) {
	path := fmt.Sprintf("%s/%s/bp", loadBalancersBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return ListLoadBalancerBalancingPools{}, "", err
	}
	req, err := lb.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListLoadBalancerBalancingPools{}, "", err
	}
	resp, err := lb.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListLoadBalancerBalancingPools](resp)
	if err != nil {
		return ListLoadBalancerBalancingPools{}, resp, err
	}
	return jsonResp, resp, err
}

// GetLoadBalancerBalancingPoolDetails retrieves details of a load balancer balancing pool
func (lb *LoadBalancersServiceOp) GetLoadBalancerBalancingPoolDetails(ctx context.Context, id string, poolId string, opt interface{}) (GetLoadBalancerBalancingPoolDetails, string, error) {
	path := fmt.Sprintf("%s/%s/bp/%s/details", loadBalancersBasePath, id, poolId)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetLoadBalancerBalancingPoolDetails{}, "", err
	}
	req, err := lb.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetLoadBalancerBalancingPoolDetails{}, "", err
	}
	resp, err := lb.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetLoadBalancerBalancingPoolDetails](resp)
	if err != nil {
		return GetLoadBalancerBalancingPoolDetails{}, resp, err
	}
	return jsonResp, resp, err
}

// DeleteLoadBalancerBalancingPool deletes a load balancer balancing pool
func (lb *LoadBalancersServiceOp) DeleteLoadBalancerBalancingPool(ctx context.Context, id string, poolId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/bp/%s", loadBalancersBasePath, id, poolId)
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

// ListLoadBalancerMembers retrieves a list of load balancer members
func (lb *LoadBalancersServiceOp) ListLoadBalancerMembers(ctx context.Context, id string, poolId string, opt interface{}) (ListLoadBalancerMembers, string, error) {
	path := fmt.Sprintf("%s/%s/%s/members", loadBalancersBasePath, id, poolId)
	path, err := addOptions(path, opt)
	if err != nil {
		return ListLoadBalancerMembers{}, "", err
	}
	req, err := lb.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListLoadBalancerMembers{}, "", err
	}
	resp, err := lb.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListLoadBalancerMembers](resp)
	if err != nil {
		return ListLoadBalancerMembers{}, resp, err
	}
	return jsonResp, resp, err
}

// DeleteLoadBalancerMember deletes a load balancer member
func (lb *LoadBalancersServiceOp) DeleteLoadBalancerMember(ctx context.Context, id string, poolId string, memberId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/%s/members/%s", loadBalancersBasePath, id, poolId, memberId)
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

// ListLoadBalancerHealthMonitors retrieves a list of load balancer health monitors
func (lb *LoadBalancersServiceOp) ListLoadBalancerHealthMonitors(ctx context.Context, id string, opt interface{}) (ListLoadBalancerHealthMonitors, string, error) {
	path := fmt.Sprintf("%s/%s/hm", loadBalancersBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return ListLoadBalancerHealthMonitors{}, "", err
	}
	req, err := lb.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListLoadBalancerHealthMonitors{}, "", err
	}
	resp, err := lb.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListLoadBalancerHealthMonitors](resp)
	if err != nil {
		return ListLoadBalancerHealthMonitors{}, resp, err
	}
	return jsonResp, resp, err
}

// CreateLoadBalancerHealthMonitor creates a new load balancer health monitor
func (lb *LoadBalancersServiceOp) CreateLoadBalancerHealthMonitor(ctx context.Context, id string, params CreateLoadBalancerHealthMonitorParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/hm", loadBalancersBasePath, id)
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

// UpdateLoadBalancerHealthMonitor updates a load balancer health monitor
func (lb *LoadBalancersServiceOp) UpdateLoadBalancerHealthMonitor(ctx context.Context, id string, hmId string, params UpdateLoadBalancerHealthMonitorParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/hm/%s", loadBalancersBasePath, id, hmId)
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

// DeleteLoadBalancerHealthMonitor deletes a load balancer health monitor
func (lb *LoadBalancersServiceOp) DeleteLoadBalancerHealthMonitor(ctx context.Context, id string, hmId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/hm/%s", loadBalancersBasePath, id, hmId)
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

// CreateLoadBalancer creates a new load balancer
func (lb *LoadBalancersServiceOp) CreateLoadBalancer(ctx context.Context, params CreateLoadBalancerParams, opt interface{}) (string, error) {
	path := loadBalancersBasePath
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

// UpdateLoadBalancerListener updates a load balancer listener
func (lb *LoadBalancersServiceOp) UpdateLoadBalancerListener(ctx context.Context, id string, listenerId string, params UpdateLoadBalancerListenerParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/listeners/%s", loadBalancersBasePath, id, listenerId)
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

// CreateLoadBalancerBalancingPool creates a new load balancer balancing pool
func (lb *LoadBalancersServiceOp) CreateLoadBalancerBalancingPool(ctx context.Context, id string, params CreateLoadBalancerBalancingPoolParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/bp", loadBalancersBasePath, id)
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

// CreateLoadBalancerMember creates a new load balancer member
func (lb *LoadBalancersServiceOp) CreateLoadBalancerMember(ctx context.Context, id string, poolId string, params CreateLoadBalancerMemberParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/%s/members", loadBalancersBasePath, id, poolId)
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

// UpdateLoadBalancerMember updates a load balancer member
func (lb *LoadBalancersServiceOp) UpdateLoadBalancerMember(ctx context.Context, id string, poolId string, memberId string, params UpdateLoadBalancerMemberParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/%s/members/%s", loadBalancersBasePath, id, poolId, memberId)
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

// getLBRaw is a helper for read-only load-balancer GET endpoints whose response
// shapes mirror the raw OpenStack objects.
func (lb *LoadBalancersServiceOp) getLBRaw(ctx context.Context, path string, opt interface{}) (string, error) {
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := lb.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := lb.client.Do(ctx, req, nil)
	if err != nil {
		return resp, err
	}
	return resp, nil
}

// GetLoadBalancerListenerDetails returns the details of a listener.
func (lb *LoadBalancersServiceOp) GetLoadBalancerListenerDetails(ctx context.Context, id string, listenerId string, opt interface{}) (string, error) {
	return lb.getLBRaw(ctx, fmt.Sprintf("%s/%s/listeners/%s/details", loadBalancersBasePath, id, listenerId), opt)
}

// GetLoadBalancerPoolDetails returns the details of a pool.
func (lb *LoadBalancersServiceOp) GetLoadBalancerPoolDetails(ctx context.Context, id string, poolId string, opt interface{}) (string, error) {
	return lb.getLBRaw(ctx, fmt.Sprintf("%s/%s/pools/%s/details", loadBalancersBasePath, id, poolId), opt)
}

// GetLoadBalancerHealthMonitorDetails returns the details of a health monitor.
func (lb *LoadBalancersServiceOp) GetLoadBalancerHealthMonitorDetails(ctx context.Context, id string, hmId string, opt interface{}) (string, error) {
	return lb.getLBRaw(ctx, fmt.Sprintf("%s/%s/hm/%s/details", loadBalancersBasePath, id, hmId), opt)
}

// ListLoadBalancerVmsByNetwork lists candidate member targets (VMs) on a network.
// opt may carry a poolId query to exclude already-attached members.
func (lb *LoadBalancersServiceOp) ListLoadBalancerVmsByNetwork(ctx context.Context, networkId string, opt interface{}) (string, error) {
	return lb.getLBRaw(ctx, fmt.Sprintf("%s/vms/%s", loadBalancersBasePath, networkId), opt)
}

// BatchUpdateLoadBalancerMembers adds/replaces multiple members in a pool at once.
func (lb *LoadBalancersServiceOp) BatchUpdateLoadBalancerMembers(ctx context.Context, id string, poolId string, params BatchUpdateLoadBalancerMembersParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/%s/members", loadBalancersBasePath, id, poolId)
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
