package godo

import (
	"fmt"
	"testing"
)

// serverId in query options
var opt = struct {
	ServerId int `url:"serverId"`
}{1}

func TestSSHKeys_List(t *testing.T) {
	setup(t)
	defer teardown()

	// Call the real API

	last, _, err := client.SSHKeys.List(ctx, opt)
	if err != nil {
		t.Fatalf("SSHKeys.List returned error: %v", err)
	}
	fmt.Printf("SSHKeys.List returned response: %+v\n", last[0])
}

func TestSSHKeys_Create(t *testing.T) {
	setup(t)
	defer teardown()

	createResp, _, err := client.SSHKeys.Create(ctx, CreateSshKeyParams{
		Name:      "testasdsadsad",
		PublicKey: "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABgQC/uR3BSAHxaGxPQg1CiFdVDb0RkpEhiLEBwnaw/yFzvVkQ8pt0GEi9aY877WWp47u7CnJVYYiZitRA2Yk46a4wjAQRVr/pQuTvr+AuCEQnkSh/28X5XZiUqgC7Pc4RswmwvqX8MYLWrYzHud5IgEyJuUUgLjsI1yECn8ojTMXoyMlWqnO4H+/yk3k82NBETsM45FXyTNz1EvFewOifT6eVtY+E+tqmkcUBujtS3RUSGpRzt2OEESZfXXyYDfcWUyDVsr9Q3ScuPG9BmHWdbWIu0xb/U76qtKRUXyLhr0hLmhEfs7gbz5LDBau/sKDc0RY9szDSZFazfpjEBW+BVkfa3s1oF/0txB2KQQCRRYQyhIhL5q1+CRVn8Uk4Paun/ffY6VfEuYFAqybX+3K+yQ8Nahqj4dp9F2vKwuXCbTpzHh8Q5lRlZ7YwRan2O3l4Wm/048Uiwy9/V1mfnfAJVNQBEZtivxJO6VH8daTNSGaN9PbJEmaSZXgGuLFTQ30FJXc= y3f@y8l",
	}, opt)
	if err != nil {
		t.Fatalf("SSHKeys.Create returned error: %v", err)
	}
	fmt.Printf("SSHKeys.Create returned response: %+v\n", createResp)
	resp, err := client.SSHKeys.Delete(ctx, createResp.Keypair.Name, opt)
	if err != nil {
		t.Fatalf("SSHKeys.Delete returned error: %v", err)
	}
	fmt.Printf("SSHKeys.Delete returned response: %+v\n", resp)
}

func TestSSHKeys_GetDetails(t *testing.T) {
	setup(t)
	defer teardown()
	createResp, _, err := client.SSHKeys.Create(ctx, CreateSshKeyParams{
		Name:      "testasdsadsads",
		PublicKey: "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABgQC/uR3BSAHxaGxPQg1CiFdVDb0RkpEhiLEBwnaw/yFzvVkQ8pt0GEi9aY877WWp47u7CnJVYYiZitRA2Yk46a4wjAQRVr/pQuTvr+AuCEQnkSh/28X5XZiUqgC7Pc4RswmwvqX8MYLWrYzHud5IgEyJuUUgLjsI1yECn8ojTMXoyMlWqnO4H+/yk3k82NBETsM45FXyTNz1EvFewOifT6eVtY+E+tqmkcUBujtS3RUSGpRzt2OEESZfXXyYDfcWUyDVsr9Q3ScuPG9BmHWdbWIu0xb/U76qtKRUXyLhr0hLmhEfs7gbz5LDBau/sKDc0RY9szDSZFazfpjEBW+BVkfa3s1oF/0txB2KQQCRRYQyhIhL5q1+CRVn8Uk4Paun/ffY6VfEuYFAqybX+3K+yQ8Nahqj4dp9F2vKwuXCbTpzHh8Q5lRlZ7YwRan2O3l4Wm/048Uiwy9/V1mfnfAJVNQBEZtivxJO6VH8daTNSGaN9PbJEmaSZXgGuLFTQ30FJXc= y3f@y8l",
	}, opt)
	if err != nil {
		t.Fatalf("SSHKeys.Create returned error: %v", err)
	}
	detailResp, _, err := client.SSHKeys.GetDetails(ctx, createResp.Keypair.Name, opt)
	if err != nil {
		t.Fatalf("SSHKeys.GetDetails returned error: %v", err)
	}
	fmt.Printf("SSHKeys.GetDetails returned response: %+v\n", detailResp)
	resp, err := client.SSHKeys.Delete(ctx, createResp.Keypair.Name, opt)
	if err != nil {
		t.Fatalf("SSHKeys.Delete returned error: %v", err)
	}
	fmt.Printf("SSHKeys.Delete returned response: %+v\n", resp)
}

func TestSSHKeys_DeleteSsh(t *testing.T) {
	setup(t)
	defer teardown()
	createResp, _, err := client.SSHKeys.Create(ctx, CreateSshKeyParams{
		Name:      "testasdsadsadssad",
		PublicKey: "ssh-rsa AAAAB3NzaC1yc2EAAAADAQABAAABgQC/uR3BSAHxaGxPQg1CiFdVDb0RkpEhiLEBwnaw/yFzvVkQ8pt0GEi9aY877WWp47u7CnJVYYiZitRA2Yk46a4wjAQRVr/pQuTvr+AuCEQnkSh/28X5XZiUqgC7Pc4RswmwvqX8MYLWrYzHud5IgEyJuUUgLjsI1yECn8ojTMXoyMlWqnO4H+/yk3k82NBETsM45FXyTNz1EvFewOifT6eVtY+E+tqmkcUBujtS3RUSGpRzt2OEESZfXXyYDfcWUyDVsr9Q3ScuPG9BmHWdbWIu0xb/U76qtKRUXyLhr0hLmhEfs7gbz5LDBau/sKDc0RY9szDSZFazfpjEBW+BVkfa3s1oF/0txB2KQQCRRYQyhIhL5q1+CRVn8Uk4Paun/ffY6VfEuYFAqybX+3K+yQ8Nahqj4dp9F2vKwuXCbTpzHh8Q5lRlZ7YwRan2O3l4Wm/048Uiwy9/V1mfnfAJVNQBEZtivxJO6VH8daTNSGaN9PbJEmaSZXgGuLFTQ30FJXc= y3f@y8l",
	}, opt)
	if err != nil {
		t.Fatalf("SSHKeys.Create returned error: %v", err)
	}
	resp, err := client.SSHKeys.Delete(ctx, createResp.Keypair.Name, opt)
	if err != nil {
		t.Fatalf("SSHKeys.Delete returned error: %v", err)
	}
	fmt.Printf("SSHKeys.Delete returned response: %+v\n", resp)
}

//
//func CreateAndDeleteSSHKey(t *testing.T, name string) (createResp CreateSshKey) {
//	t.Helper() // Test yardımcı fonksiyonu olduğunu belirtir
//
//	var err error
//	createResp, _, err = client.SSHKeys.Create(ctx, CreateSshKeyParams{
//		Name:      name,
//		PublicKey: "ssh-rsa ",
//	}, opt)
//	if err != nil {
//		t.Fatalf("SSHKeys.Create returned error: %v", err)
//	}
//	fmt.Printf("SSHKeys.Create returned response: %+v\n", createResp)
//
//	t.Cleanup(func() {
//		resp, err := client.SSHKeys.Delete(ctx, createResp.Keypair.Name, opt)
//		if err != nil {
//			t.Fatalf("SSHKeys.Delete returned error: %v", err)
//		}
//		fmt.Printf("SSHKeys.Delete returned response: %+v\n", resp)
//	})
//
//	return createResp
//}
