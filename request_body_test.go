package dtgo

import (
	"encoding/json"
	"testing"
)

func TestUpdateSubnetParamsGateway(t *testing.T) {
	cases := []struct {
		name   string
		params UpdateSubnetParams
		want   string
	}{
		{"keep", UpdateSubnetParams{}, `{"enable_dhcp":false,"dns_nameservers":null,"allocation_pools":null}`},
		{"set", UpdateSubnetParams{GatewayIP: "10.0.0.1"}, `{"enable_dhcp":false,"gateway_ip":"10.0.0.1","dns_nameservers":null,"allocation_pools":null}`},
		{"remove", UpdateSubnetParams{GatewayIP: "10.0.0.1", NoGateway: true}, `{"enable_dhcp":false,"dns_nameservers":null,"allocation_pools":null,"gateway_ip":null}`},
	}
	for _, c := range cases {
		got, err := json.Marshal(c.params)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if string(got) != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}

func TestCreateLoadBalancerParamsFloatingIPKey(t *testing.T) {
	got, err := json.Marshal(CreateLoadBalancerParams{FloatingIP: "NEW"})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(got, &body); err != nil {
		t.Fatal(err)
	}
	if body["floatingIP"] != "NEW" {
		t.Errorf("the API reads floatingIP, got body %s", got)
	}
}
