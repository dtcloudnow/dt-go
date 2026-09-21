package dtgo

import (
	"context"
	"fmt"
	"net/http"
)

const kubernetesBasePath = "/openstack/kubernetes"

type KubernetesService interface {
	List(context.Context, interface{}) (ListKubernetes, string, error)
	Create(context.Context, *CreateKubernetesParams, interface{}) (CreateKubernetes, string, error)
	GetDetails(context.Context, string, interface{}) (GetKubernetesDetails, string, error)
	GetNodeGroups(context.Context, string, interface{}) (GetKubernetesNodeGroups, string, error)
	GetVersions(context.Context, interface{}) (GetKubernetesVersions, string, error)
	Upgrade(context.Context, string, interface{}) (UpgradeKubernetes, string, error)
	Resize(context.Context, string, ResizeKubernetesParams, interface{}) (ResizeKubernetes, string, error)
	AddNodeGroup(context.Context, string, AddNodeGroupKubernetesParams, interface{}) (string, error)
	UpdateNodeGroup(context.Context, string, string, UpdateNodeGroupKubernetesParams, interface{}) (string, error)
	DeleteNodeFromNodeGroup(context.Context, string, string, DeleteNodeFromNodeGroupParams, interface{}) (DeleteNodeFromNodeGroup, string, error)
	GenerateConfigYaml(context.Context, string, interface{}) (string, error)
	DeleteNodeGroup(context.Context, string, string, interface{}) (string, error)
	Delete(context.Context, string, interface{}) (string, error)
}

type KubernetesServiceOp struct {
	client *Client
}

var _ KubernetesService = &KubernetesServiceOp{}

type ListKubernetes []struct {
	Id      string `json:"id"`
	Name    string `json:"name"`
	Status  string `json:"status"`
	Version string `json:"version"`
	Worker  int    `json:"worker"`
	Network string `json:"network"`
}

type CreateKubernetesParams struct {
	KubernetesVersion         string             `json:"kubernetesVersion"`
	ClusterName               string             `json:"clusterName"`
	SshKey                    string             `json:"sshKey"`
	NetworkId                 string             `json:"networkId"`
	NetworkSubnetId           string             `json:"networkSubnetId"`
	HighAvailability          bool               `json:"highAvailability"`
	FloatingIpEnabled         bool               `json:"floatingIpEnabled"`
	MinionFloatingIpDisabled  *bool              `json:"minionFloatingIpDisabled,omitempty"`
	ExternalNetworkId         string             `json:"externalNetworkId"`
	MasterFlavor              string             `json:"masterFlavor"`
	WorkerFlavor              string             `json:"workerFlavor"`
	StoragePolicy             string             `json:"storagePolicy"`
	DiskSize                  int                `json:"diskSize"`
	NumberOfWorker            int                `json:"numberOfWorker"`
	MaxNodeCount              *int               `json:"maxNodeCount,omitempty"`
	Monitoring                bool               `json:"monitoring"`
	AutoScaling               bool               `json:"autoScaling"`
	ExtraLabels               *map[string]string `json:"extraLabels,omitempty"`
	MasterLbFloatingIpEnabled *bool              `json:"masterLbFloatingIpEnabled,omitempty"`
}

type CreateKubernetes struct {
	Uuid string `json:"uuid"`
}

type GetKubernetesDetails struct {
	Overview struct {
		Details struct {
			ID                       string                 `json:"id"`
			Name                     string                 `json:"name"`
			KubernetesVersion        string                 `json:"kubernetesVersion"`
			Status                   string                 `json:"status"`
			SSHKey                   string                 `json:"sshKey"`
			Network                  string                 `json:"network"`
			ContainerVolume          string                 `json:"containerVolume"`
			MinionFloatingIpDisabled *string                `json:"minion_floating_ip_disabled,omitempty"`
			Fault                    map[string]interface{} `json:"fault,omitempty"`
			AutoScaling              *string                `json:"autoScaling,omitempty"`
		} `json:"details"`
		MasterNodeProperties struct {
			NumberOfNodes int     `json:"numberOfNodes"`
			Flavor        *string `json:"flavor,omitempty"`
			SystemVolume  string  `json:"systemVolume"`
		} `json:"masterNodeProperties"`
	} `json:"overview"`
}

type GetKubernetesNodeGroups struct {
	Groups struct {
		Masters []struct {
			Name  string `json:"name"`
			UUID  string `json:"uuid"`
			Nodes []struct {
				Name   string `json:"name"`
				ID     string `json:"id"`
				Status string `json:"status"`
			} `json:"nodes"`
			COEVersion string `json:"coe_version"`
			Role       string `json:"role"`
			FlavorID   string `json:"flavor_id"`
			NodeCount  int    `json:"node_count"`
			IsDefault  bool   `json:"is_default"`
		} `json:"masters"`
		Workers []struct {
			Name  string `json:"name"`
			UUID  string `json:"uuid"`
			Nodes []struct {
				Name   string `json:"name"`
				ID     string `json:"id"`
				Status string `json:"status"`
			} `json:"nodes"`
			COEVersion   string `json:"coe_version"`
			Role         string `json:"role"`
			FlavorID     string `json:"flavor_id"`
			Flavor       string `json:"flavor,omitempty"`
			NodeCount    int    `json:"node_count"`
			IsDefault    bool   `json:"is_default"`
			MinNodeCount int    `json:"minNodeCount,omitempty"`
			MaxNodeCount int    `json:"maxNodeCount,omitempty"`
		} `json:"workers"`
	} `json:"groups"`
}
type GetKubernetesVersions []struct {
	ID                   int     `json:"id"`
	Name                 string  `json:"name"`
	Version              string  `json:"version"`
	UpgradeableFrom      *string `json:"upgradeableFrom"`
	IsDeprecated         bool    `json:"isDeprecated"`
	CreatedAt            string  `json:"createdAt"`
	UpdatedAt            string  `json:"updatedAt"`
	ServerID             int     `json:"serverId"`
	CloudProviderTag     string  `json:"cloudProviderTag"`
	ClusterUpgradeMethod string  `json:"clusterUpgradeMethod"`
	AutoScalerTag        string  `json:"autoScalerTag"`
}

type UpgradeKubernetes struct {
	Uuid string `json:"uuid"`
}

type ResizeKubernetesParams struct {
	Name          string    `json:"name"`
	NodeCount     int       `json:"node_count"`
	NodesToRemove *[]string `json:"nodes_to_remove"`
}

type ResizeKubernetes struct {
	Uuid string `json:"uuid"`
}

type UpdateNodeGroupKubernetesParams struct {
	MinNodeCount *int  `json:"minNodeCount,omitempty"`
	MaxNodeCount *int  `json:"maxNodeCount,omitempty"`
	NodeCount    *int  `json:"nodeCount,omitempty"`
	AutoScaling  *bool `json:"autoScaling,omitempty"`
}

type AddNodeGroupKubernetesParams struct {
	Name         string             `json:"name"`
	NodeCount    *int               `json:"node_count,omitempty"`
	FlavorID     string             `json:"flavor_id"`
	AutoScaling  *bool              `json:"autoScaling,omitempty"`
	MinNodeCount *int               `json:"minNodeCount,omitempty"`
	MaxNodeCount *int               `json:"maxNodeCount,omitempty"`
	ExtraLabels  *map[string]string `json:"extraLabels,omitempty"`
}

type DeleteNodeFromNodeGroupParams struct {
	NodeId string `json:"nodeId"`
}

type DeleteNodeFromNodeGroup struct {
	Uuid string `json:"uuid"`
}

func (k *KubernetesServiceOp) List(ctx context.Context, opt interface{}) (ListKubernetes, string, error) {
	path := "/openstack/kubernetes"
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := k.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}

	resp, err := k.client.Do(ctx, req, nil)

	jsonResp, _ := UnmarshalJSON[ListKubernetes](resp)
	if err != nil {
		return nil, resp, err
	}

	return jsonResp, resp, err
}

func (k *KubernetesServiceOp) Create(ctx context.Context, createRequest *CreateKubernetesParams, opt interface{}) (CreateKubernetes, string, error) {
	path := "/openstack/kubernetes"
	path, err := addOptions(path, opt)
	if err != nil {
		return CreateKubernetes{}, "", err
	}

	req, err := k.client.NewRequest(ctx, http.MethodPost, path, createRequest)
	if err != nil {
		return CreateKubernetes{}, "", err
	}
	resp, err := k.client.Do(ctx, req, nil)

	jsonResp, _ := UnmarshalJSON[CreateKubernetes](resp)
	return jsonResp, resp, err
}

func (k *KubernetesServiceOp) GetDetails(ctx context.Context, kubernetesId string, opt interface{}) (GetKubernetesDetails, string, error) {
	path := fmt.Sprintf("/openstack/kubernetes/%s", kubernetesId)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetKubernetesDetails{}, "", err
	}
	req, err := k.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetKubernetesDetails{}, "", err
	}
	resp, err := k.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetKubernetesDetails](resp)
	return jsonResp, resp, err
}
func (k *KubernetesServiceOp) GetNodeGroups(ctx context.Context, kubernetesId string, opt interface{}) (GetKubernetesNodeGroups, string, error) {
	path := fmt.Sprintf("/openstack/kubernetes/%s/nodegroups", kubernetesId)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetKubernetesNodeGroups{}, "", err
	}
	req, err := k.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetKubernetesNodeGroups{}, "", err
	}
	resp, err := k.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetKubernetesNodeGroups](resp)
	if err != nil {
		return GetKubernetesNodeGroups{}, resp, err
	}
	return jsonResp, resp, err
}

func (k *KubernetesServiceOp) GetVersions(ctx context.Context, opt interface{}) (GetKubernetesVersions, string, error) {
	path := fmt.Sprintf("/openstack/kubernetes/available/versions")
	path, err := addOptions(path, opt)
	if err != nil {
		return GetKubernetesVersions{}, "", err
	}
	req, err := k.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetKubernetesVersions{}, "", err
	}
	resp, err := k.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetKubernetesVersions](resp)
	if err != nil {
		return GetKubernetesVersions{}, resp, err
	}
	return jsonResp, resp, err
}

func (k *KubernetesServiceOp) Upgrade(ctx context.Context, kubernetesId string, opt interface{}) (UpgradeKubernetes, string, error) {
	path := fmt.Sprintf("/openstack/kubernetes/%s/upgrade", kubernetesId)
	path, err := addOptions(path, opt)
	if err != nil {
		return UpgradeKubernetes{}, "", err
	}
	req, err := k.client.NewRequest(ctx, http.MethodPost, path, nil)
	if err != nil {
		return UpgradeKubernetes{}, "", err
	}
	resp, err := k.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[UpgradeKubernetes](resp)
	return jsonResp, resp, err
}

func (k *KubernetesServiceOp) Resize(ctx context.Context, kubernetesId string, resizeRequest ResizeKubernetesParams, opt interface{}) (ResizeKubernetes, string, error) {
	path := fmt.Sprintf("/openstack/kubernetes/%s/resize", kubernetesId)
	path, err := addOptions(path, opt)
	if err != nil {
		return ResizeKubernetes{}, "", err
	}
	req, err := k.client.NewRequest(ctx, http.MethodPut, path, resizeRequest)
	if err != nil {
		return ResizeKubernetes{}, "", err
	}
	resp, err := k.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ResizeKubernetes](resp)
	if err != nil {
		return ResizeKubernetes{}, resp, err
	}
	return jsonResp, resp, err
}

func (k *KubernetesServiceOp) AddNodeGroup(ctx context.Context, kubernetesId string, addNodeGroupRequest AddNodeGroupKubernetesParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("/openstack/kubernetes/%s/nodegroups", kubernetesId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := k.client.NewRequest(ctx, http.MethodPost, path, addNodeGroupRequest)
	if err != nil {
		return "", err
	}
	resp, err := k.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil

}

func (k *KubernetesServiceOp) UpdateNodeGroup(ctx context.Context, kubernetesId string, nodeGroupId string, updateNodeGroupRequest UpdateNodeGroupKubernetesParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("/openstack/kubernetes/%s/nodegroups/%s", kubernetesId, nodeGroupId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := k.client.NewRequest(ctx, http.MethodPut, path, updateNodeGroupRequest)
	if err != nil {
		return "", err
	}
	resp, err := k.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

func (k *KubernetesServiceOp) DeleteNodeFromNodeGroup(ctx context.Context, kubernetesId string, nodeGroupId string, params DeleteNodeFromNodeGroupParams, opt interface{}) (DeleteNodeFromNodeGroup, string, error) {
	path := fmt.Sprintf("/openstack/kubernetes/%s/nodegroups/%s/node", kubernetesId, nodeGroupId)
	path, err := addOptions(path, opt)
	if err != nil {
		return DeleteNodeFromNodeGroup{}, "", err
	}
	req, err := k.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return DeleteNodeFromNodeGroup{}, "", err
	}
	resp, err := k.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[DeleteNodeFromNodeGroup](resp)
	if err != nil {
		return DeleteNodeFromNodeGroup{}, "", err
	}
	return jsonResp, resp, err
}

func (k *KubernetesServiceOp) GenerateConfigYaml(ctx context.Context, kubernetesId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("/openstack/kubernetes/%s/config", kubernetesId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := k.client.NewRequest(ctx, http.MethodPost, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := k.client.Do(ctx, req, nil)
	return resp, err
}

func (k *KubernetesServiceOp) DeleteNodeGroup(ctx context.Context, kubernetesId string, nodeGroupId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("/openstack/kubernetes/%s/nodegroups/%s", kubernetesId, nodeGroupId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := k.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := k.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

func (k *KubernetesServiceOp) Delete(ctx context.Context, kubernetesId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("/openstack/kubernetes/%s", kubernetesId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := k.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := k.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}
