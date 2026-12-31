package resources

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx"
)

// stubAuth is a no-op AuthProvider for the stub server.
type stubAuth struct{}

func (stubAuth) Apply(h map[string]string)   { h["authorization"] = "tok" }
func (stubAuth) Refresh() error              { return nil }
func (stubAuth) NeedsProactiveRefresh() bool { return false }
func (stubAuth) Close() error                { return nil }

type seenRequest struct {
	Method string
	Path   string
	Body   map[string]interface{}
}

// newGpuExtrasServer answers every request with status, contentType and body,
// and records what it saw. The transport points at <server>/api/fm/, as a
// real client does.
func newGpuExtrasServer(t *testing.T, status int, contentType, body string) (*ones_gfx.Transport, *[]seenRequest) {
	t.Helper()
	var seen []seenRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := seenRequest{Method: r.Method, Path: r.URL.Path}
		if raw, _ := io.ReadAll(r.Body); len(raw) > 0 {
			if err := json.Unmarshal(raw, &rec.Body); err != nil {
				t.Errorf("request body is not JSON: %v", err)
			}
		}
		seen = append(seen, rec)
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return ones_gfx.NewTransportWithOptions(ones_gfx.FMBaseURL(srv.URL), stubAuth{}), &seen
}

func onlyRequest(t *testing.T, seen *[]seenRequest, method, path string) seenRequest {
	t.Helper()
	if len(*seen) != 1 {
		t.Fatalf("server saw %d requests, want 1", len(*seen))
	}
	got := (*seen)[0]
	if got.Method != method || got.Path != path {
		t.Fatalf("request = %s %s, want %s %s", got.Method, got.Path, method, path)
	}
	return got
}

const gpusJSON = `[{"id":7,"gpuPort":"G0","gpuHostname":"hgx-su00-h01","gpuStatus":"Allocated",
  "gpuLeafInt":"swp1","bf3Port":null,"bf3LeafInt":null,"suId":0,"leafHostname":"leaf1",
  "leafIpAddress":"10.0.0.1","tenantName":"t1","fabricName":"Fab101","config_status":"1",
  "lastConfiguredTenant":"t1","isAnyTenantInDeletingState":true,
  "createdAt":"2026-04-18T14:03:32.632+00:00","updatedAt":null}]`

func TestGPUListAndByHost(t *testing.T) {
	ctx := context.Background()
	tr, seen := newGpuExtrasServer(t, 200, "application/json", gpusJSON)
	gpus, err := NewGPUResource(tr).List(ctx, "Fab101")
	if err != nil {
		t.Fatal(err)
	}
	onlyRequest(t, seen, "GET", "/api/fm/getAllGpusList/Fab101")
	if len(gpus) != 1 {
		t.Fatalf("got %d GPUs", len(gpus))
	}
	g := gpus[0]
	if g.ID != 7 || g.GpuHostname != "hgx-su00-h01" || g.SuID == nil || *g.SuID != 0 ||
		g.LeafIPAddress != "10.0.0.1" || g.ConfigStatus != ones_gfx.ConfigStatusPass ||
		!g.IsAnyTenantInDeletingState || g.Bf3Port != "" || !g.UpdatedAt.IsZero() {
		t.Errorf("GPU decoded wrong: %+v", g)
	}
	if _, ok := g.CreatedAt.Time(); !ok {
		t.Errorf("createdAt did not parse: %q", g.CreatedAt)
	}

	tr, seen = newGpuExtrasServer(t, 200, "application/json", gpusJSON)
	if _, err := NewGPUResource(tr).ByHost(ctx, "Fab101", "hgx-su00-h01"); err != nil {
		t.Fatal(err)
	}
	// The route puts the host first even though the method takes the fabric first.
	onlyRequest(t, seen, "GET", "/api/fm/getGpusByHost/hgx-su00-h01/Fab101")
}

func TestGPUAllocationHistory(t *testing.T) {
	ctx := context.Background()
	tr, seen := newGpuExtrasServer(t, 200, "application/json", `[{"id":1,"suNumber":0,"hostName":"hgx-su00-h01",
	  "gpusAdded":"G0,G1","gpusRemoved":null,"tenantName":"t1","fabricName":"Fab101",
	  "createdAt":"2026-04-18T14:03:32.632+00:00","updatedAt":"2026-04-18T14:03:32.632+00:00"}]`)
	h, err := NewGPUResource(tr).AllocationHistory(ctx, "Fab101", "t1")
	if err != nil {
		t.Fatal(err)
	}
	onlyRequest(t, seen, "GET", "/api/fm/fabrics/Fab101/tenants/t1/gpuAllocationHistory")
	if len(h) != 1 || h[0].GpusAdded != "G0,G1" || h[0].GpusRemoved != "" || h[0].HostName != "hgx-su00-h01" {
		t.Errorf("history decoded wrong: %+v", h)
	}

	tr, _ = newGpuExtrasServer(t, 200, "application/json", `[]`)
	h, err = NewGPUResource(tr).AllocationHistory(ctx, "Fab101", "t1")
	if err != nil || h == nil || len(h) != 0 {
		t.Errorf("empty history = %v, %v; want an empty non-nil slice", h, err)
	}
}

func TestGPUAutoAllocate(t *testing.T) {
	ctx := context.Background()
	suid := SuidMap{"0": {"hgx-su00-h01": {Gpus: []string{"G0"}}}}
	tr, seen := newGpuExtrasServer(t, 200, "application/json", `true`)
	ok, err := NewGPUResource(tr).AutoAllocate(ctx, "Fab101", "t1", 8, suid)
	if err != nil || !ok {
		t.Fatalf("AutoAllocate = %v, %v", ok, err)
	}
	req := onlyRequest(t, seen, "POST", "/api/fm/autoAllocateGpusToTenants")
	if req.Body["fabricName"] != "Fab101" || req.Body["tenantName"] != "t1" || req.Body["autoAllocationDevicesNeed"] != float64(8) {
		t.Errorf("body = %v", req.Body)
	}
	if _, has := req.Body["suid"].(map[string]interface{})["0"]; !has {
		t.Errorf("suid missing from body: %v", req.Body)
	}

	tr, _ = newGpuExtrasServer(t, 200, "application/json", `false`)
	if ok, err := NewGPUResource(tr).AutoAllocate(ctx, "Fab101", "t1", 8, suid); err != nil || ok {
		t.Errorf("FM false should come back as false, nil; got %v, %v", ok, err)
	}

	tr, _ = newGpuExtrasServer(t, 409, "application/json",
		`{"status":"error","message":"ONES gateway fabric","error":{"code":"AUTO_ALLOCATION_REQUIRES_TENANT_LIFECYCLE"}}`)
	_, err = NewGPUResource(tr).AutoAllocate(ctx, "Fab101", "t1", 8, suid)
	var ce *ones_gfx.ConflictError
	if !errors.As(err, &ce) {
		t.Errorf("gateway-fabric refusal should be a *ConflictError, got %T %v", err, err)
	}
}

func TestHostTenants(t *testing.T) {
	ctx := context.Background()

	tr, seen := newGpuExtrasServer(t, 201, "text/plain;charset=UTF-8", "Tenant created successfully.")
	msg, err := NewHostTenantsResource(tr).Add(ctx, "Fab101", "ht1", ptr("web hosts"))
	if err != nil || msg != "Tenant created successfully." {
		t.Fatalf("Add = %q, %v", msg, err)
	}
	req := onlyRequest(t, seen, "POST", "/api/fm/addHostTenantData")
	if req.Body["name"] != "ht1" || req.Body["fabricName"] != "Fab101" || req.Body["description"] != "web hosts" {
		t.Errorf("Add body = %v", req.Body)
	}

	tr, _ = newGpuExtrasServer(t, 409, "text/plain;charset=UTF-8", "Tenant with the same name already exists in this fabric.")
	_, err = NewHostTenantsResource(tr).Add(ctx, "Fab101", "ht1", nil)
	var ce *ones_gfx.ConflictError
	if !errors.As(err, &ce) || ce.Message != "Tenant with the same name already exists in this fabric." {
		t.Errorf("duplicate Add error = %T %v", err, err)
	}

	tr, seen = newGpuExtrasServer(t, 200, "text/plain;charset=UTF-8", "Tenant deleted successfully.")
	if msg, err := NewHostTenantsResource(tr).Delete(ctx, "Fab101", "ht1"); err != nil || msg != "Tenant deleted successfully." {
		t.Fatalf("Delete = %q, %v", msg, err)
	}
	onlyRequest(t, seen, "DELETE", "/api/fm/delHostTenantData/Fab101/ht1")

	tr, seen = newGpuExtrasServer(t, 200, "application/json", `[{"id":3,"description":null,"name":"ht1",
	  "hostsAllocated":0,"vniId":4003,"fabricName":"Fab101","config_status":"2",
	  "createdAt":"2026-04-18T14:03:32.632+00:00","updatedAt":null}]`)
	list, err := NewHostTenantsResource(tr).List(ctx, "Fab101")
	if err != nil {
		t.Fatal(err)
	}
	onlyRequest(t, seen, "GET", "/api/fm/getHostTenantsList/Fab101")
	if len(list) != 1 || list[0].Name != "ht1" || list[0].VniID == nil || *list[0].VniID != 4003 ||
		list[0].HostsAllocated == nil || *list[0].HostsAllocated != 0 || list[0].ConfigStatus != ones_gfx.ConfigStatusNotStarted {
		t.Errorf("host tenants decoded wrong: %+v", list)
	}

	tr, seen = newGpuExtrasServer(t, 200, "application/json", `true`)
	ok, err := NewHostTenantsResource(tr).UpdateHosts(ctx, "Fab101", "ht1", HostActionAdd, []string{"h1", "h2"})
	if err != nil || !ok {
		t.Fatalf("UpdateHosts = %v, %v", ok, err)
	}
	req = onlyRequest(t, seen, "POST", "/api/fm/updateHosts")
	if req.Body["hostAction"] != "ADD" || req.Body["tenantName"] != "ht1" || req.Body["fabricName"] != "Fab101" ||
		len(req.Body["hostnames"].([]interface{})) != 2 {
		t.Errorf("UpdateHosts body = %v", req.Body)
	}
}

// Invalid input fails before any request; the resources have no transport,
// so a request would panic.
func TestGpuExtrasValidation(t *testing.T) {
	ctx := context.Background()
	g, h := &GPUResource{}, &HostTenantsResource{}
	suid := SuidMap{"0": {"h0": {}}}

	_, err := g.List(ctx, "")
	assertField(t, err, "fabricName")
	_, err = g.ByHost(ctx, "f", "a/b")
	assertField(t, err, "hostName")
	_, err = g.AllocationHistory(ctx, "f", "")
	assertField(t, err, "tenantName")
	_, err = g.AutoAllocate(ctx, "f", "t", 0, suid)
	assertField(t, err, "autoAllocationDevicesNeed")
	_, err = g.AutoAllocate(ctx, "f", "t", 8, SuidMap{})
	assertField(t, err, "suid")
	_, err = g.AutoAllocate(ctx, "", "t", 8, suid)
	assertField(t, err, "fabricName")

	_, err = h.Add(ctx, "f", "", nil)
	assertField(t, err, "tenantName")
	_, err = h.Delete(ctx, "f", "..")
	assertField(t, err, "tenantName")
	_, err = h.List(ctx, " ")
	assertField(t, err, "fabricName")
	_, err = h.UpdateHosts(ctx, "f", "t", "ADDD", []string{"h1"})
	assertField(t, err, "hostAction")
	_, err = h.UpdateHosts(ctx, "f", "t", HostActionDelete, nil)
	assertField(t, err, "hostnames")
	_, err = h.UpdateHosts(ctx, "f", "t", HostActionDelete, []string{"h1", ""})
	assertField(t, err, "hostnames[1]")

	if a, err := ParseHostAction(" delete "); err != nil || a != HostActionDelete {
		t.Errorf("ParseHostAction = %q, %v", a, err)
	}
	if _, err := ParseHostAction("REMOVE"); err == nil {
		t.Error("ParseHostAction accepted REMOVE")
	}
}
