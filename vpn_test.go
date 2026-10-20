package dtgo

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// vpnTestServer answers every request with body and records what it was sent.
type vpnTestServer struct {
	method string
	path   string
	body   map[string]any
}

func newVPNTestClient(t *testing.T, status int, body string) (*Client, *vpnTestServer) {
	t.Helper()
	got := &vpnTestServer{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.method = r.Method
		got.path = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &got.body); err != nil {
				t.Errorf("request body is not a JSON object: %s", raw)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	client, err := New(nil, SetBaseURL(server.URL), SetApiKey("access", "secret"))
	if err != nil {
		t.Fatalf("New returned error %v", err)
	}
	return client, got
}

// TestCreateVPNSendsTheRouteShape pins the body CreateVPN sends to the keys the
// create route validates: camelCase at the top level and inside the policy and
// endpoint objects' parents, snake_case inside them and inside vpn.
func TestCreateVPNSendsTheRouteShape(t *testing.T) {
	const created = `{"id":"conn-1","name":"office","peer_address":"198.51.100.7","peer_id":"198.51.100.7",
		"local_id":"","route_mode":"static","mtu":1500,"auth_mode":"psk","psk":"secret","initiator":"bi-directional",
		"dpd":{"action":"hold","interval":30,"timeout":120},"admin_state_up":true,"status":"PENDING_CREATE",
		"vpnservice_id":"svc-1","ikepolicy_id":"ike-1","ipsecpolicy_id":"ipsec-1","peer_cidrs":[],
		"local_ep_group_id":"ep-local","peer_ep_group_id":"ep-peer","project_id":"project-1"}`
	client, got := newVPNTestClient(t, http.StatusOK, created)

	params := CreateVPNParams{
		RouterID:       "router-1",
		IkePolicy:      &IkePolicy{Name: "office-ike", Lifetime: 3600, AuthAlgorithm: "sha256", EncryptionAlgorithm: "aes-256", IkeVersion: "v2", Pfs: "group14"},
		IpsecPolicy:    &IpsecPolicy{Name: "office-ipsec", Lifetime: 3600, AuthAlgorithm: "sha256", EncryptionAlgorithm: "aes-256", Pfs: "group14"},
		LocalEndpoint:  &Endpoint{Name: "office-local", Subnets: []string{"subnet-1"}},
		RemoteEndpoint: &Endpoint{Name: "office-peer", Subnets: []string{"192.168.0.0/24"}},
		VPN: VPN{
			Name:        "office",
			Psk:         "secret",
			PeerAddress: "198.51.100.7",
			Initiator:   "bi-directional",
			Dpd:         &DpdPolicy{Action: "hold", Interval: 30, Timeout: 120},
		},
	}
	body, err := client.VPN.CreateVPN(context.Background(), params, nil)
	if err != nil {
		t.Fatalf("CreateVPN returned error %v", err)
	}

	if got.method != http.MethodPost || got.path != "/openstack/vpn" {
		t.Errorf("request = %s %s, want POST /openstack/vpn", got.method, got.path)
	}
	for _, key := range []string{"routerId", "ikePolicy", "ipsecPolicy", "localEndPoint", "remoteEndPoint", "vpn"} {
		if _, ok := got.body[key]; !ok {
			t.Errorf("body has no %q key: %v", key, got.body)
		}
	}
	// An id left empty must not be sent: the route treats any id as "use this
	// existing one" and skips creating the inline object next to it.
	for _, key := range []string{"ikePolicyId", "ipsecPolicyId", "localEndPointId", "remoteEndPointId"} {
		if _, ok := got.body[key]; ok {
			t.Errorf("body carries %q although it was left empty", key)
		}
	}
	vpn, _ := got.body["vpn"].(map[string]any)
	if vpn["peer_address"] != "198.51.100.7" || vpn["psk"] != "secret" {
		t.Errorf("vpn = %v, want peer_address and psk in snake_case", vpn)
	}
	if _, ok := vpn["peer_id"]; ok {
		t.Errorf("vpn carries peer_id although it was left empty: %v", vpn)
	}
	ike, _ := got.body["ikePolicy"].(map[string]any)
	if ike["ike_version"] != "v2" || ike["lifetime"] != float64(3600) {
		t.Errorf("ikePolicy = %v, want ike_version and a numeric lifetime", ike)
	}

	conn, err := UnmarshalJSON[VPNConnection](body)
	if err != nil {
		t.Fatalf("decoding the create response: %v", err)
	}
	if conn.ID != "conn-1" || conn.LocalEpGroupID != "ep-local" || conn.Dpd.Timeout != 120 || conn.Mtu != 1500 {
		t.Errorf("decoded connection = %+v", conn)
	}
}

// TestUpdateVPNPath pins the update route and that vpn is sent.
func TestUpdateVPNPath(t *testing.T) {
	client, got := newVPNTestClient(t, http.StatusOK, "")

	params := UpdateVPNParams{
		RemoteEndpoint: &Endpoint{Name: "office-peer", Subnets: []string{"192.168.1.0/24"}},
		VPN:            &VPN{Name: "office"},
	}
	if _, err := client.VPN.UpdateVPN(context.Background(), "conn-1", params, nil); err != nil {
		t.Fatalf("UpdateVPN returned error %v", err)
	}
	if got.method != http.MethodPut || got.path != "/openstack/vpn/conn-1" {
		t.Errorf("request = %s %s, want PUT /openstack/vpn/conn-1", got.method, got.path)
	}
	if _, ok := got.body["vpn"]; !ok {
		t.Errorf("body has no vpn key; the route fails without it: %v", got.body)
	}
	if _, ok := got.body["localEndPoint"]; ok {
		t.Errorf("body carries localEndPoint although it was not set: %v", got.body)
	}
}

// TestGetVPNDetailsDecodesTheCookedShape uses the details route's own spelling,
// typos included, and the null it sends when the connection has no service.
func TestGetVPNDetailsDecodesTheCookedShape(t *testing.T) {
	const body = `{"details":{"id":"conn-1","name":"office","status":"DOWN"},
		"vpnParameters":{"rotingMode":"static","externalIpAddress":null,"pubicIpv4Address":"198.51.100.7",
		"localId":"","peerId":"198.51.100.7","psk":"secret","mtu":1500,"initiator":"bi-directional",
		"dpdPolicy":"hold","dpdInterval":30,"dpdTimeout":120}}`
	client, got := newVPNTestClient(t, http.StatusOK, body)

	details, _, err := client.VPN.GetVPNDetails(context.Background(), "conn-1", nil)
	if err != nil {
		t.Fatalf("GetVPNDetails returned error %v", err)
	}
	if got.path != "/openstack/vpn/conn-1/details" {
		t.Errorf("path = %s, want /openstack/vpn/conn-1/details", got.path)
	}
	p := details.VpnParameters
	if details.Details.Status != "DOWN" || p.PubicIpv4Address != "198.51.100.7" || p.DpdTimeout != 120 || p.ExternalIPAddress != "" {
		t.Errorf("decoded details = %+v", details)
	}
}

// TestGetVPNEndpointsDecodesAMissingPeer covers the null the endpoints route
// sends for a connection without a peer endpoint group.
func TestGetVPNEndpointsDecodesAMissingPeer(t *testing.T) {
	const body = `{"localEndPoint":{"id":"ep-local","name":"office-local","router":"edge","routerId":"router-1",
		"subnets":[{"name":"app","cidr":"10.0.0.0/24"}]},"remoteEndPoint":null}`
	client, got := newVPNTestClient(t, http.StatusOK, body)

	endpoints, _, err := client.VPN.GetVPNEndpoints(context.Background(), "conn-1", nil)
	if err != nil {
		t.Fatalf("GetVPNEndpoints returned error %v", err)
	}
	if got.path != "/openstack/vpn/conn-1/endpoints" {
		t.Errorf("path = %s, want /openstack/vpn/conn-1/endpoints", got.path)
	}
	if endpoints.LocalEndPoint.RouterID != "router-1" || len(endpoints.LocalEndPoint.LocalSubnets) != 1 || endpoints.RemoteEndPoint.RemoteID != "" {
		t.Errorf("decoded endpoints = %+v", endpoints)
	}
}

// TestRawDetailBodiesDecode covers the detail routes that answer with the
// platform's own objects and return only the body.
func TestRawDetailBodiesDecode(t *testing.T) {
	t.Run("endpoint group", func(t *testing.T) {
		client, got := newVPNTestClient(t, http.StatusOK,
			`{"id":"ep-local","name":"office-local","description":"","type":"subnet","endpoints":["subnet-1","subnet-2"],"project_id":"project-1"}`)
		body, err := client.VPN.GetEndpointDetails(context.Background(), "conn-1", "ep-local", nil)
		if err != nil {
			t.Fatalf("GetEndpointDetails returned error %v", err)
		}
		if got.path != "/openstack/vpn/conn-1/endpoint/ep-local/details" {
			t.Errorf("path = %s", got.path)
		}
		group, err := UnmarshalJSON[VPNEndpointGroup](body)
		if err != nil || group.Type != "subnet" || len(group.Endpoints) != 2 {
			t.Errorf("decoded group = %+v, err %v", group, err)
		}
	})

	t.Run("ike policy", func(t *testing.T) {
		client, _ := newVPNTestClient(t, http.StatusOK,
			`{"id":"ike-1","name":"office-ike","auth_algorithm":"sha256","encryption_algorithm":"aes-256",
			"phase1_negotiation_mode":"main","lifetime":{"units":"seconds","value":3600},"ike_version":"v2","pfs":"group14"}`)
		body, err := client.VPN.GetIKEPolicyDetails(context.Background(), "conn-1", "ike-1", nil)
		if err != nil {
			t.Fatalf("GetIKEPolicyDetails returned error %v", err)
		}
		policy, err := UnmarshalJSON[IKEPolicyDetails](body)
		if err != nil || policy.Lifetime.Value != 3600 || policy.IkeVersion != "v2" {
			t.Errorf("decoded policy = %+v, err %v", policy, err)
		}
	})

	t.Run("ipsec policy", func(t *testing.T) {
		client, _ := newVPNTestClient(t, http.StatusOK,
			`{"id":"ipsec-1","name":"office-ipsec","transform_protocol":"esp","auth_algorithm":"sha256",
			"encryption_algorithm":"aes-256","encapsulation_mode":"tunnel","lifetime":{"units":"seconds","value":3600},"pfs":"group14"}`)
		body, err := client.VPN.GetIPSECPolicyDetails(context.Background(), "conn-1", "ipsec-1", nil)
		if err != nil {
			t.Fatalf("GetIPSECPolicyDetails returned error %v", err)
		}
		policy, err := UnmarshalJSON[IPSECPolicyDetails](body)
		if err != nil || policy.EncapsulationMode != "tunnel" || policy.Lifetime.Units != "seconds" {
			t.Errorf("decoded policy = %+v, err %v", policy, err)
		}
	})

	t.Run("created vpn service", func(t *testing.T) {
		client, _ := newVPNTestClient(t, http.StatusOK,
			`{"vpnservice":{"id":"svc-1","name":"office - router-1","router_id":"router-1","admin_state_up":true,
			"external_v4_ip":"203.0.113.5","status":"PENDING_CREATE"}}`)
		body, err := client.VPN.CreateVPNService(context.Background(), "conn-1",
			CreateVPNServiceParams{Name: "office - router-1", RouterID: "router-1", AdminStateUp: PtrTo(true)}, nil)
		if err != nil {
			t.Fatalf("CreateVPNService returned error %v", err)
		}
		created, err := UnmarshalJSON[CreatedVPNService](body)
		if err != nil || created.VPNService.ExternalV4IP != "203.0.113.5" {
			t.Errorf("decoded service = %+v, err %v", created, err)
		}
	})
}
