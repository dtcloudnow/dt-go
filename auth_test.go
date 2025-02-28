package godo

import (
	"bytes"
	"fmt"
	"io"
	"testing"
)

func TestAuth_Login(t *testing.T) {
	setup()
	defer teardown()

	_, resp, err := client.Auth.Login(ctx, LoginRequest{
		Email:    "test@dt.net.tr",
		Password: "Dt2023*.",
	})
	if err != nil {
		t.Errorf("Auth.Login returned error: %v", err)
	}
	if resp == nil {
		t.Error("Auth.Login returned nil response")
	}

	fmt.Println(resp.Body)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Errorf("Error reading response body: %v", err)
		return
	}
	resp.Body = io.NopCloser(bytes.NewReader(body)) // Reset Body

	t.Logf("Response Body: %s\n", body)
}
