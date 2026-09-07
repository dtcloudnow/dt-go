package dtgo

import (
	"context"
	"fmt"
	"net/http"
)

const virtualMachinesBasePath = "/openstack/vms"

type VirtualMachinesService interface {
	ListVirtualMachines(context.Context, interface{}) (ListVirtualMachines, string, error)
	GetVirtualMachineDetails(context.Context, string, interface{}) (GetVirtualMachineDetails, string, error)
	GetVmNetworkInterfaces(context.Context, string, interface{}) (GetVmNetworkInterfaces, string, error)
	GetVmVolumeAttachments(context.Context, string, interface{}) (GetVmVolumeAttachments, string, error)
	GetVmHistory(context.Context, string, interface{}) (GetVmHistory, string, error)
	GetVmHistoryDetails(context.Context, string, string, interface{}) (GetVmHistoryDetails, string, error)
	GetVmRemoteConsoleURL(context.Context, string, interface{}) (GetVmRemoteConsoleURL, string, error)
	DeleteVm(context.Context, string, interface{}) (string, error)
	UpdateVmName(context.Context, string, string, interface{}) (string, error)
	AttachExistingVolumeToVm(context.Context, string, string, interface{}) (string, error)
	DetachVolumeFromVm(context.Context, string, string, interface{}) (string, error)
	DetachNetworkFromVm(context.Context, string, string, interface{}) (string, error)
	AttachNewVolumeToVm(context.Context, string, AttachNewVolumeToVmParams, interface{}) (string, error)
	PerformVmAction(context.Context, string, PerformVmActionParams, interface{}) (string, error)
	AttachNetworkInterfaceToVm(context.Context, string, AttachNetworkInterfaceToVmParams, interface{}) (string, error)
	UpdateNetworkInterface(context.Context, string, string, UpdateNetworkInterfaceParams, interface{}) (string, error)
	CreateVirtualMachine(context.Context, CreateVirtualMachineParams, interface{}) (string, error)
	EnableHotPlug(context.Context, string, bool, interface{}) (string, error)
}

type VirtualMachinesServiceOp struct {
	client *Client
}

var _ VirtualMachinesService = &VirtualMachinesServiceOp{}

type ListVirtualMachines []struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Status     string   `json:"status"`
	IPAddress  []string `json:"ipAddress"`
	VCpus      int      `json:"vcpus"`
	RAM        string   `json:"ram"`
	Storage    int      `json:"storage"`
	VolumeSize int      `json:"volumeSize"`
	TaskState  string   `json:"taskState"`
}

type GetVirtualMachineDetails struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Status       string `json:"status"`
	CreationTime Time   `json:"creationTime"`
	LastModified Time   `json:"lastModified"`
	Image        string `json:"image"`
	ImageOsType  string `json:"imageOsType"`
	SSHKey       string `json:"sshKey"`
	TaskState    string `json:"taskState"`
	Flavor       struct {
		Name  string `json:"name"`
		VCpus int    `json:"vcpus"`
		RAM   string `json:"ram"`
	} `json:"flavor"`
	Fault   string `json:"fault"`
	ImageID string `json:"imageId"`
}

type GetVmNetworkInterfaces []struct {
	PortID         string `json:"portId"`
	ID             string `json:"id"`
	NetworkName    string `json:"networkName"`
	MacAddress     string `json:"macAddress"`
	SecurityGroups []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"securityGroups"`
	IsPublic           bool     `json:"isPublic"`
	PrimaryIP          string   `json:"primaryIp"`
	SecondaryIps       []string `json:"secondaryIps"`
	SpoofingProtection bool     `json:"spoofingProtection"`
}

type GetVmVolumeAttachments []struct {
	ID                  string `json:"id"`
	Name                string `json:"name"`
	StoragePolicy       string `json:"storagePolicy"`
	Size                int    `json:"size"`
	DeleteOnTermination bool   `json:"deleteOnTermination"`
}

type GetVmHistory []struct {
	DateAndTime string `json:"dateAndTime"`
	Activity    string `json:"activity"`
	Initiator   string `json:"initiator"`
	ID          string `json:"id"`
}

type GetVmHistoryDetails struct {
	DateAndTime string `json:"dateAndTime"`
	Activity    string `json:"activity"`
	Status      string `json:"status"`
	Initiator   string `json:"initiator"`
	ID          string `json:"id"`
}

type GetVmRemoteConsoleURL struct {
	URL string `json:"url"`
}

type AttachNewVolumeToVmParams struct {
	Name          string `json:"name"`
	StoragePolicy string `json:"storagePolicy"`
	Size          int    `json:"size"`
}

type PerformVmActionParams struct {
	Action    string `json:"action"`
	ImageId   string `json:"imageId,omitempty"`
	FlavorRef string `json:"flavorRef,omitempty"`
}

type AttachNetworkInterfaceToVmParams struct {
	NetworkId  string `json:"network_id"`
	MacAddress string `json:"mac_address,omitempty"`
	// The API validates fixed_ips with `.required()`, so it has to be present
	// even when empty; omitempty would drop it and earn a 406.
	FixedIps       []FixedIP `json:"fixed_ips"`
	SecurityGroups []string  `json:"security_groups,omitempty"`
	// A pointer for the same reason as VmNetwork's: with a plain bool plus
	// omitempty, false was indistinguishable from unset and could never be
	// sent, so port security could not be turned off.
	PortSecurityEnabled *bool `json:"port_security_enabled,omitempty"`
}

type UpdateNetworkInterfaceParams struct {
	PortSecurityEnabled *bool `json:"port_security_enabled,omitempty"`
	// Neither slice carries omitempty: the update endpoint requires fixed_ips,
	// and an empty security_groups list is the only way to detach every group
	// from a port. With omitempty both cases silently became "field absent".
	SecurityGroups []string  `json:"security_groups"`
	FixedIPs       []FixedIP `json:"fixed_ips"`
}

type VmNetwork struct {
	UUID       string    `json:"uuid"`
	MacAddress string    `json:"mac_address,omitempty"`
	FixedIPs   []FixedIP `json:"fixed_ips"`
	// PortSecurityEnabled is a pointer so that "not specified" stays out of the
	// body entirely. A plain bool was always serialised, which forced
	// port_security_enabled onto every port: on a network whose own port
	// security is off, Neutron rejects such a port and the VM cannot be
	// created. nil means "leave it to the network".
	PortSecurityEnabled *bool    `json:"port_security_enabled,omitempty"`
	SecurityGroups      []string `json:"security_groups"`
}
type VZExtra struct {
	Name                string `json:"name"`
	ImageHwFirmwareType string `json:"image_hw_firmware_type,omitempty"`
}

// VmSecurityGroup is a security-group reference accepted at VM-create time
// (matches the API createVMSchema `securityGroups: [{ name }]`).
type VmSecurityGroup struct {
	Name string `json:"name"`
}
type BlockDevice struct {
	BootIndex           int      `json:"boot_index"`
	UUID                string   `json:"uuid,omitempty"`
	VolumeSize          int      `json:"volume_size"`
	SourceType          string   `json:"source_type"`
	DeviceType          string   `json:"device_type"`
	DestinationType     string   `json:"destination_type"`
	DeleteOnTermination bool     `json:"delete_on_termination"`
	VolumeType          string   `json:"volume_type,omitempty"`
	VZExtra             *VZExtra `json:"vz_extra,omitempty"`
}
type Script struct {
	Os          string `json:"os,omitempty"`
	Password    string `json:"password,omitempty"`
	Hostname    string `json:"hostname,omitempty"`
	Username    string `json:"username,omitempty"`
	DisableRoot bool   `json:"disable_root,omitempty"`
}
type CreateVirtualMachineParams struct {
	Name               string            `json:"name"`
	UserData           string            `json:"user_data,omitempty"`
	KeyName            string            `json:"key_name,omitempty"`
	FlavorRef          string            `json:"flavorRef"`
	Type               string            `json:"type,omitempty"`
	Networks           []VmNetwork       `json:"networks"`
	BlockDeviceMapping []BlockDevice     `json:"block_device_mapping_v2"`
	Script             *Script           `json:"script,omitempty"`
	SecurityGroups     []VmSecurityGroup `json:"securityGroups,omitempty"`
	IsGPUImage         *bool             `json:"isGPUImage,omitempty"`
	VmCount            int               `json:"vmCount,omitempty"`
	EnableHotPlug      *bool             `json:"enableHotPlug,omitempty"`
}

// ListVirtualMachines returns a list of virtual machines.
func (vm *VirtualMachinesServiceOp) ListVirtualMachines(ctx context.Context, opt interface{}) (ListVirtualMachines, string, error) {
	path := virtualMachinesBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return ListVirtualMachines{}, "", err
	}
	req, err := vm.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListVirtualMachines{}, "", err
	}
	resp, err := vm.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListVirtualMachines](resp)
	if err != nil {
		return ListVirtualMachines{}, resp, err
	}
	return jsonResp, resp, err
}

// GetVirtualMachineDetails returns the details of a virtual machine.
func (vm *VirtualMachinesServiceOp) GetVirtualMachineDetails(ctx context.Context, vmId string, opt interface{}) (GetVirtualMachineDetails, string, error) {
	path := fmt.Sprintf("%s/%s/details", virtualMachinesBasePath, vmId)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetVirtualMachineDetails{}, "", err
	}
	req, err := vm.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetVirtualMachineDetails{}, "", err
	}
	resp, err := vm.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetVirtualMachineDetails](resp)
	if err != nil {
		return GetVirtualMachineDetails{}, resp, err
	}
	return jsonResp, resp, err
}

// GetVmNetworkInterfaces returns the network interfaces of a virtual machine.
func (vm *VirtualMachinesServiceOp) GetVmNetworkInterfaces(ctx context.Context, vmId string, opt interface{}) (GetVmNetworkInterfaces, string, error) {
	path := fmt.Sprintf("%s/%s/networks", virtualMachinesBasePath, vmId)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetVmNetworkInterfaces{}, "", err
	}
	req, err := vm.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetVmNetworkInterfaces{}, "", err
	}
	resp, err := vm.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetVmNetworkInterfaces](resp)
	if err != nil {
		return GetVmNetworkInterfaces{}, resp, err
	}
	return jsonResp, resp, err
}

// GetVmVolumeAttachments returns the volume attachments of a virtual machine.
func (vm *VirtualMachinesServiceOp) GetVmVolumeAttachments(ctx context.Context, vmId string, opt interface{}) (GetVmVolumeAttachments, string, error) {
	path := fmt.Sprintf("%s/%s/volumes", virtualMachinesBasePath, vmId)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetVmVolumeAttachments{}, "", err
	}
	req, err := vm.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetVmVolumeAttachments{}, "", err
	}
	resp, err := vm.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetVmVolumeAttachments](resp)
	if err != nil {
		return GetVmVolumeAttachments{}, resp, err
	}
	return jsonResp, resp, err
}

// GetVmHistory returns the action history of a virtual machine.
func (vm *VirtualMachinesServiceOp) GetVmHistory(ctx context.Context, vmId string, opt interface{}) (GetVmHistory, string, error) {
	path := fmt.Sprintf("%s/%s/history", virtualMachinesBasePath, vmId)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetVmHistory{}, "", err
	}
	req, err := vm.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetVmHistory{}, "", err
	}
	resp, err := vm.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetVmHistory](resp)
	if err != nil {
		return GetVmHistory{}, resp, err
	}
	return jsonResp, resp, err
}

// GetVmHistoryDetails returns the details of a virtual machine's action history.
func (vm *VirtualMachinesServiceOp) GetVmHistoryDetails(ctx context.Context, vmId string, historyId string, opt interface{}) (GetVmHistoryDetails, string, error) {
	path := fmt.Sprintf("%s/%s/history/%s/detail", virtualMachinesBasePath, vmId, historyId)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetVmHistoryDetails{}, "", err
	}
	req, err := vm.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetVmHistoryDetails{}, "", err
	}
	resp, err := vm.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetVmHistoryDetails](resp)
	if err != nil {
		return GetVmHistoryDetails{}, resp, err
	}
	return jsonResp, resp, err
}

// GetVmRemoteConsoleURL returns the remote console URL of a virtual machine.
func (vm *VirtualMachinesServiceOp) GetVmRemoteConsoleURL(ctx context.Context, vmId string, opt interface{}) (GetVmRemoteConsoleURL, string, error) {
	path := fmt.Sprintf("%s/%s/console", virtualMachinesBasePath, vmId)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetVmRemoteConsoleURL{}, "", err
	}
	req, err := vm.client.NewRequest(ctx, http.MethodPost, path, nil)
	if err != nil {
		return GetVmRemoteConsoleURL{}, "", err
	}
	resp, err := vm.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetVmRemoteConsoleURL](resp)
	if err != nil {
		return GetVmRemoteConsoleURL{}, resp, err
	}
	return jsonResp, resp, err
}

// DeleteVm deletes a virtual machine.
func (vm *VirtualMachinesServiceOp) DeleteVm(ctx context.Context, vmId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s", virtualMachinesBasePath, vmId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := vm.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := vm.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// UpdateVmName updates the name of a virtual machine.
func (vm *VirtualMachinesServiceOp) UpdateVmName(ctx context.Context, vmId string, newName string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s", virtualMachinesBasePath, vmId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := vm.client.NewRequest(ctx, http.MethodPut, path, map[string]string{"name": newName})
	if err != nil {
		return "", err
	}
	resp, err := vm.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// AttachExistingVolumeToVm attaches an existing volume to a virtual machine.
func (vm *VirtualMachinesServiceOp) AttachExistingVolumeToVm(ctx context.Context, vmId string, volumeId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/volume", virtualMachinesBasePath, vmId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := vm.client.NewRequest(ctx, http.MethodPost, path, map[string]string{"volumeId": volumeId})
	if err != nil {
		return "", err
	}
	resp, err := vm.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// DetachVolumeFromVm detaches a volume from a virtual machine.
func (vm *VirtualMachinesServiceOp) DetachVolumeFromVm(ctx context.Context, vmId string, volumeId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/volumes/%s", virtualMachinesBasePath, vmId, volumeId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := vm.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := vm.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// DetachNetworkFromVm detaches a network from a virtual machine.
func (vm *VirtualMachinesServiceOp) DetachNetworkFromVm(ctx context.Context, vmId string, networkId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/network/%s", virtualMachinesBasePath, vmId, networkId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := vm.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := vm.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// AttachNewVolumeToVm attaches a new volume to a virtual machine.
func (vm *VirtualMachinesServiceOp) AttachNewVolumeToVm(ctx context.Context, vmId string, params AttachNewVolumeToVmParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/add-attach-volume", virtualMachinesBasePath, vmId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := vm.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return "", err
	}
	resp, err := vm.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// PerformVmAction performs an action on a virtual machine.
func (vm *VirtualMachinesServiceOp) PerformVmAction(ctx context.Context, vmId string, params PerformVmActionParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/actions", virtualMachinesBasePath, vmId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := vm.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return "", err
	}
	resp, err := vm.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// AttachNetworkInterfaceToVm attaches a network interface to a virtual machine.
func (vm *VirtualMachinesServiceOp) AttachNetworkInterfaceToVm(ctx context.Context, vmId string, params AttachNetworkInterfaceToVmParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/networks", virtualMachinesBasePath, vmId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := vm.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return "", err
	}
	resp, err := vm.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// UpdateNetworkInterface updates a network interface of a virtual machine.
func (vm *VirtualMachinesServiceOp) UpdateNetworkInterface(ctx context.Context, vmId string, networkId string, params UpdateNetworkInterfaceParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/network/%s", virtualMachinesBasePath, vmId, networkId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := vm.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return "", err
	}
	resp, err := vm.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// EnableHotPlug enables or disables CPU/RAM hot-plug on a virtual machine.
func (vm *VirtualMachinesServiceOp) EnableHotPlug(ctx context.Context, vmId string, enabled bool, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/hot-plug", virtualMachinesBasePath, vmId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := vm.client.NewRequest(ctx, http.MethodPut, path, map[string]bool{"enabled": enabled})
	if err != nil {
		return "", err
	}
	resp, err := vm.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// CreateVirtualMachine creates a new virtual machine.
func (vm *VirtualMachinesServiceOp) CreateVirtualMachine(ctx context.Context, params CreateVirtualMachineParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s", virtualMachinesBasePath)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := vm.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return "", err
	}
	resp, err := vm.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}
