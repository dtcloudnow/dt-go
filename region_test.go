package dtgo

import (
	"fmt"
	"testing"
)

func TestRegion_List(t *testing.T) {
	setup(t)
	defer teardown()

	jsonData, _, err := client.Region.ListRegions(ctx)
	if err != nil {
		t.Errorf("Region.ListRegions returned error: %v", err)
	}
	if len(jsonData.Regions) == 0 {
		t.Error("Region.ListRegions returned nil response")
	}
	fmt.Println(jsonData)
}
