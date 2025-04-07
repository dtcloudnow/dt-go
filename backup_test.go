package dtgo

import (
	"fmt"
	"testing"
)

// Todo Check Tests
func TestBackup_List(t *testing.T) {
	setup(t)
	defer teardown()
	last, _, err := client.Backup.List(ctx, nil)
	if err != nil {
		t.Fatalf("Backup.List returned error: %v", err)
	}
	fmt.Printf("Backup.List: %+v\n", last)
}

func TestBackup_Create(t *testing.T) {
	setup(t)
	defer teardown()
	createResp, _, err := client.Backup.Create(ctx, CreateBackupParams{
		Name:     "asdasda",
		VolumeID: "asdadasd",
	}, nil)
	if err != nil {
		t.Fatalf("Backup.Create returned error: %v", err)
	}
	fmt.Printf("Backup.Create: %+v\n", createResp)
}

func TestBackup_GetDetails(t *testing.T) {
	setup(t)
	defer teardown()
	createResp, _, err := client.Backup.Create(ctx, CreateBackupParams{
		Name:     "asdasda",
		VolumeID: "asdadasd",
	}, nil)
	if err != nil {
		t.Fatalf("Backup.Create returned error: %v", err)
	}
	fmt.Printf("Backup.Create: %+v\n", createResp)
	getResp, _, err := client.Backup.GetDetails(ctx, createResp.ID, nil)
	if err != nil {
		t.Fatalf("Backup.GetDetails returned error: %v", err)
	}
	fmt.Printf("Backup.GetDetails: %+v\n", getResp)
}
