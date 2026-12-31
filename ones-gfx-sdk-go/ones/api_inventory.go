package ones

// api_inventory.go exposes the device inventory, operation webhook-status and
// Day-1 intent endpoints as package-level functions, in the style of api.go.
// Each takes the *Client explicitly.

import "context"

// GetAllInventory calls Inventory.All.
func GetAllInventory(ctx context.Context, client *Client) ([]InventoryRecord, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Inventory.All(ctx)
}

// GetFabricInventory calls Inventory.ByFabric.
func GetFabricInventory(ctx context.Context, client *Client, fabricName string) ([]InventoryRecord, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Inventory.ByFabric(ctx, fabricName)
}

// AddInventoryData calls Inventory.Add.
func AddInventoryData(ctx context.Context, client *Client, records []InventoryRecord, opts ...CallOption) (string, error) {
	if client == nil {
		return "", ErrNilClient
	}
	return client.Inventory.Add(ctx, records, opts...)
}

// UpdateInventoryData calls Inventory.Update.
func UpdateInventoryData(ctx context.Context, client *Client, updates []InventoryUpdate, opts ...CallOption) (string, error) {
	if client == nil {
		return "", ErrNilClient
	}
	return client.Inventory.Update(ctx, updates, opts...)
}

// EditInventoryData calls Inventory.Edit. It replaces the fabric's whole
// inventory; see Inventory.Edit.
func EditInventoryData(ctx context.Context, client *Client, fabricName string, records []InventoryRecord, opts ...CallOption) (string, error) {
	if client == nil {
		return "", ErrNilClient
	}
	return client.Inventory.Edit(ctx, fabricName, records, opts...)
}

// GetFabricDevices calls Inventory.FabricDevices.
func GetFabricDevices(ctx context.Context, client *Client, fabricName string) ([]string, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Inventory.FabricDevices(ctx, fabricName)
}

// GetDevicesByLayer calls Inventory.DevicesByLayer.
func GetDevicesByLayer(ctx context.Context, client *Client, layer DeviceLayer) ([]string, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Inventory.DevicesByLayer(ctx, layer)
}

// GetHostsList calls Inventory.Hosts.
func GetHostsList(ctx context.Context, client *Client, fabricName string) ([]FabricHost, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Inventory.Hosts(ctx, fabricName)
}

// GetFMInventory calls Inventory.Summary.
func GetFMInventory(ctx context.Context, client *Client) ([]DeviceInventorySummary, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Inventory.Summary(ctx)
}

// GetOperationWebhookStatus calls Operations.WebhookStatus.
func GetOperationWebhookStatus(ctx context.Context, client *Client, operationID string) (*WebhookDeliveryStatus, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Operations.WebhookStatus(ctx, operationID)
}

// UploadDay1Config calls Intent.UploadDay1Config.
func UploadDay1Config(ctx context.Context, client *Client, filePath string, validateOnly *bool, opts ...CallOption) (string, error) {
	if client == nil {
		return "", ErrNilClient
	}
	return client.Intent.UploadDay1Config(ctx, filePath, validateOnly, opts...)
}

// GetUploadStatus calls Intent.UploadStatus.
func GetUploadStatus(ctx context.Context, client *Client) (string, error) {
	if client == nil {
		return "", ErrNilClient
	}
	return client.Intent.UploadStatus(ctx)
}

// GetDay1ConfigStatus calls Intent.Day1ConfigStatus.
func GetDay1ConfigStatus(ctx context.Context, client *Client, intentName string) (*Day1ConfigStatus, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Intent.Day1ConfigStatus(ctx, intentName)
}

// GetIntentValidation calls Intent.Validation.
func GetIntentValidation(ctx context.Context, client *Client, intentName string) (*IntentValidationResult, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Intent.Validation(ctx, intentName)
}

// UploadUIObject calls Intent.UploadUIObject.
func UploadUIObject(ctx context.Context, client *Client, intent Intent, opts ...CallOption) (string, error) {
	if client == nil {
		return "", ErrNilClient
	}
	return client.Intent.UploadUIObject(ctx, intent, opts...)
}

// GetUIObject calls Intent.UIObject.
func GetUIObject(ctx context.Context, client *Client, name *string) (*Intent, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Intent.UIObject(ctx, name)
}

// GetLastOrchestratedIntentName calls Intent.LastOrchestratedName.
func GetLastOrchestratedIntentName(ctx context.Context, client *Client) (string, error) {
	if client == nil {
		return "", ErrNilClient
	}
	return client.Intent.LastOrchestratedName(ctx)
}

// GetIntentDerivationLogs calls Intent.DerivationLogs.
func GetIntentDerivationLogs(ctx context.Context, client *Client, deviceIP string) ([]IntentDerivationLog, error) {
	if client == nil {
		return nil, ErrNilClient
	}
	return client.Intent.DerivationLogs(ctx, deviceIP)
}
