package dtgo

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

const virtualMachinesBasePath = "/openstack/vms"

type VirtualMachinesService interface {
	ListVirtualMachines(context.Context, interface{}) (ListVirtualMachines, string, error)
	GetVirtualMachineDetails(context.Context, string, interface{}) (GetVirtualMachineDetails, string, error)
	GetVmNetworkInterfaces(context.Context, string, interface{}) (GetVmNetworkInterfaces, string, error)
	GetVmVolumeAttachments(context.Context, string, interface{}) (GetVmVolumeAttachments, string, error)
	GetVmHistory(context.Context, string, interface{}) (GetVmHistory, string, error)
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
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Status       string    `json:"status"`
	CreationTime time.Time `json:"creationTime"`
	LastModified time.Time `json:"lastModified"`
	Image        string    `json:"image"`
	ImageOsType  string    `json:"imageOsType"`
	SSHKey       string    `json:"sshKey"`
	TaskState    string    `json:"taskState"`
	Flavor       struct {
		Name  string `json:"name"`
		VCpus int    `json:"vcpus"`
		RAM   string `json:"ram"`
	} `json:"flavor"`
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
