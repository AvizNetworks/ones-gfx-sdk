package ones

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx"
)

// dot1xStub is a fake Fabric Manager for the 802.1X routes. Unlike fmStub it
// records headers (If-Match, Prefer, Accept) and the raw body, and its handler
// sees the request, so a test can answer per query (session paging).
type dot1xStub struct {
	t    *testing.T
	mu   sync.Mutex
	reqs []dot1xReq
}

type dot1xReq struct {
	Method  string
	Path    string
	Query   url.Values
	Header  http.Header
	RawBody string
	Body    map[string]interface{}
}

type dot1xHandler func(r dot1xReq) (int, string, string) // status, content type, body

func newDot1xStub(t *testing.T, handle dot1xHandler) (*dot1xStub, *Client) {
	t.Helper()
	s := &dot1xStub{t: t}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		req := dot1xReq{Method: r.Method, Path: r.URL.Path, Query: r.URL.Query(), Header: r.Header.Clone(), RawBody: string(raw)}
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &req.Body); err != nil {
				t.Errorf("%s %s: body is not a JSON object: %s", r.Method, r.URL.Path, raw)
			}
		}
		s.mu.Lock()
		s.reqs = append(s.reqs, req)
		s.mu.Unlock()
		status, ct, body := handle(req)
		if ct == "" {
			ct = "application/json"
		}
		w.Header().Set("Content-Type", ct)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	c := newTestClient(t, srv.URL, "tok")
	c.GetTransport().SetFMDirectURL(srv.URL)
	return s, c
}

func (s *dot1xStub) all() []dot1xReq {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]dot1xReq(nil), s.reqs...)
}

func (s *dot1xStub) last() dot1xReq {
	r := s.all()
	if len(r) == 0 {
		s.t.Fatal("no request was sent")
	}
	return r[len(r)-1]
}

// always answers every request with the same response.
func always(status int, body string) dot1xHandler {
	return func(dot1xReq) (int, string, string) { return status, "", body }
}

func dot1xErr(code, detail string, data string) string {
	if data == "" {
		data = "null"
	}
	return `{"status":"error","message":"` + detail + `","error":{"code":"` + code + `","detail":"` + detail + `"},"data":` + data + `}`
}

// Bodies as Dot1xController builds them.
const (
	dot1xConfigJSON = `{"radiusServer":{"address":"10.0.0.5","sharedSecretSet":true,"authPort":1812,"acctPort":1813,"vrf":"mgmt"},
		"reauthenticationInterval":60,"reauthTimeoutIgnore":true,
		"txIdentityRequest":{"enabled":true,"delay":1,"interval":1},"preAuthLldp":"both","version":7,
		"status":{"state":"applied","leavesTotal":2,"leavesApplied":2,"lastJobId":"job-1","lastAppliedAt":"2026-12-28T10:00:00Z"},
		"tenantCount":3,"dynamicTenantCount":1}`
	dot1xGetBody   = `{"status":"success","message":"802.1X configuration retrieved.","data":` + dot1xConfigJSON + `}`
	dot1xWriteBody = `{"status":"success","message":"802.1X configuration applied.","data":{"config":` + dot1xConfigJSON + `,
		"warnings":[{"code":"RADIUS_IN_MGMT_VRF","field":"radiusServer.vrf","message":"check reachability"}],
		"job":{"id":"job-2","type":"dot1x_config.apply","fabric":"F","state":"succeeded","onFailure":"STOP","disruptive":false,
		  "progress":{"total":2,"succeeded":1,"noChange":1,"failed":0,"skipped":0,"pending":0},
		  "leaves":[{"hostname":"leaf1","state":"applied","nvueRevision":"r1"},{"hostname":"leaf2","state":"no_change"}]}}}`
)

func TestDot1xRouting(t *testing.T) {
	direct := []struct{ method, path string }{
		{"GET", "fabrics/F/dot1x/config"},
		{"PUT", "fabrics/F/dot1x/config"},
		{"PATCH", "fabrics/F/dot1x/config?acknowledgeDisruption=true"},
		{"DELETE", "fabrics/F/dot1x/config"},
		{"POST", "fabrics/F/dot1x/config/sync"},
		{"GET", "fabrics/F/dot1x/config/drift"},
		{"PATCH", "fabrics/F/tenants/t1/allocation-mode"},
		{"GET", "fabrics/F/dot1x/sessions?limit=500"},
		{"GET", "fabrics/F/tenants/t1/dot1x/sessions"},
		{"POST", "fabrics/F/tenants/t1/dot1x/reauthenticate?force=true"},
		{"GET", "fabrics/F/dot1x/radius-export?format=freeradius"},
	}
	for _, d := range direct {
		if !ones_gfx.IsDirectRoute(d.method, d.path) {
			t.Errorf("%s %s should go straight to FM", d.method, d.path)
		}
	}
	// Tenant create is proxied by the gateway and must stay on it.
	if ones_gfx.IsDirectRoute("POST", "fabrics/F/tenants") {
		t.Error("POST fabrics/F/tenants must go through the gateway")
	}
}

func TestGetDot1xConfig(t *testing.T) {
	stub, c := newDot1xStub(t, always(http.StatusOK, dot1xGetBody))
	cfg, err := GetDot1xConfig(context.Background(), c, "F")
	if err != nil {
		t.Fatal(err)
	}
	want := Dot1xConfig{
		RadiusServer:             Dot1xRadiusServerView{Address: "10.0.0.5", SharedSecretSet: true, AuthPort: 1812, AcctPort: 1813, Vrf: "mgmt"},
		ReauthenticationInterval: 60,
		ReauthTimeoutIgnore:      true,
		TxIdentityRequest:        Dot1xTxIdentityView{Enabled: true, Delay: 1, Interval: 1},
		PreAuthLldp:              "both",
		Version:                  7,
		Status:                   Dot1xConfigStatus{State: Dot1xConfigStateApplied, LeavesTotal: 2, LeavesApplied: 2, LastJobID: "job-1", LastAppliedAt: "2026-12-28T10:00:00Z"},
		TenantCount:              3,
		DynamicTenantCount:       1,
	}
	if !reflect.DeepEqual(*cfg, want) {
		t.Errorf("config =\n%+v\nwant\n%+v", *cfg, want)
	}
	r := stub.last()
	// Direct route: served at FM's root, no /api/fm prefix.
	if r.Method != "GET" || r.Path != "/fabrics/F/dot1x/config" || r.RawBody != "" {
		t.Errorf("request = %+v", r)
	}
	if r.Header.Get("If-Match") != "" {
		t.Errorf("GET sent If-Match %q", r.Header.Get("If-Match"))
	}
}

func TestPutDot1xConfigCreate(t *testing.T) {
	stub, c := newDot1xStub(t, always(http.StatusCreated, dot1xWriteBody))
	res, err := PutDot1xConfig(context.Background(), c, "F", Dot1xConfigRequest{
		RadiusServer: &Dot1xRadiusServer{Address: "10.0.0.5", SharedSecret: "s3cret"},
		PreAuthLldp:  Dot1xPreAuthLldpEgress,
	}, &Dot1xWriteOptions{OnFailure: Dot1xOnFailureContinue})
	if err != nil {
		t.Fatal(err)
	}
	r := stub.last()
	if r.Method != "PUT" || r.Path != "/fabrics/F/dot1x/config" || len(r.Query) != 0 {
		t.Errorf("request = %s %s ?%v", r.Method, r.Path, r.Query)
	}
	if r.Header.Get("If-Match") != "" {
		t.Errorf("create sent If-Match %q", r.Header.Get("If-Match"))
	}
	if r.Header.Get("Prefer") != "respond-sync" {
		t.Errorf("Prefer = %q", r.Header.Get("Prefer"))
	}
	// Only what was set is sent: FM applies its defaults to the rest.
	wantBody := map[string]interface{}{
		"radiusServer": map[string]interface{}{"address": "10.0.0.5", "sharedSecret": "s3cret"},
		"preAuthLldp":  "egress",
		"onFailure":    "continue",
	}
	if !reflect.DeepEqual(r.Body, wantBody) {
		t.Errorf("body = %v\nwant %v", r.Body, wantBody)
	}
	if res.Config == nil || res.Config.Version != 7 || res.Job == nil || res.Job.ID != "job-2" {
		t.Fatalf("result = %+v", res)
	}
	if res.Job.Progress != (Dot1xJobProgress{Total: 2, Succeeded: 1, NoChange: 1}) || len(res.Job.Leaves) != 2 || res.Job.Leaves[0].NvueRevision != "r1" {
		t.Errorf("job = %+v", res.Job)
	}
	if len(res.Warnings) != 1 || res.Warnings[0].Code != "RADIUS_IN_MGMT_VRF" || res.Warnings[0].Field != "radiusServer.vrf" {
		t.Errorf("warnings = %+v", res.Warnings)
	}
}

func TestPutDot1xConfigReplaceOptions(t *testing.T) {
	stub, c := newDot1xStub(t, always(http.StatusOK, dot1xWriteBody))
	full := Dot1xConfigRequest{
		RadiusServer:             &Dot1xRadiusServer{Address: "10.0.0.6", SharedSecret: "x", AuthPort: Ptr(1645), AcctPort: Ptr(1646), Vrf: "default"},
		ReauthenticationInterval: Ptr(0),
		ReauthTimeoutIgnore:      Ptr(false),
		TxIdentityRequest:        &Dot1xTxIdentity{Enabled: Ptr(false), Delay: Ptr(5), Interval: Ptr(30)},
		PreAuthLldp:              Dot1xPreAuthLldpNone,
	}
	if _, err := PutDot1xConfig(context.Background(), c, "F", full, &Dot1xWriteOptions{Version: 7, AcknowledgeDisruption: true, DryRun: true}); err != nil {
		t.Fatal(err)
	}
	r := stub.last()
	if got := r.Header.Get("If-Match"); got != `"7"` {
		t.Errorf("If-Match = %q, want \"7\" (FM's ETag form)", got)
	}
	if r.Query.Get("acknowledgeDisruption") != "true" || r.Query.Get("dry_run") != "true" {
		t.Errorf("query = %v", r.Query)
	}
	// Zero values that were set explicitly (interval 0, false) must be sent.
	want := map[string]interface{}{
		"radiusServer":             map[string]interface{}{"address": "10.0.0.6", "sharedSecret": "x", "authPort": 1645.0, "acctPort": 1646.0, "vrf": "default"},
		"reauthenticationInterval": 0.0,
		"reauthTimeoutIgnore":      false,
		"txIdentityRequest":        map[string]interface{}{"enabled": false, "delay": 5.0, "interval": 30.0},
		"preAuthLldp":              "none",
	}
	if !reflect.DeepEqual(r.Body, want) {
		t.Errorf("body = %v\nwant %v", r.Body, want)
	}

	if _, err := PutDot1xConfig(context.Background(), c, "F", full, &Dot1xWriteOptions{AnyVersion: true, Version: 3}); err != nil {
		t.Fatal(err)
	}
	if got := stub.last().Header.Get("If-Match"); got != "*" {
		t.Errorf("AnyVersion If-Match = %q", got)
	}
}

func TestPutDot1xConfigDryRunPlan(t *testing.T) {
	body := `{"status":"success","message":"Dry run: nothing was stored and no switch was contacted.","data":{"config":` + dot1xConfigJSON + `,
		"plan":[{"hostname":"leaf1","operations":[{"method":"PATCH","path":"/system/dot1x","body":{"reauth-timeout-ignore":"enabled"}},{"method":"DELETE","path":"/x"}]}]}}`
	_, c := newDot1xStub(t, always(http.StatusOK, body))
	res, err := PutDot1xConfig(context.Background(), c, "F", Dot1xConfigRequest{RadiusServer: &Dot1xRadiusServer{Address: "a", SharedSecret: "b"}}, &Dot1xWriteOptions{DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Job != nil || len(res.Plan) != 1 || res.Plan[0].Hostname != "leaf1" || len(res.Plan[0].Operations) != 2 {
		t.Fatalf("dry run result = %+v", res)
	}
	if op := res.Plan[0].Operations[0]; op.Method != "PATCH" || op.Path != "/system/dot1x" || op.Body["reauth-timeout-ignore"] != "enabled" {
		t.Errorf("operation = %+v", op)
	}
}

func TestPatchDot1xConfig(t *testing.T) {
	stub, c := newDot1xStub(t, always(http.StatusOK, dot1xWriteBody))
	_, err := PatchDot1xConfig(context.Background(), c, "F", Dot1xConfigRequest{
		ReauthenticationInterval: Ptr(120),
	}, &Dot1xWriteOptions{Version: 7, AcknowledgeDisruption: true})
	if err != nil {
		t.Fatal(err)
	}
	r := stub.last()
	if r.Method != "PATCH" || r.Path != "/fabrics/F/dot1x/config" || r.Header.Get("If-Match") != `"7"` || r.Query.Get("acknowledgeDisruption") != "true" {
		t.Errorf("request = %s %s If-Match=%q ?%v", r.Method, r.Path, r.Header.Get("If-Match"), r.Query)
	}
	if want := map[string]interface{}{"reauthenticationInterval": 120.0}; !reflect.DeepEqual(r.Body, want) {
		t.Errorf("PATCH body = %v, want only the changed field", r.Body)
	}
}

func TestDeleteAndSyncDot1xConfig(t *testing.T) {
	removed := `{"status":"success","message":"802.1X configuration removed.","data":{"config":null,"job":{"id":"job-3","type":"dot1x_config.delete","state":"succeeded","progress":{"total":2,"succeeded":2}}}}`
	stub, c := newDot1xStub(t, always(http.StatusOK, removed))
	ctx := context.Background()

	res, err := DeleteDot1xConfig(ctx, c, "F", &Dot1xWriteOptions{Version: 9, OnFailure: Dot1xOnFailureContinue})
	if err != nil {
		t.Fatal(err)
	}
	if res.Config != nil || res.Job.Type != "dot1x_config.delete" {
		t.Errorf("result = %+v", res)
	}
	r := stub.last()
	if r.Method != "DELETE" || r.Path != "/fabrics/F/dot1x/config" || r.Header.Get("If-Match") != `"9"` {
		t.Errorf("request = %s %s If-Match=%q", r.Method, r.Path, r.Header.Get("If-Match"))
	}
	if want := map[string]interface{}{"onFailure": "continue"}; !reflect.DeepEqual(r.Body, want) {
		t.Errorf("DELETE body = %v", r.Body)
	}

	// Nothing to say: no body at all.
	if _, err := DeleteDot1xConfig(ctx, c, "F", &Dot1xWriteOptions{Version: 9}); err != nil {
		t.Fatal(err)
	}
	if r := stub.last(); r.RawBody != "" {
		t.Errorf("DELETE without options sent body %q", r.RawBody)
	}

	if _, err := SyncDot1xConfig(ctx, c, "F", ""); err != nil {
		t.Fatal(err)
	}
	r = stub.last()
	if r.Method != "POST" || r.Path != "/fabrics/F/dot1x/config/sync" || r.RawBody != "" || r.Header.Get("If-Match") != "" {
		t.Errorf("sync request = %+v", r)
	}
	if _, err := SyncDot1xConfig(ctx, c, "F", Dot1xOnFailureStop); err != nil {
		t.Fatal(err)
	}
	if want := map[string]interface{}{"onFailure": "stop"}; !reflect.DeepEqual(stub.last().Body, want) {
		t.Errorf("sync body = %v", stub.last().Body)
	}
}

func TestDot1xAsyncWrites(t *testing.T) {
	accepted := `{"status":"success","message":"802.1X configuration job accepted.","data":{"config":` + dot1xConfigJSON + `,
		"job":{"id":"job-4","type":"dot1x_config.sync","state":"queued","progress":{"total":2,"pending":2}},
		"operationId":"job-4","webhookRegistered":true}}`
	stub, c := newDot1xStub(t, always(http.StatusAccepted, accepted))
	ctx := context.Background()

	res, err := SyncDot1xConfigAsync(ctx, c, "F", "", WithWebhook("http://hook:8000/x", []string{"dot1x_config.sync"}))
	if err != nil {
		t.Fatal(err)
	}
	if res.OperationID != "job-4" || res.WebhookRegistered == nil || !*res.WebhookRegistered || res.Job.State != "queued" {
		t.Errorf("async result = %+v", res)
	}
	r := stub.last()
	if r.Header.Get("Prefer") != "respond-async" {
		t.Errorf("Prefer = %q", r.Header.Get("Prefer"))
	}
	want := map[string]interface{}{"enableWebhook": true, "webhookUrl": "http://hook:8000/x", "webhookEvents": []interface{}{"dot1x_config.sync"}}
	if !reflect.DeepEqual(r.Body, want) {
		t.Errorf("async body = %v", r.Body)
	}

	if _, err := PutDot1xConfigAsync(ctx, c, "F", Dot1xConfigRequest{RadiusServer: &Dot1xRadiusServer{Address: "a", SharedSecret: "b"}}, nil, WithIdempotencyKey("k1")); err != nil {
		t.Fatal(err)
	}
	if r := stub.last(); r.Header.Get("Idempotency-Key") != "k1" || r.Header.Get("Prefer") != "respond-async" {
		t.Errorf("PUT async headers = %v", r.Header)
	}
	if _, err := PatchDot1xConfigAsync(ctx, c, "F", Dot1xConfigRequest{PreAuthLldp: "both"}, &Dot1xWriteOptions{Version: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := DeleteDot1xConfigAsync(ctx, c, "F", &Dot1xWriteOptions{Version: 1}); err != nil {
		t.Fatal(err)
	}
	if r := stub.last(); r.Method != "DELETE" || r.Header.Get("Prefer") != "respond-async" {
		t.Errorf("DELETE async = %s Prefer=%q", r.Method, r.Header.Get("Prefer"))
	}

	// A sync write has no webhook to deliver: WithWebhook adds nothing.
	stub2, c2 := newDot1xStub(t, always(http.StatusOK, dot1xWriteBody))
	if _, err := SyncDot1xConfig(ctx, c2, "F", "", WithWebhook("http://hook", nil)); err != nil {
		t.Fatal(err)
	}
	if r := stub2.last(); r.RawBody != "" {
		t.Errorf("sync write sent webhook fields: %s", r.RawBody)
	}
}

func TestDot1xErrors(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name   string
		status int
		code   string
		call   func(c *Client) error
		check  func(t *testing.T, err error)
	}{
		{"not configured", http.StatusNotFound, "DOT1X_NOT_CONFIGURED", func(c *Client) error { _, err := GetDot1xConfig(ctx, c, "F"); return err },
			func(t *testing.T, err error) {
				var nf *NotFoundError
				if !errors.As(err, &nf) {
					t.Errorf("want *NotFoundError, got %T", err)
				}
			}},
		{"stale version", http.StatusPreconditionFailed, "PRECONDITION_FAILED", func(c *Client) error {
			_, err := PatchDot1xConfig(ctx, c, "F", Dot1xConfigRequest{PreAuthLldp: "none"}, &Dot1xWriteOptions{Version: 1})
			return err
		}, nil},
		{"no version", http.StatusPreconditionRequired, "PRECONDITION_REQUIRED", func(c *Client) error {
			_, err := DeleteDot1xConfig(ctx, c, "F", nil)
			return err
		}, nil},
		{"disruption", http.StatusConflict, "DISRUPTION_NOT_ACKNOWLEDGED", func(c *Client) error {
			_, err := PatchDot1xConfig(ctx, c, "F", Dot1xConfigRequest{ReauthenticationInterval: Ptr(5)}, &Dot1xWriteOptions{Version: 1})
			return err
		}, func(t *testing.T, err error) {
			var cf *ConflictError
			if !errors.As(err, &cf) {
				t.Errorf("want *ConflictError, got %T", err)
			}
		}},
		{"not deployed", http.StatusConflict, "FABRIC_NOT_DEPLOYED", func(c *Client) error { _, err := SyncDot1xConfig(ctx, c, "F", ""); return err }, nil},
		{"bad request", http.StatusBadRequest, "VALIDATION_FAILED", func(c *Client) error {
			_, err := ListDot1xSessions(ctx, c, "F", Dot1xSessionQuery{Hostname: "nope"})
			return err
		}, nil},
		{"switch down", http.StatusBadGateway, "SWITCH_UNREACHABLE", func(c *Client) error { _, err := GetDot1xDrift(ctx, c, "F"); return err },
			func(t *testing.T, err error) {
				var se *ServerError
				if !errors.As(err, &se) {
					t.Errorf("want *ServerError, got %T", err)
				}
			}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, c := newDot1xStub(t, always(tc.status, dot1xErr(tc.code, "nope", "")))
			err := tc.call(c)
			if err == nil {
				t.Fatal("want an error")
			}
			if got := Dot1xErrorCode(err); got != tc.code {
				t.Errorf("Dot1xErrorCode = %q, want %q (err %v)", got, tc.code, err)
			}
			if tc.check != nil {
				tc.check(t, err)
			}
		})
	}
	if Dot1xErrorCode(nil) != "" || Dot1xErrorCode(errors.New("x")) != "" {
		t.Error("Dot1xErrorCode of a non-API error should be empty")
	}
}

func TestDot1xFailedJobKeepsData(t *testing.T) {
	data := `{"config":` + dot1xConfigJSON + `,"job":{"id":"j","type":"dot1x_config.apply","state":"failed","progress":{"total":2,"failed":1},
		"leaves":[{"hostname":"leaf2","state":"failed","errorCode":"NVUE_APPLY_FAILED","message":"apply rejected"}]}}`
	_, c := newDot1xStub(t, always(http.StatusBadGateway, dot1xErr("NVUE_APPLY_FAILED", "1 of 2 leaf(s) failed.", data)))
	_, err := SyncDot1xConfig(context.Background(), c, "F", "")
	if Dot1xErrorCode(err) != "NVUE_APPLY_FAILED" {
		t.Fatalf("code = %q", Dot1xErrorCode(err))
	}
	var se *ServerError
	if !errors.As(err, &se) {
		t.Fatalf("err = %T", err)
	}
	body := se.ResponseBody.(map[string]interface{})
	leaves := body["data"].(map[string]interface{})["job"].(map[string]interface{})["leaves"].([]interface{})
	if leaves[0].(map[string]interface{})["hostname"] != "leaf2" {
		t.Errorf("job leaves not in ResponseBody: %v", body)
	}
}

func TestGetDot1xDrift(t *testing.T) {
	body := `{"status":"success","message":"Drift checked.","data":{"leaves":[
		{"hostname":"leaf1","state":"in_sync"},
		{"hostname":"leaf2","state":"drifted","differences":["reauth-period: 30 != 60"]},
		{"hostname":"leaf3","state":"unreachable","message":"timeout"}]}}`
	stub, c := newDot1xStub(t, always(http.StatusOK, body))
	d, err := GetDot1xDrift(context.Background(), c, "F")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Leaves) != 3 || d.Leaves[1].Differences[0] != "reauth-period: 30 != 60" || d.Leaves[2].Message != "timeout" {
		t.Errorf("drift = %+v", d)
	}
	if r := stub.last(); r.Method != "GET" || r.Path != "/fabrics/F/dot1x/config/drift" {
		t.Errorf("request = %s %s", r.Method, r.Path)
	}
}

func TestSetTenantAllocationMode(t *testing.T) {
	body := `{"status":"success","message":"Tenant allocation mode set.","data":{"fabricName":"F","tenantName":"t1","allocationMode":"dynamic"}}`
	stub, c := newDot1xStub(t, always(http.StatusOK, body))
	res, err := SetTenantAllocationMode(context.Background(), c, "F", "t1", TenantAllocationModeDynamic)
	if err != nil {
		t.Fatal(err)
	}
	if *res != (TenantAllocationMode{FabricName: "F", TenantName: "t1", AllocationMode: "dynamic"}) {
		t.Errorf("result = %+v", res)
	}
	r := stub.last()
	if r.Method != "PATCH" || r.Path != "/fabrics/F/tenants/t1/allocation-mode" {
		t.Errorf("request = %s %s", r.Method, r.Path)
	}
	if want := map[string]interface{}{"allocationMode": "dynamic"}; !reflect.DeepEqual(r.Body, want) {
		t.Errorf("body = %v", r.Body)
	}
}

func TestDot1xSessions(t *testing.T) {
	page := `{"status":"success","message":"802.1X sessions retrieved.","data":{"sessions":[
		{"hostname":"leaf1","interface":"swp1","serverName":"srv1","tenantName":"t1","expectedVrf":"t1-vrf","state":"bound","actualVrf":"t1-vrf",
		 "username":"srv1","macAddress":"aa:bb:cc:dd:ee:ff","authType":"eap","sessionId":"s1"}],
		"total":1,"unreachableLeaves":["leaf9"]}}`
	stub, c := newDot1xStub(t, always(http.StatusOK, page))
	ctx := context.Background()

	res, err := ListDot1xSessions(ctx, c, "F", Dot1xSessionQuery{
		TenantName: "t1", Hostname: "leaf1", ServerName: "srv1", State: Dot1xSessionStateBound,
		IncludeUnallocated: Ptr(true), Limit: 50, Cursor: "c1",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := Dot1xSession{Hostname: "leaf1", Interface: "swp1", ServerName: "srv1", TenantName: "t1", ExpectedVrf: "t1-vrf", State: "bound",
		ActualVrf: "t1-vrf", Username: "srv1", MacAddress: "aa:bb:cc:dd:ee:ff", AuthType: "eap", SessionID: "s1"}
	if len(res.Sessions) != 1 || res.Sessions[0] != want || res.Total != 1 || res.UnreachableLeaves[0] != "leaf9" || res.NextCursor != "" {
		t.Errorf("page = %+v", res)
	}
	r := stub.last()
	wantQ := url.Values{"tenantName": {"t1"}, "hostname": {"leaf1"}, "serverName": {"srv1"}, "state": {"bound"},
		"includeUnallocated": {"true"}, "limit": {"50"}, "cursor": {"c1"}}
	if r.Path != "/fabrics/F/dot1x/sessions" || !reflect.DeepEqual(r.Query, wantQ) {
		t.Errorf("request = %s ?%v", r.Path, r.Query)
	}

	if _, err := ListTenantDot1xSessions(ctx, c, "F", "t1", Dot1xSessionQuery{State: Dot1xSessionStateRejected}); err != nil {
		t.Fatal(err)
	}
	r = stub.last()
	if r.Path != "/fabrics/F/tenants/t1/dot1x/sessions" || !reflect.DeepEqual(r.Query, url.Values{"state": {"rejected"}}) {
		t.Errorf("tenant request = %s ?%v", r.Path, r.Query)
	}
}

func TestListAllDot1xSessionsPages(t *testing.T) {
	// Three pages: c0 -> c1 -> c2 -> end.
	stub, c := newDot1xStub(t, func(r dot1xReq) (int, string, string) {
		next := map[string]string{"": "c1", "c1": "c2", "c2": ""}[r.Query.Get("cursor")]
		host := "leaf-" + r.Query.Get("cursor")
		cursor := ""
		if next != "" {
			cursor = `,"nextCursor":"` + next + `"`
		}
		return http.StatusOK, "", `{"status":"success","data":{"sessions":[{"hostname":"` + host + `","interface":"swp1","state":"bound"}],
			"total":3` + cursor + `,"unreachableLeaves":["leaf9"]}}`
	})
	res, err := ListAllDot1xSessions(context.Background(), c, "F", "", Dot1xSessionQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Sessions) != 3 || res.Sessions[2].Hostname != "leaf-c2" || res.Total != 3 || len(res.UnreachableLeaves) != 1 || res.NextCursor != "" {
		t.Errorf("joined = %+v", res)
	}
	reqs := stub.all()
	if len(reqs) != 3 {
		t.Fatalf("%d requests, want 3", len(reqs))
	}
	for _, r := range reqs {
		if r.Query.Get("limit") != "500" {
			t.Errorf("page read with limit %q, want 500", r.Query.Get("limit"))
		}
	}

	// A server that hands back the same cursor must not loop forever.
	stub2, c2 := newDot1xStub(t, always(http.StatusOK, `{"status":"success","data":{"sessions":[],"total":0,"nextCursor":"same"}}`))
	if _, err := ListAllDot1xSessions(context.Background(), c2, "F", "t1", Dot1xSessionQuery{Limit: 10}); err != nil {
		t.Fatal(err)
	}
	if n := len(stub2.all()); n != 2 {
		t.Errorf("repeating cursor: %d requests, want 2", n)
	}
	if p := stub2.last().Path; p != "/fabrics/F/tenants/t1/dot1x/sessions" {
		t.Errorf("tenant paging path = %s", p)
	}
}

func TestReauthenticateDot1x(t *testing.T) {
	ok := `{"status":"success","message":"1 session(s) de-authenticated; the hosts log in again.","data":{"tenantName":"t1","deauthenticated":1,"skipped":0,"failed":0,
		"ports":[{"hostname":"leaf1","interface":"swp1","macAddress":"aa:bb:cc:dd:ee:ff","result":"deauthenticated"},{"hostname":"leaf1","interface":"swp2","result":"no_session"}]}}`
	stub, c := newDot1xStub(t, always(http.StatusOK, ok))
	ctx := context.Background()

	res, err := ReauthenticateDot1x(ctx, c, "F", "t1", []Dot1xPort{{Hostname: "leaf1", Interface: "swp1"}, {Hostname: "leaf1", Interface: "swp2"}}, true)
	if err != nil {
		t.Fatal(err)
	}
	if res.Deauthenticated != 1 || len(res.Ports) != 2 || res.Ports[1].Result != "no_session" {
		t.Errorf("result = %+v", res)
	}
	r := stub.last()
	if r.Method != "POST" || r.Path != "/fabrics/F/tenants/t1/dot1x/reauthenticate" || r.Query.Get("force") != "true" {
		t.Errorf("request = %s %s ?%v", r.Method, r.Path, r.Query)
	}
	wantBody := map[string]interface{}{"ports": []interface{}{
		map[string]interface{}{"hostname": "leaf1", "interface": "swp1"},
		map[string]interface{}{"hostname": "leaf1", "interface": "swp2"},
	}}
	if !reflect.DeepEqual(r.Body, wantBody) {
		t.Errorf("body = %v", r.Body)
	}

	// Every port: no body, no force.
	if _, err := ReauthenticateDot1x(ctx, c, "F", "t1", nil, false); err != nil {
		t.Fatal(err)
	}
	if r := stub.last(); r.RawBody != "" || len(r.Query) != 0 {
		t.Errorf("all-ports request = body %q ?%v", r.RawBody, r.Query)
	}
}

func TestGetDot1xRadiusExport(t *testing.T) {
	jsonBody := `{"status":"success","message":"RADIUS export retrieved.","data":{
		"vendor":{"name":"Nvidia","id":5703,"attribute":"Nvidia-VRF-Name","attributeId":2,"type":"string"},
		"clients":[{"hostname":"leaf1","nasIpAddress":"10.1.1.1","nasIdentifier":"leaf1"}],
		"portMappings":[{"nasIdentifier":"leaf1","nasPortId":"swp1","vrfName":"t1-vrf","tenantName":"t1","serverName":"srv1"}]}}`
	text := "# FreeRADIUS export for F\nclient leaf1 {\n  ipaddr = 10.1.1.1\n}\n"
	stub, c := newDot1xStub(t, func(r dot1xReq) (int, string, string) {
		if r.Query.Get("format") == "freeradius" {
			return http.StatusOK, "text/plain", text
		}
		return http.StatusOK, "", jsonBody
	})
	ctx := context.Background()

	exp, err := GetDot1xRadiusExport(ctx, c, "F")
	if err != nil {
		t.Fatal(err)
	}
	if exp.Vendor != (Dot1xRadiusVendor{Name: "Nvidia", ID: 5703, Attribute: "Nvidia-VRF-Name", AttributeID: 2, Type: "string"}) ||
		exp.Clients[0].NasIPAddress != "10.1.1.1" || exp.PortMappings[0].VrfName != "t1-vrf" {
		t.Errorf("export = %+v", exp)
	}
	if r := stub.last(); r.Path != "/fabrics/F/dot1x/radius-export" || len(r.Query) != 0 {
		t.Errorf("json request = %s ?%v", r.Path, r.Query)
	}

	got, err := GetDot1xRadiusExportFreeRadius(ctx, c, "F")
	if err != nil {
		t.Fatal(err)
	}
	if got != text {
		t.Errorf("freeradius text = %q", got)
	}
	r := stub.last()
	if r.Query.Get("format") != "freeradius" || !strings.Contains(r.Header.Get("Accept"), "text/plain") {
		t.Errorf("freeradius request = ?%v Accept=%q", r.Query, r.Header.Get("Accept"))
	}
}

func TestCreateTenantAllocationMode(t *testing.T) {
	created := `{"status":"success","message":"Tenant created","data":"tenant t1 created"}`
	stub, c := newDot1xStub(t, always(http.StatusOK, created))
	ctx := context.Background()

	if _, err := CreateTenant(ctx, c, "F", "t1", nil, nil, nil, WithAllocationMode(TenantAllocationModeDynamic)); err != nil {
		t.Fatal(err)
	}
	r := stub.last()
	// Tenant create stays on the gateway.
	if r.Method != "POST" || r.Path != "/api/fm/fabrics/F/tenants" {
		t.Errorf("request = %s %s", r.Method, r.Path)
	}
	if want := map[string]interface{}{"tenantName": "t1", "allocationMode": "dynamic"}; !reflect.DeepEqual(r.Body, want) {
		t.Errorf("body = %v", r.Body)
	}

	// Without the option the body is unchanged from before.
	if _, err := CreateTenant(ctx, c, "F", "t1", nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, has := stub.last().Body["allocationMode"]; has {
		t.Errorf("allocationMode sent without WithAllocationMode: %v", stub.last().Body)
	}

	stub2, c2 := newDot1xStub(t, always(http.StatusAccepted, `{"status":"accepted","operationId":"op-1"}`))
	if _, err := CreateTenantAsync(ctx, c2, "F", "t1", nil, nil, nil, WithAllocationMode(TenantAllocationModeStatic)); err != nil {
		t.Fatal(err)
	}
	if got := stub2.last().Body["allocationMode"]; got != "static" {
		t.Errorf("async create allocationMode = %v", got)
	}
}

func TestGetTenantAllocationMode(t *testing.T) {
	body := `{"status":"success","data":{"tenant":{"name":"t1","fabricName":"F","allocationMode":"dynamic"}}}`
	_, c := newDot1xStub(t, always(http.StatusOK, body))
	tn, err := GetTenant(context.Background(), c, "F", "t1")
	if err != nil {
		t.Fatal(err)
	}
	if tn.AllocationMode != "dynamic" {
		t.Errorf("AllocationMode = %q", tn.AllocationMode)
	}
}

func TestDot1xValidationRejectsBeforeAnyRequest(t *testing.T) {
	stub, c := newDot1xStub(t, always(http.StatusOK, `{}`))
	ctx := context.Background()
	good := Dot1xConfigRequest{RadiusServer: &Dot1xRadiusServer{Address: "a", SharedSecret: "b"}}
	cases := []struct {
		field string
		call  func() error
	}{
		{"fabricName", func() error { _, err := GetDot1xConfig(ctx, c, ""); return err }},
		{"fabricName", func() error { _, err := GetDot1xDrift(ctx, c, "a/b"); return err }},
		{"RadiusServer", func() error { _, err := PutDot1xConfig(ctx, c, "F", Dot1xConfigRequest{}, nil); return err }},
		{"RadiusServer", func() error {
			_, err := PutDot1xConfig(ctx, c, "F", Dot1xConfigRequest{RadiusServer: &Dot1xRadiusServer{Address: "a"}}, nil)
			return err
		}},
		{"PreAuthLldp", func() error {
			_, err := PatchDot1xConfig(ctx, c, "F", Dot1xConfigRequest{PreAuthLldp: "sideways"}, &Dot1xWriteOptions{Version: 1})
			return err
		}},
		{"OnFailure", func() error {
			_, err := PutDot1xConfig(ctx, c, "F", good, &Dot1xWriteOptions{OnFailure: "retry"})
			return err
		}},
		{"OnFailure", func() error { _, err := SyncDot1xConfig(ctx, c, "F", "STOPPED"); return err }},
		{"Version", func() error { _, err := DeleteDot1xConfig(ctx, c, "F", &Dot1xWriteOptions{Version: -1}); return err }},
		{"Dot1xWriteOptions", func() error { _, err := DeleteDot1xConfig(ctx, c, "F", &Dot1xWriteOptions{DryRun: true}); return err }},
		{"allocationMode", func() error { _, err := SetTenantAllocationMode(ctx, c, "F", "t1", "auto"); return err }},
		{"allocationMode", func() error { _, err := SetTenantAllocationMode(ctx, c, "F", "t1", ""); return err }},
		{"tenantName", func() error { _, err := SetTenantAllocationMode(ctx, c, "F", "", "static"); return err }},
		{"allocationMode", func() error {
			_, err := CreateTenant(ctx, c, "F", "t1", nil, nil, nil, WithAllocationMode("Dynamic"))
			return err
		}},
		{"Limit", func() error { _, err := ListDot1xSessions(ctx, c, "F", Dot1xSessionQuery{Limit: 501}); return err }},
		{"State", func() error { _, err := ListDot1xSessions(ctx, c, "F", Dot1xSessionQuery{State: "up"}); return err }},
		{"Dot1xSessionQuery", func() error {
			_, err := ListTenantDot1xSessions(ctx, c, "F", "t1", Dot1xSessionQuery{IncludeUnallocated: Ptr(true)})
			return err
		}},
		{"ports[1].interface", func() error {
			_, err := ReauthenticateDot1x(ctx, c, "F", "t1", []Dot1xPort{{Hostname: "l", Interface: "swp1"}, {Hostname: "l"}}, false)
			return err
		}},
		{"fabricName", func() error { _, err := GetDot1xRadiusExportFreeRadius(ctx, c, ""); return err }},
	}
	for i, tc := range cases {
		err := tc.call()
		var ve *ValidationError
		if !errors.As(err, &ve) {
			t.Errorf("case %d: want *ValidationError on %s, got %v", i, tc.field, err)
			continue
		}
		if ve.Field != tc.field {
			t.Errorf("case %d: field = %q, want %q", i, ve.Field, tc.field)
		}
	}
	if n := len(stub.all()); n != 0 {
		t.Errorf("%d request(s) reached the server", n)
	}
}

func TestDot1xNilClient(t *testing.T) {
	ctx := context.Background()
	if _, err := GetDot1xConfig(ctx, nil, "F"); !errors.Is(err, ErrNilClient) {
		t.Errorf("GetDot1xConfig(nil) = %v", err)
	}
	if _, err := GetDot1xRadiusExportFreeRadius(ctx, nil, "F"); !errors.Is(err, ErrNilClient) {
		t.Errorf("GetDot1xRadiusExportFreeRadius(nil) = %v", err)
	}
}
