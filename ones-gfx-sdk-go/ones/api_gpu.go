package ones

// api_gpu.go exposes the GPU inventory, GPU auto-allocation and host-tenant
// (HBN) endpoints as package-level functions, like api.go.

import "context"

// GetAllGpus calls GPU.List.
func GetAllGpus(ctx context.Context, client *Client, fabricName string) ([]Gpu, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.GPU.List(ctx, fabricName)
}

// GetGpusByHost calls GPU.ByHost.
func GetGpusByHost(ctx context.Context, client *Client, fabricName, hostName string) ([]Gpu, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.GPU.ByHost(ctx, fabricName, hostName)
}

// GetGpuAllocationHistory calls GPU.AllocationHistory.
func GetGpuAllocationHistory(ctx context.Context, client *Client, fabricName, tenantName string) ([]GpuAllocationHistoryEntry, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.GPU.AllocationHistory(ctx, fabricName, tenantName)
}

// AutoAllocateGpus calls GPU.AutoAllocate.
func AutoAllocateGpus(ctx context.Context, client *Client, fabricName, tenantName string, devicesNeeded int, suid SuidMap, opts ...CallOption) (bool, error) {
	if client == nil {
		return false, ErrNilClient
	}
	return client.GPU.AutoAllocate(ctx, fabricName, tenantName, devicesNeeded, suid, opts...)
}

// AddHostTenant calls HostTenants.Add.
func AddHostTenant(ctx context.Context, client *Client, fabricName, tenantName string, description *string, opts ...CallOption) (string, error) {
	if client == nil {
		return "", ErrNilClient
	}
	return client.HostTenants.Add(ctx, fabricName, tenantName, description, opts...)
}

// DeleteHostTenant calls HostTenants.Delete.
func DeleteHostTenant(ctx context.Context, client *Client, fabricName, tenantName string, opts ...CallOption) (string, error) {
	if client == nil {
		return "", ErrNilClient
	}
	return client.HostTenants.Delete(ctx, fabricName, tenantName, opts...)
}

// ListHostTenants calls HostTenants.List.
func ListHostTenants(ctx context.Context, client *Client, fabricName string) ([]HostTenant, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.HostTenants.List(ctx, fabricName)
}

// UpdateHosts calls HostTenants.UpdateHosts.
func UpdateHosts(ctx context.Context, client *Client, fabricName, tenantName string, action HostAction, hostnames []string, opts ...CallOption) (bool, error) {
	if client == nil {
		return false, ErrNilClient
	}
	return client.HostTenants.UpdateHosts(ctx, fabricName, tenantName, action, hostnames, opts...)
}
