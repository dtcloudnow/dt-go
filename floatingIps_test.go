package dtgo

import (
	"fmt"
	"testing"
)

//Todo Check Tests

func TestFloatingIps_List(t *testing.T) {
	setup(t)
	defer teardown()
	last, _, err := client.FloatingIps.List(ctx, nil)
	if err != nil {
		t.Errorf("FloatingIps.List returned error: %v", err)
	}
	fmt.Printf("FloatingIps.List last : %+v\n", last)
}

func TestFloatingIps_Create(t *testing.T) {
	setup(t)
	defer teardown()

	last, _, err := client.FloatingIps.Create(ctx, CreateFloatingIpParams{
		FloatingNetworkID: "4246337c-2f58-40c8-b31c-0f02a2c5eee5",
	}, nil)
	if err != nil {
		t.Errorf("FloatingIps.Create returned error: %v", err)
	}
	fmt.Printf("FloatingIps.Create returned response: %+v\n", last)
}

func TestFloatingIps_GetDetails(t *testing.T) {
	setup(t)
	defer teardown()
	createResp, _, err := client.FloatingIps.Create(ctx, CreateFloatingIpParams{
		FloatingNetworkID: "4246337c-2f58-40c8-b31c-0f02a2c5eee5", //TODO
	}, nil)
	if err != nil {
		t.Errorf("FloatingIps.Create returned error: %v", err)
	}
	last, _, err := client.FloatingIps.GetDetails(ctx, createResp.ID, nil)
	fmt.Printf("FloatingIps.GetDetails last: %+v\n", last)
}

func TestFloatingIps_Update(t *testing.T) {
	setup(t)
	defer teardown()
	createResp, _, err := client.FloatingIps.Create(ctx, CreateFloatingIpParams{
		FloatingNetworkID: "4246337c-2f58-40c8-b31c-0f02a2c5eee5", //TODO
	}, nil)
	if err != nil {
		t.Errorf("FloatingIps.Create returned error: %v", err)
	}

	last, _, err := client.FloatingIps.Update(ctx, createResp.ID, UpdateFloatingIpParams{
		FixedIPAddress: "nasdasdsadasdil",
		PortID:         "deneme",
	}, nil)
	if err != nil {
		t.Fatalf("FloatingIps.Update returned error: %v", err)
	}
	fmt.Printf("FloatingIps.Update last: %+v\n", last)
}

func CreateAndDeleteFloatingIp(t *testing.T) (createResp *CreateFloatingIp) {
	t.Helper()

	createResp, _, err := client.FloatingIps.Create(ctx, CreateFloatingIpParams{
		FloatingNetworkID: "sadasd",
	}, nil)
	if err != nil {
		t.Fatalf("FloatingIps.Create returned error: %v", err)
	}
	fmt.Printf("FloatingIps.Create returned response: %+v\n", createResp)

	t.Cleanup(func() {
		resp, err := client.FloatingIps.Delete(ctx, createResp.ID, nil)
		if err != nil {
			t.Errorf("FloatingIps.Delete returned error: %v", err)
		}
		fmt.Printf("FloatingIps.Delete returned response: %+v\n", resp)
	})
	return createResp
}
