package ones

// api_fabrics.go exposes the fabric lifecycle, fabric simulation, topology
// and fabric-wide NetOps endpoints as package-level functions, in the style
// of api.go: the *Client is explicit and a nil client is ErrNilClient.

import "context"

// GetAllFabrics calls Fabrics.ListAll.
func GetAllFabrics(ctx context.Context, client *Client) ([]Fabric, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Fabrics.ListAll(ctx)
}

// GetFabricByName calls Fabrics.GetByName.
func GetFabricByName(ctx context.Context, client *Client, name string) (*Fabric, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Fabrics.GetByName(ctx, name)
}

// AddFabricData calls Fabrics.AddData.
func AddFabricData(ctx context.Context, client *Client, req AddFabricRequest) (string, error) {
	if client == nil {
		return "", ErrNilClient
	}
	return client.Fabrics.AddData(ctx, req)
}

// EditFabricData calls Fabrics.EditData.
func EditFabricData(ctx context.Context, client *Client, fabricName string, settings FabricSettings) (string, error) {
	if client == nil {
		return "", ErrNilClient
	}
	return client.Fabrics.EditData(ctx, fabricName, settings)
}

// DeleteFabricData calls Fabrics.DeleteData.
func DeleteFabricData(ctx context.Context, client *Client, name string) (string, error) {
	if client == nil {
		return "", ErrNilClient
	}
	return client.Fabrics.DeleteData(ctx, name)
}

// UpdateFabricStatus calls Fabrics.UpdateStatus.
func UpdateFabricStatus(ctx context.Context, client *Client, req FabricStatusUpdate) (string, error) {
	if client == nil {
		return "", ErrNilClient
	}
	return client.Fabrics.UpdateStatus(ctx, req)
}

// StartTopologyAudit calls Fabrics.TopologyAudit.
func StartTopologyAudit(ctx context.Context, client *Client, fabricName string, opts ...CallOption) (*OperationAccepted, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Fabrics.TopologyAudit(ctx, fabricName, opts...)
}

// CheckFabricTopology calls Fabrics.CheckTopology.
func CheckFabricTopology(ctx context.Context, client *Client, fabricName string, opts ...CallOption) (*TopologyCheckResult, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Fabrics.CheckTopology(ctx, fabricName, opts...)
}

// NetOpsFabric calls Fabrics.NetOpsFabric.
func NetOpsFabric(ctx context.Context, client *Client, fabricName string, req NetOpsRequest) (*NetOpsResult, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Fabrics.NetOpsFabric(ctx, fabricName, req)
}

// AddFabricSim calls FabricSims.Add.
func AddFabricSim(ctx context.Context, client *Client, req AddFabricSimRequest) (string, error) {
	if client == nil {
		return "", ErrNilClient
	}
	return client.FabricSims.Add(ctx, req)
}

// GetAllFabricSims calls FabricSims.List.
func GetAllFabricSims(ctx context.Context, client *Client) ([]FabricSim, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.FabricSims.List(ctx)
}

// GetFabricSimByName calls FabricSims.GetByName.
func GetFabricSimByName(ctx context.Context, client *Client, fabricName string) (*FabricSim, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.FabricSims.GetByName(ctx, fabricName)
}

// DeleteFabricSim calls FabricSims.Delete.
func DeleteFabricSim(ctx context.Context, client *Client, fabricName string) (string, error) {
	if client == nil {
		return "", ErrNilClient
	}
	return client.FabricSims.Delete(ctx, fabricName)
}

// UpdateFabricSimStatus calls FabricSims.UpdateStatus.
func UpdateFabricSimStatus(ctx context.Context, client *Client, fabricName, status string) (string, error) {
	if client == nil {
		return "", ErrNilClient
	}
	return client.FabricSims.UpdateStatus(ctx, fabricName, status)
}
