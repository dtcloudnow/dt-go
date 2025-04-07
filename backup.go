package dtgo

import (
	"context"
	"net/http"
)

const backupBasePath = "/openstack/backup"

type BackupService interface {
	List(context.Context, interface{}) (ListBackups, string, error)
	Create(context.Context, CreateBackupParams, interface{}) (*CreateBackup, string, error)
	GetDetails(context.Context, string, interface{}) (*GetBackupDetails, string, error)
	Update(context.Context, string, UpdateBackupParams, interface{}) (*UpdateBackup, string, error)
	Restore(context.Context, string, RestoreBackupParams, interface{}) (*RestoreBackup, string, error)
	Delete(context.Context, string, interface{}) (string, error)
}

type BackupServiceOp struct {
	client *Client
}

var _ BackupService = &BackupServiceOp{}

type ListBackups []struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Status       string `json:"status"`
	VolumeID     string `json:"volume_id"`
	Size         int    `json:"size"`
	CreateAt     string `json:"create_at"`
	RestoreVM    bool   `json:"restore_vm"`
	BackupPlanID string `json:"backupPlanId,omitempty"`
}

type CreateBackupParams struct {
	Name     string `json:"name"`
	VolumeID string `json:"volume_id"`
}

type CreateBackup struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Links []struct {
		Rel  string `json:"rel"`
		Href string `json:"href"`
	} `json:"links"`
}

type GetBackupDetails struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Status         string `json:"status"`
	VolumeID       string `json:"volume_id"`
	Size           int    `json:"size"`
	CreateAt       string `json:"create_at"`
	BackupPlanID   any    `json:"backupPlanId"`
	BackupPlanName any    `json:"backupPlanName"`
	RestoreVM      bool   `json:"restore_vm"`
}

type UpdateBackupParams struct {
	Name string `json:"name"`
}

type UpdateBackup struct {
	Backup struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Links []struct {
			Rel  string `json:"rel"`
			Href string `json:"href"`
		} `json:"links"`
	} `json:"backup"`
}

type RestoreBackupParams struct {
	Name       string `json:"name"`
	VolumeType string `json:"volumeType"`
}

type RestoreBackup struct {
	Restore struct {
		BackupID   string `json:"backup_id"`
		VolumeID   string `json:"volume_id"`
		VolumeName string `json:"volume_name"`
	} `json:"restore"`
}

func (b *BackupServiceOp) List(ctx context.Context, opt interface{}) (ListBackups, string, error) {
	path := backupBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := b.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := b.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListBackups](resp)
	if err != nil {
		return nil, resp, err
	}

	return jsonResp, resp, err
}

func (b *BackupServiceOp) Create(ctx context.Context, createRequest CreateBackupParams, opt interface{}) (*CreateBackup, string, error) {
	path := backupBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := b.client.NewRequest(ctx, http.MethodPost, path, createRequest)
	if err != nil {
		return nil, "", err
	}
	resp, err := b.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*CreateBackup](resp)

	return jsonResp, resp, err
}

func (b *BackupServiceOp) GetDetails(ctx context.Context, backupId string, opt interface{}) (*GetBackupDetails, string, error) {
	path := backupBasePath + "/" + backupId + "/details"
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := b.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := b.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*GetBackupDetails](resp)

	return jsonResp, resp, err
}

func (b *BackupServiceOp) Update(ctx context.Context, backupId string, updateRequest UpdateBackupParams, opt interface{}) (*UpdateBackup, string, error) {
	path := backupBasePath + "/" + backupId
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := b.client.NewRequest(ctx, http.MethodPut, path, updateRequest)
	if err != nil {
		return nil, "", err
	}
	resp, err := b.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*UpdateBackup](resp)

	return jsonResp, resp, err
}

func (b *BackupServiceOp) Restore(ctx context.Context, backupId string, restoreBackup RestoreBackupParams, opt interface{}) (*RestoreBackup, string, error) {
	path := backupBasePath + "/" + backupId + "/restore"
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := b.client.NewRequest(ctx, http.MethodPost, path, restoreBackup)
	if err != nil {
		return nil, "", err
	}
	resp, err := b.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[*RestoreBackup](resp)

	return jsonResp, resp, err
}

func (b *BackupServiceOp) Delete(ctx context.Context, backupId string, opt interface{}) (string, error) {
	path := backupBasePath + "/" + backupId
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := b.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := b.client.Do(ctx, req, nil)

	return resp, err
}
