package dtgo

import (
	"context"
	"fmt"
	"net/http"
)

const backupPlanBasePath = "/openstack/backup/plan"

type BackupPlanService interface {
	ListBackupPlans(context.Context, interface{}) (ListBackupPlans, string, error)
	GetBackupPlanDetails(context.Context, string, interface{}) (GetBackupPlanDetails, string, error)
	SetBackupPlanDisabledStatus(context.Context, string, bool, interface{}) (string, error)
	DeleteBackupPlan(context.Context, string, interface{}) (string, error)
	AddVolumesToBackupPlan(context.Context, string, []string, interface{}) (string, error)
	RemoveVolumesFromBackupPlan(context.Context, string, []string, interface{}) (string, error)
	GetBackupPlanVolumes(context.Context, string, interface{}) (GetBackupPlanVolumes, string, error)
	CreateBackupPlan(context.Context, CreateBackupPlanParams, interface{}) (CreateBackupPlan, string, error)
	UpdateBackupPlan(context.Context, string, UpdateBackupPlanParams, interface{}) (string, error)
}

type BackupPlanServiceOp struct {
	client *Client
}

var _ BackupPlanService = &BackupPlanServiceOp{}

type ListBackupPlans []struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
	LastRun     string `json:"lastRun"`
}

type JobSchedule struct {
	ScheduleMonth     string `json:"schedule_month"`
	ScheduleDayOfWeek string `json:"schedule_day_of_week"`
	ScheduleDay       string `json:"schedule_day"`
	ScheduleHour      string `json:"schedule_hour"`
	ScheduleMinute    string `json:"schedule_minute"`
}

type GetBackupPlanDetails struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	Status         string `json:"status"`
	Disabled       bool   `json:"disabled"`
	LastRun        string `json:"lastRun"`
	RecoveryPoints []struct {
		ID           string `json:"id"`
		Name         string `json:"name"`
		Status       string `json:"status"`
		VolumeID     string `json:"volume_id"`
		Size         int    `json:"size"`
		CreateAt     string `json:"create_at"`
		RestoreVM    bool   `json:"restore_vm"`
		BackupPlanID string `json:"backupPlanId"`
	} `json:"recoveryPoints"`
	Schedule          JobSchedule `json:"schedule"`
	MaxRecoveryPoints int         `json:"maxRecoveryPoints"`
}

type GetBackupPlanVolumes []struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type BackupPlans []struct {
	Name           string      `json:"name"`
	Description    string      `json:"description,omitempty"`
	JobSchedule    JobSchedule `json:"job_schedule"`
	RecoveryPoints int         `json:"recoveryPoints"`
}

type CreateBackupPlanParams struct {
	VolumeIDs   []string    `json:"volumeIds,omitempty"`
	BackupPlans BackupPlans `json:"backupPlans"`
}

type CreateBackupPlan struct {
	Message string `json:"message"`
	ID      string `json:"id"`
}

type UpdateBackupPlanParams struct {
	Name           string      `json:"name,omitempty"`
	Description    string      `json:"description,omitempty"`
	JobSchedule    JobSchedule `json:"job_schedule"`
	RecoveryPoints int         `json:"recoveryPoints"`
}

func (bp *BackupPlanServiceOp) ListBackupPlans(ctx context.Context, opt interface{}) (ListBackupPlans, string, error) {
	path := backupPlanBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := bp.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := bp.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[ListBackupPlans](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

func (bp *BackupPlanServiceOp) GetBackupPlanDetails(ctx context.Context, id string, opt interface{}) (GetBackupPlanDetails, string, error) {
	path := fmt.Sprintf("%s/%s/details", backupPlanBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return GetBackupPlanDetails{}, "", err
	}
	req, err := bp.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return GetBackupPlanDetails{}, "", err
	}
	resp, err := bp.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetBackupPlanDetails](resp)
	if err != nil {
		return GetBackupPlanDetails{}, resp, err
	}
	return jsonResp, resp, err
}

func (bp *BackupPlanServiceOp) SetBackupPlanDisabledStatus(ctx context.Context, id string, disabled bool, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/disabled", backupPlanBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := bp.client.NewRequest(ctx, http.MethodPut, path, map[string]bool{"disabled": disabled})
	if err != nil {
		return "", err
	}
	resp, err := bp.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

func (bp *BackupPlanServiceOp) DeleteBackupPlan(ctx context.Context, id string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s", backupPlanBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := bp.client.NewRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return "", err
	}
	resp, err := bp.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

func (bp *BackupPlanServiceOp) AddVolumesToBackupPlan(ctx context.Context, id string, volumeIDs []string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/addvolumes", backupPlanBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := bp.client.NewRequest(ctx, http.MethodPut, path, map[string][]string{"volumeIds": volumeIDs})
	if err != nil {
		return "", err
	}
	resp, err := bp.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

func (bp *BackupPlanServiceOp) RemoveVolumesFromBackupPlan(ctx context.Context, id string, volumeIDs []string, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s/removevolumes", backupPlanBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := bp.client.NewRequest(ctx, http.MethodPut, path, map[string][]string{"volumeIds": volumeIDs})
	if err != nil {
		return "", err
	}
	resp, err := bp.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}

func (bp *BackupPlanServiceOp) GetBackupPlanVolumes(ctx context.Context, id string, opt interface{}) (GetBackupPlanVolumes, string, error) {
	path := fmt.Sprintf("%s/%s/volumes", backupPlanBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, "", err
	}
	req, err := bp.client.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := bp.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[GetBackupPlanVolumes](resp)
	if err != nil {
		return nil, resp, err
	}
	return jsonResp, resp, err
}

func (bp *BackupPlanServiceOp) CreateBackupPlan(ctx context.Context, params CreateBackupPlanParams, opt interface{}) (CreateBackupPlan, string, error) {
	path := backupPlanBasePath
	path, err := addOptions(path, opt)
	if err != nil {
		return CreateBackupPlan{}, "", err
	}
	req, err := bp.client.NewRequest(ctx, http.MethodPost, path, params)
	if err != nil {
		return CreateBackupPlan{}, "", err
	}
	resp, err := bp.client.Do(ctx, req, nil)
	jsonResp, _ := UnmarshalJSON[CreateBackupPlan](resp)
	if err != nil {
		return CreateBackupPlan{}, resp, err
	}
	return jsonResp, resp, nil
}

func (bp *BackupPlanServiceOp) UpdateBackupPlan(ctx context.Context, id string, params UpdateBackupPlanParams, opt interface{}) (string, error) {
	path := fmt.Sprintf("%s/%s", backupPlanBasePath, id)
	path, err := addOptions(path, opt)
	if err != nil {
		return "", err
	}
	req, err := bp.client.NewRequest(ctx, http.MethodPut, path, params)
	if err != nil {
		return "", err
	}
	resp, err := bp.client.Do(ctx, req, nil)
	if err != nil {
		return "", err
	}
	return resp, nil
}
