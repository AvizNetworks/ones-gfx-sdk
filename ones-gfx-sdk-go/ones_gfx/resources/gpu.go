package resources

import (
	"context"
	"net/url"

	"github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx"
)

// GPUResource covers GPU inventory, mapping and port-assignment endpoints.
type GPUResource struct {
	transport *ones_gfx.Transport
}

// NewGPUResource constructs a GPUResource.
func NewGPUResource(transport *ones_gfx.Transport) *GPUResource {
	return &GPUResource{transport: transport}
}

// GpuTenantMappingItem mirrors Models/GpuTenantMapping.java JSON.
type GpuTenantMappingItem struct {
	ID             int    `json:"id,omitempty"`
	FabricName     string `json:"fabricName,omitempty"`
	ServerName     string `json:"serverName,omitempty"`
	GPUIndex       *int   `json:"gpuIndex,omitempty"`
	LogicalGpuName string `json:"logicalGpuName,omitempty"`
	TenantName     string `json:"tenantName,omitempty"`
	ConfigStatus   string `json:"configStatus,omitempty"`
	CreatedAt      string `json:"createdAt,omitempty"`
	UpdatedAt      string `json:"updatedAt,omitempty"`
}

// AvailableServerResult mirrors Cumulus/dto/AvailableServer.java.
type AvailableServerResult struct {
	AvailableGPUs []string `json:"availableGPUs,omitempty"`
}

// GpuPortAssignmentResult is the response of AssignPorts
// (POST /fabrics/{fabricName}/tenants/{tenantName}/gpus).
type GpuPortAssignmentResult struct {
	FabricName       string   `json:"fabricName,omitempty"`
	TenantName       string   `json:"tenantName,omitempty"`
	Servers          []string `json:"servers,omitempty"`
	Success          bool     `json:"success,omitempty"`
	Error            string   `json:"error,omitempty"`
	Message          string   `json:"message,omitempty"`
	ServersProcessed int      `json:"serversProcessed,omitempty"`
	Operation        string   `json:"operation,omitempty"`
	GpuIdsProcessed  *int     `json:"gpuIdsProcessed,omitempty"`
}

// AssignPorts assigns or removes InfiniBand GPU ports for a tenant's UFM
// partition. Maps to POST /fabrics/{fabricName}/tenants/{tenantName}/gpus.
func (r *GPUResource) AssignPorts(ctx context.Context, fabricName, tenantName string, operation ones_gfx.GpuAction, serverNames []string, gpuIds []int, membership *string) (*GpuPortAssignmentResult, error) {
	if err := firstErr(fabricTenant(fabricName, tenantName), gpuAction("operation", operation), nonEmptyNames("serverNames", serverNames), gpuIDs(gpuIds)); err != nil {
		return nil, err
	}
	body := struct {
		Operation   ones_gfx.GpuAction `json:"operation"`
		ServerNames []string           `json:"serverNames,omitempty"`
		GpuIds      []int              `json:"gpuIds,omitempty"`
		Membership  *string            `json:"membership,omitempty"`
	}{operation, serverNames, gpuIds, membership}
	return ones_gfx.Call[GpuPortAssignmentResult](r.transport, "POST", "fabrics/"+fabricName+"/tenants/"+tenantName+"/gpus", body, ones_gfx.OperationModeSynchronous, nil)
}

// TenantMappings returns per-GPU logical tenant mappings, optionally filtered
// by tenant. Maps to GET /fabrics/{fabricName}/gpuTenantMappings.
func (r *GPUResource) TenantMappings(ctx context.Context, fabricName string, tenantName *string) ([]GpuTenantMappingItem, error) {
	q := url.Values{}
	if tenantName != nil {
		q.Set("tenantName", *tenantName)
	}
	res, err := ones_gfx.Call[[]GpuTenantMappingItem](r.transport, "GET", "fabrics/"+fabricName+"/gpuTenantMappings", nil, ones_gfx.OperationModeSynchronous, &ones_gfx.ReqOpts{Query: q})
	if err != nil || res == nil {
		return nil, err
	}
	return *res, nil
}

// AvailableServers lists servers with free GPUs in a fabric.
// Maps to GET /fabrics/{fabricName}/available_servers.
func (r *GPUResource) AvailableServers(ctx context.Context, fabricName string) (*AvailableServerResult, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	return ones_gfx.Call[AvailableServerResult](r.transport, "GET", "fabrics/"+fabricName+"/available_servers", nil, ones_gfx.OperationModeSynchronous, nil)
}

// Gpu mirrors Models/Gpus.java: one GPU port row of a fabric, as returned by
// List and ByHost. config_status is FM's string status ("0".."5"); see
// ones_gfx.ConfigStatus.
type Gpu struct {
	ID          int64  `json:"id,omitempty"`
	GpuPort     string `json:"gpuPort,omitempty"`
	GpuHostname string `json:"gpuHostname,omitempty"`
	GpuStatus   string `json:"gpuStatus,omitempty"`
	GpuLeafInt  string `json:"gpuLeafInt,omitempty"`
	// Bf3Port and Bf3LeafInt are set only on RTX Pro converged-leaf rows.
	Bf3Port              string                `json:"bf3Port,omitempty"`
	Bf3LeafInt           string                `json:"bf3LeafInt,omitempty"`
	SuID                 *int                  `json:"suId,omitempty"`
	LeafHostname         string                `json:"leafHostname,omitempty"`
	LeafIPAddress        string                `json:"leafIpAddress,omitempty"`
	TenantName           string                `json:"tenantName,omitempty"`
	FabricName           string                `json:"fabricName,omitempty"`
	ConfigStatus         ones_gfx.ConfigStatus `json:"config_status"`
	LastConfiguredTenant string                `json:"lastConfiguredTenant,omitempty"`
	// IsAnyTenantInDeletingState is computed by List (getAllGpusList): true
	// while any tenant in the fabric is being deleted.
	IsAnyTenantInDeletingState bool               `json:"isAnyTenantInDeletingState,omitempty"`
	CreatedAt                  ones_gfx.Timestamp `json:"createdAt,omitempty"`
	UpdatedAt                  ones_gfx.Timestamp `json:"updatedAt,omitempty"`
}

// GpuAllocationHistoryEntry mirrors Models/GpuAllocationHistory.java: one
// allocation or deallocation on one host. Exactly one of GpusAdded and
// GpusRemoved is set; it is FM's free-form description of the GPUs, not a
// list.
type GpuAllocationHistoryEntry struct {
	ID          int64              `json:"id,omitempty"`
	SuNumber    int                `json:"suNumber"`
	HostName    string             `json:"hostName,omitempty"`
	GpusAdded   string             `json:"gpusAdded,omitempty"`
	GpusRemoved string             `json:"gpusRemoved,omitempty"`
	TenantName  string             `json:"tenantName,omitempty"`
	FabricName  string             `json:"fabricName,omitempty"`
	CreatedAt   ones_gfx.Timestamp `json:"createdAt,omitempty"`
	UpdatedAt   ones_gfx.Timestamp `json:"updatedAt,omitempty"`
}

// List returns every GPU port row of a fabric.
// Maps to GET /getAllGpusList/{fabricName}.
func (r *GPUResource) List(ctx context.Context, fabricName string) ([]Gpu, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	res, err := ones_gfx.Call[[]Gpu](r.transport, "GET", "getAllGpusList/"+fabricName, nil, ones_gfx.OperationModeSynchronous, nil)
	if err != nil || res == nil {
		return nil, err
	}
	return *res, nil
}

// ByHost returns the GPU port rows of one host in a fabric. The arguments
// are fabric first, like every other SDK call; the route puts the host first.
// Maps to GET /getGpusByHost/{hostName}/{fabricName}.
func (r *GPUResource) ByHost(ctx context.Context, fabricName, hostName string) ([]Gpu, error) {
	if err := firstErr(pathName("fabricName", fabricName), pathName("hostName", hostName)); err != nil {
		return nil, err
	}
	res, err := ones_gfx.Call[[]Gpu](r.transport, "GET", "getGpusByHost/"+hostName+"/"+fabricName, nil, ones_gfx.OperationModeSynchronous, nil)
	if err != nil || res == nil {
		return nil, err
	}
	return *res, nil
}

// AllocationHistory returns a tenant's GPU allocation and deallocation
// history. FM takes no paging or time-range parameters; an unknown tenant
// yields an empty slice. Maps to
// GET /fabrics/{fabricName}/tenants/{tenantName}/gpuAllocationHistory.
func (r *GPUResource) AllocationHistory(ctx context.Context, fabricName, tenantName string) ([]GpuAllocationHistoryEntry, error) {
	if err := fabricTenant(fabricName, tenantName); err != nil {
		return nil, err
	}
	res, err := ones_gfx.Call[[]GpuAllocationHistoryEntry](r.transport, "GET", "fabrics/"+fabricName+"/tenants/"+tenantName+"/gpuAllocationHistory", nil, ones_gfx.OperationModeSynchronous, nil)
	if err != nil {
		return nil, err
	}
	if res == nil {
		return []GpuAllocationHistoryEntry{}, nil
	}
	return *res, nil
}

// AutoAllocate lets Fabric Manager pick servers for a tenant from a candidate
// pool and allocate them. Maps to POST /autoAllocateGpusToTenants.
//
// devicesNeeded is the number of GPUs wanted; FM requires a positive multiple
// of the fabric's GPUs per server. suid is the candidate pool (server index
// -> hostname -> GPUs), taken in hostname order until enough are eligible.
//
// The call is synchronous and can run for minutes; pass ones_gfx.WithTimeout
// to extend it. FM reports the outcome as a bare boolean: false means the
// allocation did not happen (unknown tenant, bad GPU count, no eligible
// servers, a device push failure) and the reason is only in FM's log and
// audit trail. ONES gateway fabrics are refused with a *ConflictError
// (AUTO_ALLOCATION_REQUIRES_TENANT_LIFECYCLE); use Tenants.Update there.
func (r *GPUResource) AutoAllocate(ctx context.Context, fabricName, tenantName string, devicesNeeded int, suid SuidMap, opts ...ones_gfx.CallOption) (bool, error) {
	if err := firstErr(required("fabricName", fabricName), required("tenantName", tenantName), positive("autoAllocationDevicesNeed", devicesNeeded), suidMap(suid)); err != nil {
		return false, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	body := struct {
		FabricName                string  `json:"fabricName"`
		TenantName                string  `json:"tenantName"`
		AutoAllocationDevicesNeed int     `json:"autoAllocationDevicesNeed"`
		Suid                      SuidMap `json:"suid"`
	}{fabricName, tenantName, devicesNeeded, suid}
	res, err := ones_gfx.Call[bool](r.transport, "POST", "autoAllocateGpusToTenants", body, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
	if err != nil || res == nil {
		return false, err
	}
	return *res, nil
}

// positive requires a count greater than zero. It lives here rather than in
// validation.go so this file owns everything the GPU extras need.
func positive(field string, v int) error {
	if v <= 0 {
		return invalid(field, "%d is not allowed: must be greater than zero", v)
	}
	return nil
}
