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
