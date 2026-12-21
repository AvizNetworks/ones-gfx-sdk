package ones_gfx

import "testing"

// TestIsDirectRoutePerMethod pins the routes the gateway proxies under some
// methods but not others, so a table edit cannot silently move a call.
func TestIsDirectRoutePerMethod(t *testing.T) {
	cases := []struct {
		method, path string
		want         bool
	}{
		// NICo: GET/PUT config via the gateway, DELETE direct.
		{"GET", "fabrics/F/nico/config", false},
		{"PUT", "fabrics/F/nico/config", false},
		{"DELETE", "fabrics/F/nico/config", true},
		{"delete", "fabrics/F/nico/config", true},
		// NICo routes the gateway does not proxy at all.
		{"POST", "fabrics/F/nico/test", true},
		{"GET", "fabrics/F/nico/machines", true},
		{"GET", "fabrics/F/nico/servers", false},
		{"POST", "fabrics/F/nico/sync", false},
		// FM's own topology check.
		{"POST", "fabrics/F/checkTopology", true},
		// Multipart upload direct; the rest of intent via the gateway.
		{"POST", "uploadDay1Config", true},
		{"GET", "uploadStatus", false},
		// Query-string GETs direct, the query itself ignored when matching.
		{"GET", "getDevicesByLayer?layer=spine", true},
		{"GET", "getDay1ConfigStatus", true},
		{"GET", "getIntentValidation", true},
		{"GET", "getIntentDerivationLogs", true},
		{"GET", "getUIObject", true},
		{"POST", "uploadUIObject", false},
		// Unchanged: GET-only VPC peering reads, gateway-proxied fabric CRUD.
		{"GET", "fabrics/F/vpcpeering", true},
		{"POST", "fabrics/F/vpcpeering", false},
		{"GET", "getAllFabrics", false},
		{"POST", "addFabricData", false},
	}
	for _, c := range cases {
		if got := IsDirectRoute(c.method, c.path); got != c.want {
			t.Errorf("IsDirectRoute(%q, %q) = %v, want %v", c.method, c.path, got, c.want)
		}
	}
}
