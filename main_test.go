package godo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

var (
	mux *http.ServeMux

	ctx = context.TODO()

	client *Client

	server *httptest.Server
)

func setup() {
	client = NewClient(nil) // Ensure NewClient initializes everything correctly

	// Use dev API
	baseURL := "https://dev.cms.dt.net.tr/api/v1"
	client.BaseURL, _ = url.Parse(baseURL)

	// Use default HTTP client
	client.HTTPClient = http.DefaultClient
}

func teardown() {
	// No need to close a test server since we're using the dev environment
}

func testMethod(t *testing.T, r *http.Request, expected string) {
	if expected != r.Method {
		t.Errorf("Request method = %v, expected %v", r.Method, expected)
	}
}
