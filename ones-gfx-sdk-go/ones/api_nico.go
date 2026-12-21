package ones

// api_nico.go exposes the NICo (NVIDIA Infra Controller) endpoints as
// package-level functions, in the style of api.go. Each takes the *Client
// explicitly.

import "context"

// GetNicoConfig calls Nico.GetConfig.
func GetNicoConfig(ctx context.Context, client *Client, fabricName string, opts ...CallOption) (*NicoConfigState, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Nico.GetConfig(ctx, fabricName, opts...)
}

// SaveNicoConfig calls Nico.SaveConfig.
func SaveNicoConfig(ctx context.Context, client *Client, fabricName string, cfg NicoConfigRequest, opts ...CallOption) (*NicoConfig, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Nico.SaveConfig(ctx, fabricName, cfg, opts...)
}

// DeleteNicoConfig calls Nico.DeleteConfig.
func DeleteNicoConfig(ctx context.Context, client *Client, fabricName string, opts ...CallOption) (*NicoSuccess, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Nico.DeleteConfig(ctx, fabricName, opts...)
}

// CheckNicoConnection calls Nico.TestConnection.
func CheckNicoConnection(ctx context.Context, client *Client, fabricName string, cfg NicoConfigRequest, opts ...CallOption) (*NicoTestResult, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Nico.TestConnection(ctx, fabricName, cfg, opts...)
}

// ListNicoMachines calls Nico.Machines.
func ListNicoMachines(ctx context.Context, client *Client, fabricName string, opts ...CallOption) ([]NicoMachine, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Nico.Machines(ctx, fabricName, opts...)
}

// ListNicoServers calls Nico.Servers.
func ListNicoServers(ctx context.Context, client *Client, fabricName string, opts ...CallOption) ([]NicoServerInstance, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Nico.Servers(ctx, fabricName, opts...)
}

// MapNicoServers calls Nico.MapServers.
func MapNicoServers(ctx context.Context, client *Client, fabricName string, servers []NicoServerMapping, opts ...CallOption) ([]NicoServerInstance, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Nico.MapServers(ctx, fabricName, servers, opts...)
}

// MapNicoServer calls Nico.MapServer.
func MapNicoServer(ctx context.Context, client *Client, fabricName, serverName string, machineID, serial, bmcMac *string, opts ...CallOption) (*NicoServerInstance, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Nico.MapServer(ctx, fabricName, serverName, machineID, serial, bmcMac, opts...)
}

// GetNicoTenant calls Nico.Tenant.
func GetNicoTenant(ctx context.Context, client *Client, fabricName, tenantName string, opts ...CallOption) (*NicoTenantView, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Nico.Tenant(ctx, fabricName, tenantName, opts...)
}

// GetNicoStatus calls Nico.Status.
func GetNicoStatus(ctx context.Context, client *Client, fabricName string, opts ...CallOption) (*NicoFabricStatus, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Nico.Status(ctx, fabricName, opts...)
}

// SyncNico calls Nico.Sync (always a dry run).
func SyncNico(ctx context.Context, client *Client, fabricName string, snapshot NicoSyncSnapshot, opts ...CallOption) (*NicoSyncPlan, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Nico.Sync(ctx, fabricName, snapshot, opts...)
}
