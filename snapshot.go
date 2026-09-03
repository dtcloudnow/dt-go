package dtgo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

const snapshotsBasePath = "/openstack/snapshots"

type SnapshotsService interface {
	ListSnapshots(context.Context, interface{}) (ListSnapshots, string, error)
	GetSnapshotDetails(context.Context, string, interface{}) (GetSnapshotDetails, string, error)
	CreateSnapshot(context.Context, CreateSnapshotParams, interface{}) (CreateSnapshot, string, error)
	UpdateSnapshot(context.Context, string, UpdateSnapshotParams, interface{}) (CreateSnapshot, string, error)
	DeleteSnapshot(context.Context, string, interface{}) (string, error)
	CreateImageFromSnapshot(context.Context, string, string, interface{}) (string, error)
	CreateVolumeFromSnapshot(context.Context, string, CreateVolumeFromSnapshotParams, interface{}) (string, error)
}

type SnapshotsServiceOp struct {
	client *Client
}

var _ SnapshotsService = &SnapshotsServiceOp{}

type ListSnapshots struct {
	Snapshots []struct {
		ID           string `json:"id"`
		CreatedAt    string `json:"created_at"`
		UpdatedAt    string `json:"updated_at"`
		Name         string `json:"name"`
		Description  string `json:"description"`
		VolumeID     string `json:"volume_id"`
		VolumeTypeID string `json:"volume_type_id"`
		Status       string `json:"status"`
		Size         int    `json:"size"`
	} `json:"snapshots"`
}

type GetSnapshotDetails struct {
	Snapshot struct {
		ID                                    string `json:"id"`
		CreatedAt                             string `json:"created_at"`
		UpdatedAt                             string `json:"updated_at"`
		Name                                  string `json:"name"`
		Description                           string `json:"description"`
		VolumeID                              string `json:"volume_id"`
		VolumeTypeID                          string `json:"volume_type_id"`
		Status                                string `json:"status"`
		Size                                  int    `json:"size"`
		OsExtendedSnapshotAttributesProjectID string `json:"os-extended-snapshot-attributes:project_id"`
		OsExtendedSnapshotAttributesProgress  string `json:"os-extended-snapshot-attributes:progress"`
	} `json:"snapshot"`
}

type CreateSnapshotParams struct {
	Name     string `json:"name"`
	VolumeID string `json:"volume_id"`
}

type CreateSnapshot struct {
	Snapshot struct {
		ID           string `json:"id"`
		CreatedAt    string `json:"created_at"`
		UpdatedAt    string `json:"updated_at"`
		Name         string `json:"name"`
		Description  string `json:"description"`
		VolumeID     string `json:"volume_id"`
		VolumeTypeID string `json:"volume_type_id"`
		Status       string `json:"status"`
		Size         int    `json:"size"`
	} `json:"snapshot"`
}

// UpdateSnapshotParams carries the two fields the snapshot update endpoint
// accepts. Both are optional and an omitted one is left alone.
//
// Removing a description needs ClearDescription rather than an empty string:
// the API rejects an empty string, and expresses "no description" as a JSON
// null, which a plain Go string cannot produce.
type UpdateSnapshotParams struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`

	// ClearDescription sends `"description": null`, removing the description
	// instead of setting it. Ignored when Description is non-empty, so the two
	// cannot contradict each other.
	//
	// A separate field rather than a *string, so that existing callers keep
	// compiling and behaving exactly as before.
	ClearDescription bool `json:"-"`
}

// MarshalJSON renders the null that ClearDescription asks for. Without it
// omitempty allows only a non-empty string or nothing at all.
func (p UpdateSnapshotParams) MarshalJSON() ([]byte, error) {
	body := map[string]interface{}{}
	if p.Name != "" {
		body["name"] = p.Name
	}
	switch {
	case p.Description != "":
		body["description"] = p.Description
	case p.ClearDescription:
		body["description"] = nil
	}
	return json.Marshal(body)
}

type CreateVolumeFromSnapshotParams struct {
	Name          string `json:"name"`
	Size          int    `json:"size"`
	StoragePolicy string `json:"storagePolicy"`
}

// ListSnapshots that retrieves the list of snapshots
func (s *SnapshotsServiceOp) ListSnapshots(ctx context.Context, opt interface{}) (ListSnapshots, string, error) {
	path := snapshotsBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return ListSnapshots{}, "", err
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return ListSnapshots{}, "", err
	}
	resp, err := s.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListSnapshots](resp)
	if err != nil {
		return ListSnapshots{}, resp, err
	}
	return jsonResp, resp, err
}

// GetSnapshotDetails that retrieves the details of a snapshot
func (s *SnapshotsServiceOp) GetSnapshotDetails(ctx context.Context, snapshotId string, opt interface{}) (GetSnapshotDetails, string, error) {
	path := fmt.Sprintf("%s/%s/details", snapshotsBasePath, snapshotId)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetSnapshotDetails{}, "", err
	}
	req, err := s.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetSnapshotDetails{}, "", err
	}
	resp, err := s.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetSnapshotDetails](resp)
	if err != nil {
		return GetSnapshotDetails{}, resp, err
	}
	return jsonResp, resp, err
}

// CreateSnapshot that creates a snapshot
func (s *SnapshotsServiceOp) CreateSnapshot(ctx context.Context, params CreateSnapshotParams, opt interface{}) (CreateSnapshot, string, error) {
	path := snapshotsBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return CreateSnapshot{}, "", err
	}
	req, err := s.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return CreateSnapshot{}, "", err
	}
	resp, err := s.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[CreateSnapshot](resp)
	if err != nil {
		return CreateSnapshot{}, resp, err
	}
	return jsonResp, resp, err
}

// UpdateSnapshot that updates either the name or description of a snapshot
func (s *SnapshotsServiceOp) UpdateSnapshot(ctx context.Context, snapshotId string, params UpdateSnapshotParams, opt interface{}) (CreateSnapshot, string, error) {
	path := fmt.Sprintf("%s/%s", snapshotsBasePath, snapshotId)
	path, err := addOptions(path, opt)
	if err != nil {
		return CreateSnapshot{}, "", err
	}
	req, err := s.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return CreateSnapshot{}, "", err
	}
	resp, err := s.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[CreateSnapshot](resp)
	if err != nil {
		return CreateSnapshot{}, resp, err
	}
	return jsonResp, resp, err
}

// DeleteSnapshot that deletes a snapshot
func (s *SnapshotsServiceOp) DeleteSnapshot(ctx context.Context, snapshotId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s", snapshotsBasePath, snapshotId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := s.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := s.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// CreateImageFromSnapshot that creates an image from a snapshot
func (s *SnapshotsServiceOp) CreateImageFromSnapshot(ctx context.Context, snapshotId string, imageName string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/upload-to-image", snapshotsBasePath, snapshotId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	params := map[string]string{
		"name": imageName,
	}
	req, err := s.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return "", err
	}
	resp, err := s.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// CreateVolumeFromSnapshot that creates a volume from a snapshot
func (s *SnapshotsServiceOp) CreateVolumeFromSnapshot(ctx context.Context, snapshotId string, params CreateVolumeFromSnapshotParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/snapshot-to-volume", snapshotsBasePath, snapshotId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := s.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return "", err
	}
	resp, err := s.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}
