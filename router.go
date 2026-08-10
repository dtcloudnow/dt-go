package dtgo

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

const routersBasePath = "/openstack/routers"

type RoutersService interface {
	ListRouters(context.Context, interface{}) (ListRouters, string, error)
	GetRouterDetails(context.Context, string, interface{}) (*GetRouterDetails, string, error)
	DeleteRouter(context.Context, string, interface{}) (string, error)
	ListRouterInterfaces(context.Context, string, interface{}) (ListRouterInterfaces, string, error)
	ListRouterStaticRoutes(context.Context, string, interface{}) (ListRouterStaticRoutes, string, error)
	DeleteRouterInterface(context.Context, string, DeleteRouterInterfaceParams, interface{}) (string, error)
	AddStaticRouteToRouter(context.Context, string, AddStaticRouteToRouterParams, interface{}) (*GetRouterDetails, string, error)
	DeleteStaticRouteFromRouter(context.Context, string, AddStaticRouteToRouterParams, interface{}) (*GetRouterDetails, string, error)
	UpdateRouter(context.Context, string, UpdateRouterParams, interface{}) (*GetRouterDetails, string, error)
	UpdateStaticRoute(context.Context, string, UpdateStaticRouteParams, interface{}) (*GetRouterDetails, string, error)
	DeleteExternalGatewayFromRouter(context.Context, string, interface{}) (*GetRouterDetails, string, error)
	CreateRouter(context.Context, CreateRouterParams, interface{}) (*CreateRouter, string, error)
	AttachExternalGatewayToRouter(context.Context, string, AttachExternalGatewayToRouterParams, interface{}) (*GetRouterDetails, string, error)
	AttachInterfaceToRouter(context.Context, string, AttachInterfaceToRouterParams, interface{}) (*GetRouterDetails, string, error)
	ListExternalNetworks(context.Context, interface{}) (string, error)
	RestartRouter(context.Context, string, interface{}) (string, error)
}

type RoutersServiceOp struct {
	client *Client
}

var _ RoutersService = &RoutersServiceOp{}

type ListRouters []struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Status          string `json:"status"`
	Snat            bool   `json:"snat"`
	ExternalNetwork string `json:"externalNetwork"`
	Cidr            string `json:"cidr"`
	IsExternal      bool   `json:"isExternal"`
}

type GetRouterDetails struct {
	ID                  string `json:"id"`
	Name                string `json:"name"`
	TenantID            string `json:"tenant_id"`
	AdminStateUp        bool   `json:"admin_state_up"`
	Status              string `json:"status"`
	ExternalGatewayInfo struct {
		NetworkID        string `json:"network_id"`
		ExternalFixedIps []struct {
			SubnetID  string `json:"subnet_id"`
			IPAddress string `json:"ip_address"`
		} `json:"external_fixed_ips"`
		EnableSnat bool `json:"enable_snat"`
	} `json:"external_gateway_info"`
	Description           string        `json:"description"`
	AvailabilityZones     []string      `json:"availability_zones"`
	AvailabilityZoneHints []interface{} `json:"availability_zone_hints"`
	Routes                []struct {
		Destination string `json:"destination"`
		Nexthop     string `json:"nexthop"`
	} `json:"routes"`
	FlavorID       interface{}   `json:"flavor_id"`
	Tags           []interface{} `json:"tags"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
	RevisionNumber int           `json:"revision_number"`
	ProjectID      string        `json:"project_id"`
}

type ListRouterInterfaces []struct {
	ID        string `json:"id"`
	Network   string `json:"network"`
	IPAddress string `json:"ipAddress"`
	Status    string `json:"status"`
	Type      string `json:"type"`
	Cidr      string `json:"cidr"`
	NetworkID string `json:"network_id,omitempty"`
	SubnetID  string `json:"subnet_id,omitempty"`
}

type ListRouterStaticRoutes []struct {
	DestinationSubnet string `json:"destinationSubnet"`
	NextHop           string `json:"nextHop"`
}

type DeleteRouterInterfaceParams struct {
	PortID string `json:"port_id"`
}

type AddStaticRouteToRouterParams struct {
	Destination string `json:"destination"`
	Nexthop     string `json:"nexthop"`
}

type UpdateRouterParams struct {
	Name string `json:"name"`
}

type UpdateStaticRouteParams struct {
	Destination    string `json:"destination"`
	Nexthop        string `json:"nexthop"`
	NewDestination string `json:"newDestination"`
	NewNextHop     string `json:"newNextHop"`
}

type CreateRouterParams struct {
	Name               string              `json:"name"`
	ExternalNetworkId  string              `json:"external_networkId"`
	ExternalEnableSnat bool                `json:"external_enableSnat"`
	SubnetIds          []map[string]string `json:"subnetIds,omitempty"`
}

type CreateRouter struct {
	Router struct {
		ID                  string `json:"id"`
		Name                string `json:"name"`
		TenantID            string `json:"tenant_id"`
		AdminStateUp        bool   `json:"admin_state_up"`
		Status              string `json:"status"`
		ExternalGatewayInfo struct {
			NetworkID        string `json:"network_id"`
			ExternalFixedIps []struct {
				SubnetID  string `json:"subnet_id"`
				IPAddress string `json:"ip_address"`
			} `json:"external_fixed_ips"`
			EnableSnat bool `json:"enable_snat"`
		} `json:"external_gateway_info"`
		Description           string        `json:"description"`
		AvailabilityZones     []interface{} `json:"availability_zones"`
		AvailabilityZoneHints []interface{} `json:"availability_zone_hints"`
		Routes                []struct {
			Destination string `json:"destination"`
			Nexthop     string `json:"nexthop"`
		} `json:"routes"`
		FlavorID       interface{}   `json:"flavor_id"`
		Tags           []interface{} `json:"tags"`
		CreatedAt      time.Time     `json:"created_at"`
		UpdatedAt      time.Time     `json:"updated_at"`
		RevisionNumber int           `json:"revision_number"`
		ProjectID      string        `json:"project_id"`
	} `json:"router"`
}

type FixedIP struct {
	IPVersion int    `json:"ip_version,omitempty"`
	IPAddress string `json:"ip_address,omitempty"`
}

type AttachExternalGatewayToRouterParams struct {
	ExternalGatewayInfo struct {
		NetworkId        string    `json:"network_id"`
		EnableSnat       bool      `json:"enable_snat"`
		ExternalFixedIPs []FixedIP `json:"external_fixed_ips"`
	} `json:"external_gateway_info"`
}

type AttachInterfaceToRouterParams struct {
	PortSecurityEnabled bool      `json:"port_security_enabled"`
	NetworkId           string    `json:"network_id"`
	FixedIPs            []FixedIP `json:"fixed_ips"`
}

// ListRouters that retrieves the list of routers
func (r *RoutersServiceOp) ListRouters(ctx context.Context, opt interface{}) (ListRouters, string, error) {
	path := routersBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := r.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := r.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListRouters](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// GetRouterDetails retrieves the details of a router
func (r *RoutersServiceOp) GetRouterDetails(ctx context.Context, routerId string, opt interface{}) (*GetRouterDetails, string, error) {
	path := fmt.Sprintf("%s/%s/details", routersBasePath, routerId)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := r.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := r.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*GetRouterDetails](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// DeleteRouter deletes a router
func (r *RoutersServiceOp) DeleteRouter(ctx context.Context, routerId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s", routersBasePath, routerId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := r.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := r.client.Do(ctx, req, nil)
	if err != nil {
		return resp, err
	}
	return resp, nil
}

// ListRouterInterfaces retrieves the list of router interfaces
func (r *RoutersServiceOp) ListRouterInterfaces(ctx context.Context, routerId string, opt interface{}) (ListRouterInterfaces, string, error) {
	path := fmt.Sprintf("%s/%s/interfaces", routersBasePath, routerId)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := r.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := r.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListRouterInterfaces](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// ListRouterStaticRoutes retrieves the list of router static routes
func (r *RoutersServiceOp) ListRouterStaticRoutes(ctx context.Context, routerId string, opt interface{}) (ListRouterStaticRoutes, string, error) {
	path := fmt.Sprintf("%s/%s/staticroutes", routersBasePath, routerId)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := r.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := r.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListRouterStaticRoutes](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// DeleteRouterInterface deletes a router interface
func (r *RoutersServiceOp) DeleteRouterInterface(ctx context.Context, routerId string, params DeleteRouterInterfaceParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/interface", routersBasePath, routerId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := r.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return "", err
	}
	resp, err := r.client.Do(ctx, req, nil)
	if err != nil {
		return resp, err
	}
	return resp, nil
}

// AddStaticRouteToRouter adds a static route to a router
func (r *RoutersServiceOp) AddStaticRouteToRouter(ctx context.Context, routerId string, params AddStaticRouteToRouterParams, opt interface{}) (*GetRouterDetails, string, error) {
	path := fmt.Sprintf("%s/%s/routes", routersBasePath, routerId)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := r.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return nil, "", err
	}
	resp, err := r.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*GetRouterDetails](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// DeleteStaticRouteFromRouter deletes a static route from a router
func (r *RoutersServiceOp) DeleteStaticRouteFromRouter(ctx context.Context, routerId string, params AddStaticRouteToRouterParams, opt interface{}) (*GetRouterDetails, string, error) {
	path := fmt.Sprintf("%s/%s/removeroutes", routersBasePath, routerId)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := r.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return nil, "", err
	}
	resp, err := r.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*GetRouterDetails](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// UpdateRouter updates a router
func (r *RoutersServiceOp) UpdateRouter(ctx context.Context, routerId string, params UpdateRouterParams, opt interface{}) (*GetRouterDetails, string, error) {
	path := fmt.Sprintf("%s/%s/update", routersBasePath, routerId)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := r.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return nil, "", err
	}
	resp, err := r.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*GetRouterDetails](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// UpdateStaticRoute updates a static route
func (r *RoutersServiceOp) UpdateStaticRoute(ctx context.Context, routerId string, params UpdateStaticRouteParams, opt interface{}) (*GetRouterDetails, string, error) {
	path := fmt.Sprintf("%s/%s/routes/update", routersBasePath, routerId)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := r.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return nil, "", err
	}
	resp, err := r.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*GetRouterDetails](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// DeleteExternalGatewayFromRouter deletes an external gateway from a router
func (r *RoutersServiceOp) DeleteExternalGatewayFromRouter(ctx context.Context, routerId string, opt interface{}) (*GetRouterDetails, string, error) {
	path := fmt.Sprintf("%s/%s/update", routersBasePath, routerId)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	body := map[string]interface{}{
		"external_gateway_info": nil,
	}
	req, err := r.client.NewRequest(ctx, http.MethodPut, path, body)
	if err != nil {
		return nil, "", err
	}
	resp, err := r.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*GetRouterDetails](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// CreateRouter creates a new router
func (r *RoutersServiceOp) CreateRouter(ctx context.Context, params CreateRouterParams, opt interface{}) (*CreateRouter, string, error) {
	path := routersBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := r.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return nil, "", err
	}
	resp, err := r.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*CreateRouter](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// AttachExternalGatewayToRouter attaches an external gateway to a router
func (r *RoutersServiceOp) AttachExternalGatewayToRouter(ctx context.Context, routerId string, params AttachExternalGatewayToRouterParams, opt interface{}) (*GetRouterDetails, string, error) {
	path := fmt.Sprintf("%s/%s/update", routersBasePath, routerId)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := r.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return nil, "", err
	}
	resp, err := r.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*GetRouterDetails](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// AttachInterfaceToRouter attaches an interface to a router
func (r *RoutersServiceOp) AttachInterfaceToRouter(ctx context.Context, routerId string, params AttachInterfaceToRouterParams, opt interface{}) (*GetRouterDetails, string, error) {
	path := fmt.Sprintf("%s/%s/interfaces", routersBasePath, routerId)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := r.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return nil, "", err
	}
	resp, err := r.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*GetRouterDetails](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// ListExternalNetworks lists the external networks available as router gateways.
func (r *RoutersServiceOp) ListExternalNetworks(ctx context.Context, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/externals", routersBasePath)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := r.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := r.client.Do(ctx, req, nil)
	if err != nil {
		return resp, err
	}
	return resp, nil
}

// RestartRouter restarts a router.
func (r *RoutersServiceOp) RestartRouter(ctx context.Context, routerId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/restart", routersBasePath, routerId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := r.client.NewRequest(ctx, http.MethodPut, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := r.client.Do(ctx, req, nil)
	if err != nil {
		return resp, err
	}
	return resp, nil
}
