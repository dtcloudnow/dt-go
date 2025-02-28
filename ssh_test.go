package godo

//
//import (
//	"fmt"
//	"io"
//	"testing"
//)
//
//// serverId in query options
//var opt = struct {
//	ServerId int `url:"serverId"`
//}{1}
//
//func TestSSHKeys_List(t *testing.T) {
//	setup()
//	defer teardown()
//
//	// Call the real API
//	_, resp, err := client.SSHKeys.List(ctx, opt)
//	if err != nil {
//		t.Fatalf("SSHKeys.List returned error: %v", err)
//	}
//
//	// Debugging: Print status code and headers
//	fmt.Printf("Response Status Code: %d\n", resp.StatusCode)
//	fmt.Printf("Response Headers: %v\n", resp.Header)
//
//	// Read and print the response body
//	body, err := io.ReadAll(resp.Body)
//	if err != nil {
//		t.Errorf("Error reading response body: %v", err)
//		return
//	}
//
//	// Print the response body
//	fmt.Printf("Response Body: %s\n", body)
//
//	// Optional: Validate response structure if expected
//	// expectedKeys := []Key{{ID: 1}, {ID: 2}}
//	// if !reflect.DeepEqual(keys, expectedKeys) {
//	// 	t.Errorf("SSHKeys.List returned keys %+v, expected %+v", keys, expectedKeys)
//	// }
//}
