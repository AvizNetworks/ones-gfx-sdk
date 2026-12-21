package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx"
)

// staticAuth is a fixed bearer token: enough for the transport, no refresh.
type staticAuth struct{}

func (staticAuth) Apply(h map[string]string)   { h["Authorization"] = "Bearer tok" }
func (staticAuth) Refresh() error              { return nil }
func (staticAuth) NeedsProactiveRefresh() bool { return false }
func (staticAuth) Close() error                { return nil }

type nicoReq struct {
	Method, Path, Query string
	Body                json.RawMessage
}

// nicoStub serves FM's NICo routes whether the transport sends them through
// the gateway (/api/fm/...) or straight to FM: the routing table is not this
// file's concern, so the prefix is stripped before matching.
type nicoStub struct {
	mu        sync.Mutex
	reqs      []nicoReq
	responses map[string]string // "METHOD /path" -> body (200)
}

func newNicoStub(t *testing.T, responses map[string]string) (*nicoStub, *NicoResource) {
	t.Helper()
	s := &nicoStub{responses: responses}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		path := strings.TrimPrefix(r.URL.Path, "/api/fm")
		s.mu.Lock()
		s.reqs = append(s.reqs, nicoReq{r.Method, path, r.URL.RawQuery, raw})
		s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		body, ok := s.responses[r.Method+" "+path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"success":false,"message":"no stub"}`)
			return
		}
		if strings.HasPrefix(body, "!") { // "!<status> <body>"
			var code int
			var rest string
			fmt.Sscanf(body, "!%d", &code)
			rest = body[strings.IndexByte(body, ' ')+1:]
			w.WriteHeader(code)
			_, _ = io.WriteString(w, rest)
			return
		}
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	tr := ones_gfx.NewTransportWithOptions(ones_gfx.FMBaseURL(srv.URL), staticAuth{})
	tr.SetFMDirectURL(srv.URL)
	return s, NewNicoResource(tr)
}

func (s *nicoStub) last(t *testing.T) nicoReq {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.reqs) == 0 {
		t.Fatal("no request was sent")
	}
	return s.reqs[len(s.reqs)-1]
}

func (s *nicoStub) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.reqs)
}

func bodyMap(t *testing.T, raw json.RawMessage) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("body %s: %v", raw, err)
	}
	return m
}

func TestNicoGetConfig(t *testing.T) {
	stub, r := newNicoStub(t, map[string]string{
		"GET /fabrics/F/nico/config": `{"configured":true,"config":{"fabricName":"F","apiUrl":"https://nico","tokenUrl":"https://idp",
			"clientId":"c","providerOrg":"p","tenantOrg":"t","siteId":"s1","ipxeScript":"#!ipxe\nexit","mode":"ONES_DRIVEN",
			"updatedAt":1766300000000,"clientSecretConfigured":true}}`,
		"GET /fabrics/G/nico/config": `{"configured":false,"config":null}`,
	})
	ctx := context.Background()
	st, err := r.GetConfig(ctx, "F")
	if err != nil {
		t.Fatal(err)
	}
	if !st.Configured || st.Config == nil || st.Config.Mode != NicoModeOnesDriven || !st.Config.ClientSecretConfigured || st.Config.SiteID != "s1" {
		t.Fatalf("config = %+v", st.Config)
	}
	if _, ok := st.Config.UpdatedAt.Time(); !ok {
		t.Errorf("epoch updatedAt did not parse: %q", st.Config.UpdatedAt)
	}
	if req := stub.last(t); req.Method != "GET" || req.Path != "/fabrics/F/nico/config" || len(req.Body) != 0 {
		t.Errorf("request = %+v", req)
	}
	st, err = r.GetConfig(ctx, "G")
	if err != nil || st.Configured || st.Config != nil {
		t.Fatalf("unconfigured = %+v, %v", st, err)
	}
}

func TestNicoSaveConfig(t *testing.T) {
	stub, r := newNicoStub(t, map[string]string{
		"PUT /fabrics/F/nico/config": `{"fabricName":"F","mode":"EXTERNAL","siteId":"s1","clientSecretConfigured":false}`,
	})
	ctx := context.Background()

	// EXTERNAL needs no connection fields and sends only mode + siteId.
	cfg, err := r.SaveConfig(ctx, "F", NicoConfigRequest{Mode: "external", SiteID: "s1"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Mode != NicoModeExternal || cfg.ClientSecretConfigured {
		t.Errorf("cfg = %+v", cfg)
	}
	got := bodyMap(t, stub.last(t).Body)
	if len(got) != 2 || got["mode"] != "EXTERNAL" || got["siteId"] != "s1" {
		t.Errorf("EXTERNAL body = %v", got)
	}

	// ONES_DRIVEN sends the connection, secret included.
	full := NicoConfigRequest{APIURL: "https://nico", TokenURL: "https://idp", ClientID: "c", ClientSecret: "s3cret", ProviderOrg: "p", TenantOrg: "t"}
	if _, err := r.SaveConfig(ctx, "F", full); err != nil {
		t.Fatal(err)
	}
	got = bodyMap(t, stub.last(t).Body)
	if got["clientSecret"] != "s3cret" || got["apiUrl"] != "https://nico" || got["mode"] != nil {
		t.Errorf("ONES_DRIVEN body = %v", got)
	}

	// Validation happens before sending.
	n := stub.count()
	_, err = r.SaveConfig(ctx, "F", NicoConfigRequest{APIURL: "https://nico"})
	assertField(t, err, "tokenUrl")
	_, err = r.SaveConfig(ctx, "F", NicoConfigRequest{Mode: "MODE_A"})
	assertField(t, err, "mode")
	_, err = r.SaveConfig(ctx, "a/b", full)
	assertField(t, err, "fabricName")
	if stub.count() != n {
		t.Error("an invalid call reached the server")
	}
}

func TestNicoConfigRequestHidesSecret(t *testing.T) {
	q := NicoConfigRequest{ClientID: "c", ClientSecret: "s3cret"}
	for _, s := range []string{fmt.Sprint(q), fmt.Sprintf("%+v", q), fmt.Sprintf("%#v", q)} {
		if strings.Contains(s, "s3cret") {
			t.Errorf("secret printed: %s", s)
		}
	}
}

func TestNicoDeleteAndTest(t *testing.T) {
	stub, r := newNicoStub(t, map[string]string{
		"DELETE /fabrics/F/nico/config": `{"success":true}`,
		"POST /fabrics/F/nico/test": `{"success":true,"nicoVersion":"1.2","sites":[{"id":"s1","name":"site","status":"Registered","nativeNetworking":true}],
			"machineCount":8,"message":"Connected to NICo; provider and tenant org access verified."}`,
		"POST /fabrics/X/nico/test": `!409 {"success":false,"message":"Fabric X is in NICo EXTERNAL mode","code":"NICO_MODE_MISMATCH"}`,
	})
	ctx := context.Background()
	del, err := r.DeleteConfig(ctx, "F")
	if err != nil || !del.Success {
		t.Fatalf("delete = %+v, %v", del, err)
	}
	if req := stub.last(t); req.Method != "DELETE" || req.Path != "/fabrics/F/nico/config" {
		t.Errorf("request = %+v", req)
	}

	conn := NicoConfigRequest{Mode: NicoModeOnesDriven, APIURL: "https://nico", TokenURL: "https://idp", ClientID: "c", ProviderOrg: "p", TenantOrg: "t"}
	res, err := r.TestConnection(ctx, "F", conn)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Success || res.MachineCount != 8 || len(res.Sites) != 1 || !res.Sites[0].NativeNetworking {
		t.Errorf("test = %+v", res)
	}
	got := bodyMap(t, stub.last(t).Body)
	if _, has := got["clientSecret"]; has {
		t.Errorf("an empty secret must be omitted so FM uses the stored one: %v", got)
	}
	if _, has := got["mode"]; has {
		t.Errorf("mode is not part of the test body: %v", got)
	}

	if _, err := r.TestConnection(ctx, "X", conn); err == nil || !strings.Contains(err.Error(), "EXTERNAL") {
		t.Errorf("409 should surface FM's message, got %v", err)
	}
	_, err = r.TestConnection(ctx, "F", NicoConfigRequest{})
	assertField(t, err, "apiUrl")
}

func TestNicoMachinesAndServers(t *testing.T) {
	_, r := newNicoStub(t, map[string]string{
		"GET /fabrics/F/nico/machines": `[{"machineId":"m1","status":"Ready","free":true,"hasDpu":true,"serial":"SN1","bmcMac":"aa:bb",
			"name":"gpu1","nicoHostname":"h1","tenantId":null,"mappedServer":"server1"},
			{"machineId":"m2","status":"InUse","free":false,"hasDpu":false,"serial":null,"bmcMac":null,"name":null,"nicoHostname":null,"tenantId":"t9","mappedServer":null}]`,
		"GET /fabrics/F/nico/servers": `[{"id":1,"fabricName":"F","serverName":"server1","machineId":"m1","tenantName":"t1","instanceId":"i1",
			"interfaceIps":"{\"pf\":\"10.0.0.2\",\"vf0\":\"10.0.0.3\"}","generation":4,"message":null,"updatedAt":"2026-12-01T10:00:00.000+00:00"}]`,
	})
	ctx := context.Background()
	ms, err := r.Machines(ctx, "F")
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 2 || ms[0].MappedServer != "server1" || !ms[0].HasDpu || ms[1].MappedServer != "" || ms[1].TenantID != "t9" {
		t.Errorf("machines = %+v", ms)
	}
	ss, err := r.Servers(ctx, "F")
	if err != nil {
		t.Fatal(err)
	}
	if len(ss) != 1 || ss[0].InstanceID != "i1" || ss[0].Generation == nil || *ss[0].Generation != 4 {
		t.Fatalf("servers = %+v", ss)
	}
	ips, err := ss[0].Interfaces()
	if err != nil || ips["pf"] != "10.0.0.2" || ips["vf0"] != "10.0.0.3" {
		t.Errorf("interfaces = %v, %v", ips, err)
	}
}

func TestNicoMapServers(t *testing.T) {
	stub, r := newNicoStub(t, map[string]string{
		"PUT /fabrics/F/nico/servers":         `[{"serverName":"s1","machineId":"m1"},{"serverName":"s2","machineId":"m2"}]`,
		"PUT /fabrics/F/nico/servers/server1": `{"id":3,"serverName":"server1","machineId":"m1"}`,
	})
	ctx := context.Background()
	rows, err := r.MapServers(ctx, "F", []NicoServerMapping{{ServerName: "s1", MachineID: "m1"}, {ServerName: "s2", Serial: "SN2"}})
	if err != nil || len(rows) != 2 {
		t.Fatalf("rows = %+v, %v", rows, err)
	}
	var sent []map[string]interface{}
	if err := json.Unmarshal(stub.last(t).Body, &sent); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 2 || sent[1]["serial"] != "SN2" || sent[1]["machineId"] != nil {
		t.Errorf("bulk body = %v", sent)
	}

	row, err := r.MapServer(ctx, "F", "server1", nil, nil, ptr("AA:BB"))
	if err != nil || row.MachineID != "m1" {
		t.Fatalf("row = %+v, %v", row, err)
	}
	if got := bodyMap(t, stub.last(t).Body); len(got) != 1 || got["bmcMac"] != "AA:BB" {
		t.Errorf("single body = %v", got)
	}

	n := stub.count()
	_, err = r.MapServers(ctx, "F", nil)
	assertField(t, err, "servers")
	_, err = r.MapServers(ctx, "F", []NicoServerMapping{{ServerName: "s1", MachineID: "m1"}, {ServerName: "s1", MachineID: "m2"}})
	assertField(t, err, "servers[1].serverName")
	_, err = r.MapServers(ctx, "F", []NicoServerMapping{{ServerName: "s1"}})
	assertField(t, err, "servers[0]")
	_, err = r.MapServer(ctx, "F", "server1", nil, nil, nil)
	assertField(t, err, "machineId")
	_, err = r.MapServer(ctx, "F", "a/b", ptr("m1"), nil, nil)
	assertField(t, err, "serverName")
	if stub.count() != n {
		t.Error("an invalid call reached the server")
	}
}

func TestNicoTenantView(t *testing.T) {
	_, r := newNicoStub(t, map[string]string{
		"GET /fabrics/F/nico/tenants/t1": `{"mode":"EXTERNAL","state":"ACTIVE",
			"tenant":{"id":1,"fabricName":"F","tenantName":"t1","vpcId":"v1","status":"BOUND","vpcName":"RED","virt":"FNN","internal":false,"prefixes":"[\"10.20.64.0/24\"]","generation":12},
			"servers":[{"serverName":"server1","machineId":"m1","tenantName":"t1","instanceId":"i1"}],
			"borderLeafIntent":{"vrf":"Vrft1","l3Vni":3024500,"routeTarget":"11414:3024500","note":"..."},
			"borderSynced":true,"peerings":[{"name":"p1","peerVpc":"t2-F-north-south","nicoPeeringId":"np1"}],"warnings":[],"later":1}`,
	})
	v, err := r.Tenant(context.Background(), "F", "t1")
	if err != nil {
		t.Fatal(err)
	}
	if v.State != "ACTIVE" || v.Tenant == nil || v.Tenant.VpcID != "v1" || v.BorderLeafIntent == nil || v.BorderLeafIntent.L3Vni != 3024500 {
		t.Errorf("view = %+v", v)
	}
	if v.BorderSynced == nil || !*v.BorderSynced || len(v.Peerings) != 1 || len(v.Servers) != 1 {
		t.Errorf("Mode A fields = %+v", v)
	}
	if _, ok := v.Extra["later"]; !ok || len(v.Extra) != 1 {
		t.Errorf("Extra = %v", v.Extra)
	}
}

func TestNicoStatus(t *testing.T) {
	_, r := newNicoStub(t, map[string]string{
		"GET /fabrics/F/nico/status": `{"fabric":"F","mode":"EXTERNAL",
			"tenants":[{"tenant":"t1","state":"ACTIVE","prefixes":["10.20.64.0/24"],"vpcId":"v1","vrf":"Vrft1","l3Vni":3024500,
				"routeTarget":"11414:3024500","generation":12,"borderSynced":false,
				"servers":[{"server":"server1","machineId":"m1","nicoInstanceId":"i1","generation":3}],"peerings":[],
				"warnings":["BORDER_NOT_SYNCED: ..."]},
				{"tenant":"t2","state":"RESERVED","prefixes":[],"borderSynced":false,"servers":[],"peerings":[],"warnings":[]}],
			"servers":{"mapped":3,"allocated":1,"free":["server2","server3"]},
			"warnings":["1 tenant(s) carry warnings; see tenants[].warnings."]}`,
	})
	s, err := r.Status(context.Background(), "F")
	if err != nil {
		t.Fatal(err)
	}
	if s.Mode != NicoModeExternal || len(s.Tenants) != 2 || s.Servers.Mapped != 3 || len(s.Servers.Free) != 2 || len(s.Warnings) != 1 {
		t.Fatalf("status = %+v", s)
	}
	t1, t2 := s.Tenants[0], s.Tenants[1]
	if t1.L3Vni == nil || *t1.L3Vni != 3024500 || len(t1.Servers) != 1 || t1.Servers[0].NicoInstanceID != "i1" {
		t.Errorf("t1 = %+v", t1)
	}
	if t2.L3Vni != nil || t2.VpcID != "" || t2.State != "RESERVED" {
		t.Errorf("unbound t2 = %+v", t2)
	}
	if s.Extra != nil {
		t.Errorf("Extra = %v", s.Extra)
	}
}

func TestNicoSync(t *testing.T) {
	stub, r := newNicoStub(t, map[string]string{
		"POST /fabrics/F/nico/sync": `{"dryRun":true,"inSync":false,"plan":[
			{"method":"PUT","path":"/fabrics/F/nico/servers/server1","body":{"machineId":"m1"},"reason":"unmapped","step":1},
			{"method":"DELETE","path":"/fabrics/F/tenants/old","reason":"not in the snapshot","step":2}],
			"conflicts":["Tenant t1: L3 VNI 1 -> 2 while servers are allocated; release them first (VNI migration is not supported)."]}`,
	})
	snap := NicoSyncSnapshot{
		Tenants: []NicoSnapshotTenant{{Name: "t1", Nico: &NicoVpcBinding{VpcID: "v1", L3Vni: ptr(2), RouteTarget: "11414:2"},
			Servers: []NicoSnapshotServer{{ServerName: "server1", NicoInstanceID: "i1"}}}},
		Servers: []NicoSnapshotServer{{ServerName: "server1", MachineID: "m1"}},
	}
	plan, err := r.Sync(context.Background(), "F", snap)
	if err != nil {
		t.Fatal(err)
	}
	if !plan.DryRun || plan.InSync || len(plan.Plan) != 2 || len(plan.Conflicts) != 1 {
		t.Fatalf("plan = %+v", plan)
	}
	if p := plan.Plan[0]; p.Step != 1 || p.Method != "PUT" || string(p.Body) != `{"machineId":"m1"}` {
		t.Errorf("step 1 = %+v", p)
	}
	if p := plan.Plan[1]; p.Body != nil {
		t.Errorf("a bodiless step decoded a body: %s", p.Body)
	}
	req := stub.last(t)
	// No dryRun query: FM defaults it to true, and the gateway would
	// duplicate a query string into "true,true".
	if req.Query != "" {
		t.Errorf("query = %q, want none", req.Query)
	}
	got := bodyMap(t, req.Body)
	// A nil list stays null ("not compared"), never [] ("delete everything").
	if got["peerings"] != nil {
		t.Errorf("nil peerings must be sent as null, got %v", got["peerings"])
	}
	if _, present := got["peerings"]; !present {
		t.Errorf("peerings key missing")
	}

	// An empty, non-nil list is sent as [].
	if _, err := r.Sync(context.Background(), "F", NicoSyncSnapshot{Tenants: []NicoSnapshotTenant{}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(stub.last(t).Body), `"tenants":[]`) {
		t.Errorf("empty tenants not sent as []: %s", stub.last(t).Body)
	}

	_, err = r.Sync(context.Background(), "F", NicoSyncSnapshot{Tenants: []NicoSnapshotTenant{{}}})
	assertField(t, err, "tenants[0].name")
}
