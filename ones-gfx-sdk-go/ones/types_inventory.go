package ones

import "github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx/resources"

// Types for the device inventory, webhook delivery status and Day-1 intent
// endpoints (api_inventory.go).

type (
	// Device inventory.
	InventoryRecord        = resources.InventoryRecord
	InventoryUpdate        = resources.InventoryUpdate
	FabricHost             = resources.FabricHost
	DeviceInventorySummary = resources.DeviceInventorySummary
	DeviceLayer            = resources.DeviceLayer

	// Webhook delivery status of an async operation.
	WebhookDeliveryStatus  = resources.WebhookDeliveryStatus
	WebhookDeliveryAttempt = resources.WebhookDeliveryAttempt

	// Day-1 intent.
	Intent                 = resources.Intent
	IntentValidationResult = resources.IntentValidationResult
	Day1ConfigStatus       = resources.Day1ConfigStatus
	Day1DeviceStatus       = resources.Day1DeviceStatus
	IntentDerivationLog    = resources.IntentDerivationLog
)

const (
	DeviceLayerSpine = resources.DeviceLayerSpine
	DeviceLayerLeaf  = resources.DeviceLayerLeaf
	DeviceLayerTor   = resources.DeviceLayerTor
	DeviceLayerHost  = resources.DeviceLayerHost

	InventoryExecuteConfigNo = resources.InventoryExecuteConfigNo

	WebhookDeliveryPending   = resources.WebhookDeliveryPending
	WebhookDeliverySuccess   = resources.WebhookDeliverySuccess
	WebhookDeliveryFailed    = resources.WebhookDeliveryFailed
	WebhookDeliveryExhausted = resources.WebhookDeliveryExhausted
	WebhookDeliveryNoWebhook = resources.WebhookDeliveryNoWebhook
)
