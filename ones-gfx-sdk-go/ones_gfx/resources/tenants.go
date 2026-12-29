package resources

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx"
)

// TenantsResource covers the tenant CRUD, GPU allocation and auto-allocation
// endpoints under /api/fm.
type TenantsResource struct {
	transport *ones_gfx.Transport
}

// NewTenantsResource constructs a TenantsResource.
func NewTenantsResource(transport *ones_gfx.Transport) *TenantsResource {
	return &TenantsResource{transport: transport}
}

// DeviceGpus mirrors Java AutoAllocateGpuRequest.DeviceGpus: the inner value
// of a suid map. It carries a single `gpus` list; a bare JSON array in its
// place fails to deserialize server-side.
type DeviceGpus struct {
	Gpus []string `json:"gpus"`
}

// SuidMap mirrors the Java GpuStatusUpdate.suid / AutoAllocateGpuRequest.suid:
// server index (as string; Jackson coerces to Integer) → hostname → DeviceGpus.
type SuidMap = map[string]map[string]DeviceGpus

// GpuServerInfo is one entry of the UpdateTenant.servers list
// (Helper/GpuServerInfo.java). Shared nil keeps the existing sharing mode.
type GpuServerInfo struct {
	ServerName string `json:"serverName"`
	Shared     *bool  `json:"shared,omitempty"`
}

// ConfigScope discriminates whole-server vs per-GPU configuration
// (GpuStatusUpdate.ConfigScope).
type ConfigScope string

const (
	ConfigScopeWholeServer   ConfigScope = "WHOLE_SERVER"
	ConfigScopeParticularGPU ConfigScope = "PARTICULAR_GPU"
)

// Valid reports whether s is WHOLE_SERVER or PARTICULAR_GPU.
func (s ConfigScope) Valid() bool {
	return s == ConfigScopeWholeServer || s == ConfigScopeParticularGPU
}

// String returns the wire value.
func (s ConfigScope) String() string { return string(s) }

// ParseConfigScope converts external input into a ConfigScope. It is
// case-insensitive; anything other than WHOLE_SERVER or PARTICULAR_GPU is an
// error.
func ParseConfigScope(s string) (ConfigScope, error) {
	cs := ConfigScope(strings.ToUpper(strings.TrimSpace(s)))
	if !cs.Valid() {
		return "", fmt.Errorf("invalid config scope %q: want %s or %s", s, ConfigScopeWholeServer, ConfigScopeParticularGPU)
	}
	return cs, nil
}

// ApiResponseMessage is the {"status", "message"} body returned by
// ApiResponse.success(message) calls that carry no data payload.
type ApiResponseMessage struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

// tenantWebhookFields is embedded by every body that supports webhook params.
type tenantWebhookFields struct {
	EnableWebhook bool     `json:"enableWebhook,omitempty"`
	WebhookURL    string   `json:"webhookUrl,omitempty"`
	WebhookEvents []string `json:"webhookEvents,omitempty"`
}

// Create registers a new tenant on a fabric (synchronous).
// Maps to POST /fabrics/{fabricName}/tenants.
// Returns the unwrapped success payload (tenant details string).
func (r *TenantsResource) Create(ctx context.Context, fabricName, tenantName string, description *string, maxGpusAllowed *int, shared *bool, opts ...ones_gfx.CallOption) (string, error) {
	rc := ones_gfx.ResolveCallOptions(opts...)
	if err := firstErr(fabricTenant(fabricName, tenantName), maxGpus(maxGpusAllowed), optAllocationMode(rc.AllocationMode)); err != nil {
		return "", err
	}
	body := struct {
		TenantName     string                   `json:"tenantName"`
		Description    *string                  `json:"description,omitempty"`
		MaxGpusAllowed *int                     `json:"maxGpusAllowed,omitempty"`
		Shared         *bool                    `json:"shared,omitempty"`
		AnycastGateway *ones_gfx.AnycastGateway `json:"anycastGateway,omitempty"`
		AllocationMode string                   `json:"allocationMode,omitempty"`
	}{tenantName, description, maxGpusAllowed, shared, rc.AnycastGateway, rc.AllocationMode}
	res, err := ones_gfx.Call[string](r.transport, "POST", "fabrics/"+fabricName+"/tenants", body, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
	if err != nil || res == nil {
		return "", err
	}
	return *res, nil
}

// CreateAsync registers a new tenant and returns the 202 operation handle.
// Poll with Operations.Get; use WithWebhook for push delivery and
// WithIdempotencyKey to make retries replay-safe.
func (r *TenantsResource) CreateAsync(ctx context.Context, fabricName, tenantName string, description *string, maxGpusAllowed *int, shared *bool, opts ...ones_gfx.CallOption) (*ones_gfx.OperationAccepted, error) {
	rc := ones_gfx.ResolveCallOptions(opts...)
	if err := firstErr(fabricTenant(fabricName, tenantName), maxGpus(maxGpusAllowed), optAllocationMode(rc.AllocationMode)); err != nil {
		return nil, err
	}
	body := struct {
		TenantName     string  `json:"tenantName"`
		Description    *string `json:"description,omitempty"`
		MaxGpusAllowed *int    `json:"maxGpusAllowed,omitempty"`
		Shared         *bool   `json:"shared,omitempty"`
		AllocationMode string  `json:"allocationMode,omitempty"`
		tenantWebhookFields
	}{TenantName: tenantName, Description: description, MaxGpusAllowed: maxGpusAllowed, Shared: shared, AllocationMode: rc.AllocationMode}
	attachTenantWebhook(&body.tenantWebhookFields, rc)
	return ones_gfx.Call[ones_gfx.OperationAccepted](r.transport, "POST", "fabrics/"+fabricName+"/tenants", body, ones_gfx.OperationModeAsyncPoll, rc.ReqOpts())
}

// tenantListEnvelope is FM's wrapper for the list response.
type tenantListEnvelope struct {
	Tenants []ones_gfx.Tenant `json:"tenants"`
}

// tenantEnvelope is FM's wrapper for a single tenant.
type tenantEnvelope struct {
	Tenant ones_gfx.Tenant `json:"tenant"`
}

// List returns the tenants of a fabric.
// Maps to GET /fabrics/{fabricName}/tenants.
//
// FM wraps the array in a {"tenants": [...]} envelope; that is unwrapped here,
// so an empty fabric yields an empty slice rather than a nil map to inspect.
func (r *TenantsResource) List(ctx context.Context, fabricName string) ([]ones_gfx.Tenant, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	res, err := ones_gfx.Call[tenantListEnvelope](r.transport, "GET", "fabrics/"+fabricName+"/tenants", nil, ones_gfx.OperationModeSynchronous, nil)
	if err != nil || res == nil {
		return nil, err
	}
	return res.Tenants, nil
}

// ListRaw returns the list response exactly as FM sent it.
//
// Prefer List. This exists for a payload the typed model does not cover and
// Tenant.Extra cannot express — a response whose envelope itself changes.
func (r *TenantsResource) ListRaw(ctx context.Context, fabricName string) (map[string]interface{}, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	res, err := ones_gfx.Call[map[string]interface{}](r.transport, "GET", "fabrics/"+fabricName+"/tenants", nil, ones_gfx.OperationModeSynchronous, nil)
	if err != nil || res == nil {
		return nil, err
	}
	return *res, nil
}

// Get returns one tenant, including its GPU assignment and config status.
// Maps to GET /fabrics/{fabricName}/tenants/{tenantName}.
//
// FM wraps the object in a {"tenant": {...}} envelope; that is unwrapped here.
// Fields FM adds per fabric type that this SDK does not model are kept in
// Tenant.Extra rather than dropped.
func (r *TenantsResource) Get(ctx context.Context, fabricName, tenantName string) (*ones_gfx.Tenant, error) {
	if err := fabricTenant(fabricName, tenantName); err != nil {
		return nil, err
	}
	res, err := ones_gfx.Call[tenantEnvelope](r.transport, "GET", "fabrics/"+fabricName+"/tenants/"+tenantName, nil, ones_gfx.OperationModeSynchronous, nil)
	if err != nil || res == nil {
		return nil, err
	}
	return &res.Tenant, nil
}

// GetRaw returns the tenant response exactly as FM sent it.
//
// Prefer Get. This exists for a payload the typed model does not cover and
// Tenant.Extra cannot express — a response whose envelope itself changes.
func (r *TenantsResource) GetRaw(ctx context.Context, fabricName, tenantName string) (map[string]interface{}, error) {
	if err := fabricTenant(fabricName, tenantName); err != nil {
		return nil, err
	}
	res, err := ones_gfx.Call[map[string]interface{}](r.transport, "GET", "fabrics/"+fabricName+"/tenants/"+tenantName, nil, ones_gfx.OperationModeSynchronous, nil)
	if err != nil || res == nil {
		return nil, err
	}
	return *res, nil
}

// Delete removes a tenant (synchronous).
// Maps to DELETE /fabrics/{fabricName}/tenants/{tenantName}.
func (r *TenantsResource) Delete(ctx context.Context, fabricName, tenantName string, opts ...ones_gfx.CallOption) (*ApiResponseMessage, error) {
	if err := fabricTenant(fabricName, tenantName); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	body := struct {
		tenantWebhookFields
	}{}
	attachTenantWebhook(&body.tenantWebhookFields, rc)
	return ones_gfx.Call[ApiResponseMessage](r.transport, "DELETE", "fabrics/"+fabricName+"/tenants/"+tenantName, body, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
}

// DeleteAsync removes a tenant and returns the 202 operation handle.
func (r *TenantsResource) DeleteAsync(ctx context.Context, fabricName, tenantName string, opts ...ones_gfx.CallOption) (*ones_gfx.OperationAccepted, error) {
	if err := fabricTenant(fabricName, tenantName); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	body := struct {
		tenantWebhookFields
	}{}
	attachTenantWebhook(&body.tenantWebhookFields, rc)
	return ones_gfx.Call[ones_gfx.OperationAccepted](r.transport, "DELETE", "fabrics/"+fabricName+"/tenants/"+tenantName, body, ones_gfx.OperationModeAsyncPoll, rc.ReqOpts())
}

// Update adds or removes whole GPU servers on a tenant (synchronous).
// Maps to PATCH /fabrics/{fabricName}/tenants/{tenantName}.
//
// "Synchronous" is the OperationModeSynchronous argument below, not anything
// this method sets: the transport turns it into Prefer: respond-sync. The
// only difference between this and UpdateAsync is that argument. Never set
// Prefer in a resource method — see CONTRIBUTING.md.
func (r *TenantsResource) Update(ctx context.Context, fabricName, tenantName string, servers []GpuServerInfo, operation *ones_gfx.GpuAction, opts ...ones_gfx.CallOption) (*ApiResponseMessage, error) {
	if err := firstErr(fabricTenant(fabricName, tenantName), gpuServers(servers), optGpuAction("gpuAction", operation)); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	body := struct {
		Operation *ones_gfx.GpuAction `json:"operation,omitempty"`
		Servers   []GpuServerInfo     `json:"servers"`
		tenantWebhookFields
	}{Operation: operation, Servers: servers}
	attachTenantWebhook(&body.tenantWebhookFields, rc)
	res, err := ones_gfx.Call[ApiResponseMessage](r.transport, "PATCH", "fabrics/"+fabricName+"/tenants/"+tenantName, body, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
	if err != nil && ones_gfx.IsTimeout(err) {
		if fb := r.transport.SyncPatchFallback(); fb.Enabled {
			return r.awaitAfterTimeout(ctx, fabricName, tenantName, fb, err)
		}
	}
	return res, err
}

// awaitAfterTimeout resolves a synchronous PATCH that timed out.
//
// The HTTP timeout says nothing about whether Fabric Manager applied the
// change, so rather than guessing, the tenant's own config_status is read
// until it settles. A terminal status is the answer the PATCH could not
// deliver: PASS means the change landed, FAIL means it did not. Running out
// of patience is neither, and returns SyncPatchTimeoutError.
func (r *TenantsResource) awaitAfterTimeout(
	ctx context.Context,
	fabricName, tenantName string,
	fb ones_gfx.SyncPatchFallback,
	cause error,
) (*ApiResponseMessage, error) {
	deadline := time.Now().Add(fb.MaxWait)
	started := time.Now()
	last := ones_gfx.ConfigStatusNotStarted

	for {
		tn, getErr := r.Get(ctx, fabricName, tenantName)
		if getErr == nil && tn != nil {
			last = tn.ConfigStatus
			if last.IsTerminal() {
				switch {
				case last.IsSuccess():
					return &ApiResponseMessage{
						Status: "success",
						Message: fmt.Sprintf(
							"sync PATCH timed out; tenant %s/%s reached %v after %s",
							fabricName, tenantName, last, time.Since(started).Round(time.Second)),
					}, nil
				case last.IsSkipped():
					// Deliberately not configured; neither applied nor failed.
					return &ApiResponseMessage{
						Status: "success",
						Message: fmt.Sprintf(
							"sync PATCH timed out; tenant %s/%s is %v (not configured by design)",
							fabricName, tenantName, last),
					}, nil
				default:
					return nil, &ones_gfx.APIError{
						StatusCode: 0,
						Message: fmt.Sprintf(
							"sync PATCH on tenant %s/%s timed out and the tenant settled as %v",
							fabricName, tenantName, last),
					}
				}
			}
		}
		// A read that fails is not fatal here: the tenant may be mid-update.
		// Keep trying until the budget runs out.
		if !time.Now().Add(fb.PollInterval).Before(deadline) {
			return nil, &ones_gfx.SyncPatchTimeoutError{
				FabricName: fabricName,
				TenantName: tenantName,
				LastStatus: last,
				Waited:     time.Since(started).Round(time.Second),
				Cause:      cause,
			}
		}
		select {
		case <-ctx.Done():
			return nil, &ones_gfx.SyncPatchTimeoutError{
				FabricName: fabricName,
				TenantName: tenantName,
				LastStatus: last,
				Waited:     time.Since(started).Round(time.Second),
				Cause:      ctx.Err(),
			}
		case <-time.After(fb.PollInterval):
		}
	}
}

// UpdateAsync adds or removes whole GPU servers and returns the 202 handle.
func (r *TenantsResource) UpdateAsync(ctx context.Context, fabricName, tenantName string, servers []GpuServerInfo, operation *ones_gfx.GpuAction, opts ...ones_gfx.CallOption) (*ones_gfx.OperationAccepted, error) {
	if err := firstErr(fabricTenant(fabricName, tenantName), gpuServers(servers), optGpuAction("gpuAction", operation)); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	body := struct {
		Operation *ones_gfx.GpuAction `json:"operation,omitempty"`
		Servers   []GpuServerInfo     `json:"servers"`
		tenantWebhookFields
	}{Operation: operation, Servers: servers}
	attachTenantWebhook(&body.tenantWebhookFields, rc)
	return ones_gfx.Call[ones_gfx.OperationAccepted](r.transport, "PATCH", "fabrics/"+fabricName+"/tenants/"+tenantName, body, ones_gfx.OperationModeAsyncPoll, rc.ReqOpts())
}

// ModifyAllocations records per-GPU allocations for servers already attached
// to a tenant on an externally managed fabric (synchronous).
// Maps to POST /fabrics/{fabricName}/tenants/{tenantName}/gpuAllocations.
func (r *TenantsResource) ModifyAllocations(ctx context.Context, fabricName, tenantName string, suid SuidMap, operation *ones_gfx.GpuAction, configScope *ConfigScope, unreachableDevices []string, opts ...ones_gfx.CallOption) (*ApiResponseMessage, error) {
	if err := firstErr(fabricTenant(fabricName, tenantName), suidMap(suid), optGpuAction("gpuAction", operation), optConfigScope(configScope)); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	body := struct {
		Suid               SuidMap             `json:"suid"`
		Operation          *ones_gfx.GpuAction `json:"gpuAction,omitempty"`
		TenantName         string              `json:"tenantName"`
		FabricName         string              `json:"fabricName"`
		ConfigScope        *ConfigScope        `json:"configScope,omitempty"`
		UnreachableDevices []string            `json:"unreachableDevices,omitempty"`
		tenantWebhookFields
	}{Suid: suid, Operation: operation, TenantName: tenantName, FabricName: fabricName, ConfigScope: configScope, UnreachableDevices: unreachableDevices}
	attachTenantWebhook(&body.tenantWebhookFields, rc)
	return ones_gfx.Call[ApiResponseMessage](r.transport, "POST", "fabrics/"+fabricName+"/tenants/"+tenantName+"/gpuAllocations", body, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
}

// ModifyAllocationsAsync is the async variant of ModifyAllocations.
func (r *TenantsResource) ModifyAllocationsAsync(ctx context.Context, fabricName, tenantName string, suid SuidMap, operation *ones_gfx.GpuAction, configScope *ConfigScope, unreachableDevices []string, opts ...ones_gfx.CallOption) (*ones_gfx.OperationAccepted, error) {
	if err := firstErr(fabricTenant(fabricName, tenantName), suidMap(suid), optGpuAction("gpuAction", operation), optConfigScope(configScope)); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	body := struct {
		Suid               SuidMap             `json:"suid"`
		Operation          *ones_gfx.GpuAction `json:"gpuAction,omitempty"`
		TenantName         string              `json:"tenantName"`
		FabricName         string              `json:"fabricName"`
		ConfigScope        *ConfigScope        `json:"configScope,omitempty"`
		UnreachableDevices []string            `json:"unreachableDevices,omitempty"`
		tenantWebhookFields
	}{Suid: suid, Operation: operation, TenantName: tenantName, FabricName: fabricName, ConfigScope: configScope, UnreachableDevices: unreachableDevices}
	attachTenantWebhook(&body.tenantWebhookFields, rc)
	return ones_gfx.Call[ones_gfx.OperationAccepted](r.transport, "POST", "fabrics/"+fabricName+"/tenants/"+tenantName+"/gpuAllocations", body, ones_gfx.OperationModeAsyncPoll, rc.ReqOpts())
}

// attachTenantWebhook fills webhook body fields when WithWebhook was supplied.
func attachTenantWebhook(fields *tenantWebhookFields, rc ones_gfx.ResolvedCall) {
	if rc.WebhookURL == "" {
		return
	}
	fields.EnableWebhook = true
	fields.WebhookURL = rc.WebhookURL
	fields.WebhookEvents = rc.WebhookEvents
}
