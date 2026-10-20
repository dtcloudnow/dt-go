package dtgo

import (
	"context"
	"fmt"
	"net/http"
)

const vpnBasePath = "/openstack/vpn"

type VPNsService interface {
	ListVPNs(context.Context, interface{}) (ListVPNs, string, error)
	GetVPNDetails(context.Context, string, interface{}) (GetVPNDetails, string, error)
	GetVPNEndpoints(context.Context, string, interface{}) (GetVPNEndpoints, string, error)
	GetVPNPolicies(context.Context, string, interface{}) (GetVPNPolicies, string, error)
	DeleteVPN(context.Context, string, interface{}) (string, error)
	ListVPNServices(context.Context, interface{}) (ListVPNServices, string, error)
	GetVPNServiceDetails(context.Context, string, string, interface{}) (string, error)
	CreateVPNService(context.Context, string, CreateVPNServiceParams, interface{}) (string, error)
	UpdateVPNService(context.Context, string, string, UpdateVPNServiceParams, interface{}) (string, error)
	DeleteVPNService(context.Context, string, string, interface{}) (string, error)
	RestartVPN(context.Context, string, interface{}) (string, error)
	ListIKEPolicies(context.Context, interface{}) (ListIKEPolicies, string, error)
	GetIKEPolicyDetails(context.Context, string, string, interface{}) (string, error)
	CreateIKEPolicy(context.Context, string, CreateIKEPolicyParams, interface{}) (string, error)
	UpdateIKEPolicy(context.Context, string, string, UpdateIKEPolicyParams, interface{}) (string, error)
	DeleteIKEPolicy(context.Context, string, string, interface{}) (string, error)
	ListEndpointPolicies(context.Context, interface{}) (ListEndpointPolicies, string, error)
	GetEndpointDetails(context.Context, string, string, interface{}) (string, error)
	CreateEndpoint(context.Context, string, CreateEndpointParams, interface{}) (string, error)
	UpdateEndpoint(context.Context, string, string, UpdateEndpointParams, interface{}) (string, error)
	DeleteEndpoint(context.Context, string, string, interface{}) (string, error)
	ListIPSECPolicies(context.Context, interface{}) (ListIPSECPolicies, string, error)
	GetIPSECPolicyDetails(context.Context, string, string, interface{}) (string, error)
	CreateIPSECPolicy(context.Context, string, CreateIPSECPolicyParams, interface{}) (string, error)
	UpdateIPSECPolicy(context.Context, string, string, UpdateIPSECPolicyParams, interface{}) (string, error)
	DeleteIPSECPolicy(context.Context, string, string, interface{}) (string, error)
	CreateVPN(context.Context, CreateVPNParams, interface{}) (string, error)
	UpdateVPN(context.Context, string, UpdateVPNParams, interface{}) (string, error)
}

type CreateVPNServiceParams struct {
	Name         string `json:"name"`
	RouterID     string `json:"router_id"`
	AdminStateUp *bool  `json:"admin_state_up,omitempty"`
}

type UpdateVPNServiceParams struct {
	Name         string `json:"name,omitempty"`
	AdminStateUp *bool  `json:"admin_state_up,omitempty"`
	Description  string `json:"description,omitempty"`
}

type VPNsServiceOp struct {
	client *Client
}

var _ VPNsService = &VPNsServiceOp{}

type ListVPNs []struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Status           string `json:"status"`
	PeerIP           string `json:"peerIp"`
	LocalEndpointID  string `json:"localEndpointId"`
	LocalEndpoint    string `json:"localEndpoint"`
	RemoteEndpointID string `json:"remoteEndpointId"`
	RemoteEndpoint   string `json:"remoteEndpoint"`
	IkePolicyID      string `json:"ikePolicyId"`
	IkePolicy        string `json:"ikePolicy"`
	VpnIpsecPolicyID string `json:"vpnIpsecPolicyId"`
	VpnIpsecPolicy   string `json:"vpnIpsecPolicy"`
}

type GetVPNDetails struct {
	Details struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Status string `json:"status"`
	} `json:"details"`
	VpnParameters struct {
		RotingMode        string `json:"rotingMode"`
		ExternalIPAddress string `json:"externalIpAddress"`
		PubicIpv4Address  string `json:"pubicIpv4Address"`
		LocalID           string `json:"localId"`
		PeerID            string `json:"peerId"`
		Psk               string `json:"psk"`
		Mtu               int    `json:"mtu"`
		Initiator         string `json:"initiator"`
		DpdPolicy         string `json:"dpdPolicy"`
		DpdInterval       int    `json:"dpdInterval"`
		DpdTimeout        int    `json:"dpdTimeout"`
	} `json:"vpnParameters"`
}

type GetVPNEndpoints struct {
	LocalEndPoint struct {
		LocalID      string `json:"id"`
		LocalName    string `json:"name"`
		Router       string `json:"router"`
		RouterID     string `json:"routerId"`
		LocalSubnets []struct {
			Name string `json:"name"`
			Cidr string `json:"cidr"`
		} `json:"subnets"`
	} `json:"localEndPoint"`
	RemoteEndPoint struct {
		RemoteID      string   `json:"id"`
		RemoteName    string   `json:"name"`
		RemoteSubnets []string `json:"subnets"`
	} `json:"remoteEndPoint"`
}

type GetVPNPolicies struct {
	IkePolicy struct {
		ID                  string `json:"id"`
		Name                string `json:"name"`
		Lifetime            int    `json:"lifetime"`
		AuthAlgorithm       string `json:"authAlgorithm"`
		EncryptionAlgorithm string `json:"encryptionAlgorithm"`
		DhGroup             string `json:"dhGroup"`
		Version             string `json:"version"`
		MatchMode           string `json:"matchMode"`
	} `json:"ikePolicy"`
	IpsecPolicy struct {
		ID                  string `json:"id"`
		Name                string `json:"name"`
		Lifetime            int    `json:"lifetime"`
		AuthAlgorithm       string `json:"authAlgorithm"`
		EncryptionAlgorithm string `json:"encryptionAlgorithm"`
		DhGroup             string `json:"dhGroup"`
		EncapsulationMode   string `json:"encapsulationMode"`
		TransformProtocol   string `json:"transformProtocol"`
	} `json:"ipsecPolicy"`
}

type ListVPNServices []struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	SubnetID     string `json:"subnet_id"`
	RouterID     string `json:"router_id"`
	FlavorID     string `json:"flavor_id"`
	AdminStateUp bool   `json:"admin_state_up"`
	ExternalV4IP string `json:"external_v4_ip"`
	ExternalV6IP string `json:"external_v6_ip"`
	Status       string `json:"status"`
	ProjectID    string `json:"project_id"`
}

type Lifetime struct {
	Units string `json:"units,omitempty"`
	Value int    `json:"value,omitempty"`
}

type ListIKEPolicies struct {
	IkePolicies []struct {
		ID                    string   `json:"id"`
		Name                  string   `json:"name"`
		Description           string   `json:"description"`
		AuthAlgorithm         string   `json:"auth_algorithm"`
		EncryptionAlgorithm   string   `json:"encryption_algorithm"`
		Phase1NegotiationMode string   `json:"phase1_negotiation_mode"`
		Lifetime              Lifetime `json:"lifetime"`
		IkeVersion            string   `json:"ike_version"`
		Pfs                   string   `json:"pfs"`
		ProjectID             string   `json:"project_id"`
	} `json:"ikepolicies"`
}

type CreateIKEPolicyParams struct {
	Name                string   `json:"name"`
	Pfs                 string   `json:"pfs"`
	AuthAlgorithm       string   `json:"auth_algorithm"`
	EncryptionAlgorithm string   `json:"encryption_algorithm"`
	IkeVersion          string   `json:"ike_version"`
	Lifetime            Lifetime `json:"lifetime"`
}

type UpdateIKEPolicyParams struct {
	Name                string    `json:"name,omitempty"`
	Pfs                 string    `json:"pfs,omitempty"`
	AuthAlgorithm       string    `json:"auth_algorithm,omitempty"`
	EncryptionAlgorithm string    `json:"encryption_algorithm,omitempty"`
	IkeVersion          string    `json:"ike_version,omitempty"`
	Lifetime            *Lifetime `json:"lifetime,omitempty"`
}

type EndpointSubnet struct {
	Cidr        string `json:"cidr,omitempty"`
	NetworkName string `json:"networkName,omitempty"`
}

type ListEndpointPolicies []struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Type        string           `json:"type"`
	Description string           `json:"description"`
	Endpoints   []string         `json:"endpoints"`
	Subnets     []EndpointSubnet `json:"subnets,omitempty"`
}

type CreateEndpointParams struct {
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	Endpoints []string `json:"endpoints"`
}

type UpdateEndpointParams struct {
	Name string `json:"name"`
}

type ListIPSECPolicies struct {
	IPSECPolicies []struct {
		ID                  string   `json:"id"`
		Name                string   `json:"name"`
		Description         string   `json:"description"`
		TransformProtocol   string   `json:"transform_protocol"`
		AuthAlgorithm       string   `json:"auth_algorithm"`
		EncryptionAlgorithm string   `json:"encryption_algorithm"`
		EncapsulationMode   string   `json:"encapsulation_mode"`
		Lifetime            Lifetime `json:"lifetime"`
		Pfs                 string   `json:"pfs"`
		ProjectID           string   `json:"project_id"`
	} `json:"ipsecpolicies"`
}

type CreateIPSECPolicyParams struct {
	Name                string   `json:"name"`
	Pfs                 string   `json:"pfs"`
	AuthAlgorithm       string   `json:"auth_algorithm"`
	EncryptionAlgorithm string   `json:"encryption_algorithm"`
	Lifetime            Lifetime `json:"lifetime"`
	EncapsulationMode   string   `json:"encapsulation_mode"`
	TransformProtocol   string   `json:"transform_protocol"`
	Description         string   `json:"description"`
}

type UpdateIPSECPolicyParams struct {
	Name                string    `json:"name,omitempty"`
	Pfs                 string    `json:"pfs,omitempty"`
	AuthAlgorithm       string    `json:"auth_algorithm,omitempty"`
	EncryptionAlgorithm string    `json:"encryption_algorithm,omitempty"`
	Lifetime            *Lifetime `json:"lifetime,omitempty"`
	EncapsulationMode   string    `json:"encapsulation_mode,omitempty"`
	TransformProtocol   string    `json:"transform_protocol,omitempty"`
	Description         string    `json:"description,omitempty"`
}

type IkePolicy struct {
	Name                string `json:"name"`
	Lifetime            int    `json:"lifetime"`
	AuthAlgorithm       string `json:"auth_algorithm"`
	EncryptionAlgorithm string `json:"encryption_algorithm"`
	IkeVersion          string `json:"ike_version"`
	Pfs                 string `json:"pfs"`
}

type IpsecPolicy struct {
	Name                string `json:"name"`
	Lifetime            int    `json:"lifetime"`
	AuthAlgorithm       string `json:"auth_algorithm"`
	EncryptionAlgorithm string `json:"encryption_algorithm"`
	Pfs                 string `json:"pfs"`
}

type Endpoint struct {
	Name    string   `json:"name"`
	Subnets []string `json:"subnets"`
}

type DpdPolicy struct {
	Action   string `json:"action,omitempty"`
	Interval int    `json:"interval,omitempty"`
	Timeout  int    `json:"timeout,omitempty"`
}

type VPN struct {
	Name        string     `json:"name,omitempty"`
	Psk         string     `json:"psk,omitempty"`
	PeerAddress string     `json:"peer_address,omitempty"`
	PeerID      string     `json:"peer_id,omitempty"`
	LocalID     string     `json:"local_id,omitempty"`
	Initiator   string     `json:"initiator,omitempty"`
	Dpd         *DpdPolicy `json:"dpd,omitempty"`
}

type CreateVPNParams struct {
	IkePolicyID      string       `json:"ikePolicyId,omitempty"`
	IkePolicy        *IkePolicy   `json:"ikePolicy,omitempty"`
	IpsecPolicyID    string       `json:"ipsecPolicyId,omitempty"`
	IpsecPolicy      *IpsecPolicy `json:"ipsecPolicy,omitempty"`
	RouterID         string       `json:"routerId"`
	LocalEndpointID  string       `json:"localEndPointId,omitempty"`
	LocalEndpoint    *Endpoint    `json:"localEndPoint,omitempty"`
	RemoteEndpointID string       `json:"remoteEndPointId,omitempty"`
	RemoteEndpoint   *Endpoint    `json:"remoteEndPoint,omitempty"`
	VPN              VPN          `json:"vpn"`
}

// UpdateVPNParams is the body of UpdateVPN. VPN has to be sent on every update:
// the endpoint reads its fields unconditionally and fails without it. A field
// left empty inside it is left unchanged, so peer_id and local_id cannot be
// cleared through this endpoint.
type UpdateVPNParams struct {
	LocalEndpointID  string    `json:"localEndPointId,omitempty"`
	LocalEndpoint    *Endpoint `json:"localEndPoint,omitempty"`
	RemoteEndpointID string    `json:"remoteEndPointId,omitempty"`
	RemoteEndpoint   *Endpoint `json:"remoteEndPoint,omitempty"`
	VPN              *VPN      `json:"vpn,omitempty"`
}

// The types below describe the bodies of the methods that return only the raw
// response. Those methods keep their signatures; decode their body with
// UnmarshalJSON, e.g. UnmarshalJSON[VPNConnection](body).

// VPNConnection is an IPsec site connection as the platform stores it. It is
// the body CreateVPN answers with.
type VPNConnection struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Description    string    `json:"description"`
	PeerAddress    string    `json:"peer_address"`
	PeerID         string    `json:"peer_id"`
	LocalID        string    `json:"local_id"`
	RouteMode      string    `json:"route_mode"`
	Mtu            int       `json:"mtu"`
	AuthMode       string    `json:"auth_mode"`
	Psk            string    `json:"psk"`
	Initiator      string    `json:"initiator"`
	Dpd            DpdPolicy `json:"dpd"`
	AdminStateUp   bool      `json:"admin_state_up"`
	Status         string    `json:"status"`
	VPNServiceID   string    `json:"vpnservice_id"`
	IkePolicyID    string    `json:"ikepolicy_id"`
	IpsecPolicyID  string    `json:"ipsecpolicy_id"`
	PeerCidrs      []string  `json:"peer_cidrs"`
	LocalEpGroupID string    `json:"local_ep_group_id"`
	PeerEpGroupID  string    `json:"peer_ep_group_id"`
	ProjectID      string    `json:"project_id"`
}

// VPNEndpointGroup is an endpoint group: the body of GetEndpointDetails,
// CreateEndpoint and UpdateEndpoint. Endpoints holds subnet ids when Type is
// "subnet" (the local side of a VPN) and CIDRs when it is "cidr" (the peer side).
type VPNEndpointGroup struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Type        string   `json:"type"`
	Endpoints   []string `json:"endpoints"`
	ProjectID   string   `json:"project_id"`
}

// IKEPolicyDetails is an IKE policy: the body of GetIKEPolicyDetails,
// CreateIKEPolicy and UpdateIKEPolicy.
type IKEPolicyDetails struct {
	ID                    string   `json:"id"`
	Name                  string   `json:"name"`
	Description           string   `json:"description"`
	AuthAlgorithm         string   `json:"auth_algorithm"`
	EncryptionAlgorithm   string   `json:"encryption_algorithm"`
	Phase1NegotiationMode string   `json:"phase1_negotiation_mode"`
	Lifetime              Lifetime `json:"lifetime"`
	IkeVersion            string   `json:"ike_version"`
	Pfs                   string   `json:"pfs"`
	ProjectID             string   `json:"project_id"`
}

// IPSECPolicyDetails is an IPsec policy: the body of GetIPSECPolicyDetails,
// CreateIPSECPolicy and UpdateIPSECPolicy.
type IPSECPolicyDetails struct {
	ID                  string   `json:"id"`
	Name                string   `json:"name"`
	Description         string   `json:"description"`
	TransformProtocol   string   `json:"transform_protocol"`
	AuthAlgorithm       string   `json:"auth_algorithm"`
	EncryptionAlgorithm string   `json:"encryption_algorithm"`
	EncapsulationMode   string   `json:"encapsulation_mode"`
	Lifetime            Lifetime `json:"lifetime"`
	Pfs                 string   `json:"pfs"`
	ProjectID           string   `json:"project_id"`
}

// VPNServiceDetails is a VPN service: the body of GetVPNServiceDetails and
// UpdateVPNService. CreateVPNService answers with the same object wrapped in a
// "vpnservice" key; decode that one into CreatedVPNService.
type VPNServiceDetails struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	SubnetID     string `json:"subnet_id"`
	RouterID     string `json:"router_id"`
	FlavorID     string `json:"flavor_id"`
	AdminStateUp bool   `json:"admin_state_up"`
	ExternalV4IP string `json:"external_v4_ip"`
	ExternalV6IP string `json:"external_v6_ip"`
	Status       string `json:"status"`
	ProjectID    string `json:"project_id"`
}

// CreatedVPNService is the body CreateVPNService answers with.
type CreatedVPNService struct {
	VPNService VPNServiceDetails `json:"vpnservice"`
}

// ListVPNs that retrieves the list of vpn connections
func (v *VPNsServiceOp) ListVPNs(ctx context.Context, opt interface{}) (ListVPNs, string, error) {
	path := vpnBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListVPNs](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// GetVPNDetails that retrieves the details of a vpn connection
func (v *VPNsServiceOp) GetVPNDetails(ctx context.Context, id string, opt interface{}) (GetVPNDetails, string, error) {
	path := fmt.Sprintf("%s/%s/details", vpnBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetVPNDetails{}, "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetVPNDetails{}, "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetVPNDetails](resp)
	if err != nil {
		return GetVPNDetails{}, resp, err
	}
	return jsonResp, resp, err
}

// GetVPNEndpoints that retrieves the endpoints of a vpn connection
func (v *VPNsServiceOp) GetVPNEndpoints(ctx context.Context, id string, opt interface{}) (GetVPNEndpoints, string, error) {
	path := fmt.Sprintf("%s/%s/endpoints", vpnBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetVPNEndpoints{}, "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetVPNEndpoints{}, "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetVPNEndpoints](resp)
	if err != nil {
		return GetVPNEndpoints{}, resp, err
	}
	return jsonResp, resp, err
}

// GetVPNPolicies that retrieves the policies of a vpn connection
func (v *VPNsServiceOp) GetVPNPolicies(ctx context.Context, id string, opt interface{}) (GetVPNPolicies, string, error) {
	path := fmt.Sprintf("%s/%s/policies", vpnBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetVPNPolicies{}, "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetVPNPolicies{}, "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetVPNPolicies](resp)
	if err != nil {
		return GetVPNPolicies{}, resp, err
	}
	return jsonResp, resp, err
}

// DeleteVPN that deletes a vpn connection
func (v *VPNsServiceOp) DeleteVPN(ctx context.Context, id string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s", vpnBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// ListVPNServices that retrieves the list of vpn services
func (v *VPNsServiceOp) ListVPNServices(ctx context.Context, opt interface{}) (ListVPNServices, string, error) {
	path := fmt.Sprintf("%s/service", vpnBasePath)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListVPNServices](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// RestartVPN that restarts a vpn connection
func (v *VPNsServiceOp) RestartVPN(ctx context.Context, id string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/restart", vpnBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodPost, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// ListIKEPolicies that retrieves the list of ike policies
func (v *VPNsServiceOp) ListIKEPolicies(ctx context.Context, opt interface{}) (ListIKEPolicies, string, error) {
	path := fmt.Sprintf("%s/ike", vpnBasePath)
	path, err := addOptions(path, opt)
	if err != nil {
		return ListIKEPolicies{}, "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListIKEPolicies{}, "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListIKEPolicies](resp)
	if err != nil {
		return ListIKEPolicies{}, resp, err
	}
	return jsonResp, resp, err
}

// CreateIKEPolicy that creates a new ike policy
func (v *VPNsServiceOp) CreateIKEPolicy(ctx context.Context, id string, params CreateIKEPolicyParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/ike", vpnBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// UpdateIKEPolicy that updates an existing ike policy
func (v *VPNsServiceOp) UpdateIKEPolicy(ctx context.Context, id string, policyId string, params UpdateIKEPolicyParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/ike/%s", vpnBasePath, id, policyId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// DeleteIKEPolicy that deletes an existing ike policy
func (v *VPNsServiceOp) DeleteIKEPolicy(ctx context.Context, id string, policyId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/ike/%s", vpnBasePath, id, policyId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// ListEndpointPolicies that retrieves the list of endpoint policies
func (v *VPNsServiceOp) ListEndpointPolicies(ctx context.Context, opt interface{}) (ListEndpointPolicies, string, error) {
	path := fmt.Sprintf("%s/endpoint", vpnBasePath)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListEndpointPolicies](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// CreateEndpoint that creates a new endpoint
func (v *VPNsServiceOp) CreateEndpoint(ctx context.Context, id string, params CreateEndpointParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/endpoint", vpnBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// UpdateEndpoint that updates an existing endpoint
func (v *VPNsServiceOp) UpdateEndpoint(ctx context.Context, id string, endpointId string, params UpdateEndpointParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/endpoint/%s", vpnBasePath, id, endpointId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// DeleteEndpoint that deletes an existing endpoint
func (v *VPNsServiceOp) DeleteEndpoint(ctx context.Context, id string, endpointId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/endpoint/%s", vpnBasePath, id, endpointId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// ListIPSECPolicies that retrieves the list of ipsec policies
func (v *VPNsServiceOp) ListIPSECPolicies(ctx context.Context, opt interface{}) (ListIPSECPolicies, string, error) {
	path := fmt.Sprintf("%s/ipsec", vpnBasePath)
	path, err := addOptions(path, opt)
	if err != nil {
		return ListIPSECPolicies{}, "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListIPSECPolicies{}, "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListIPSECPolicies](resp)
	if err != nil {
		return ListIPSECPolicies{}, resp, err
	}
	return jsonResp, resp, err
}

// CreateIPSECPolicy that creates a new ipsec policy
func (v *VPNsServiceOp) CreateIPSECPolicy(ctx context.Context, id string, params CreateIPSECPolicyParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/ipsec", vpnBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// UpdateIPSECPolicy that updates an existing ipsec policy
func (v *VPNsServiceOp) UpdateIPSECPolicy(ctx context.Context, id string, policyId string, params UpdateIPSECPolicyParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/ipsec/%s", vpnBasePath, id, policyId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// DeleteIPSECPolicy that deletes an existing ipsec policy
func (v *VPNsServiceOp) DeleteIPSECPolicy(ctx context.Context, id string, policyId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/ipsec/%s", vpnBasePath, id, policyId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// CreateVPN that creates a new vpn connection
func (v *VPNsServiceOp) CreateVPN(ctx context.Context, params CreateVPNParams, opt interface{}) (string, error) {
	path := vpnBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// UpdateVPN that updates an existing vpn connection
func (v *VPNsServiceOp) UpdateVPN(ctx context.Context, id string, params UpdateVPNParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s", vpnBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// getVPNSubResourceDetails is a small helper for the read-only `.../details` GET
// endpoints whose response shapes mirror the raw OpenStack objects.
func (v *VPNsServiceOp) getVPNSubResourceDetails(ctx context.Context, path string, opt interface{}) (string, error) {
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return resp, err
	}
	return resp, nil
}

// GetIKEPolicyDetails returns the details of an IKE policy.
func (v *VPNsServiceOp) GetIKEPolicyDetails(ctx context.Context, id string, policyId string, opt interface{}) (string, error) {
	return v.getVPNSubResourceDetails(ctx, fmt.Sprintf("%s/%s/ike/%s/details", vpnBasePath, id, policyId), opt)
}

// GetIPSECPolicyDetails returns the details of an IPSEC policy.
func (v *VPNsServiceOp) GetIPSECPolicyDetails(ctx context.Context, id string, policyId string, opt interface{}) (string, error) {
	return v.getVPNSubResourceDetails(ctx, fmt.Sprintf("%s/%s/ipsec/%s/details", vpnBasePath, id, policyId), opt)
}

// GetEndpointDetails returns the details of a VPN endpoint group.
func (v *VPNsServiceOp) GetEndpointDetails(ctx context.Context, id string, endpointId string, opt interface{}) (string, error) {
	return v.getVPNSubResourceDetails(ctx, fmt.Sprintf("%s/%s/endpoint/%s/details", vpnBasePath, id, endpointId), opt)
}

// GetVPNServiceDetails returns the details of a VPN service.
func (v *VPNsServiceOp) GetVPNServiceDetails(ctx context.Context, id string, serviceId string, opt interface{}) (string, error) {
	return v.getVPNSubResourceDetails(ctx, fmt.Sprintf("%s/%s/service/%s/details", vpnBasePath, id, serviceId), opt)
}

// CreateVPNService creates a VPN service on a router.
func (v *VPNsServiceOp) CreateVPNService(ctx context.Context, id string, params CreateVPNServiceParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/service", vpnBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// UpdateVPNService updates a VPN service.
func (v *VPNsServiceOp) UpdateVPNService(ctx context.Context, id string, serviceId string, params UpdateVPNServiceParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/service/%s", vpnBasePath, id, serviceId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// DeleteVPNService deletes a VPN service.
func (v *VPNsServiceOp) DeleteVPNService(ctx context.Context, id string, serviceId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/service/%s", vpnBasePath, id, serviceId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}
