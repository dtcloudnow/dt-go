package dtgo

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

const securityGroupsBasePath = "/openstack/securitygroups"

type SecurityGroupsService interface {
	ListSecurityGroups(context.Context, interface{}) (ListSecurityGroups, string, error)
	GetSecurityGroupDetails(context.Context, string, interface{}) (GetSecurityGroupDetails, string, error)
	CreateSecurityGroup(context.Context, CreateSecurityGroupParams, interface{}) (CreateSecurityGroup, string, error)
	UpdateSecurityGroup(context.Context, string, UpdateSecurityGroupParams, interface{}) (CreateSecurityGroup, string, error)
	DeleteSecurityGroup(context.Context, string, interface{}) (string, error)
	GetSecurityGroupRules(context.Context, string, interface{}) (GetSecurityGroupRules, string, error)
	GetSecurityGroupRuleDetails(context.Context, string, string, interface{}) (string, error)
	DeleteSecurityGroupRule(context.Context, string, string, interface{}) (string, error)
	CreateSecurityGroupRule(context.Context, string, CreateSecurityGroupRuleParams, interface{}) (string, error)
	GetMyIP(context.Context, interface{}) (string, error)
}

type SecurityGroupsServiceOp struct {
	client *Client
}

var _ SecurityGroupsService = &SecurityGroupsServiceOp{}

type ListSecurityGroups []struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type Rule struct {
	ID        string `json:"id"`
	Protocol  string `json:"protocol"`
	PortRange string `json:"portRange"`
	Source    string `json:"source"`
}

type GetSecurityGroupDetails struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	InboundRules  []Rule `json:"inboundRules"`
	OutboundRules []Rule `json:"outboundRules"`
}

type CreateSecurityGroupParams struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type UpdateSecurityGroupParams struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
}

type CreateSecurityGroup struct {
	SecurityGroup struct {
		ID                 string `json:"id"`
		Name               string `json:"name"`
		Stateful           bool   `json:"stateful"`
		Description        string `json:"description"`
		SecurityGroupRules []struct {
			ID              string    `json:"id"`
			SecurityGroupID string    `json:"security_group_id"`
			Ethertype       string    `json:"ethertype"`
			Direction       string    `json:"direction"`
			StandardAttrID  int       `json:"standard_attr_id"`
			CreatedAt       time.Time `json:"created_at"`
			UpdatedAt       time.Time `json:"updated_at"`
			RevisionNumber  int       `json:"revision_number"`
		} `json:"security_group_rules"`
		CreatedAt      time.Time `json:"created_at"`
		UpdatedAt      time.Time `json:"updated_at"`
		RevisionNumber int       `json:"revision_number"`
	} `json:"security_group"`
}

type GetSecurityGroupRules struct {
	SecurityGroupRules []struct {
		ID                   string    `json:"id"`
		SecurityGroupID      string    `json:"security_group_id"`
		Ethertype            string    `json:"ethertype"`
		Direction            string    `json:"direction"`
		Protocol             string    `json:"protocol"`
		PortRangeMin         int       `json:"port_range_min"`
		PortRangeMax         int       `json:"port_range_max"`
		RemoteIPPrefix       string    `json:"remote_ip_prefix"`
		RemoteAddressGroupID string    `json:"remote_address_group_id"`
		NormalizedCidr       string    `json:"normalized_cidr"`
		RemoteGroupID        string    `json:"remote_group_id"`
		Description          string    `json:"description"`
		CreatedAt            time.Time `json:"created_at"`
		UpdatedAt            time.Time `json:"updated_at"`
		RevisionNumber       int       `json:"revision_number"`
	} `json:"security_group_rules"`
}

type CreateSecurityGroupRuleParams struct {
	Direction      string `json:"direction"`
	RemoteIpPrefix string `json:"remote_ip_prefix,omitempty"`
	Protocol       string `json:"protocol,omitempty"`
	Ethertype      string `json:"ethertype,omitempty"`
	PortRangeMax   int    `json:"port_range_max,omitempty"`
	PortRangeMin   int    `json:"port_range_min,omitempty"`
	RemoteGroupId  string `json:"remote_group_id,omitempty"`
}

// ListSecurityGroups retrieves a list of security groups.
func (sg *SecurityGroupsServiceOp) ListSecurityGroups(ctx context.Context, opt interface{}) (ListSecurityGroups, string, error) {
	path := securityGroupsBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return ListSecurityGroups{}, "", err
	}
	req, err := sg.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListSecurityGroups{}, "", err
	}
	resp, err := sg.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListSecurityGroups](resp)
	if err != nil {
		return ListSecurityGroups{}, resp, err
	}
	return jsonResp, resp, err
}

// GetSecurityGroupDetails retrieves the details of a specific security group.
func (sg *SecurityGroupsServiceOp) GetSecurityGroupDetails(ctx context.Context, securityGroupId string, opt interface{}) (GetSecurityGroupDetails, string, error) {
	path := fmt.Sprintf("%s/%s/details", securityGroupsBasePath, securityGroupId)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetSecurityGroupDetails{}, "", err
	}
	req, err := sg.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetSecurityGroupDetails{}, "", err
	}
	resp, err := sg.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetSecurityGroupDetails](resp)
	if err != nil {
		return GetSecurityGroupDetails{}, resp, err
	}
	return jsonResp, resp, err
}

// CreateSecurityGroup creates a new security group.
func (sg *SecurityGroupsServiceOp) CreateSecurityGroup(ctx context.Context, params CreateSecurityGroupParams, opt interface{}) (CreateSecurityGroup, string, error) {
	path := securityGroupsBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return CreateSecurityGroup{}, "", err
	}
	req, err := sg.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return CreateSecurityGroup{}, "", err
	}
	resp, err := sg.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[CreateSecurityGroup](resp)
	if err != nil {
		return CreateSecurityGroup{}, resp, err
	}
	return jsonResp, resp, err
}

// UpdateSecurityGroup updates an existing security group.
func (sg *SecurityGroupsServiceOp) UpdateSecurityGroup(ctx context.Context, securityGroupId string, params UpdateSecurityGroupParams, opt interface{}) (CreateSecurityGroup, string, error) {
	path := fmt.Sprintf("%s/%s", securityGroupsBasePath, securityGroupId)
	path, err := addOptions(path, opt)
	if err != nil {
		return CreateSecurityGroup{}, "", err
	}
	req, err := sg.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return CreateSecurityGroup{}, "", err
	}
	resp, err := sg.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[CreateSecurityGroup](resp)
	if err != nil {
		return CreateSecurityGroup{}, resp, err
	}
	return jsonResp, resp, err
}

// DeleteSecurityGroup deletes a security group.
func (sg *SecurityGroupsServiceOp) DeleteSecurityGroup(ctx context.Context, securityGroupId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s", securityGroupsBasePath, securityGroupId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := sg.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := sg.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// GetSecurityGroupRules retrieves the rules of a specific security group.
func (sg *SecurityGroupsServiceOp) GetSecurityGroupRules(ctx context.Context, securityGroupId string, opt interface{}) (GetSecurityGroupRules, string, error) {
	path := fmt.Sprintf("%s/%s/rules", securityGroupsBasePath, securityGroupId)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetSecurityGroupRules{}, "", err
	}
	req, err := sg.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetSecurityGroupRules{}, "", err
	}
	resp, err := sg.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetSecurityGroupRules](resp)
	if err != nil {
		return GetSecurityGroupRules{}, resp, err
	}
	return jsonResp, resp, err
}

// DeleteSecurityGroupRule deletes a specific rule from a security group.
func (sg *SecurityGroupsServiceOp) DeleteSecurityGroupRule(ctx context.Context, securityGroupId string, ruleId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/rules/%s", securityGroupsBasePath, securityGroupId, ruleId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := sg.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := sg.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// CreateSecurityGroupRule creates a new rule in a security group.
func (sg *SecurityGroupsServiceOp) CreateSecurityGroupRule(ctx context.Context, securityGroupId string, params CreateSecurityGroupRuleParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/rules", securityGroupsBasePath, securityGroupId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := sg.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return "", err
	}
	resp, err := sg.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// GetSecurityGroupRuleDetails returns the details of a single security-group rule.
func (sg *SecurityGroupsServiceOp) GetSecurityGroupRuleDetails(ctx context.Context, securityGroupId string, ruleId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/rules/%s/details", securityGroupsBasePath, securityGroupId, ruleId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := sg.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := sg.client.Do(ctx, req, nil)
	if err != nil {
		return resp, err
	}
	return resp, nil
}

// GetMyIP returns the caller's public IP as seen by the API (helper for rule creation).
func (sg *SecurityGroupsServiceOp) GetMyIP(ctx context.Context, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/ip", securityGroupsBasePath)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := sg.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := sg.client.Do(ctx, req, nil)
	if err != nil {
		return resp, err
	}
	return resp, nil
}
