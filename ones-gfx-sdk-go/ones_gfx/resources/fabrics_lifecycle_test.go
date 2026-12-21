package resources

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx"
)

// fabricStubAuth is a fixed-token AuthProvider.
type fabricStubAuth struct{}

func (fabricStubAuth) Apply(h map[string]string)   { h["authorization"] = "tok" }
func (fabricStubAuth) Refresh() error              { return nil }
func (fabricStubAuth) NeedsProactiveRefresh() bool { return false }
func (fabricStubAuth) Close() error                { return nil }

type fabricStubReq struct {
	Method, Path, Prefer string
	Body                 interface{}
}

type fabricStubResp struct {
	status      int
	contentType string
	body        string
}

// fabricStub serves both the gateway (/api/fm/...) and FM-direct (/...)
// bases from one server. Responses are keyed by "METHOD /path" with the
// /api/fm prefix stripped, so a test holds whichever way a route is
// currently routed; the recorded Path keeps the prefix.
type fabricStub struct {
	mu   sync.Mutex
	reqs []fabricStubReq
}

func newFabricStub(t *testing.T, responses map[string]fabricStubResp) (*fabricStub, *ones_gfx.Transport) {
	t.Helper()
	s := &fabricStub{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := fabricStubReq{Method: r.Method, Path: r.URL.Path, Prefer: r.Header.Get("Prefer")}
		if raw, _ := io.ReadAll(r.Body); len(raw) > 0 {
			if err := json.Unmarshal(raw, &rec.Body); err != nil {
				t.Errorf("%s %s: body is not JSON: %s", r.Method, r.URL.Path, raw)
			}
		}
		s.mu.Lock()
		s.reqs = append(s.reqs, rec)
		s.mu.Unlock()
		key := r.Method + " " + strings.TrimPrefix(r.URL.Path, "/api/fm")
		resp, ok := responses[key]
		if !ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, `{"status":"error","message":"no stub for `+key+`"}`)
			return
		}
		ct := resp.contentType
		if ct == "" {
			ct = "application/json"
		}
		w.Header().Set("Content-Type", ct)
		w.WriteHeader(resp.status)
		_, _ = io.WriteString(w, resp.body)
	}))
	t.Cleanup(srv.Close)
	tr := ones_gfx.NewTransportWithOptions(ones_gfx.FMBaseURL(srv.URL), fabricStubAuth{})
	tr.SetFMDirectURL(srv.URL)
	return s, tr
}

func (s *fabricStub) last(t *testing.T) fabricStubReq {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.reqs) == 0 {
		t.Fatal("no request was sent")
	}
	return s.reqs[len(s.reqs)-1]
}

func (s *fabricStub) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.reqs)
}

func text(status int, body string) fabricStubResp {
	return fabricStubResp{status: status, contentType: "text/plain", body: body}
}

func jsonResp(status int, body string) fabricStubResp {
	return fabricStubResp{status: status, body: body}
}

// A Fabrics.java row as Jackson writes it (timestamps as epoch millis).
const fabricRow = `{"id":7,"name":"Fab101","type":"SPECTRUMX","createdAt":1766300000000,"updatedAt":1766300000000,
	"status":"Deployed","description":"lab","orchestrationStatus":"VERIFICATION_SUCCESS","validateOnlyError":null,
	"numOfSus":2,"maxNumOfSus":4,"dedicated":null,"hybrid":false,"isDPUFabric":true,"isEvpnMhFabric":false,
	"startingSubnetGpu":10,"startingSubnetCpu":"10.1.0.0/16","simulationId":null,"intent":"fab101.yaml",
	"ewTenantAware":true,"isOnesControlled":true,"isVxlanFabric":true,"deploymentType":"DEFAULT",
	"spineEvpnConfigured":true,"isimported":false,"gpuScaleMode":"SCALE_OUT_ETH","cnpq":"ucq6",
	"ufmUrl":null,"ufmUsername":null,"ufmPasswordEncrypted":null,"ufmPasswordConfigured":false,
	"gatewayWriterMode":"EXTERNAL","ewConfigManager":"ONES","nicoEnabled":false,"nsSwitchNosType":"sonic",
	"futureField":{"x":1}}`

func TestFabricLifecycleReads(t *testing.T) {
	stub, tr := newFabricStub(t, map[string]fabricStubResp{
		"GET /getAllFabrics":           jsonResp(200, "["+fabricRow+"]"),
		"GET /getFabricByName/Fab101":  jsonResp(200, fabricRow),
		"GET /getFabricByName/missing": {status: 404},
	})
	r := NewFabricsResource(tr)
	ctx := context.Background()

	all, err := r.ListAll(ctx)
	if err != nil || len(all) != 1 {
		t.Fatalf("ListAll = %v, %v", all, err)
	}
	f := all[0]
	if f.ID != 7 || f.Name != "Fab101" || f.Status != "Deployed" || f.Cnpq != "ucq6" ||
		f.OrchestrationStatus != FabricOrchestrationVerificationSuccess || f.GpuScaleMode != GpuScaleModeScaleOutEth {
		t.Errorf("fabric decoded wrong: %+v", f)
	}
	if f.NumOfSus == nil || *f.NumOfSus != 2 || f.IsDPUFabric == nil || !*f.IsDPUFabric || f.Dedicated != nil {
		t.Errorf("nullable fields decoded wrong: %+v", f)
	}
	if _, ok := f.CreatedAt.Time(); !ok {
		t.Errorf("createdAt did not parse: %q", f.CreatedAt)
	}
	if _, ok := f.Extra["futureField"]; !ok {
		t.Errorf("unmodelled key not kept in Extra: %v", f.Extra)
	}
	if _, ok := f.Extra["ufmPasswordEncrypted"]; !ok {
		t.Errorf("ufmPasswordEncrypted should stay in Extra: %v", f.Extra)
	}
	if req := stub.last(t); req.Method != "GET" || req.Path != "/api/fm/getAllFabrics" {
		t.Errorf("request = %+v", req)
	}

	one, err := r.GetByName(ctx, "Fab101")
	if err != nil || one.Name != "Fab101" {
		t.Fatalf("GetByName = %+v, %v", one, err)
	}
	if _, err := r.GetByName(ctx, "missing"); !errors.As(err, new(*ones_gfx.NotFoundError)) {
		t.Errorf("missing fabric: want NotFoundError, got %T %v", err, err)
	}
}

func TestFabricLifecycleWrites(t *testing.T) {
	stub, tr := newFabricStub(t, map[string]fabricStubResp{
		"POST /addFabricData":                  text(200, "Fabric Added"),
		"PATCH /fabrics/Fab101/editFabricData": text(200, "Fabric updated successfully"),
		"DELETE /delFabricData/Fab101":         text(200, "Fabric deleted successfully"),
		"POST /updateFabricStatus":             text(200, "Fabric Status Updated"),
	})
	r := NewFabricsResource(tr)
	ctx := context.Background()

	msg, err := r.AddData(ctx, AddFabricRequest{
		Name: "Fab101",
		FabricSettings: FabricSettings{
			Type: ptr("SPECTRUMX"), MaxNumOfSus: ptr(4), UfmPassword: ptr("secret"), Cnpq: ptr("ucq6"),
		},
	})
	if err != nil || msg != "Fabric Added" {
		t.Fatalf("AddData = %q, %v", msg, err)
	}
	req := stub.last(t)
	body := req.Body.(map[string]interface{})
	if req.Method != "POST" || req.Path != "/api/fm/addFabricData" || body["name"] != "Fab101" ||
		body["type"] != "SPECTRUMX" || body["maxNumOfSus"] != float64(4) || body["ufmPasswordEncrypted"] != "secret" {
		t.Errorf("add request = %+v", req)
	}
	if _, sent := body["description"]; sent {
		t.Errorf("nil field was sent: %v", body)
	}

	msg, err = r.EditData(ctx, "Fab101", FabricSettings{Cnpq: ptr("ucq8"), Hybrid: ptr(false)})
	if err != nil || msg != "Fabric updated successfully" {
		t.Fatalf("EditData = %q, %v", msg, err)
	}
	req = stub.last(t)
	if b := req.Body.(map[string]interface{}); req.Method != "PATCH" || len(b) != 2 || b["cnpq"] != "ucq8" || b["hybrid"] != false {
		t.Errorf("edit request = %+v", req)
	}

	if msg, err = r.DeleteData(ctx, "Fab101"); err != nil || msg != "Fabric deleted successfully" {
		t.Fatalf("DeleteData = %q, %v", msg, err)
	}
	if req = stub.last(t); req.Method != "DELETE" || req.Path != "/api/fm/delFabricData/Fab101" || req.Body != nil {
		t.Errorf("delete request = %+v", req)
	}

	msg, err = r.UpdateStatus(ctx, FabricStatusUpdate{Name: "Fab101", Status: "Deployed", Intent: ptr("fab101.yaml")})
	if err != nil || msg != "Fabric Status Updated" {
		t.Fatalf("UpdateStatus = %q, %v", msg, err)
	}
	if b := stub.last(t).Body.(map[string]interface{}); b["name"] != "Fab101" || b["status"] != "Deployed" || b["intent"] != "fab101.yaml" {
		t.Errorf("status body = %v", b)
	}
}

func TestFabricLifecycleAddConflict(t *testing.T) {
	_, tr := newFabricStub(t, map[string]fabricStubResp{
		"POST /addFabricData": jsonResp(409, `{"status":"error","message":"Fabric 'F' already exists","error":{"code":"FABRIC_ALREADY_EXISTS"}}`),
	})
	_, err := NewFabricsResource(tr).AddData(context.Background(), AddFabricRequest{Name: "F"})
	if !errors.As(err, new(*ones_gfx.ConflictError)) {
		t.Errorf("want ConflictError, got %T %v", err, err)
	}
}

func TestFabricLifecycleValidation(t *testing.T) {
	stub, tr := newFabricStub(t, nil)
	r := NewFabricsResource(tr)
	sims := NewFabricSimsResource(tr)
	ctx := context.Background()

	_, err := r.GetByName(ctx, "a/b")
	assertField(t, err, "name")
	_, err = r.AddData(ctx, AddFabricRequest{})
	assertField(t, err, "name")
	_, err = r.AddData(ctx, AddFabricRequest{Name: "F", FabricSettings: FabricSettings{GpuScaleMode: ptr("SCALE_SIDEWAYS")}})
	assertField(t, err, "gpuScaleMode")
	_, err = r.EditData(ctx, "F", FabricSettings{NsSwitchNosType: ptr("SONIC")})
	assertField(t, err, "nsSwitchNosType")
	_, err = r.EditData(ctx, "F", FabricSettings{MaxNumOfSus: ptr(-1)})
	assertField(t, err, "maxNumOfSus")
	_, err = r.EditData(ctx, "", FabricSettings{})
	assertField(t, err, "fabricName")
	_, err = r.DeleteData(ctx, "..")
	assertField(t, err, "name")
	_, err = r.UpdateStatus(ctx, FabricStatusUpdate{Name: "F"})
	assertField(t, err, "status")
	_, err = r.UpdateStatus(ctx, FabricStatusUpdate{Name: "F", Status: "Deployed", DeploymentType: ptr("GREENFIELD")})
	assertField(t, err, "deploymentType")
	_, err = r.TopologyAudit(ctx, "a?b")
	assertField(t, err, "fabricName")
	_, err = r.CheckTopology(ctx, " ")
	assertField(t, err, "fabricName")
	_, err = sims.Add(ctx, AddFabricSimRequest{})
	assertField(t, err, "fabricName")
	_, err = sims.UpdateStatus(ctx, "F", "")
	assertField(t, err, "status")
	_, err = sims.GetByName(ctx, "a#b")
	assertField(t, err, "name")

	if n := stub.count(); n != 0 {
		t.Errorf("validation failures sent %d request(s)", n)
	}
}

func TestFabricSims(t *testing.T) {
	const sim = `{"id":3,"fabricName":"Fab101","simulationId":"sim-9","username":"u","token":"t","orgUuid":"o",
		"status":"RUNNING","uiLink":"https://air/x","createdAt":"2026-12-01T10:00:00.000+00:00"}`
	stub, tr := newFabricStub(t, map[string]fabricStubResp{
		"POST /addFabricSim":              text(200, "Fabric Simulation Added"),
		"GET /getAllFabricSims":           jsonResp(200, "["+sim+"]"),
		"GET /getFabricSimByName/Fab101":  jsonResp(200, sim),
		"DELETE /delFabricSim/Fab101":     text(200, "Fabric simulation deleted successfully"),
		"POST /updateFabricSimStatus":     text(200, "Fabric Simulation Status Updated"),
		"GET /getFabricSimByName/no-such": {status: 404},
	})
	r := NewFabricSimsResource(tr)
	ctx := context.Background()

	if msg, err := r.Add(ctx, AddFabricSimRequest{FabricName: "Fab101", SimulationID: ptr("sim-9")}); err != nil || msg != "Fabric Simulation Added" {
		t.Fatalf("Add = %q, %v", msg, err)
	}
	if b := stub.last(t).Body.(map[string]interface{}); b["fabricName"] != "Fab101" || b["simulationId"] != "sim-9" || len(b) != 2 {
		t.Errorf("add body = %v", b)
	}

	list, err := r.List(ctx)
	if err != nil || len(list) != 1 || list[0].SimulationID != "sim-9" || list[0].UILink != "https://air/x" || list[0].ID != 3 {
		t.Fatalf("List = %+v, %v", list, err)
	}
	if _, ok := list[0].CreatedAt.Time(); !ok {
		t.Errorf("createdAt did not parse: %q", list[0].CreatedAt)
	}
	if one, err := r.GetByName(ctx, "Fab101"); err != nil || one.Status != "RUNNING" {
		t.Fatalf("GetByName = %+v, %v", one, err)
	}
	if _, err := r.GetByName(ctx, "no-such"); !errors.As(err, new(*ones_gfx.NotFoundError)) {
		t.Errorf("want NotFoundError, got %T %v", err, err)
	}
	if msg, err := r.Delete(ctx, "Fab101"); err != nil || !strings.Contains(msg, "deleted") {
		t.Fatalf("Delete = %q, %v", msg, err)
	}
	if msg, err := r.UpdateStatus(ctx, "Fab101", "STOPPED"); err != nil || msg != "Fabric Simulation Status Updated" {
		t.Fatalf("UpdateStatus = %q, %v", msg, err)
	}
	if b := stub.last(t).Body.(map[string]interface{}); b["name"] != "Fab101" || b["status"] != "STOPPED" {
		t.Errorf("status body = %v", b)
	}
}

func TestTopologyAuditAndCheck(t *testing.T) {
	stub, tr := newFabricStub(t, map[string]fabricStubResp{
		"POST /fabrics/Fab101/topology-audit": jsonResp(202,
			`{"status":"success","message":"Topology audit accepted.","data":{"operationId":"op-1","status":"PENDING"}}`),
		"POST /fabrics/Fab101/checkTopology": jsonResp(200, `{"success":true,"valid":false,"links":[
			{"device":"leaf1","localInterface":"Ethernet0","remoteDevice":"spine1","remoteInterface":"Ethernet4",
			 "observedRemoteDevice":"spine2","observedRemoteInterface":"Ethernet4","status":"FAIL","message":"mismatch"}]}`),
		"POST /fabrics/Busy/checkTopology": jsonResp(409, `{"success":false,"error":"CHECK_IN_PROGRESS","message":"in progress"}`),
	})
	r := NewFabricsResource(tr)
	ctx := context.Background()

	op, err := r.TopologyAudit(ctx, "Fab101")
	if err != nil || op.OperationID != "op-1" || op.Status != "PENDING" {
		t.Fatalf("TopologyAudit = %+v, %v", op, err)
	}
	if req := stub.last(t); req.Method != "POST" || req.Prefer != "respond-async" || req.Body != nil {
		t.Errorf("audit request = %+v", req)
	}

	res, err := r.CheckTopology(ctx, "Fab101")
	if err != nil || !res.Success || res.Valid || len(res.Links) != 1 {
		t.Fatalf("CheckTopology = %+v, %v", res, err)
	}
	if l := res.Links[0]; l.Device != "leaf1" || l.ObservedRemoteDevice != "spine2" || l.Status != "FAIL" {
		t.Errorf("link = %+v", l)
	}
	if req := stub.last(t); !strings.HasSuffix(req.Path, "/fabrics/Fab101/checkTopology") {
		t.Errorf("check request = %+v", req)
	}
	if _, err := r.CheckTopology(ctx, "Busy"); !errors.As(err, new(*ones_gfx.ConflictError)) {
		t.Errorf("want ConflictError, got %T %v", err, err)
	}
}

func TestNetOpsFabric(t *testing.T) {
	stub, tr := newFabricStub(t, map[string]fabricStubResp{
		"POST /netopsfabric/Fab101": jsonResp(200, `{"success":true,"message":"done","devices":[
			{"ipAddress":"10.0.0.1","nos":"sonic","success":true,"refused":false,"message":"ok"}]}`),
		"POST /netopsfabric/Partial": jsonResp(502, `{"success":false,"message":"1 of 2 switches failed","devices":[
			{"ipAddress":"10.0.0.1","nos":"sonic","success":true,"refused":false,"message":"ok"},
			{"ipAddress":"10.0.0.2","nos":null,"success":false,"refused":false,"message":"ssh timeout"}]}`),
		"POST /netopsfabric/Refused": jsonResp(422, `{"success":false,"message":"refused","devices":[
			{"ipAddress":"10.0.0.1","success":false,"refused":true,"message":"VLAN in use"}]}`),
	})
	r := NewFabricsResource(tr)
	ctx := context.Background()

	res, err := r.NetOpsFabric(ctx, "Fab101", NewNetOpsVlanRequest(100, "create"))
	if err != nil || !res.Success || len(res.Devices) != 1 || res.Devices[0].Nos != "sonic" {
		t.Fatalf("NetOpsFabric = %+v, %v", res, err)
	}
	req := stub.last(t)
	b := req.Body.(map[string]interface{})
	params := b["params"].(map[string]interface{})
	if req.Path != "/api/fm/netopsfabric/Fab101" || b["action"] != "vlan" || params["vlanId"] != float64(100) || params["operation"] != "create" {
		t.Errorf("netops request = %+v", req)
	}

	res, err = r.NetOpsFabric(ctx, "Partial", NewNetOpsPortChangeRequest([]string{"Ethernet0", "Ethernet4"}, "down"))
	if !errors.As(err, new(*ones_gfx.ServerError)) {
		t.Fatalf("want ServerError, got %T %v", err, err)
	}
	if res == nil || res.Success || len(res.Devices) != 2 || res.Devices[1].Message != "ssh timeout" {
		t.Errorf("verdict not recovered from 502: %+v", res)
	}
	if p := stub.last(t).Body.(map[string]interface{})["params"].(map[string]interface{}); p["portList"] != "Ethernet0,Ethernet4" {
		t.Errorf("portList = %v", p["portList"])
	}

	res, err = r.NetOpsFabric(ctx, "Refused", NewNetOpsVlanMemberRequest(100, []string{"1"}, "add", "trunk"))
	if err == nil || res == nil || !res.Devices[0].Refused {
		t.Errorf("422: res=%+v err=%v", res, err)
	}
}

func TestNetOpsRequestValidate(t *testing.T) {
	ok := []NetOpsRequest{
		NewNetOpsVlanRequest(1, "create"),
		NewNetOpsVlanRequest(4094, "DELETE"),
		{Action: "vlan", Params: map[string]interface{}{"vlanId": "200", "operation": "create"}},
		NewNetOpsPortChangeRequest([]string{"Ethernet0"}, "up"),
		NewNetOpsVlanMemberRequest(10, []string{"1", "2"}, "remove", "access"),
		NewNetOpsVlanMemberRequest(10, nil, "set", "trunk"), // set with no ports empties the VLAN
	}
	for _, q := range ok {
		if err := q.Validate(); err != nil {
			t.Errorf("%+v rejected: %v", q, err)
		}
	}
	bad := []struct {
		q     NetOpsRequest
		field string
	}{
		{NetOpsRequest{Action: "reboot"}, "action"},
		{NetOpsRequest{Action: "vlan", Params: map[string]interface{}{"operation": "create"}}, "params.vlanId"},
		{NewNetOpsVlanRequest(0, "create"), "params.vlanId"},
		{NewNetOpsVlanRequest(4095, "create"), "params.vlanId"},
		{NewNetOpsVlanRequest(10, "modify"), "params.operation"},
		{NewNetOpsPortChangeRequest(nil, "up"), "params.portList"},
		{NewNetOpsPortChangeRequest([]string{"Ethernet0"}, "flap"), "params.state"},
		{NewNetOpsVlanMemberRequest(10, nil, "add", "trunk"), "params.memberPorts"},
		{NewNetOpsVlanMemberRequest(10, []string{"1"}, "add", "hybrid"), "params.taggingMode"},
	}
	for _, tc := range bad {
		assertField(t, tc.q.Validate(), tc.field)
	}
}
