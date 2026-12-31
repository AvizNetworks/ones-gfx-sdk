package resources

import (
	"context"

	"github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx"
)

// OperationsResource handles async operation polling and webhook status.
type OperationsResource struct {
	transport *ones_gfx.Transport
}

// NewOperationsResource constructs an OperationsResource.
func NewOperationsResource(transport *ones_gfx.Transport) *OperationsResource {
	return &OperationsResource{transport: transport}
}

// OperationStatusItem mirrors Models/OperationStatus.java JSON
// (GET /operations/{operationId}).
type OperationStatusItem struct {
	ID             string `json:"id,omitempty"`
	Type           string `json:"type,omitempty"`
	Status         string `json:"status,omitempty"`
	CreatedAt      string `json:"createdAt,omitempty"`
	UpdatedAt      string `json:"updatedAt,omitempty"`
	CompletedAt    string `json:"completedAt,omitempty"`
	Progress       *int   `json:"progress,omitempty"`
	ErrorMessage   string `json:"errorMessage,omitempty"`
	Result         string `json:"result,omitempty"`
	IdempotencyKey string `json:"idempotencyKey,omitempty"`
	CachedResponse string `json:"cachedResponse,omitempty"`
	HTTPStatusCode *int   `json:"httpStatusCode,omitempty"`
	TenantName     string `json:"tenantName,omitempty"`
	FabricName     string `json:"fabricName,omitempty"`
}

// Get fetches the current state of an async operation.
// Maps to GET /operations/{operationId}.
func (r *OperationsResource) Get(ctx context.Context, operationID string) (*OperationStatusItem, error) {
	if err := pathName("operationId", operationID); err != nil {
		return nil, err
	}
	return ones_gfx.Call[OperationStatusItem](r.transport, "GET", "operations/"+operationID, nil, ones_gfx.OperationModeSynchronous, nil)
}

// Webhook delivery states (Models/WebhookDeliveryLog.DeliveryStatus), plus
// WebhookDeliveryNoWebhook for an operation that never had a webhook.
const (
	WebhookDeliveryPending   = "PENDING"
	WebhookDeliverySuccess   = "SUCCESS"
	WebhookDeliveryFailed    = "FAILED"
	WebhookDeliveryExhausted = "EXHAUSTED"
	WebhookDeliveryNoWebhook = "NO_WEBHOOK"
)

// WebhookDeliveryAttempt mirrors
// Helper/WebhookDeliveryStatusResponse.DeliveryAttempt: one POST to the
// webhook URL.
type WebhookDeliveryAttempt struct {
	AttemptNumber int `json:"attemptNumber"`
	// Status is one of the WebhookDelivery* states.
	Status string `json:"status,omitempty"`
	// StatusCode is the receiver's HTTP status; nil when no response came back.
	StatusCode   *int               `json:"statusCode,omitempty"`
	ErrorMessage string             `json:"errorMessage,omitempty"`
	AttemptedAt  ones_gfx.Timestamp `json:"attemptedAt,omitempty"`
}

// WebhookDeliveryStatus mirrors Helper/WebhookDeliveryStatusResponse.java:
// how the completion webhook of an async operation was delivered.
//
// DeliveryStatus is WebhookDeliveryNoWebhook, with TotalAttempts 0 and no
// Attempts, when the operation was not started with a webhook (or none has
// fired yet). Attempts is newest first.
type WebhookDeliveryStatus struct {
	OperationID      string                   `json:"operationId,omitempty"`
	DeliveryStatus   string                   `json:"deliveryStatus,omitempty"`
	TotalAttempts    int                      `json:"totalAttempts"`
	LastStatusCode   *int                     `json:"lastStatusCode,omitempty"`
	LastErrorMessage string                   `json:"lastErrorMessage,omitempty"`
	LastAttemptedAt  ones_gfx.Timestamp       `json:"lastAttemptedAt,omitempty"`
	NextRetryAt      ones_gfx.Timestamp       `json:"nextRetryAt,omitempty"`
	Attempts         []WebhookDeliveryAttempt `json:"attempts,omitempty"`
}

// Delivered reports whether the latest attempt succeeded.
func (s *WebhookDeliveryStatus) Delivered() bool {
	return s != nil && s.DeliveryStatus == WebhookDeliverySuccess
}

// WebhookStatus reports how an async operation's completion webhook was
// delivered. FM answers 404 (*ones_gfx.NotFoundError) for an unknown
// operation.
// Maps to GET /operations/{operationId}/webhook-status.
func (r *OperationsResource) WebhookStatus(ctx context.Context, operationID string) (*WebhookDeliveryStatus, error) {
	if err := pathName("operationId", operationID); err != nil {
		return nil, err
	}
	return ones_gfx.Call[WebhookDeliveryStatus](r.transport, "GET", "operations/"+operationID+"/webhook-status", nil, ones_gfx.OperationModeSynchronous, nil)
}
