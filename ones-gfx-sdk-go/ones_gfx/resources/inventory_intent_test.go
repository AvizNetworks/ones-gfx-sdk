package resources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx"
)

// invIntentAuth is a no-op AuthProvider for wire tests.
type invIntentAuth struct{}

func (invIntentAuth) Apply(h map[string]string)   { h["authorization"] = "tok" }
func (invIntentAuth) Refresh() error              { return nil }
func (invIntentAuth) NeedsProactiveRefresh() bool { return false }
func (invIntentAuth) Close() error                { return nil }

// invIntentReq is what the stub server saw.
type invIntentReq struct {
	Method, Path, Query, ContentType string
	Body                             []byte
	Form                             map[string]string
	Files                            map[string]string // field -> filename
	FileBody                         string
}

// invIntentServer answers every request with status/body and records it.
func invIntentServer(t *testing.T, status int, contentType, body string) (*ones_gfx.Transport, *invIntentReq) {
	t.Helper()
	seen := &invIntentReq{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen.Method, seen.Path, seen.Query = r.Method, r.URL.Path, r.URL.RawQuery
		seen.ContentType = r.Header.Get("Content-Type")
		if strings.HasPrefix(seen.ContentType, "multipart/") {
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Errorf("ParseMultipartForm: %v", err)
			}
			seen.Form, seen.Files = map[string]string{}, map[string]string{}
			for k, v := range r.MultipartForm.Value {
				seen.Form[k] = v[0]
			}
			for k, v := range r.MultipartForm.File {
				seen.Files[k] = v[0].Filename
				f, _ := v[0].Open()
				b, _ := io.ReadAll(f)
				f.Close()
				seen.FileBody = string(b)
			}
		} else {
			seen.Body, _ = io.ReadAll(r.Body)
		}
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	tr := ones_gfx.NewTransportWithOptions(srv.URL+"/api/fm/", invIntentAuth{})
	tr.SetFMDirectURL("") // keep every call on the gateway path for these tests
	return tr, seen
}

func TestInventoryReads(t *testing.T) {
	ctx := context.Background()
	body := `[{"id":7,"ipAddress":"10.0.0.1","username":"admin","hostname":"leaf1","deviceType":"switch",
		"deviceRole":"leaf","fabricName":"f1","executeConfig":"no","createdAt":1700000000000}]`
	tr, seen := invIntentServer(t, 200, "application/json", body)
	inv := NewInventoryResource(tr)

	recs, err := inv.ByFabric(ctx, "f1")
	if err != nil {
		t.Fatal(err)
	}
	if seen.Method != "GET" || seen.Path != "/api/fm/getInventoryByFabricName/f1" {
		t.Errorf("request = %s %s", seen.Method, seen.Path)
	}
	if len(recs) != 1 || recs[0].Hostname != "leaf1" || *recs[0].ID != 7 || recs[0].ExecuteConfig != InventoryExecuteConfigNo ||
		recs[0].CreatedAt != "1700000000000" {
		t.Errorf("decoded %+v", recs)
	}

	if _, err := inv.All(ctx); err != nil || seen.Path != "/api/fm/getAllInventory" {
		t.Errorf("All: %v %s", err, seen.Path)
	}
	assertField(t, func() error { _, err := inv.ByFabric(ctx, "a/b"); return err }(), "fabricName")
}

func TestInventoryEmptyBodyIsEmptyList(t *testing.T) {
	tr, _ := invIntentServer(t, 200, "", "")
	got, err := NewInventoryResource(tr).Summary(context.Background())
	if err != nil || got == nil || len(got) != 0 {
		t.Errorf("Summary = %#v, %v; want empty non-nil slice", got, err)
	}
}

func TestInventoryCredentialsRedacted(t *testing.T) {
	r := InventoryRecord{Hostname: "leaf1", Password: "s3cret"}
	u := InventoryUpdate{Hostname: "leaf1", Password: "s3cret"}
	for _, s := range []string{r.String(), fmt.Sprintf("%v", r), fmt.Sprintf("%+v", u), fmt.Sprint(u)} {
		if strings.Contains(s, "s3cret") {
			t.Errorf("password leaked: %s", s)
		}
		if !strings.Contains(s, "<redacted>") {
			t.Errorf("expected redaction marker: %s", s)
		}
	}
}

func TestInventoryAddSendsList(t *testing.T) {
	tr, seen := invIntentServer(t, 200, "text/plain", "Inventory Added")
	msg, err := NewInventoryResource(tr).Add(context.Background(), []InventoryRecord{
		{FabricName: "f1", Hostname: "leaf1", IPAddress: "10.0.0.1", Username: "admin", Password: "pw"},
	})
	if err != nil || msg != "Inventory Added" {
		t.Fatalf("Add = %q, %v", msg, err)
	}
	var sent []map[string]any
	if err := json.Unmarshal(seen.Body, &sent); err != nil {
		t.Fatal(err)
	}
	if seen.Method != "POST" || seen.Path != "/api/fm/addInventoryData" || sent[0]["password"] != "pw" || sent[0]["fabricName"] != "f1" {
		t.Errorf("sent %s %s %v", seen.Method, seen.Path, sent)
	}
	if _, ok := sent[0]["id"]; ok {
		t.Error("unset id should be omitted")
	}
}

func TestInventoryEditFillsFabricAndKeepsInput(t *testing.T) {
	tr, seen := invIntentServer(t, 200, "text/plain", "Inventory updated successfully")
	in := []InventoryRecord{{Hostname: "leaf1"}, {Hostname: "leaf2", FabricName: "f1"}}
	if _, err := NewInventoryResource(tr).Edit(context.Background(), "f1", in); err != nil {
		t.Fatal(err)
	}
	if seen.Method != "PATCH" || seen.Path != "/api/fm/fabrics/f1/editInventoryData" {
		t.Errorf("request = %s %s", seen.Method, seen.Path)
	}
	var sent []InventoryRecord
	_ = json.Unmarshal(seen.Body, &sent)
	if sent[0].FabricName != "f1" || sent[1].FabricName != "f1" {
		t.Errorf("fabricName not filled: %+v", sent)
	}
	if in[0].FabricName != "" {
		t.Error("Edit modified the caller's slice")
	}
}

func TestInventoryValidation(t *testing.T) {
	ctx := context.Background()
	inv := NewInventoryResource(nil) // validation fails before the transport is used
	call := func(f func() (string, error)) error { _, err := f(); return err }

	assertField(t, call(func() (string, error) { return inv.Add(ctx, nil) }), "records")
	assertField(t, call(func() (string, error) { return inv.Add(ctx, []InventoryRecord{{FabricName: "f"}}) }), "records[0].hostname")
	assertField(t, call(func() (string, error) { return inv.Add(ctx, []InventoryRecord{{Hostname: "h"}}) }), "records[0].fabricName")
	assertField(t, call(func() (string, error) {
		return inv.Edit(ctx, "f1", []InventoryRecord{{Hostname: "h", FabricName: "f2"}})
	}), "records[0].fabricName")
	assertField(t, call(func() (string, error) { return inv.Edit(ctx, "", []InventoryRecord{{Hostname: "h"}}) }), "fabricName")

	assertField(t, call(func() (string, error) { return inv.Update(ctx, nil) }), "updates")
	assertField(t, call(func() (string, error) {
		return inv.Update(ctx, []InventoryUpdate{{FabricName: "f", Hostname: "h", IPAddress: "1.1.1.1", Username: "u"}})
	}), "updates[0].password")
	if err := inventoryUpdates([]InventoryUpdate{{FabricName: "f", Hostname: "h", Configure: "NO"}}); err != nil {
		t.Errorf("configure=no should not need address or credentials: %v", err)
	}

	_, err := inv.DevicesByLayer(ctx, "core")
	assertField(t, err, "layer")
}

func TestDevicesByLayerQuery(t *testing.T) {
	tr, seen := invIntentServer(t, 200, "application/json", `["10.0.0.1","10.0.0.2"]`)
	ips, err := NewInventoryResource(tr).DevicesByLayer(context.Background(), "Spine")
	if err != nil || len(ips) != 2 {
		t.Fatalf("DevicesByLayer = %v, %v", ips, err)
	}
	if seen.Path != "/api/fm/getDevicesByLayer" || seen.Query != "layer=spine" {
		t.Errorf("request = %s?%s", seen.Path, seen.Query)
	}
}

func TestHostsDecode(t *testing.T) {
	tr, seen := invIntentServer(t, 200, "application/json",
		`[{"id":1,"hostname":"h0","hostStatus":"UP","tenantName":"t1","fabricName":"f1","config_status":"SUCCESS"}]`)
	hosts, err := NewInventoryResource(tr).Hosts(context.Background(), "f1")
	if err != nil || len(hosts) != 1 || hosts[0].ConfigStatus != "SUCCESS" || hosts[0].TenantName != "t1" {
		t.Fatalf("Hosts = %+v, %v", hosts, err)
	}
	if seen.Path != "/api/fm/getHostsList/f1" {
		t.Errorf("path = %s", seen.Path)
	}
}

func TestOperationWebhookStatus(t *testing.T) {
	tr, seen := invIntentServer(t, 200, "application/json", `{"operationId":"op1","deliveryStatus":"FAILED","totalAttempts":2,
		"lastStatusCode":500,"lastAttemptedAt":"2026-12-01T10:00:00Z","attempts":[
		{"attemptNumber":2,"status":"FAILED","statusCode":500,"attemptedAt":"2026-12-01T10:00:00Z"},
		{"attemptNumber":1,"status":"FAILED","errorMessage":"connection refused"}]}`)
	st, err := NewOperationsResource(tr).WebhookStatus(context.Background(), "op1")
	if err != nil {
		t.Fatal(err)
	}
	if seen.Path != "/api/fm/operations/op1/webhook-status" {
		t.Errorf("path = %s", seen.Path)
	}
	if st.Delivered() || st.TotalAttempts != 2 || *st.LastStatusCode != 500 || len(st.Attempts) != 2 ||
		st.Attempts[1].StatusCode != nil || st.Attempts[1].ErrorMessage != "connection refused" {
		t.Errorf("decoded %+v", st)
	}

	_, err = NewOperationsResource(nil).WebhookStatus(context.Background(), "")
	assertField(t, err, "operationId")
}

func TestOperationWebhookStatusNotFound(t *testing.T) {
	tr, _ := invIntentServer(t, 404, "", "")
	_, err := NewOperationsResource(tr).WebhookStatus(context.Background(), "nope")
	var nf *ones_gfx.NotFoundError
	if !errors.As(err, &nf) {
		t.Errorf("want NotFoundError, got %T %v", err, err)
	}
}

func TestDay1ConfigStatusSplitsSummary(t *testing.T) {
	tr, seen := invIntentServer(t, 200, "application/json", `[
		{"hostname":"leaf1","ip":"10.0.0.1","config_status":"1","verification_status":"1","config_logs":"",
		 "verification_logs":"","last_orchestrated":1700000000000,"last_backup":"Not Backed Up Yet"},
		{"hostname":"bmc1","ip":null,"device_role":"oob","deviceRole":"oob","config_status":"Skipped",
		 "verification_status":"Skipped","last_orchestrated":"Not Orchestrated"},
		{"isorchestrationover":true,"fabricName":"f1"}]`)
	st, err := NewIntentResource(tr).Day1ConfigStatus(context.Background(), "intent.yaml_20261221101010")
	if err != nil {
		t.Fatal(err)
	}
	if seen.Path != "/api/fm/getDay1ConfigStatus" || seen.Query != "intentName=intent.yaml_20261221101010" {
		t.Errorf("request = %s?%s", seen.Path, seen.Query)
	}
	if !st.OrchestrationOver || st.FabricName != "f1" || len(st.Devices) != 2 {
		t.Fatalf("decoded %+v", st)
	}
	if st.Devices[1].IP != "" || st.Devices[1].DeviceRole != "oob" || st.Devices[1].Extra["device_role"] == nil ||
		st.Devices[1].LastOrchestrated != "Not Orchestrated" {
		t.Errorf("row 1 = %+v", st.Devices[1])
	}
}

func TestDay1ConfigStatusPending(t *testing.T) {
	tr, _ := invIntentServer(t, 200, "application/json", `[{"isorchestrationover":false}]`)
	st, err := NewIntentResource(tr).Day1ConfigStatus(context.Background(), "x")
	if err != nil || st.OrchestrationOver || st.Devices == nil || len(st.Devices) != 0 {
		t.Errorf("Day1ConfigStatus = %+v, %v", st, err)
	}
}

func TestIntentValidationAndDerivationLogs(t *testing.T) {
	ctx := context.Background()
	tr, seen := invIntentServer(t, 200, "application/json", `[{"status":false,"logs":"leaf count mismatch"}]`)
	v, err := NewIntentResource(tr).Validation(ctx, "i1")
	if err != nil || v.Status || v.Logs != "leaf count mismatch" || seen.Query != "intentName=i1" {
		t.Errorf("Validation = %+v, %v (%s)", v, err, seen.Query)
	}

	tr, seen = invIntentServer(t, 200, "application/json", `[{"ip":"10.0.0.1","orchestrated_config":"cfg","derieved_config":"why"}]`)
	logs, err := NewIntentResource(tr).DerivationLogs(ctx, "10.0.0.1")
	if err != nil || len(logs) != 1 || logs[0].DerivedConfig != "why" || seen.Query != "device=10.0.0.1" {
		t.Errorf("DerivationLogs = %+v, %v (%s)", logs, err, seen.Query)
	}

	_, err = NewIntentResource(nil).Validation(ctx, " ")
	assertField(t, err, "intentName")
	_, err = NewIntentResource(nil).DerivationLogs(ctx, "")
	assertField(t, err, "device")
	_, err = NewIntentResource(nil).UploadUIObject(ctx, Intent{})
	assertField(t, err, "name")
}

func TestIntentPlainTextReplies(t *testing.T) {
	ctx := context.Background()
	tr, seen := invIntentServer(t, 200, "text/plain;charset=UTF-8", "intent.yaml_20261221101010")
	name, err := NewIntentResource(tr).LastOrchestratedName(ctx)
	if err != nil || name != "intent.yaml_20261221101010" || seen.Path != "/api/fm/getLastOrchestratedIntentName" {
		t.Errorf("LastOrchestratedName = %q, %v (%s)", name, err, seen.Path)
	}
	tr, _ = invIntentServer(t, 200, "text/plain", "uploadStatus")
	if s, err := NewIntentResource(tr).UploadStatus(ctx); err != nil || s != "uploadStatus" {
		t.Errorf("UploadStatus = %q, %v", s, err)
	}
}

func TestIntentRoundTripKeepsExtra(t *testing.T) {
	in := `{"id":3,"name":"i1","fabricId":9,"spineCount":2,"mtu":"9216","isBGP_U":true,"ND_RA":1,
		"devices":[{"hostname":"leaf1","devicefacts":{"ipAddress":"10.0.0.1"}}],"QoS":{"x":1}}`
	tr, seen := invIntentServer(t, 200, "application/json", in)
	r := NewIntentResource(tr)
	got, err := r.UIObject(context.Background(), ptr("i1"))
	if err != nil {
		t.Fatal(err)
	}
	if seen.Query != "name=i1" || got.Name != "i1" || *got.FabricID != 9 || *got.SpineCount != 2 || len(got.Devices) != 1 {
		t.Fatalf("decoded %+v (%s)", got, seen.Query)
	}
	if string(got.Extra["isBGP_U"]) != "true" || got.Extra["QoS"] == nil {
		t.Errorf("Extra = %v", got.Extra)
	}

	out, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var a, b map[string]any
	_ = json.Unmarshal([]byte(in), &a)
	_ = json.Unmarshal(out, &b)
	if fmt.Sprint(a) != fmt.Sprint(b) {
		t.Errorf("round trip changed the object:\n in  %v\n out %v", a, b)
	}

	if _, err := r.UIObject(context.Background(), nil); err != nil || seen.Query != "" {
		t.Errorf("UIObject(nil) query = %q, %v", seen.Query, err)
	}
}

func TestUploadDay1ConfigMultipart(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "intent.yaml")
	if err := os.WriteFile(file, []byte("fabric: f1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// FM sends the name as text/plain; see the report on CallMultipart's
	// plain-text handling. A JSON string body exercises the request shape.
	tr, seen := invIntentServer(t, 200, "application/json", `"intent.yaml_20261221101010"`)
	name, err := NewIntentResource(tr).UploadDay1Config(context.Background(), file, ptr(true))
	if err != nil || name != "intent.yaml_20261221101010" {
		t.Fatalf("UploadDay1Config = %q, %v", name, err)
	}
	if seen.Method != "POST" || seen.Path != "/api/fm/uploadDay1Config" || seen.Files["file"] != "intent.yaml" ||
		seen.FileBody != "fabric: f1\n" || seen.Form["validateOnly"] != "true" {
		t.Errorf("request = %+v", seen)
	}

	_, err = NewIntentResource(nil).UploadDay1Config(context.Background(), "", nil)
	assertField(t, err, "file")
}
