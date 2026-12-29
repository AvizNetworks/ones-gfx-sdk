package resources

import (
	"context"
	"errors"
	"net/url"
	"strconv"

	"github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx"
)

// Dot1xResource covers the fabric's 802.1X (dot1x) port authentication
// (GFX-7139): the fabric-wide RADIUS configuration pushed to every east-west
// leaf, the live authentication sessions on the leaf ports, forced
// re-authentication, the data a RADIUS server needs, and the tenant
// allocation mode that decides whether a tenant's servers join by 802.1X
// ("dynamic") or through the API ("static").
//
//	GET|PUT|PATCH|DELETE /fabrics/{fabricName}/dot1x/config
//	POST                 /fabrics/{fabricName}/dot1x/config/sync
//	GET                  /fabrics/{fabricName}/dot1x/config/drift
//	PATCH                /fabrics/{fabricName}/tenants/{tenantName}/allocation-mode
//	GET                  /fabrics/{fabricName}/dot1x/sessions
//	GET                  /fabrics/{fabricName}/tenants/{tenantName}/dot1x/sessions
//	POST                 /fabrics/{fabricName}/tenants/{tenantName}/dot1x/reauthenticate
//	GET                  /fabrics/{fabricName}/dot1x/radius-export
//
// Writes to the configuration need a deployed, east-west tenant-aware fabric
// with Cumulus east-west leaves, and are refused otherwise (409
// FABRIC_NOT_DEPLOYED, NO_EW_LEAVES, ...). Use Dot1xErrorCode to read FM's
// error code from a returned error.
type Dot1xResource struct {
	transport *ones_gfx.Transport
}

// NewDot1xResource constructs a Dot1xResource.
func NewDot1xResource(transport *ones_gfx.Transport) *Dot1xResource {
	return &Dot1xResource{transport: transport}
}

// onFailure values: what a write does when a leaf fails.
const (
	Dot1xOnFailureStop     = "stop" // FM's default: stop at the first failed leaf
	Dot1xOnFailureContinue = "continue"
)

// preAuthLldp values: where LLDP may pass before a port is authenticated.
const (
	Dot1xPreAuthLldpNone    = "none"
	Dot1xPreAuthLldpIngress = "ingress"
	Dot1xPreAuthLldpEgress  = "egress"
	Dot1xPreAuthLldpBoth    = "both" // FM's default
)

// Configuration states (Dot1xConfigStatus.State).
const (
	Dot1xConfigStatePending          = "pending"
	Dot1xConfigStateApplying         = "applying"
	Dot1xConfigStateApplied          = "applied"
	Dot1xConfigStatePartiallyApplied = "partially_applied"
	Dot1xConfigStateFailed           = "failed"
	Dot1xConfigStateDeleting         = "deleting"
)

// Session states (Dot1xSession.State and the State filter of a query).
const (
	Dot1xSessionStateBound                  = "bound"
	Dot1xSessionStateBoundRadiusUnreachable = "bound_radius_unreachable"
	Dot1xSessionStateAwaitingAuthentication = "awaiting_authentication"
	Dot1xSessionStateRejected               = "rejected"
	Dot1xSessionStateVrfMismatch            = "vrf_mismatch"
	Dot1xSessionStateUnallocatedBound       = "unallocated_bound"
	Dot1xSessionStateUnallocated            = "unallocated"
	Dot1xSessionStateUnknown                = "unknown"
)

// MaxDot1xSessionPageSize is the largest page of sessions FM serves; it
// serves 100 when no limit is given.
const MaxDot1xSessionPageSize = 500

// ─── Configuration types ────────────────────────────────────────────────────

// Dot1xRadiusServer is the radiusServer object of a PUT or PATCH body. Unset
// (zero) fields are not sent: on PUT FM then applies its defaults (authPort
// 1812, acctPort 1813, vrf "mgmt"); on PATCH they keep their current value.
// A PATCH that changes Address must send SharedSecret as well.
type Dot1xRadiusServer struct {
	Address      string `json:"address,omitempty"`
	SharedSecret string `json:"sharedSecret,omitempty"`
	AuthPort     *int   `json:"authPort,omitempty"`
	AcctPort     *int   `json:"acctPort,omitempty"`
	Vrf          string `json:"vrf,omitempty"`
}

// Dot1xTxIdentity is the txIdentityRequest object: whether and how often the
// leaf asks a silent host for its identity. Nil fields are not sent.
type Dot1xTxIdentity struct {
	Enabled  *bool `json:"enabled,omitempty"`
	Delay    *int  `json:"delay,omitempty"`    // 1-60 s, FM default 1
	Interval *int  `json:"interval,omitempty"` // 1-3600 s, FM default 1
}

// Dot1xConfigRequest is the body of PutConfig and PatchConfig. Unset fields
// are not sent. PUT needs RadiusServer with Address and SharedSecret and takes
// FM's defaults for the rest; PATCH changes only the fields that are set.
type Dot1xConfigRequest struct {
	RadiusServer *Dot1xRadiusServer `json:"radiusServer,omitempty"`
	// ReauthenticationInterval is in seconds, 0-86640; FM default 60.
	ReauthenticationInterval *int `json:"reauthenticationInterval,omitempty"`
	// ReauthTimeoutIgnore keeps a port authorized when RADIUS does not answer a
	// re-authentication; FM default true.
	ReauthTimeoutIgnore *bool            `json:"reauthTimeoutIgnore,omitempty"`
	TxIdentityRequest   *Dot1xTxIdentity `json:"txIdentityRequest,omitempty"`
	// PreAuthLldp is one of the Dot1xPreAuthLldp* values; FM default "both".
	PreAuthLldp string `json:"preAuthLldp,omitempty"`
}

// Dot1xWriteOptions tunes a write to the configuration. The zero value (or a
// nil pointer) sends none of them.
type Dot1xWriteOptions struct {
	// Version is the configuration version the write expects to replace, sent
	// as If-Match. PATCH, DELETE and a PUT that replaces an existing
	// configuration need it: without it FM answers 428 PRECONDITION_REQUIRED,
	// and with a stale one 412 PRECONDITION_FAILED. Take it from
	// Dot1xConfig.Version. 0 sends no If-Match.
	Version int64
	// AnyVersion sends "If-Match: *" instead, skipping the version check.
	AnyVersion bool
	// AcknowledgeDisruption allows a change that makes the hosts of dynamic
	// tenants authenticate again (RADIUS server, reauthentication interval,
	// timeout ignore, tx identity). Without it such a change is refused with
	// 409 DISRUPTION_NOT_ACKNOWLEDGED. PUT and PATCH only.
	AcknowledgeDisruption bool
	// DryRun validates the write and returns the per-leaf plan in
	// Dot1xWriteResult.Plan; nothing is stored and no switch is contacted.
	// PUT and PATCH only.
	DryRun bool
	// OnFailure is one of the Dot1xOnFailure* values; empty takes FM's
	// default ("stop").
	OnFailure string
}

// Dot1xRadiusServerView is the radiusServer object FM returns. The shared
// secret is never returned; SharedSecretSet says whether one is stored.
type Dot1xRadiusServerView struct {
	Address         string `json:"address"`
	SharedSecretSet bool   `json:"sharedSecretSet"`
	AuthPort        int    `json:"authPort"`
	AcctPort        int    `json:"acctPort"`
	Vrf             string `json:"vrf"`
}

// Dot1xTxIdentityView is the txIdentityRequest object FM returns.
type Dot1xTxIdentityView struct {
	Enabled  bool `json:"enabled"`
	Delay    int  `json:"delay"`
	Interval int  `json:"interval"`
}

// Dot1xConfigStatus is how far the configuration has reached the leaves.
type Dot1xConfigStatus struct {
	State         string `json:"state,omitempty"` // a Dot1xConfigState* value
	LeavesTotal   int    `json:"leavesTotal"`
	LeavesApplied int    `json:"leavesApplied"`
	LastJobID     string `json:"lastJobId,omitempty"`
	LastAppliedAt string `json:"lastAppliedAt,omitempty"`
}

// Dot1xConfig is the fabric's 802.1X configuration as FM stores it.
type Dot1xConfig struct {
	RadiusServer             Dot1xRadiusServerView `json:"radiusServer"`
	ReauthenticationInterval int                   `json:"reauthenticationInterval"`
	ReauthTimeoutIgnore      bool                  `json:"reauthTimeoutIgnore"`
	TxIdentityRequest        Dot1xTxIdentityView   `json:"txIdentityRequest"`
	PreAuthLldp              string                `json:"preAuthLldp"`
	// Version goes in Dot1xWriteOptions.Version for the next write.
	Version            int64             `json:"version"`
	Status             Dot1xConfigStatus `json:"status"`
	TenantCount        int               `json:"tenantCount"`
	DynamicTenantCount int               `json:"dynamicTenantCount"`
}

// Dot1xWarning is a non-fatal remark FM makes about a write.
type Dot1xWarning struct {
	Code    string `json:"code"`
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

// Dot1xLeafResult is one leaf's outcome in a job.
type Dot1xLeafResult struct {
	Hostname     string `json:"hostname"`
	State        string `json:"state"` // pending, applying, applied, no_change, failed, skipped
	NvueRevision string `json:"nvueRevision,omitempty"`
	ErrorCode    string `json:"errorCode,omitempty"`
	Message      string `json:"message,omitempty"`
}

// Dot1xJobProgress counts the leaves of a job by outcome.
type Dot1xJobProgress struct {
	Total     int `json:"total"`
	Succeeded int `json:"succeeded"`
	NoChange  int `json:"noChange"`
	Failed    int `json:"failed"`
	Skipped   int `json:"skipped"`
	Pending   int `json:"pending"`
}

// Dot1xJob is the job a write ran or queued. An async write's job is also an
// operation: Operations.Get(ctx, job.ID) follows it.
type Dot1xJob struct {
	ID         string            `json:"id"`
	Type       string            `json:"type"` // dot1x_config.apply, .sync or .delete
	Fabric     string            `json:"fabric,omitempty"`
	State      string            `json:"state"` // queued, running, succeeded, partially_succeeded, failed
	Message    string            `json:"message,omitempty"`
	OnFailure  string            `json:"onFailure,omitempty"`
	Disruptive bool              `json:"disruptive"`
	Progress   Dot1xJobProgress  `json:"progress"`
	Leaves     []Dot1xLeafResult `json:"leaves"`
	StartedAt  string            `json:"startedAt,omitempty"`
	FinishedAt string            `json:"finishedAt,omitempty"`
}

// Dot1xNvueOperation is one NVUE call a dry run would make on a leaf.
type Dot1xNvueOperation struct {
	Method string                 `json:"method"`
	Path   string                 `json:"path"`
	Body   map[string]interface{} `json:"body,omitempty"`
}

// Dot1xLeafPlan is the NVUE calls a dry run would make on one leaf.
type Dot1xLeafPlan struct {
	Hostname   string               `json:"hostname"`
	Operations []Dot1xNvueOperation `json:"operations"`
}

// Dot1xWriteResult is what a write to the configuration returns.
//
// Config is nil once a delete has removed the configuration. Job is nil for a
// dry run, which fills Plan instead. An async write (the ...Async methods)
// returns while the job runs, with OperationID set.
type Dot1xWriteResult struct {
	Config            *Dot1xConfig    `json:"config"`
	Warnings          []Dot1xWarning  `json:"warnings,omitempty"`
	Job               *Dot1xJob       `json:"job,omitempty"`
	Plan              []Dot1xLeafPlan `json:"plan,omitempty"`
	OperationID       string          `json:"operationId,omitempty"`
	WebhookRegistered *bool           `json:"webhookRegistered,omitempty"`
}

// Dot1xLeafDrift is how one east-west leaf compares with the configuration.
type Dot1xLeafDrift struct {
	Hostname    string   `json:"hostname"`
	State       string   `json:"state"` // in_sync, drifted or unreachable
	Differences []string `json:"differences,omitempty"`
	Message     string   `json:"message,omitempty"`
}

// Dot1xDrift is the result of GetDrift.
type Dot1xDrift struct {
	Leaves []Dot1xLeafDrift `json:"leaves"`
}

// TenantAllocationMode is the result of SetTenantAllocationMode.
type TenantAllocationMode struct {
	FabricName     string `json:"fabricName"`
	TenantName     string `json:"tenantName"`
	AllocationMode string `json:"allocationMode"`
}

// ─── Session types ──────────────────────────────────────────────────────────

// Dot1xSession is the live 802.1X state of one dynamic port.
type Dot1xSession struct {
	Hostname    string `json:"hostname"`
	Interface   string `json:"interface"`
	ServerName  string `json:"serverName,omitempty"`
	TenantName  string `json:"tenantName,omitempty"`
	ExpectedVrf string `json:"expectedVrf,omitempty"`
	State       string `json:"state"` // a Dot1xSessionState* value
	ActualVrf   string `json:"actualVrf,omitempty"`
	Username    string `json:"username,omitempty"`
	MacAddress  string `json:"macAddress,omitempty"`
	AuthType    string `json:"authType,omitempty"`
	SessionID   string `json:"sessionId,omitempty"`
}

// Dot1xSessionPage is one page of sessions. Pass NextCursor back in
// Dot1xSessionQuery.Cursor for the next page; it is empty on the last one.
// UnreachableLeaves lists leaves whose sessions could not be read.
type Dot1xSessionPage struct {
	Sessions          []Dot1xSession `json:"sessions"`
	Total             int            `json:"total"`
	NextCursor        string         `json:"nextCursor,omitempty"`
	UnreachableLeaves []string       `json:"unreachableLeaves,omitempty"`
}

// Dot1xSessionQuery filters a sessions query. Empty fields are not sent.
type Dot1xSessionQuery struct {
	// TenantName filters the fabric-wide query by tenant. Not used by
	// ListTenantSessions, which takes the tenant in the path.
	TenantName string
	Hostname   string
	ServerName string
	// State is one of the Dot1xSessionState* values.
	State string
	// IncludeUnallocated adds the dynamic ports no tenant owns. Fabric-wide
	// query only.
	IncludeUnallocated *bool
	// Limit is the page size, 1..MaxDot1xSessionPageSize; 0 takes FM's
	// default (100).
	Limit int
	// Cursor is the NextCursor of the previous page.
	Cursor string
}

// Dot1xPort names one leaf port.
type Dot1xPort struct {
	Hostname  string `json:"hostname"`
	Interface string `json:"interface"`
}

// Dot1xReauthPort is one port's outcome of a re-authentication.
type Dot1xReauthPort struct {
	Hostname   string `json:"hostname"`
	Interface  string `json:"interface"`
	MacAddress string `json:"macAddress,omitempty"`
	// Result is deauthenticated, no_session, skipped_radius_unreachable or failed.
	Result    string `json:"result"`
	ErrorCode string `json:"errorCode,omitempty"`
	Message   string `json:"message,omitempty"`
}

// Dot1xReauthResult is the result of Reauthenticate.
type Dot1xReauthResult struct {
	TenantName      string            `json:"tenantName"`
	Deauthenticated int               `json:"deauthenticated"`
	Skipped         int               `json:"skipped"`
	Failed          int               `json:"failed"`
	Ports           []Dot1xReauthPort `json:"ports"`
}

// ─── RADIUS export types ────────────────────────────────────────────────────

// Dot1xRadiusVendor is the vendor-specific attribute that carries the VRF.
type Dot1xRadiusVendor struct {
	Name        string `json:"name"`
	ID          int    `json:"id"`
	Attribute   string `json:"attribute"`
	AttributeID int    `json:"attributeId"`
	Type        string `json:"type"`
}

// Dot1xRadiusClient is one leaf as a RADIUS client.
type Dot1xRadiusClient struct {
	Hostname      string `json:"hostname"`
	NasIPAddress  string `json:"nasIpAddress"`
	NasIdentifier string `json:"nasIdentifier"`
}

// Dot1xRadiusPortMapping maps one dynamic-tenant port to its tenant's VRF.
type Dot1xRadiusPortMapping struct {
	NasIdentifier string `json:"nasIdentifier"`
	NasPortID     string `json:"nasPortId"`
	VrfName       string `json:"vrfName"`
	TenantName    string `json:"tenantName"`
	ServerName    string `json:"serverName"`
}

// Dot1xRadiusExport is the data a RADIUS server needs: the leaves as clients
// and one port-to-VRF rule per dynamic-tenant port. Never the shared secret.
type Dot1xRadiusExport struct {
	Vendor       Dot1xRadiusVendor        `json:"vendor"`
	Clients      []Dot1xRadiusClient      `json:"clients"`
	PortMappings []Dot1xRadiusPortMapping `json:"portMappings"`
}

// ─── Errors ─────────────────────────────────────────────────────────────────

// Dot1xErrorCode returns FM's error code (error.code of the response body,
// e.g. "DOT1X_NOT_CONFIGURED", "DISRUPTION_NOT_ACKNOWLEDGED",
// "PRECONDITION_FAILED") from an error a Dot1x call returned, or "" when err
// carries none. The full body, with the job or per-port results of a failed
// write or re-authentication in its "data", is in the APIError's
// ResponseBody.
func Dot1xErrorCode(err error) string {
	var apiErr *ones_gfx.APIError
	if !errors.As(err, &apiErr) {
		// The typed errors embed APIError by value.
		var br *ones_gfx.BadRequestError
		var nf *ones_gfx.NotFoundError
		var cf *ones_gfx.ConflictError
		var au *ones_gfx.AuthenticationError
		var se *ones_gfx.ServerError
		switch {
		case errors.As(err, &br):
			apiErr = &br.APIError
		case errors.As(err, &nf):
			apiErr = &nf.APIError
		case errors.As(err, &cf):
			apiErr = &cf.APIError
		case errors.As(err, &au):
			apiErr = &au.APIError
		case errors.As(err, &se):
			apiErr = &se.APIError
		default:
			return ""
		}
	}
	body, ok := apiErr.ResponseBody.(map[string]interface{})
	if !ok {
		return ""
	}
	if e, ok := body["error"].(map[string]interface{}); ok {
		if code, ok := e["code"].(string); ok {
			return code
		}
	}
	// Some FM errors put the code at the top level.
	if code, ok := body["error"].(string); ok {
		return code
	}
	return ""
}

// ─── Configuration ──────────────────────────────────────────────────────────

func dot1xConfigPath(fabricName string) string {
	return "fabrics/" + fabricName + "/dot1x/config"
}

// GetConfig returns the fabric's 802.1X configuration.
// Maps to GET /fabrics/{fabricName}/dot1x/config.
//
// A fabric without one answers 404 with code DOT1X_NOT_CONFIGURED; an unknown
// fabric answers 404 NOT_FOUND.
func (r *Dot1xResource) GetConfig(ctx context.Context, fabricName string) (*Dot1xConfig, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	return ones_gfx.Call[Dot1xConfig](r.transport, "GET", dot1xConfigPath(fabricName), nil, ones_gfx.OperationModeSynchronous, nil)
}

// PutConfig creates the configuration, or replaces it whole, and pushes it to
// every east-west leaf; it returns once the job has finished.
// Maps to PUT /fabrics/{fabricName}/dot1x/config.
//
// Creating needs no Version; replacing needs wo.Version (or wo.AnyVersion).
// A job that fails on a leaf is returned as an error whose ResponseBody
// carries the job.
func (r *Dot1xResource) PutConfig(ctx context.Context, fabricName string, config Dot1xConfigRequest, wo *Dot1xWriteOptions, opts ...ones_gfx.CallOption) (*Dot1xWriteResult, error) {
	return r.writeConfig("PUT", fabricName, config, wo, ones_gfx.OperationModeSynchronous, opts)
}

// PutConfigAsync is PutConfig returning as soon as FM has accepted the job
// (202, with OperationID). Follow it with Operations.Get; WithWebhook asks
// for push delivery and WithIdempotencyKey makes a retry replay-safe.
func (r *Dot1xResource) PutConfigAsync(ctx context.Context, fabricName string, config Dot1xConfigRequest, wo *Dot1xWriteOptions, opts ...ones_gfx.CallOption) (*Dot1xWriteResult, error) {
	return r.writeConfig("PUT", fabricName, config, wo, ones_gfx.OperationModeAsyncPoll, opts)
}

// PatchConfig changes only the fields set in config and pushes the result to
// every east-west leaf. wo.Version (or wo.AnyVersion) is required.
// Maps to PATCH /fabrics/{fabricName}/dot1x/config.
func (r *Dot1xResource) PatchConfig(ctx context.Context, fabricName string, config Dot1xConfigRequest, wo *Dot1xWriteOptions, opts ...ones_gfx.CallOption) (*Dot1xWriteResult, error) {
	return r.writeConfig("PATCH", fabricName, config, wo, ones_gfx.OperationModeSynchronous, opts)
}

// PatchConfigAsync is PatchConfig returning once FM has accepted the job.
func (r *Dot1xResource) PatchConfigAsync(ctx context.Context, fabricName string, config Dot1xConfigRequest, wo *Dot1xWriteOptions, opts ...ones_gfx.CallOption) (*Dot1xWriteResult, error) {
	return r.writeConfig("PATCH", fabricName, config, wo, ones_gfx.OperationModeAsyncPoll, opts)
}

// DeleteConfig removes 802.1X from every east-west leaf and then the stored
// configuration. wo.Version (or wo.AnyVersion) is required; wo.OnFailure is
// the only other option used.
// Maps to DELETE /fabrics/{fabricName}/dot1x/config.
//
// Refused with 409 DYNAMIC_TENANTS_EXIST while a tenant is dynamic.
func (r *Dot1xResource) DeleteConfig(ctx context.Context, fabricName string, wo *Dot1xWriteOptions, opts ...ones_gfx.CallOption) (*Dot1xWriteResult, error) {
	return r.action("DELETE", fabricName, dot1xConfigPath(fabricName), wo, ones_gfx.OperationModeSynchronous, opts)
}

// DeleteConfigAsync is DeleteConfig returning once FM has accepted the job.
func (r *Dot1xResource) DeleteConfigAsync(ctx context.Context, fabricName string, wo *Dot1xWriteOptions, opts ...ones_gfx.CallOption) (*Dot1xWriteResult, error) {
	return r.action("DELETE", fabricName, dot1xConfigPath(fabricName), wo, ones_gfx.OperationModeAsyncPoll, opts)
}

// SyncConfig pushes the stored configuration to every east-west leaf again,
// repairing drift and covering leaves added since. onFailure is one of the
// Dot1xOnFailure* values, or empty for FM's default.
// Maps to POST /fabrics/{fabricName}/dot1x/config/sync.
func (r *Dot1xResource) SyncConfig(ctx context.Context, fabricName, onFailure string, opts ...ones_gfx.CallOption) (*Dot1xWriteResult, error) {
	return r.action("POST", fabricName, dot1xConfigPath(fabricName)+"/sync", &Dot1xWriteOptions{OnFailure: onFailure}, ones_gfx.OperationModeSynchronous, opts)
}

// SyncConfigAsync is SyncConfig returning once FM has accepted the job.
func (r *Dot1xResource) SyncConfigAsync(ctx context.Context, fabricName, onFailure string, opts ...ones_gfx.CallOption) (*Dot1xWriteResult, error) {
	return r.action("POST", fabricName, dot1xConfigPath(fabricName)+"/sync", &Dot1xWriteOptions{OnFailure: onFailure}, ones_gfx.OperationModeAsyncPoll, opts)
}

// GetDrift reads every east-west leaf and reports how each compares with the
// configuration.
// Maps to GET /fabrics/{fabricName}/dot1x/config/drift.
func (r *Dot1xResource) GetDrift(ctx context.Context, fabricName string) (*Dot1xDrift, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	return ones_gfx.Call[Dot1xDrift](r.transport, "GET", dot1xConfigPath(fabricName)+"/drift", nil, ones_gfx.OperationModeSynchronous, nil)
}

// dot1xWebhookFields are the webhook fields every configuration write accepts.
type dot1xWebhookFields struct {
	EnableWebhook *bool    `json:"enableWebhook,omitempty"`
	WebhookURL    string   `json:"webhookUrl,omitempty"`
	WebhookEvents []string `json:"webhookEvents,omitempty"`
}

// dot1xWebhook sends WithWebhook's fields on an async write only: FM delivers
// webhooks for async jobs, and a sync write has nothing to deliver.
func dot1xWebhook(rc ones_gfx.ResolvedCall, mode ones_gfx.OperationMode) dot1xWebhookFields {
	if rc.WebhookURL == "" || mode == ones_gfx.OperationModeSynchronous {
		return dot1xWebhookFields{}
	}
	enabled := true
	return dot1xWebhookFields{EnableWebhook: &enabled, WebhookURL: rc.WebhookURL, WebhookEvents: rc.WebhookEvents}
}

// reqOpts builds the transport options of a write: the call options plus
// If-Match.
func (wo *Dot1xWriteOptions) reqOpts(rc ones_gfx.ResolvedCall) *ones_gfx.ReqOpts {
	ro := rc.ReqOpts()
	if wo != nil {
		switch {
		case wo.AnyVersion:
			ro.IfMatch = "*"
		case wo.Version > 0:
			ro.IfMatch = `"` + strconv.FormatInt(wo.Version, 10) + `"`
		}
	}
	return ro
}

func (wo *Dot1xWriteOptions) validate() error {
	if wo == nil {
		return nil
	}
	if wo.Version < 0 {
		return invalid("Version", "%d is not a configuration version", wo.Version)
	}
	return optOneOf("OnFailure", wo.OnFailure, Dot1xOnFailureStop, Dot1xOnFailureContinue)
}

func (r *Dot1xResource) writeConfig(method, fabricName string, config Dot1xConfigRequest, wo *Dot1xWriteOptions, mode ones_gfx.OperationMode, opts []ones_gfx.CallOption) (*Dot1xWriteResult, error) {
	if err := firstErr(
		pathName("fabricName", fabricName),
		wo.validate(),
		optOneOf("PreAuthLldp", config.PreAuthLldp, Dot1xPreAuthLldpNone, Dot1xPreAuthLldpIngress, Dot1xPreAuthLldpEgress, Dot1xPreAuthLldpBoth),
	); err != nil {
		return nil, err
	}
	if method == "PUT" && (config.RadiusServer == nil || config.RadiusServer.Address == "" || config.RadiusServer.SharedSecret == "") {
		return nil, invalid("RadiusServer", "PUT needs the RADIUS server's address and shared secret")
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	body := struct {
		Dot1xConfigRequest
		OnFailure string `json:"onFailure,omitempty"`
		dot1xWebhookFields
	}{Dot1xConfigRequest: config, dot1xWebhookFields: dot1xWebhook(rc, mode)}
	q := url.Values{}
	if wo != nil {
		body.OnFailure = wo.OnFailure
		if wo.AcknowledgeDisruption {
			q.Set("acknowledgeDisruption", "true")
		}
		if wo.DryRun {
			q.Set("dry_run", "true")
		}
	}
	ro := wo.reqOpts(rc)
	ro.Query = q
	return ones_gfx.Call[Dot1xWriteResult](r.transport, method, dot1xConfigPath(fabricName), body, mode, ro)
}

// action runs DELETE and sync, whose body takes only onFailure and webhook
// fields.
func (r *Dot1xResource) action(method, fabricName, path string, wo *Dot1xWriteOptions, mode ones_gfx.OperationMode, opts []ones_gfx.CallOption) (*Dot1xWriteResult, error) {
	if err := firstErr(pathName("fabricName", fabricName), wo.validate()); err != nil {
		return nil, err
	}
	if wo != nil && (wo.AcknowledgeDisruption || wo.DryRun) {
		return nil, invalid("Dot1xWriteOptions", "AcknowledgeDisruption and DryRun apply to PUT and PATCH only")
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	body := struct {
		OnFailure string `json:"onFailure,omitempty"`
		dot1xWebhookFields
	}{dot1xWebhookFields: dot1xWebhook(rc, mode)}
	if wo != nil {
		body.OnFailure = wo.OnFailure
	}
	var payload any
	if body.OnFailure != "" || body.WebhookURL != "" {
		payload = body
	}
	return ones_gfx.Call[Dot1xWriteResult](r.transport, method, path, payload, mode, wo.reqOpts(rc))
}

// ─── Tenant allocation mode ─────────────────────────────────────────────────

// SetTenantAllocationMode switches a tenant between "static" and "dynamic"
// (ones_gfx.TenantAllocationMode*). Allowed only while no server is allocated
// to the tenant (409 TENANT_HAS_ALLOCATED_SERVERS otherwise); "dynamic" needs
// the fabric's 802.1X configuration (409 DOT1X_NOT_CONFIGURED).
// Maps to PATCH /fabrics/{fabricName}/tenants/{tenantName}/allocation-mode.
func (r *Dot1xResource) SetTenantAllocationMode(ctx context.Context, fabricName, tenantName, mode string, opts ...ones_gfx.CallOption) (*TenantAllocationMode, error) {
	if err := firstErr(fabricTenant(fabricName, tenantName), allocationMode(mode)); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	body := map[string]string{"allocationMode": mode}
	return ones_gfx.Call[TenantAllocationMode](r.transport, "PATCH", "fabrics/"+fabricName+"/tenants/"+tenantName+"/allocation-mode", body, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
}

// ─── Sessions ───────────────────────────────────────────────────────────────

// ListSessions returns one page of the live 802.1X state of the fabric's
// dynamic ports, read from the leaves.
// Maps to GET /fabrics/{fabricName}/dot1x/sessions.
func (r *Dot1xResource) ListSessions(ctx context.Context, fabricName string, query Dot1xSessionQuery) (*Dot1xSessionPage, error) {
	if err := firstErr(pathName("fabricName", fabricName), query.validate()); err != nil {
		return nil, err
	}
	q := query.values()
	if query.TenantName != "" {
		q.Set("tenantName", query.TenantName)
	}
	if query.IncludeUnallocated != nil {
		q.Set("includeUnallocated", strconv.FormatBool(*query.IncludeUnallocated))
	}
	return r.sessionPage("fabrics/"+fabricName+"/dot1x/sessions", q)
}

// ListTenantSessions returns one page of sessions on one tenant's ports.
// query.TenantName and query.IncludeUnallocated are not used here.
// Maps to GET /fabrics/{fabricName}/tenants/{tenantName}/dot1x/sessions.
func (r *Dot1xResource) ListTenantSessions(ctx context.Context, fabricName, tenantName string, query Dot1xSessionQuery) (*Dot1xSessionPage, error) {
	if err := firstErr(fabricTenant(fabricName, tenantName), query.validate()); err != nil {
		return nil, err
	}
	if query.TenantName != "" || query.IncludeUnallocated != nil {
		return nil, invalid("Dot1xSessionQuery", "TenantName and IncludeUnallocated apply to ListSessions only")
	}
	return r.sessionPage("fabrics/"+fabricName+"/tenants/"+tenantName+"/dot1x/sessions", query.values())
}

// ListAllSessions follows NextCursor from query.Cursor until the last page and
// returns every session, with Total and UnreachableLeaves from the pages
// read. With tenantName set it reads ListTenantSessions instead. query.Limit
// 0 reads pages of MaxDot1xSessionPageSize.
func (r *Dot1xResource) ListAllSessions(ctx context.Context, fabricName, tenantName string, query Dot1xSessionQuery) (*Dot1xSessionPage, error) {
	if query.Limit == 0 {
		query.Limit = MaxDot1xSessionPageSize
	}
	out := &Dot1xSessionPage{Sessions: []Dot1xSession{}}
	seenLeaf := map[string]bool{}
	seenCursor := map[string]bool{}
	for {
		var page *Dot1xSessionPage
		var err error
		if tenantName != "" {
			page, err = r.ListTenantSessions(ctx, fabricName, tenantName, query)
		} else {
			page, err = r.ListSessions(ctx, fabricName, query)
		}
		if err != nil {
			return nil, err
		}
		if page == nil {
			return out, nil
		}
		out.Sessions = append(out.Sessions, page.Sessions...)
		out.Total = page.Total
		for _, l := range page.UnreachableLeaves {
			if !seenLeaf[l] {
				seenLeaf[l] = true
				out.UnreachableLeaves = append(out.UnreachableLeaves, l)
			}
		}
		// A cursor seen before would loop forever; stop instead.
		if page.NextCursor == "" || seenCursor[page.NextCursor] {
			return out, nil
		}
		seenCursor[page.NextCursor] = true
		query.Cursor = page.NextCursor
	}
}

func (q Dot1xSessionQuery) validate() error {
	if q.Limit < 0 || q.Limit > MaxDot1xSessionPageSize {
		return invalid("Limit", "%d is not allowed: want 1..%d, or 0 for FM's default", q.Limit, MaxDot1xSessionPageSize)
	}
	return optOneOf("State", q.State,
		Dot1xSessionStateBound, Dot1xSessionStateBoundRadiusUnreachable, Dot1xSessionStateAwaitingAuthentication,
		Dot1xSessionStateRejected, Dot1xSessionStateVrfMismatch, Dot1xSessionStateUnallocatedBound,
		Dot1xSessionStateUnallocated, Dot1xSessionStateUnknown)
}

// values holds the filters both session endpoints share.
func (q Dot1xSessionQuery) values() url.Values {
	v := url.Values{}
	if q.Hostname != "" {
		v.Set("hostname", q.Hostname)
	}
	if q.ServerName != "" {
		v.Set("serverName", q.ServerName)
	}
	if q.State != "" {
		v.Set("state", q.State)
	}
	if q.Limit > 0 {
		v.Set("limit", strconv.Itoa(q.Limit))
	}
	if q.Cursor != "" {
		v.Set("cursor", q.Cursor)
	}
	return v
}

func (r *Dot1xResource) sessionPage(path string, q url.Values) (*Dot1xSessionPage, error) {
	return ones_gfx.Call[Dot1xSessionPage](r.transport, "GET", path, nil, ones_gfx.OperationModeSynchronous, &ones_gfx.ReqOpts{Query: q})
}

// ─── Re-authentication ──────────────────────────────────────────────────────

// Reauthenticate ends the authorized 802.1X sessions on a dynamic tenant's
// ports (all of them, or only ports) so that the hosts log in again and pick
// up RADIUS changes now. force skips FM's check that the RADIUS server is
// reachable.
// Maps to POST /fabrics/{fabricName}/tenants/{tenantName}/dot1x/reauthenticate.
//
// When a port fails, FM answers with the status and code of the first failure
// and every port's result in the error's ResponseBody "data".
func (r *Dot1xResource) Reauthenticate(ctx context.Context, fabricName, tenantName string, ports []Dot1xPort, force bool, opts ...ones_gfx.CallOption) (*Dot1xReauthResult, error) {
	if err := fabricTenant(fabricName, tenantName); err != nil {
		return nil, err
	}
	for i, p := range ports {
		if err := firstErr(required("ports["+strconv.Itoa(i)+"].hostname", p.Hostname), required("ports["+strconv.Itoa(i)+"].interface", p.Interface)); err != nil {
			return nil, err
		}
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	ro := rc.ReqOpts()
	if force {
		ro.Query = url.Values{"force": []string{"true"}}
	}
	var body any
	if len(ports) > 0 {
		body = map[string][]Dot1xPort{"ports": ports}
	}
	return ones_gfx.Call[Dot1xReauthResult](r.transport, "POST", "fabrics/"+fabricName+"/tenants/"+tenantName+"/dot1x/reauthenticate", body, ones_gfx.OperationModeSynchronous, ro)
}

// ─── RADIUS export ──────────────────────────────────────────────────────────

// GetRadiusExport returns the data a RADIUS server needs to authorize the
// fabric's dynamic ports.
// Maps to GET /fabrics/{fabricName}/dot1x/radius-export.
func (r *Dot1xResource) GetRadiusExport(ctx context.Context, fabricName string) (*Dot1xRadiusExport, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	return ones_gfx.Call[Dot1xRadiusExport](r.transport, "GET", "fabrics/"+fabricName+"/dot1x/radius-export", nil, ones_gfx.OperationModeSynchronous, nil)
}

// GetRadiusExportFreeRadius returns the same data rendered as FreeRADIUS
// configuration text.
// Maps to GET /fabrics/{fabricName}/dot1x/radius-export?format=freeradius.
func (r *Dot1xResource) GetRadiusExportFreeRadius(ctx context.Context, fabricName string) (string, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return "", err
	}
	ro := &ones_gfx.ReqOpts{
		Query: url.Values{"format": []string{"freeradius"}},
		// FM answers text/plain; an Accept of only application/json gets 406.
		Accept: "text/plain, */*",
	}
	res, err := ones_gfx.Call[string](r.transport, "GET", "fabrics/"+fabricName+"/dot1x/radius-export", nil, ones_gfx.OperationModeSynchronous, ro)
	if err != nil || res == nil {
		return "", err
	}
	return *res, nil
}

// ─── Validation helpers ─────────────────────────────────────────────────────

// optOneOf allows "" (not sent) or one of the allowed values.
func optOneOf(field, v string, allowed ...string) error {
	if v == "" {
		return nil
	}
	for _, a := range allowed {
		if v == a {
			return nil
		}
	}
	return invalid(field, "%q is not valid: want one of %v", v, allowed)
}

// allocationMode checks a required tenant allocation mode.
func allocationMode(v string) error {
	if v == "" {
		return invalid("allocationMode", "must not be empty")
	}
	return optAllocationMode(v)
}

// optAllocationMode allows "" (FM's default, static) or a known mode.
func optAllocationMode(v string) error {
	return optOneOf("allocationMode", v, ones_gfx.TenantAllocationModeStatic, ones_gfx.TenantAllocationModeDynamic)
}
