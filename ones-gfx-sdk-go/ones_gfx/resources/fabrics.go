package resources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx"
)

// FabricsResource covers the fabric endpoints: listing (GET /fabrics), the
// fabric record lifecycle (getAllFabrics, getFabricByName, addFabricData,
// editFabricData, delFabricData, updateFabricStatus), topology checks and
// fabric-wide NetOps. Fabric simulations are on FabricSimsResource.
type FabricsResource struct {
	transport *ones_gfx.Transport
}

// NewFabricsResource constructs a FabricsResource.
func NewFabricsResource(transport *ones_gfx.Transport) *FabricsResource {
	return &FabricsResource{transport: transport}
}

// FabricDtoItem mirrors Cumulus/dto/FabricDto.java (GET /fabrics entries).
type FabricDtoItem struct {
	ID                 int    `json:"id,omitempty"`
	FabricName         string `json:"fabricName,omitempty"`
	Description        string `json:"description,omitempty"`
	NumOfSUs           int    `json:"numOfSUs,omitempty"`
	MaxNumOfSUs        int    `json:"maxNumOfSUs,omitempty"`
	EWTenantAware      bool   `json:"ewTenantAware,omitempty"`
	NSTenantAware      bool   `json:"nsTenantAware,omitempty"`
	DefaultStorageName string `json:"defaultStorageName,omitempty"`
	Cnpq               string `json:"cnpq,omitempty"`
	CreatedAt          string `json:"createdAt,omitempty"`
	UpdatedAt          string `json:"updatedAt,omitempty"`
}

// FabricsListResponse is the GET /fabrics body: {"fabrics": [...]}.
type FabricsListResponse struct {
	Fabrics []FabricDtoItem `json:"fabrics"`
}

// ListDTOs returns the FabricDto projection. Maps to GET /fabrics.
func (r *FabricsResource) ListDTOs(ctx context.Context) (*FabricsListResponse, error) {
	return ones_gfx.Call[FabricsListResponse](r.transport, "GET", "fabrics", nil, ones_gfx.OperationModeSynchronous, nil)
}

// TopologyYAML returns the fabric's topology YAML (the file it was deployed
// from).
// Maps to GET /fabrics/{fabricName} on the ONES gateway, served at the root
// rather than under /api/fm. The gateway answers 404 NOT_FOUND when it has no
// topology for the fabric.
func (r *FabricsResource) TopologyYAML(ctx context.Context, fabricName string, opts ...ones_gfx.CallOption) (string, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return "", err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	ro := rc.ReqOpts()
	ro.Accept = "application/x-yaml, application/json"
	// The leading "/" resolves against the host root, not the /api/fm/ base.
	res, err := ones_gfx.Call[string](r.transport, "GET", "/fabrics/"+url.PathEscape(fabricName), nil, ones_gfx.OperationModeSynchronous, ro)
	if err != nil || res == nil {
		return "", err
	}
	return *res, nil
}

// NSInterfaces returns each host's north-south interfaces on a fabric: it
// fetches TopologyYAML and reduces it with ones_gfx.ExtractNSInterfaces.
// opts.FabricName defaults to fabricName; opts.LeafPatterns to
// ones_gfx.DefaultNSLeafPatterns (^leaf-cn, ^leaf-fn, ^leaf-sn).
// Render the result with its YAML method.
func (r *FabricsResource) NSInterfaces(ctx context.Context, fabricName string, opts ones_gfx.NSInterfaceOptions, callOpts ...ones_gfx.CallOption) (*ones_gfx.NSInterfaces, error) {
	text, err := r.TopologyYAML(ctx, fabricName, callOpts...)
	if err != nil {
		return nil, err
	}
	if opts.FabricName == "" {
		opts.FabricName = fabricName
	}
	return ones_gfx.ExtractNSInterfaces([]byte(text), opts)
}

// ─── Fabric record lifecycle ────────────────────────────────────────────────

// Values FM accepts for the enum-typed fields of a fabric (Models/Fabrics.java
// and SDK/lib/Types.java). The fields stay plain strings so a value added on
// the server still decodes; the request validators check against these.
const (
	FabricOrchestrationNotStarted          = "NOT_STARTED"
	FabricOrchestrationInProgress          = "IN_PROGRESS"
	FabricOrchestrationConfigFailed        = "CONFIG_FAILED"
	FabricOrchestrationConfigSuccess       = "CONFIG_SUCCESS"
	FabricOrchestrationVerificationFailed  = "VERIFICATION_FAILED"
	FabricOrchestrationVerificationSuccess = "VERIFICATION_SUCCESS"
	FabricOrchestrationValidateOnlyFailed  = "VALIDATE_ONLY_FAILED"
	FabricOrchestrationValidateOnlySuccess = "VALIDATE_ONLY_SUCCESS"

	DeploymentTypeDefault         = "DEFAULT"
	DeploymentTypeBrownfield      = "BROWNFIELD"
	DeploymentTypePartialConfig   = "PARTIAL_CONFIG"
	DeploymentTypeAlreadyDeployed = "ALREADY_DEPLOYED"

	GpuScaleModeScaleOutEth        = "SCALE_OUT_ETH"
	GpuScaleModeScaleOutIB         = "SCALE_OUT_IB"
	GpuScaleModeScaleOutScaleUpEth = "SCALE_OUT_SCALE_UP_ETH"
	GpuScaleModeScaleOutScaleUpIB  = "SCALE_OUT_SCALE_UP_IB"
	GpuScaleModeScaleNone          = "SCALE_NONE"

	EwConfigManagerONES = "ONES"
	EwConfigManagerNVCM = "NVCM"

	GatewayWriterModeExternal = "EXTERNAL"
	GatewayWriterModeONES     = "ONES"
)

var (
	fabricOrchestrationStatuses = []string{FabricOrchestrationNotStarted, FabricOrchestrationInProgress,
		FabricOrchestrationConfigFailed, FabricOrchestrationConfigSuccess, FabricOrchestrationVerificationFailed,
		FabricOrchestrationVerificationSuccess, FabricOrchestrationValidateOnlyFailed, FabricOrchestrationValidateOnlySuccess}
	fabricDeploymentTypes = []string{DeploymentTypeDefault, DeploymentTypeBrownfield, DeploymentTypePartialConfig, DeploymentTypeAlreadyDeployed}
	fabricGpuScaleModes   = []string{GpuScaleModeScaleOutEth, GpuScaleModeScaleOutIB, GpuScaleModeScaleOutScaleUpEth,
		GpuScaleModeScaleOutScaleUpIB, GpuScaleModeScaleNone}
	fabricEwConfigManagers   = []string{EwConfigManagerONES, EwConfigManagerNVCM}
	fabricGatewayWriterModes = []string{GatewayWriterModeExternal, GatewayWriterModeONES}
	// Types.NOS: FM binds these case-sensitively (lower case).
	fabricNOSTypes = []string{"sonic", "ios", "eos", "cumulus", "server", "sonic_ccs_fmcli_integrated", "ocnos", "h3c"}
)

// Fabric mirrors Models/Fabrics.java, the full fabric record returned by
// GET /getAllFabrics and GET /getFabricByName/{name}. GET /fabrics returns the
// smaller FabricDtoItem projection instead.
//
// Nullable Java columns are pointers, so "not set" is distinguishable from
// false or 0. Extra collects any key this SDK does not model yet.
type Fabric struct {
	ID          int64  `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	Type        string `json:"type,omitempty"`
	Status      string `json:"status,omitempty"`
	Description string `json:"description,omitempty"`

	// OrchestrationStatus is the Day-0 rollup (FabricOrchestration* values).
	OrchestrationStatus string `json:"orchestrationStatus,omitempty"`
	// ValidateOnlyError is why the last validate-only run failed before its
	// LLDP check; set only while OrchestrationStatus is VALIDATE_ONLY_FAILED.
	ValidateOnlyError string `json:"validateOnlyError,omitempty"`

	NumOfSus              *int   `json:"numOfSus,omitempty"`
	MaxNumOfSus           *int   `json:"maxNumOfSus,omitempty"`
	Dedicated             *bool  `json:"dedicated,omitempty"`
	Hybrid                *bool  `json:"hybrid,omitempty"`
	IsDPUFabric           *bool  `json:"isDPUFabric,omitempty"`
	IsEvpnMhFabric        *bool  `json:"isEvpnMhFabric,omitempty"`
	StartingSubnetGpu     *int   `json:"startingSubnetGpu,omitempty"`
	StartingSubnetCpu     string `json:"startingSubnetCpu,omitempty"`
	StartingSubnetTenants string `json:"startingSubnetTenants,omitempty"`
	StartingSubnetStorage string `json:"startingSubnetStorage,omitempty"`
	SimulationID          *int   `json:"simulationId,omitempty"`
	Intent                string `json:"intent,omitempty"`
	EwTenantAware         *bool  `json:"ewTenantAware,omitempty"`
	StorageTenantAware    *bool  `json:"storageTenantAware,omitempty"`
	IsOnesControlled      *bool  `json:"isOnesControlled,omitempty"`
	SuHostCnt             string `json:"suHostCnt,omitempty"`
	IsVxlanFabric         *bool  `json:"isVxlanFabric,omitempty"`
	NodeType              string `json:"nodeType,omitempty"`
	DeploymentType        string `json:"deploymentType,omitempty"`
	SpineEvpnConfigured   *bool  `json:"spineEvpnConfigured,omitempty"`
	Isimported            bool   `json:"isimported"`
	GpuScaleMode          string `json:"gpuScaleMode,omitempty"`
	// Cnpq is the fabric's congestion-notification profile; FM stores "ucq6"
	// when a fabric is created without one.
	Cnpq string `json:"cnpq,omitempty"`

	UfmURL      string `json:"ufmUrl,omitempty"`
	UfmUsername string `json:"ufmUsername,omitempty"`
	// UfmPasswordConfigured reports whether a fabric-specific UFM password is
	// stored. FM also echoes the stored password itself as
	// "ufmPasswordEncrypted"; the SDK leaves that key in Extra rather than
	// promote a credential to a typed field.
	UfmPasswordConfigured *bool `json:"ufmPasswordConfigured,omitempty"`

	BorderLeafGatewayMode *bool  `json:"borderLeafGatewayMode,omitempty"`
	GatewayWriterMode     string `json:"gatewayWriterMode,omitempty"`
	EwConfigManager       string `json:"ewConfigManager,omitempty"`
	NicoEnabled           *bool  `json:"nicoEnabled,omitempty"`
	NsSwitchNosType       string `json:"nsSwitchNosType,omitempty"`
	EwSwitchNosType       string `json:"ewSwitchNosType,omitempty"`

	CreatedAt ones_gfx.Timestamp `json:"createdAt,omitempty"`
	UpdatedAt ones_gfx.Timestamp `json:"updatedAt,omitempty"`

	// Extra holds any key this SDK does not model yet.
	Extra map[string]json.RawMessage `json:"-"`
}

var fabricKeys = keySet("id", "name", "type", "status", "description", "orchestrationStatus",
	"validateOnlyError", "numOfSus", "maxNumOfSus", "dedicated", "hybrid", "isDPUFabric", "isEvpnMhFabric",
	"startingSubnetGpu", "startingSubnetCpu", "startingSubnetTenants", "startingSubnetStorage", "simulationId",
	"intent", "ewTenantAware", "storageTenantAware", "isOnesControlled", "suHostCnt", "isVxlanFabric",
	"nodeType", "deploymentType", "spineEvpnConfigured", "isimported", "gpuScaleMode", "cnpq", "ufmUrl",
	"ufmUsername", "ufmPasswordConfigured", "borderLeafGatewayMode", "gatewayWriterMode", "ewConfigManager",
	"nicoEnabled", "nsSwitchNosType", "ewSwitchNosType", "createdAt", "updatedAt")

// UnmarshalJSON decodes the fabric and collects unmodelled keys into Extra.
func (f *Fabric) UnmarshalJSON(data []byte) error {
	type alias Fabric
	if err := json.Unmarshal(data, (*alias)(f)); err != nil {
		return err
	}
	f.Extra = extraKeys(data, fabricKeys)
	return nil
}

// FabricSettings are the writable fields of a fabric, shared by
// AddFabricRequest and EditData. Every field is optional: nil is omitted
// from the body, and on an edit FM leaves an omitted field unchanged.
//
// FM applies further rules that depend on the fabric and the deployment
// (licence tier, EVPN-MH, NVCM / NICo ownership, 802.1X, gateway mode); those
// stay server-side and come back as 400 / 403 / 409 with an error code.
type FabricSettings struct {
	Type        *string `json:"type,omitempty"`
	Description *string `json:"description,omitempty"`
	Status      *string `json:"status,omitempty"`
	// OrchestrationStatus is one of the FabricOrchestration* values.
	OrchestrationStatus *string `json:"orchestrationStatus,omitempty"`

	NumOfSus              *int    `json:"numOfSus,omitempty"`
	MaxNumOfSus           *int    `json:"maxNumOfSus,omitempty"`
	Dedicated             *bool   `json:"dedicated,omitempty"`
	Hybrid                *bool   `json:"hybrid,omitempty"`
	IsDPUFabric           *bool   `json:"isDPUFabric,omitempty"`
	IsEvpnMhFabric        *bool   `json:"isEvpnMhFabric,omitempty"`
	StartingSubnetGpu     *int    `json:"startingSubnetGpu,omitempty"`
	StartingSubnetCpu     *string `json:"startingSubnetCpu,omitempty"`
	StartingSubnetTenants *string `json:"startingSubnetTenants,omitempty"`
	StartingSubnetStorage *string `json:"startingSubnetStorage,omitempty"`
	SimulationID          *int    `json:"simulationId,omitempty"`
	Intent                *string `json:"intent,omitempty"`
	EwTenantAware         *bool   `json:"ewTenantAware,omitempty"`
	StorageTenantAware    *bool   `json:"storageTenantAware,omitempty"`
	IsOnesControlled      *bool   `json:"isOnesControlled,omitempty"`
	SuHostCnt             *string `json:"suHostCnt,omitempty"`
	IsVxlanFabric         *bool   `json:"isVxlanFabric,omitempty"`
	NodeType              *string `json:"nodeType,omitempty"`
	// DeploymentType is one of the DeploymentType* values.
	DeploymentType *string `json:"deploymentType,omitempty"`
	// GpuScaleMode is one of the GpuScaleMode* values.
	GpuScaleMode *string `json:"gpuScaleMode,omitempty"`
	// Cnpq sets the fabric's congestion-notification profile. FM has no
	// dedicated CNPQ route; this field is how it is changed.
	Cnpq *string `json:"cnpq,omitempty"`

	UfmURL      *string `json:"ufmUrl,omitempty"`
	UfmUsername *string `json:"ufmUsername,omitempty"`
	// UfmPassword is sent as FM's "ufmPasswordEncrypted" field. Despite the
	// name, FM takes and stores the password as given.
	UfmPassword *string `json:"ufmPasswordEncrypted,omitempty"`

	BorderLeafGatewayMode *bool `json:"borderLeafGatewayMode,omitempty"`
	// GatewayWriterMode is GatewayWriterModeExternal or GatewayWriterModeONES.
	GatewayWriterMode *string `json:"gatewayWriterMode,omitempty"`
	// EwConfigManager is EwConfigManagerONES or EwConfigManagerNVCM.
	EwConfigManager *string `json:"ewConfigManager,omitempty"`
	NicoEnabled     *bool   `json:"nicoEnabled,omitempty"`
	// NsSwitchNosType / EwSwitchNosType are lower-case NOS names ("sonic",
	// "cumulus", "eos", ...).
	NsSwitchNosType *string `json:"nsSwitchNosType,omitempty"`
	EwSwitchNosType *string `json:"ewSwitchNosType,omitempty"`
}

// Validate reports the first problem with s, without contacting the server.
func (s FabricSettings) Validate() error {
	return firstErr(
		fabricEnum("orchestrationStatus", s.OrchestrationStatus, fabricOrchestrationStatuses),
		fabricEnum("deploymentType", s.DeploymentType, fabricDeploymentTypes),
		fabricEnum("gpuScaleMode", s.GpuScaleMode, fabricGpuScaleModes),
		fabricEnum("gatewayWriterMode", s.GatewayWriterMode, fabricGatewayWriterModes),
		fabricEnum("ewConfigManager", s.EwConfigManager, fabricEwConfigManagers),
		fabricEnum("nsSwitchNosType", s.NsSwitchNosType, fabricNOSTypes),
		fabricEnum("ewSwitchNosType", s.EwSwitchNosType, fabricNOSTypes),
		fabricCount("numOfSus", s.NumOfSus),
		fabricCount("maxNumOfSus", s.MaxNumOfSus),
	)
}

// AddFabricRequest is the input of FabricsResource.AddData.
type AddFabricRequest struct {
	// Name is required. It later addresses the fabric in URL paths, so it
	// must be a valid path segment.
	Name string `json:"name"`
	FabricSettings
	// SpineEvpnConfigured is nil to leave FM's default (true).
	SpineEvpnConfigured *bool `json:"spineEvpnConfigured,omitempty"`
	// Isimported marks a fabric imported rather than created in ONES.
	Isimported *bool `json:"isimported,omitempty"`
}

// Validate reports the first problem with q, without contacting the server.
func (q AddFabricRequest) Validate() error {
	return firstErr(pathName("name", q.Name), q.FabricSettings.Validate())
}

// FabricStatusUpdate is the body of FabricsResource.UpdateStatus
// (Helper/FabricStatusUpdate.java).
//
// FM writes every field: an Intent, Description or DeploymentType left nil
// clears the stored value rather than keeping it. Send the current values of
// the fields you do not mean to change.
type FabricStatusUpdate struct {
	Name           string  `json:"name"`   // required
	Status         string  `json:"status"` // required, e.g. "Deployed"
	Intent         *string `json:"intent,omitempty"`
	Description    *string `json:"description,omitempty"`
	DeploymentType *string `json:"deploymentType,omitempty"`
}

// Validate reports the first problem with q, without contacting the server.
func (q FabricStatusUpdate) Validate() error {
	return firstErr(required("name", q.Name), required("status", q.Status),
		fabricEnum("deploymentType", q.DeploymentType, fabricDeploymentTypes))
}

// ListAll returns every fabric record.
// Maps to GET /getAllFabrics.
func (r *FabricsResource) ListAll(ctx context.Context) ([]Fabric, error) {
	res, err := ones_gfx.Call[[]Fabric](r.transport, "GET", "getAllFabrics", nil, ones_gfx.OperationModeSynchronous, nil)
	if err != nil || res == nil {
		return nil, err
	}
	return *res, nil
}

// GetByName returns one fabric record; *ones_gfx.NotFoundError when FM has
// no fabric of that name.
// Maps to GET /getFabricByName/{name}.
func (r *FabricsResource) GetByName(ctx context.Context, name string) (*Fabric, error) {
	if err := pathName("name", name); err != nil {
		return nil, err
	}
	return ones_gfx.Call[Fabric](r.transport, "GET", "getFabricByName/"+name, nil, ones_gfx.OperationModeSynchronous, nil)
}

// AddData creates a fabric record and returns FM's message ("Fabric Added").
// A name already in use is a *ones_gfx.ConflictError (FABRIC_ALREADY_EXISTS).
// Maps to POST /addFabricData.
func (r *FabricsResource) AddData(ctx context.Context, req AddFabricRequest) (string, error) {
	if err := req.Validate(); err != nil {
		return "", err
	}
	return fabricMessage(ones_gfx.Call[string](r.transport, "POST", "addFabricData", req, ones_gfx.OperationModeSynchronous, nil))
}

// EditData partially updates a fabric: only the non-nil fields of settings
// are changed. Returns FM's message ("Fabric updated successfully").
// Maps to PATCH /fabrics/{fabricName}/editFabricData.
func (r *FabricsResource) EditData(ctx context.Context, fabricName string, settings FabricSettings) (string, error) {
	if err := firstErr(pathName("fabricName", fabricName), settings.Validate()); err != nil {
		return "", err
	}
	return fabricMessage(ones_gfx.Call[string](r.transport, "PATCH", "fabrics/"+fabricName+"/editFabricData", settings, ones_gfx.OperationModeSynchronous, nil))
}

// DeleteData deletes a fabric record and everything FM keeps for it.
// Returns FM's message ("Fabric deleted successfully"). A fabric FM refuses
// to delete (a managed gateway) is a *ones_gfx.ConflictError.
// Maps to DELETE /delFabricData/{name}.
func (r *FabricsResource) DeleteData(ctx context.Context, name string) (string, error) {
	if err := pathName("name", name); err != nil {
		return "", err
	}
	return fabricMessage(ones_gfx.Call[string](r.transport, "DELETE", "delFabricData/"+name, nil, ones_gfx.OperationModeSynchronous, nil))
}

// UpdateStatus sets a fabric's status, intent, description and deployment
// type in one write; see FabricStatusUpdate for why every field matters.
// FM answers 200 ("Fabric Status Updated") even when no fabric has that name.
// Maps to POST /updateFabricStatus.
func (r *FabricsResource) UpdateStatus(ctx context.Context, req FabricStatusUpdate) (string, error) {
	if err := req.Validate(); err != nil {
		return "", err
	}
	return fabricMessage(ones_gfx.Call[string](r.transport, "POST", "updateFabricStatus", req, ones_gfx.OperationModeSynchronous, nil))
}

// ─── Topology ───────────────────────────────────────────────────────────────

// TopologyAudit starts an asynchronous topology audit (live LLDP against the
// fabric's intent) and returns the 202 operation handle. Poll it with
// Operations.Get; the result is in the operation's result field.
// *ones_gfx.NotFoundError (INVALID_FABRIC) when the fabric or its intent is
// unknown; *ones_gfx.ServerError (503, AUDIT_QUEUE_FULL) when FM's audit
// queue is full.
// Maps to POST /fabrics/{fabricName}/topology-audit.
func (r *FabricsResource) TopologyAudit(ctx context.Context, fabricName string, opts ...ones_gfx.CallOption) (*ones_gfx.OperationAccepted, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	return ones_gfx.Call[ones_gfx.OperationAccepted](r.transport, "POST", "fabrics/"+fabricName+"/topology-audit", nil, ones_gfx.OperationModeAsyncPoll, rc.ReqOpts())
}

// TopologyLinkCheck is one link of a TopologyCheckResult
// (dto/TopologyCheckResult.LinkCheckResult). Status is "PASS", "FAIL",
// "SKIPPED" or "VALIDATION_ERROR"; for VALIDATION_ERROR only Message is set.
type TopologyLinkCheck struct {
	Device                  string `json:"device,omitempty"`
	LocalInterface          string `json:"localInterface,omitempty"`
	RemoteDevice            string `json:"remoteDevice,omitempty"`
	RemoteInterface         string `json:"remoteInterface,omitempty"`
	ObservedRemoteDevice    string `json:"observedRemoteDevice,omitempty"`
	ObservedRemoteInterface string `json:"observedRemoteInterface,omitempty"`
	Status                  string `json:"status,omitempty"`
	Message                 string `json:"message,omitempty"`
}

// TopologyCheckResult is the 200 body of CheckTopology. ValidationError is
// set when the fabric's last validate-only upload failed before its links
// were checked; Valid is then false and Links holds one VALIDATION_ERROR
// entry carrying the same reason.
type TopologyCheckResult struct {
	Success         bool                `json:"success"`
	Valid           bool                `json:"valid"`
	Links           []TopologyLinkCheck `json:"links"`
	ValidationError string              `json:"validationError,omitempty"`
}

// CheckTopology re-collects live LLDP from the fabric's devices and compares
// it with the deployed intent, synchronously. It pushes no configuration.
// Errors carry FM's code: 404 FABRIC_NOT_FOUND / INTENT_NOT_FOUND, 409
// CHECK_IN_PROGRESS (an audit or another check is running), 500
// TOPOLOGY_CHECK_FAILED. A large fabric can outlast the client timeout; use
// TopologyAudit there, or ones_gfx.WithTimeout.
// Maps to POST /fabrics/{fabricName}/checkTopology.
func (r *FabricsResource) CheckTopology(ctx context.Context, fabricName string, opts ...ones_gfx.CallOption) (*TopologyCheckResult, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	return ones_gfx.Call[TopologyCheckResult](r.transport, "POST", "fabrics/"+fabricName+"/checkTopology", nil, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
}

// ─── Fabric-wide NetOps ─────────────────────────────────────────────────────

// NetOps actions (Helper/NetOpsRequest.java).
const (
	NetOpsActionVlan       = "vlan"
	NetOpsActionPortChange = "portchange"
	NetOpsActionVlanMember = "vlanmember"
)

// NetOpsRequest is the body of NetOpsFabric: an action and its parameters.
//
//	vlan:       vlanId (1-4094), operation ("create" | "delete")
//	portchange: portList (comma-separated), state ("up" | "down")
//	vlanmember: vlanId, memberPorts (comma-separated), operation ("add" |
//	            "remove" | "set"), taggingMode ("trunk" | "access");
//	            "set" with no ports empties the VLAN
//
// The NewNetOps*Request constructors build the three shapes.
type NetOpsRequest struct {
	Action string                 `json:"action"`
	Params map[string]interface{} `json:"params,omitempty"`
}

// NewNetOpsVlanRequest creates (operation "create") or deletes ("delete") a VLAN.
func NewNetOpsVlanRequest(vlanID int, operation string) NetOpsRequest {
	return NetOpsRequest{Action: NetOpsActionVlan, Params: map[string]interface{}{"vlanId": vlanID, "operation": operation}}
}

// NewNetOpsPortChangeRequest brings ports up or down (state "up" | "down").
func NewNetOpsPortChangeRequest(ports []string, state string) NetOpsRequest {
	return NetOpsRequest{Action: NetOpsActionPortChange, Params: map[string]interface{}{"portList": strings.Join(ports, ","), "state": state}}
}

// NewNetOpsVlanMemberRequest adds, removes or sets a VLAN's member ports.
func NewNetOpsVlanMemberRequest(vlanID int, ports []string, operation, taggingMode string) NetOpsRequest {
	return NetOpsRequest{Action: NetOpsActionVlanMember, Params: map[string]interface{}{
		"vlanId": vlanID, "memberPorts": strings.Join(ports, ","), "operation": operation, "taggingMode": taggingMode}}
}

// Validate applies FM's own NetOpsRequest.isValid rules, so a malformed
// request fails without contacting the server.
func (q NetOpsRequest) Validate() error {
	p := q.Params
	param := func(key string) (string, bool) {
		v, ok := p[key]
		if !ok || v == nil {
			return "", false
		}
		return strings.ToLower(strings.TrimSpace(fmt.Sprint(v))), true
	}
	need := func(key string, allowed ...string) error {
		v, ok := param(key)
		if !ok {
			return invalid("params."+key, "is required for action %q", q.Action)
		}
		if len(allowed) > 0 && !fabricContains(allowed, v) {
			return invalid("params."+key, "%q is not valid: want one of %s", v, strings.Join(allowed, ", "))
		}
		return nil
	}
	switch q.Action {
	case NetOpsActionVlan:
		return firstErr(netOpsVlanID(p), need("operation", "create", "delete"))
	case NetOpsActionPortChange:
		if err := need("state", "up", "down"); err != nil {
			return err
		}
		return netOpsPorts(p, "portList")
	case NetOpsActionVlanMember:
		if err := firstErr(netOpsVlanID(p), need("operation", "add", "remove", "delete", "set"),
			need("taggingMode", "trunk", "tagged", "access", "untagged")); err != nil {
			return err
		}
		if op, _ := param("operation"); op == "set" {
			if _, ok := p["memberPorts"]; !ok {
				return invalid("params.memberPorts", "is required for action %q", q.Action)
			}
			return nil
		}
		return netOpsPorts(p, "memberPorts")
	default:
		return invalid("action", "%q is not valid: want %s, %s or %s", q.Action, NetOpsActionVlan, NetOpsActionPortChange, NetOpsActionVlanMember)
	}
}

// NetOpsDeviceOutcome is one switch's result (NetOpsResult.DeviceOutcome).
// Refused means the request was turned down before anything was sent (bad
// port, VLAN in use, ...); Nos is empty when FM could not tell.
type NetOpsDeviceOutcome struct {
	IPAddress string `json:"ipAddress"`
	Nos       string `json:"nos,omitempty"`
	Success   bool   `json:"success"`
	Refused   bool   `json:"refused"`
	Message   string `json:"message,omitempty"`
}

// NetOpsResult is FM's NetOps verdict (Helper/NetOpsResult.java): Success is
// true only when every switch succeeded.
type NetOpsResult struct {
	Success bool                  `json:"success"`
	Message string                `json:"message,omitempty"`
	Devices []NetOpsDeviceOutcome `json:"devices"`
}

// NetOpsFabric runs a NetOps action on every switch of a fabric.
//
// FM answers 200 only when every switch succeeded; otherwise 400 (not run
// at all), 422 (every failure was a refusal) or 502 (carrying it out
// failed). On those statuses NetOpsFabric returns the error and, when FM
// sent its per-switch verdict, that verdict too, so the caller can see which
// switches failed. NVCM-managed fabrics are refused.
// Maps to POST /netopsfabric/{fabricName}.
func (r *FabricsResource) NetOpsFabric(ctx context.Context, fabricName string, req NetOpsRequest) (*NetOpsResult, error) {
	if err := firstErr(pathName("fabricName", fabricName), req.Validate()); err != nil {
		return nil, err
	}
	res, err := ones_gfx.Call[NetOpsResult](r.transport, "POST", "netopsfabric/"+fabricName, req, ones_gfx.OperationModeSynchronous, nil)
	if err != nil {
		return netOpsResultFromError(err), err
	}
	return res, nil
}

// ─── helpers ────────────────────────────────────────────────────────────────

// fabricMessage dereferences a plain-text message response.
func fabricMessage(res *string, err error) (string, error) {
	if err != nil || res == nil {
		return "", err
	}
	return *res, nil
}

// fabricEnum checks an optional enum-valued string; nil is "not set".
func fabricEnum(field string, v *string, allowed []string) error {
	if v == nil || fabricContains(allowed, *v) {
		return nil
	}
	return invalid(field, "%q is not valid: want one of %s", *v, strings.Join(allowed, ", "))
}

// fabricCount rejects a negative SU count; nil is "not set".
func fabricCount(field string, v *int) error {
	if v == nil || *v >= 0 {
		return nil
	}
	return invalid(field, "%d is negative", *v)
}

func fabricContains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

// netOpsVlanID requires params.vlanId to be one VLAN from 1 to 4094, as a
// number or a numeric string (FM accepts both).
func netOpsVlanID(p map[string]interface{}) error {
	v, ok := p["vlanId"]
	if !ok || v == nil {
		return invalid("params.vlanId", "is required")
	}
	n, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(v)), 64)
	if err != nil || n != float64(int(n)) || n < 1 || n > 4094 {
		return invalid("params.vlanId", "must be one VLAN from 1 to 4094, not %v", v)
	}
	return nil
}

// netOpsPorts requires at least one port, as a comma-separated string or a
// list.
func netOpsPorts(p map[string]interface{}, key string) error {
	n := 0
	switch v := p[key].(type) {
	case nil:
	case []string:
		for _, s := range v {
			if strings.TrimSpace(s) != "" {
				n++
			}
		}
	case []interface{}:
		for _, s := range v {
			if strings.TrimSpace(fmt.Sprint(s)) != "" {
				n++
			}
		}
	default:
		for _, s := range strings.Split(fmt.Sprint(v), ",") {
			if strings.TrimSpace(s) != "" {
				n++
			}
		}
	}
	if n == 0 {
		return invalid("params."+key, "must name at least one port")
	}
	return nil
}

// netOpsResultFromError recovers FM's per-switch verdict from a non-2xx
// NetOps response, or nil when the error body is not one.
func netOpsResultFromError(err error) *NetOpsResult {
	var body interface{}
	var (
		br *ones_gfx.BadRequestError
		se *ones_gfx.ServerError
		ae *ones_gfx.APIError
	)
	switch {
	case errors.As(err, &br):
		body = br.ResponseBody
	case errors.As(err, &se):
		body = se.ResponseBody
	case errors.As(err, &ae):
		body = ae.ResponseBody
	default:
		return nil
	}
	m, ok := body.(map[string]interface{})
	if !ok {
		return nil
	}
	if _, ok := m["devices"]; !ok {
		return nil
	}
	raw, mErr := json.Marshal(m)
	if mErr != nil {
		return nil
	}
	var out NetOpsResult
	if json.Unmarshal(raw, &out) != nil {
		return nil
	}
	return &out
}
