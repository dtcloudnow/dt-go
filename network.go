package dtgo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

const networksBasePath = "/openstack/networks"

type NetworksService interface {
	ListNetworks(context.Context, interface{}) (ListNetworks, string, error)
	GetNetworkDetails(context.Context, string) (GetNetworkDetails, string, error)
	DeleteNetwork(context.Context, string, interface{}) (string, error)
	UpdateNetwork(context.Context, string, string, interface{}) (*UpdateNetwork, string, error)
	ShowSubnetDetails(context.Context, string, string) (*ShowSubnetDetails, string, error)
	UpdateSubnet(context.Context, string, string, UpdateSubnetParams, interface{}) (*ShowSubnetDetails, string, error)
	CreateNetwork(context.Context, CreateNetworkRequest) (*CreateNetworkResponse, string, error)
}

type NetworksServiceOp struct {
	client *Client
}

var _ NetworksService = &NetworksServiceOp{}

type ListNetworks []struct {
	Name                string `json:"name"`
	Ipam                string `json:"ipam"`
	Type                string `json:"type"`
	ID                  string `json:"id"`
	SubnetID            string `json:"subnetId"`
	Cidr                string `json:"cidr"`
	Gateway             string `json:"gateway"`
	Dhcp                string `json:"dhcp"`
	PortSecurityEnabled bool   `json:"portSecurityEnabled"`
}

type AllocationPool struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

type GetNetworkDetails struct {
	NetworkConfiguration struct {
		Name string  `json:"name"`
		Type string  `json:"type"`
		ID   string  `json:"id"`
		IPAM *string `json:"ipam,omitempty"`
	} `json:"networkConfiguration"`
	Subnets *struct {
		ID              string           `json:"id"`
		SubnetIPVersion int              `json:"subnetIpVersion"`
		CIDR            string           `json:"cidr"`
		Gateway         string           `json:"gateway"`
		DHCP            bool             `json:"dhcp"`
		AllocationPools []AllocationPool `json:"allocation_pools"`
		DNSServer       []string         `json:"dnsServer"`
	} `json:"subnets,omitempty"`
}

type UpdateNetwork struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type ShowSubnetDetails struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	TenantID        string           `json:"tenant_id"`
	NetworkID       string           `json:"network_id"`
	IPVersion       int              `json:"ip_version"`
	SubnetPoolID    interface{}      `json:"subnetpool_id"`
	EnableDhcp      bool             `json:"enable_dhcp"`
	Ipv6RaMode      interface{}      `json:"ipv6_ra_mode"`
	Ipv6AddressMode interface{}      `json:"ipv6_address_mode"`
	GatewayIP       string           `json:"gateway_ip"`
	Cidr            string           `json:"cidr"`
	AllocationPools []AllocationPool `json:"allocation_pools"`
	DNSNameservers  []string         `json:"dns_nameservers"`
	Description     string           `json:"description"`
	CreatedAt       Time             `json:"created_at"`
	UpdatedAt       Time             `json:"updated_at"`
	RevisionNumber  int              `json:"revision_number"`
	ProjectID       string           `json:"project_id"`
}

type UpdateSubnetParams struct {
	EnableDHCP bool `json:"enable_dhcp"`
	// GatewayIP left empty keeps the subnet's current gateway.
	GatewayIP string `json:"gateway_ip,omitempty"`
	// NoGateway removes the subnet's gateway: gateway_ip goes out as null.
	// GatewayIP is ignored when it is set.
	NoGateway       bool             `json:"-"`
	DNSNameservers  []string         `json:"dns_nameservers"`
	AllocationPools []AllocationPool `json:"allocation_pools"`
}

// MarshalJSON sends gateway_ip as null when NoGateway is set. An empty string
// cannot carry that: the field is omitted, and omitted means "keep".
func (p UpdateSubnetParams) MarshalJSON() ([]byte, error) {
	type plain UpdateSubnetParams
	if !p.NoGateway {
		return json.Marshal(plain(p))
	}
	p.GatewayIP = ""
	return json.Marshal(struct {
		plain
		GatewayIP *string `json:"gateway_ip"`
	}{plain: plain(p)})
}

type CreateNetworkRequest struct {
	IPAM            bool             `json:"IP_address_management"`
	Name            string           `json:"name"`
	CIDR            string           `json:"cidr,omitempty"`
	AllocationPools []AllocationPool `json:"allocation_pools,omitempty"`
	DNSNameservers  []string         `json:"dns_nameservers,omitempty"`
	EnableDHCP      bool             `json:"enable_dhcp"`
	GatewayIP       string           `json:"gateway_ip,omitempty"`
	IPVersion       int              `json:"ip_version,omitempty"`
}

type Network struct {
	ID                    string      `json:"id"`
	Name                  string      `json:"name"`
	TenantID              string      `json:"tenant_id"`
	AdminStateUp          bool        `json:"admin_state_up"`
	MTU                   int         `json:"mtu"`
	DefaultVNICType       interface{} `json:"default_vnic_type"`
	Status                string      `json:"status"`
	Subnets               []string    `json:"subnets"`
	Shared                bool        `json:"shared"`
	ProjectID             string      `json:"project_id"`
	PortSecurityEnabled   bool        `json:"port_security_enabled"`
	QosPolicyID           interface{} `json:"qos_policy_id"`
	RouterExternal        bool        `json:"router:external"`
	ProviderNetworkType   string      `json:"provider:network_type"`
	IsDefault             bool        `json:"is_default"`
	AvailabilityZoneHints []string    `json:"availability_zone_hints"`
	AvailabilityZones     []string    `json:"availability_zones"`
	IPv4AddressScope      interface{} `json:"ipv4_address_scope"`
	IPv6AddressScope      interface{} `json:"ipv6_address_scope"`
	Description           string      `json:"description"`
	RBACPolicies          []string    `json:"rbac_policies"`
	Tags                  []string    `json:"tags"`
	CreatedAt             string      `json:"created_at"`
	UpdatedAt             string      `json:"updated_at"`
	RevisionNumber        int         `json:"revision_number"`
}

type Subnet struct {
	ID              string           `json:"id"`
	Name            string           `json:"name"`
	TenantID        string           `json:"tenant_id"`
	NetworkID       string           `json:"network_id"`
	IPVersion       int              `json:"ip_version"`
	SubnetpoolID    *string          `json:"subnetpool_id"`
	EnableDHCP      bool             `json:"enable_dhcp"`
	IPv6RAMode      *string          `json:"ipv6_ra_mode"`
	IPv6AddrMode    *string          `json:"ipv6_address_mode"`
	GatewayIP       string           `json:"gateway_ip"`
	CIDR            string           `json:"cidr"`
	AllocationPools []AllocationPool `json:"allocation_pools"`
	HostRoutes      []string         `json:"host_routes"`
	DNSNameservers  []string         `json:"dns_nameservers"`
	Description     string           `json:"description"`
	ServiceTypes    []string         `json:"service_types"`
	Tags            []string         `json:"tags"`
	CreatedAt       string           `json:"created_at"`
	UpdatedAt       string           `json:"updated_at"`
	RevisionNumber  int              `json:"revision_number"`
	ProjectID       string           `json:"project_id"`
}

type CreateNetworkResponse struct {
	Network *Network `json:"network,omitempty"`
	Subnet  *Subnet  `json:"subnet,omitempty"`
}

// ListNetworks that retrieves the list of networks
func (n *NetworksServiceOp) ListNetworks(ctx context.Context, opt interface{}) (ListNetworks, string, error) {
	path := networksBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := n.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := n.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListNetworks](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// GetNetworkDetails that retrieves the details of a network
func (n *NetworksServiceOp) GetNetworkDetails(ctx context.Context, networkId string) (GetNetworkDetails, string, error) {
	path := fmt.Sprintf("%s/%s/details", networksBasePath, networkId)
	req, err := n.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetNetworkDetails{}, "", err
	}
	resp, err := n.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetNetworkDetails](resp)
	if err != nil {
		return GetNetworkDetails{}, resp, err
	}
	return jsonResp, resp, err
}

// DeleteNetwork that deletes a network
func (n *NetworksServiceOp) DeleteNetwork(ctx context.Context, networkId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/", networksBasePath, networkId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := n.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := n.client.Do(ctx, req, nil)
	return resp, err
}

// UpdateNetwork that updates a network
func (n *NetworksServiceOp) UpdateNetwork(ctx context.Context, networkId string, name string, opt interface{}) (*UpdateNetwork, string, error) {
	path := fmt.Sprintf("%s/%s", networksBasePath, networkId)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := n.client.NewRequest(ctx, http.MethodPut, path, UpdateNetwork{
		Name: name,
	})
	if err != nil {
		return nil, "", err
	}
	resp, err := n.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[UpdateNetwork](resp)
	if err != nil {
		return nil, resp, err
	}
	return &jsonResp, resp, err
}

// ShowSubnetDetails that retrieves the details of a subnet
func (n *NetworksServiceOp) ShowSubnetDetails(ctx context.Context, networkId string, subnetId string) (*ShowSubnetDetails, string, error) {
	path := fmt.Sprintf("%s/%s/subnets/%s/details", networksBasePath, networkId, subnetId)
	req, err := n.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := n.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*ShowSubnetDetails](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// UpdateSubnet that updates a subnet
func (n *NetworksServiceOp) UpdateSubnet(ctx context.Context, networkId string, subnetId string, updateRequest UpdateSubnetParams, opt interface{}) (*ShowSubnetDetails, string, error) {
	path := fmt.Sprintf("%s/%s/subnets/%s", networksBasePath, networkId, subnetId)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := n.client.NewRequest(ctx, http.MethodPut, path, updateRequest)
	if err != nil {
		return nil, "", err
	}
	resp, err := n.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*ShowSubnetDetails](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// CreateNetwork that creates a network
func (n *NetworksServiceOp) CreateNetwork(ctx context.Context, createRequest CreateNetworkRequest) (*CreateNetworkResponse, string, error) {
	path := networksBasePath
	req, err := n.client.NewRequest(ctx, http.MethodPost, path, createRequest)
	if err != nil {
		return nil, "", err
	}
	resp, err := n.client.Do(ctx, req, nil)
	if err != nil {
		return nil, resp, err
	}
	if strings.Contains(resp, `"subnet"`) {
		jsonResp, err := UnmarshalJSON[*CreateNetworkResponse](resp)
		if err != nil {
			return nil, resp, err
		}
		return jsonResp, resp, nil
	} else {
		network, err := UnmarshalJSON[*Network](resp)
		if err != nil {
			return nil, resp, err
		}
		return &CreateNetworkResponse{
			Network: network,
			Subnet:  nil,
		}, resp, nil
	}
}
