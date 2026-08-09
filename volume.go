package dtgo

import (
	"context"
	"fmt"
	"net/http"
)

const volumesBasePath = "/openstack/volumes"

type VolumesService interface {
	ListVolumes(context.Context, interface{}) (ListVolumes, string, error)
	GetVolumeDetails(context.Context, string, interface{}) (GetVolumeDetails, string, error)
	CreateVolume(context.Context, CreateVolumeParams, interface{}) (CreateVolume, string, error)
	DeleteVolume(context.Context, string, interface{}) (string, error)
	ListVolumeSnapshots(context.Context, string, interface{}) (ListVolumeSnapshots, string, error)
	ListStoragePolicies(context.Context, interface{}) (ListStoragePolicies, string, error)
	UpdateVolume(context.Context, string, UpdateVolumeParams, interface{}) (UpdateVolume, string, error)
	AttachVolumeToVm(context.Context, string, string, interface{}) (string, error)
	DetachVolumeFromVm(context.Context, string, string, interface{}) (string, error)
	CloneVolume(context.Context, string, CreateVolumeParams, interface{}) (UpdateVolume, string, error)
	PerformActionOnVolume(context.Context, string, PerformActionParams, interface{}) (string, error)
}

type VolumesServiceOp struct {
	client *Client
}

var _ VolumesService = &VolumesServiceOp{}

type ListVolumes []struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Status       string `json:"status"`
	Policy       string `json:"policy"`
	Bootable     string `json:"bootable"`
	Size         string `json:"size"`
	AttachedTo   string `json:"attachedTo"`
	AttachedToID string `json:"attachedToId"`
	VMStatus     string `json:"vmStatus"`
	Type         string `json:"type"`
	IsDetachable bool   `json:"isDetachable"`
}

type VolumeImageMetadata struct {
	OsDistro         string `json:"os_distro"`
	ImageValidated   string `json:"image_validated"`
	HwQemuGuestAgent string `json:"hw_qemu_guest_agent"`
	OsType           string `json:"os_type"`
	ImageID          string `json:"image_id"`
	ImageName        string `json:"image_name"`
	Checksum         string `json:"checksum"`
	ContainerFormat  string `json:"container_format"`
	DiskFormat       string `json:"disk_format"`
	MinDisk          string `json:"min_disk"`
	MinRAM           string `json:"min_ram"`
	Size             string `json:"size"`
}

type GetVolumeDetails struct {
	ID                  string              `json:"id"`
	Name                string              `json:"name"`
	Status              string              `json:"status"`
	AttachedTo          string              `json:"attachedTo"`
	AttachedToStatus    string              `json:"attachedToStatus"`
	AttachedToID        string              `json:"attachedToId"`
	Size                int                 `json:"size"`
	StoragePolicy       string              `json:"storagePolicy"`
	Bootable            string              `json:"bootable"`
	Created             string              `json:"created"`
	LastModified        string              `json:"lastModified"`
	VolumeImageMetadata VolumeImageMetadata `json:"volume_image_metadata,omitempty"`
	Type                string              `json:"type"`
	IsDetachable        bool                `json:"isDetachable"`
}

type CreateVolumeParams struct {
	Name          string `json:"name"`
	StoragePolicy string `json:"storagePolicy"`
	Size          int    `json:"size"`
	ImageRef      string `json:"imageRef,omitempty"`
}

type CreateVolume struct {
	VolumeID         string `json:"volumeId"`
	Name             string `json:"name"`
	Status           string `json:"status"`
	Policy           string `json:"policy"`
	Size             int    `json:"size"`
	Bootable         string `json:"bootable"`
	Type             string `json:"type"`
	DiskSerialNumber string `json:"diskSerialNumber"`
}

type ListVolumeSnapshots []struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Status        string `json:"status"`
	Description   string `json:"description"`
	Size          int    `json:"size"`
	StoragePolicy string `json:"storagePolicy"`
	CreatedOn     string `json:"createdOn"`
}

type ListStoragePolicies []struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type UpdateVolumeParams struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
}

type UpdateVolume struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	Size        int    `json:"size"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
	Name        string `json:"name"`
	Description string `json:"description"`
	VolumeType  string `json:"volume_type"`
}

type OsExtend struct {
	NewSize int `json:"new_size"`
}

type OsUploadImage struct {
	ImageName       string `json:"image_name"`
	DiskFormat      string `json:"disk_format"`
	ContainerFormat string `json:"container_format"`
	Visibility      string `json:"visibility"`
}

type Revert struct {
	SnapshotId string `json:"snapshot_id"`
}

type OsRetype struct {
	NewType string `json:"new_type"`
}

type PerformActionParams struct {
	OsExtend      *OsExtend      `json:"osExtend,omitempty"`
	OsUploadImage *OsUploadImage `json:"osUploadImage,omitempty"`
	Revert        *Revert        `json:"revert,omitempty"`
	OsRetype      *OsRetype      `json:"osRetype,omitempty"`
}

// ListVolumes that retrieves the list of volumes
func (v *VolumesServiceOp) ListVolumes(ctx context.Context, opt interface{}) (ListVolumes, string, error) {
	path := volumesBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListVolumes](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// GetVolumeDetails that retrieves the details of a volume
func (v *VolumesServiceOp) GetVolumeDetails(ctx context.Context, volumeId string, opt interface{}) (GetVolumeDetails, string, error) {
	path := fmt.Sprintf("%s/%s/details", volumesBasePath, volumeId)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetVolumeDetails{}, "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetVolumeDetails{}, "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetVolumeDetails](resp)
	if err != nil {
		return GetVolumeDetails{}, resp, err
	}
	return jsonResp, resp, err
}

// CreateVolume that creates a new volume
func (v *VolumesServiceOp) CreateVolume(ctx context.Context, params CreateVolumeParams, opt interface{}) (CreateVolume, string, error) {
	path := volumesBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return CreateVolume{}, "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return CreateVolume{}, "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[CreateVolume](resp)
	if err != nil {
		return CreateVolume{}, resp, err
	}
	return jsonResp, resp, err
}

// DeleteVolume that deletes a volume
func (v *VolumesServiceOp) DeleteVolume(ctx context.Context, volumeId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s", volumesBasePath, volumeId)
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

// ListVolumeSnapshots that retrieves the list of volume snapshots
func (v *VolumesServiceOp) ListVolumeSnapshots(ctx context.Context, volumeId string, opt interface{}) (ListVolumeSnapshots, string, error) {
	path := fmt.Sprintf("%s/%s/snapshots", volumesBasePath, volumeId)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListVolumeSnapshots](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// ListStoragePolicies that retrieves the list of storage policies
func (v *VolumesServiceOp) ListStoragePolicies(ctx context.Context, opt interface{}) (ListStoragePolicies, string, error) {
	path := fmt.Sprintf("%s/storage-policies", volumesBasePath)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListStoragePolicies](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// UpdateVolume that updates a volume
func (v *VolumesServiceOp) UpdateVolume(ctx context.Context, volumeId string, params UpdateVolumeParams, opt interface{}) (UpdateVolume, string, error) {
	path := fmt.Sprintf("%s/%s", volumesBasePath, volumeId)
	path, err := addOptions(path, opt)
	if err != nil {
		return UpdateVolume{}, "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return UpdateVolume{}, "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[UpdateVolume](resp)
	if err != nil {
		return UpdateVolume{}, resp, err
	}
	return jsonResp, resp, err
}

// AttachVolumeToVm that attaches a volume to a VM
func (v *VolumesServiceOp) AttachVolumeToVm(ctx context.Context, volumeId string, vmId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/actions/attach", volumesBasePath, volumeId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodPost, path, map[string]string{"vmId": vmId})
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// DetachVolumeFromVm that detaches a volume from a VM
func (v *VolumesServiceOp) DetachVolumeFromVm(ctx context.Context, volumeId string, vmId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/actions/forceDetach", volumesBasePath, volumeId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodPost, path, map[string]string{"vmId": vmId})
	if err != nil {
		return "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// CloneVolume that clones a volume
func (v *VolumesServiceOp) CloneVolume(ctx context.Context, volumeId string, params CreateVolumeParams, opt interface{}) (UpdateVolume, string, error) {
	path := fmt.Sprintf("%s/%s/clone", volumesBasePath, volumeId)
	path, err := addOptions(path, opt)
	if err != nil {
		return UpdateVolume{}, "", err
	}
	req, err := v.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return UpdateVolume{}, "", err
	}
	resp, err := v.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[UpdateVolume](resp)
	if err != nil {
		return UpdateVolume{}, resp, err
	}
	return jsonResp, resp, err
}

// PerformActionOnVolume that performs an action on a volume
func (v *VolumesServiceOp) PerformActionOnVolume(ctx context.Context, volumeId string, params PerformActionParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/actions", volumesBasePath, volumeId)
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
