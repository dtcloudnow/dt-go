package dtgo

import (
	"context"
	"net/http"
	"time"
)

const floatingIpsBasePath = "/openstack/floatingips"

type FloatingIpsService interface {
	List(context.Context, interface{}) (ListFloatingIps, string, error)
	Create(context.Context, CreateFloatingIpParams, interface{}) (*CreateFloatingIp, string, error)
	GetDetails(context.Context, string, interface{}) (*GetFloatingIpDetails, string, error)
	Update(context.Context, string, UpdateFloatingIpParams, interface{}) (*UpdateFloatingIp, string, error)
	Delete(context.Context, string, interface{}) (string, error)
}

type FloatingIpsServiceOp struct {
	client *Client
}

var _ FloatingIpsService = &FloatingIpsServiceOp{}

type ListFloatingIps []struct {
	ID         string  `json:"id"`
	IPAddress  string  `json:"ipAddress"`
	Status     string  `json:"status"`
	Network    string  `json:"network"`
	NetworkID  string  `json:"networkId"`
	VMOrLB     string  `json:"vmORlb"`
	VMIp       *string `json:"vmIpAddress"`
	AssignedTo string  `json:"assignedTo"`
	AssignedID string  `json:"assignedId"`
}

type CreateFloatingIpParams struct {
	FloatingNetworkID string `json:"floating_network_id"`
	PortID            string `json:"port_id,omitempty"`
	SubnetID          string `json:"subnet_id,omitempty"`
	FixedIPAddress    string `json:"fixed_ip_address,omitempty"`
}

type CreateFloatingIp struct {
	ID                string    `json:"id"`
	TenantID          string    `json:"tenant_id"`
	FloatingIPAddress string    `json:"floating_ip_address"`
	FloatingNetworkID string    `json:"floating_network_id"`
	RouterID          *string   `json:"router_id"`
	PortID            *string   `json:"port_id"`
	FixedIPAddress    *string   `json:"fixed_ip_address"`
	Status            string    `json:"status"`
	ProjectID         string    `json:"project_id"`
	Description       string    `json:"description"`
	QosPolicyID       *string   `json:"qos_policy_id"`
	PortDetails       *string   `json:"port_details"`
	Tags              []string  `json:"tags"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	RevisionNumber    int       `json:"revision_number"`
}

type GetFloatingIpDetails struct {
	ID                string    `json:"id"`
	TenantID          string    `json:"tenant_id"`
	ProjectID         string    `json:"project_id"`
	FloatingIPAddress string    `json:"floating_ip_address"`
	FloatingNetworkID string    `json:"floating_network_id"`
	RouterID          *string   `json:"router_id,omitempty"`
	PortID            *string   `json:"port_id,omitempty"`
	FixedIPAddress    *string   `json:"fixed_ip_address,omitempty"`
	Status            string    `json:"status"`
	Description       string    `json:"description"`
	QosPolicyID       *string   `json:"qos_policy_id,omitempty"`
	PortDetails       *string   `json:"port_details,omitempty"`
	Tags              []string  `json:"tags"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	RevisionNumber    int       `json:"revision_number"`
}

type UpdateFloatingIpParams struct {
	PortID         string `json:"port_id,omitempty"`
	FixedIPAddress string `json:"fixed_ip_address,omitempty"`
}

type UpdateFloatingIp struct {
	ID                string  `json:"id"`
	TenantID          string  `json:"tenant_id"`
	ProjectID         string  `json:"project_id"`
	FloatingIPAddress string  `json:"floating_ip_address"`
	FloatingNetworkID string  `json:"floating_network_id"`
	RouterID          string  `json:"router_id"`
	PortID            string  `json:"port_id"`
	FixedIPAddress    string  `json:"fixed_ip_address"`
	Status            string  `json:"status"`
	Description       string  `json:"description"`
	QosPolicyID       *string `json:"qos_policy_id,omitempty"`
	PortDetails       *struct {
		Name         string `json:"name"`
		NetworkID    string `json:"network_id"`
		MacAddress   string `json:"mac_address"`
		AdminStateUp bool   `json:"admin_state_up"`
		Status       string `json:"status"`
		DeviceID     string `json:"device_id"`
		DeviceOwner  string `json:"device_owner"`
	} `json:"port_details,omitempty"`
	Tags           []string  `json:"tags"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	RevisionNumber int       `json:"revision_number"`
}

func (f *FloatingIpsServiceOp) List(ctx context.Context, opt interface{}) (ListFloatingIps, string, error) {
	path := floatingIpsBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := f.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := f.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListFloatingIps](resp)
	if err != nil {
		return nil, resp, err
	}

	return jsonResp, resp, err
}

func (f *FloatingIpsServiceOp) Create(ctx context.Context, createRequest CreateFloatingIpParams, opt interface{}) (*CreateFloatingIp, string, error) {
	path := floatingIpsBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := f.client.NewRequest(ctx, http.MethodPost, path, createRequest)
	if err != nil {
		return nil, "", err
	}
	resp, err := f.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*CreateFloatingIp](resp)

	return jsonResp, resp, err
}

func (f *FloatingIpsServiceOp) GetDetails(ctx context.Context, floatingIpId string, opt interface{}) (*GetFloatingIpDetails, string, error) {
	path := floatingIpsBasePath + "/" + floatingIpId + "/details"
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := f.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := f.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*GetFloatingIpDetails](resp)

	return jsonResp, resp, err
}

func (f *FloatingIpsServiceOp) Update(ctx context.Context, floatingIpId string, updateRequest UpdateFloatingIpParams, opt interface{}) (*UpdateFloatingIp, string, error) {
	path := floatingIpsBasePath + "/" + floatingIpId
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := f.client.NewRequest(ctx, http.MethodPut, path, updateRequest)
	if err != nil {
		return nil, "", err
	}
	resp, err := f.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*UpdateFloatingIp](resp)

	return jsonResp, resp, err
}

func (f *FloatingIpsServiceOp) Delete(ctx context.Context, floatingIpId string, opt interface{}) (string, error) {
	path := floatingIpsBasePath + "/" + floatingIpId
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := f.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := f.client.Do(ctx, req, nil)

	return resp, err
}
