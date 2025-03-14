package dtgo

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestAuth_Login(t *testing.T) {
	setup(t)
	defer teardown()

	jsonData, _, err := client.Auth.Login(ctx, LoginRequest{
		Email:    "test@dt.net.tr",
		Password: "Dt2023*.",
	})
	if err != nil {
		t.Errorf("Auth.Login returned error: %v", err)
	}
	if jsonData == nil {
		t.Error("Auth.Login returned nil response")
	}
	fmt.Println(jsonData)
	assert.NotEmpty(t, jsonData.AccessToken)
	assert.NotEmpty(t, jsonData.RefreshToken)
	assert.NotEmpty(t, jsonData.Root)
}
