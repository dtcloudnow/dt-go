package dtgo

import (
	"context"
	"fmt"
	"net/http"
)

const imagesBasePath = "/openstack/images"

type ImagesService interface {
	ListImages(context.Context, interface{}) (ListImages, string, error)
	GetImageDetails(context.Context, string, interface{}) (GetImageDetails, string, error)
	GetImageVersions(context.Context, interface{}) (GetImageVersions, string, error)
	DeleteImage(context.Context, string, interface{}) (string, error)
	PerformImageAction(context.Context, string, PerformImageActionParams, interface{}) (string, error)
}

type ImagesServiceOp struct {
	client *Client
}

var _ ImagesService = &ImagesServiceOp{}

type ListImages []struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Status        string `json:"status"`
	Type          string `json:"type"`
	OsType        string `json:"osType,omitempty"`
	OsDistro      string `json:"osDistro,omitempty"`
	MinVolumeSize string `json:"minVolumeSize"`
	Size          string `json:"size"`
	Visibility    string `json:"visibility"`
}

type GetImageDetails struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Status        string `json:"status"`
	Size          string `json:"size"`
	OsType        string `json:"osType,omitempty"`
	MinVolumeSize string `json:"minVolumeSize"`
	Type          string `json:"type"`
	Visibility    string `json:"visibility"`
	OsDistro      string `json:"os_distro"`
}

type GetImageVersions map[string][]struct {
	ID             string      `json:"id"`
	Version        string      `json:"version"`
	Type           string      `json:"type"`
	MinVolumeSize  int         `json:"minVolumeSize"`
	ValidFlavorIds interface{} `json:"validFlavorIds"`
}

type PerformImageActionParams struct {
	Op    string `json:"op"`
	Path  string `json:"path"`
	Value any    `json:"value"`
}

// ListImages that retrieves the list of images
func (i *ImagesServiceOp) ListImages(ctx context.Context, opt interface{}) (ListImages, string, error) {
	path := imagesBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := i.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := i.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListImages](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// GetImageDetails retrieves the details of a specific image
func (i *ImagesServiceOp) GetImageDetails(ctx context.Context, imageId string, opt interface{}) (GetImageDetails, string, error) {
	path := fmt.Sprintf("%s/%s/details", imagesBasePath, imageId)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetImageDetails{}, "", err
	}
	req, err := i.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetImageDetails{}, "", err
	}
	resp, err := i.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetImageDetails](resp)
	if err != nil {
		return GetImageDetails{}, resp, err
	}
	return jsonResp, resp, err
}

// GetImageVersions retrieves the versions of images
func (i *ImagesServiceOp) GetImageVersions(ctx context.Context, opt interface{}) (GetImageVersions, string, error) {
	path := fmt.Sprintf("%s/versions", imagesBasePath)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := i.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := i.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetImageVersions](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

// DeleteImage deletes a specific image
func (i *ImagesServiceOp) DeleteImage(ctx context.Context, imageId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s", imagesBasePath, imageId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := i.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := i.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// PerformImageAction performs an action on a specific image
func (i *ImagesServiceOp) PerformImageAction(ctx context.Context, imageId string, params PerformImageActionParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s", imagesBasePath, imageId)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := i.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return "", err
	}
	resp, err := i.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}
