package dtgo

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

const imagesBasePath = "/openstack/images"

type ImagesService interface {
	ListImages(context.Context, interface{}) (ListImages, string, error)
	GetImageDetails(context.Context, string, interface{}) (GetImageDetails, string, error)
	GetImageVersions(context.Context, interface{}) (GetImageVersions, string, error)
	DeleteImage(context.Context, string, interface{}) (string, error)
	PerformImageAction(context.Context, string, PerformImageActionParams, interface{}) (string, error)
	CreateImage(context.Context, CreateImageParams, interface{}) (string, error)
	UploadImage(context.Context, string, string, interface{}) (string, error)
	DownloadImage(context.Context, string, interface{}) (string, error)
}

type CreateImageParams struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"`
	OsDistro    string   `json:"os_distro"`
	MinDisk     int      `json:"min_disk"`
	MinRAM      int      `json:"min_ram,omitempty"`
	Visibility  string   `json:"visibility,omitempty"`
	IsProtected *bool    `json:"isProtected,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Uefi        *bool    `json:"uefi,omitempty"`
	// FileSize lets the API refuse an oversized image before any bytes are uploaded.
	// Optional; when set it must match the size of the file passed to UploadImage.
	FileSize int64 `json:"fileSize,omitempty"`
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
	Uefi          bool   `json:"uefi"`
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
	Uefi          bool   `json:"uefi"`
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

// CreateImage creates a new (empty) image record that can subsequently be uploaded to.
func (i *ImagesServiceOp) CreateImage(ctx context.Context, params CreateImageParams, opt interface{}) (string, error) {
	path := imagesBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := i.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return "", err
	}
	resp, err := i.client.Do(ctx, req, nil)
	if err != nil {
		return resp, err
	}
	return resp, nil
}

// uploadImageOptions carries the two values the upload endpoint reads from the query
// string. fileSize is enforced exactly: the request is refused if the body turns out to
// be larger or smaller than the size declared here.
type uploadImageOptions struct {
	ImageId  string `url:"imageId"`
	FileSize int64  `url:"fileSize"`
}

// UploadImage uploads a local file as the binary payload of a previously created image.
// The call returns once the whole file has been transferred; server-side progress events
// (delivered over websockets in the web console) are not surfaced here.
func (i *ImagesServiceOp) UploadImage(ctx context.Context, imageId string, filePath string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/upload", imagesBasePath)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}

	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return "", err
	}

	// The endpoint takes the image id and the declared size from the query string, not from
	// the multipart body, so they are appended after any caller-supplied options.
	path, err = addOptions(path, uploadImageOptions{ImageId: imageId, FileSize: info.Size()})
	if err != nil {
		return "", err
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	if err := writer.WriteField("imageId", imageId); err != nil {
		return "", err
	}
	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(part, file); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}

	// Reuse NewRequest to inherit auth headers and serverId handling, then swap in
	// the multipart body and content type.
	req, err := i.client.NewRequest(ctx, http.MethodPost, path, nil)
	if err != nil {
		return "", err
	}
	req.Body = io.NopCloser(body)
	req.ContentLength = int64(body.Len())
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := i.client.Do(ctx, req, nil)
	if err != nil {
		return resp, err
	}
	return resp, nil
}

// DownloadImage triggers a download of an image's binary payload by id.
func (i *ImagesServiceOp) DownloadImage(ctx context.Context, imageId string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/download", imagesBasePath)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := i.client.NewRequest(ctx, http.MethodPost, path, map[string]string{"imageId": imageId})
	if err != nil {
		return "", err
	}
	resp, err := i.client.Do(ctx, req, nil)
	if err != nil {
		return resp, err
	}
	return resp, nil
}
