package godo

import (
	"testing"
)

// serverId in query options
var opt = struct {
	ServerId int `url:"serverId"`
}{1}

func TestSSHKeys_List(t *testing.T) {
	setup()
	defer teardown()

	// Call the real API
	_, _, err := client.SSHKeys.List(ctx, opt)
	if err != nil {
		t.Fatalf("SSHKeys.List returned error: %v", err)
	}
	// TODO: Check the response with new return type
}
