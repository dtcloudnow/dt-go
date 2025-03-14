package dtgo

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"testing"
)

var (
	ctx = context.TODO()

	client *Client
)

func setup(t *testing.T) {
	client = NewClient(nil)

	baseURL := "https://dev.cms.dt.net.tr/api/v1"
	client.BaseURL, _ = url.Parse(baseURL)

	client.HTTPClient = http.DefaultClient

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
	regions, _, regionsError := client.Region.ListRegions(ctx)
	if regionsError != nil {
		t.Errorf("Region.ListRegions returned error: %v", err)
	}
	if len(regions.Regions) == 0 {
		t.Error("Region.ListRegions returned empty response")
	}
	client.ServerId = strconv.Itoa(regions.Regions[0].ID)
}

func teardown() {
	// No need to close a test server since we're using the dev environment
}

func testMethod(t *testing.T, r *http.Request, expected string) {
	if expected != r.Method {
		t.Errorf("Request method = %v, expected %v", r.Method, expected)
	}
}
