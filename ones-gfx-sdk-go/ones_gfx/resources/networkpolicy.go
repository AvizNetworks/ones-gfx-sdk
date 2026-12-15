package resources

import (
	"context"
	"strings"

	"github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx"
)

// NetworkPolicyResource covers the fabric's network policies: which source is
// allowed to reach which destination. Policies apply on VXLAN (Cumulus, SONiC
// and DPU) and VRF-LITE (Cumulus and SONiC) fabrics alike.
type NetworkPolicyResource struct {
	transport *ones_gfx.Transport
}

// NewNetworkPolicyResource constructs a NetworkPolicyResource.
func NewNetworkPolicyResource(transport *ones_gfx.Transport) *NetworkPolicyResource {
	return &NetworkPolicyResource{transport: transport}
}

// Network policy endpoint types. FM matches these case-insensitively.
const (
	NetworkPolicyTypeTenant  = "tenant"
	NetworkPolicyTypeService = "service"
)

// Network policy rule protocols and actions. FM lowercases both and reads
// "permit" as "allow".
const (
	NetworkPolicyProtocolTCP  = "tcp"
	NetworkPolicyProtocolUDP  = "udp"
	NetworkPolicyProtocolICMP = "icmp"

	NetworkPolicyActionAllow = "allow"
	NetworkPolicyActionDeny  = "deny"
)

// MaxNetworkPolicyNameLength is the longest policy name FM accepts.
const MaxNetworkPolicyNameLength = 24

// NetworkPolicySide is one end of a policy — the source or the destination.
// ServiceName applies when Type is "service". Endpoints is empty on a
// tenant-to-tenant policy, which carries none.
type NetworkPolicySide struct {
	Type        string   `json:"type"`
	TenantName  string   `json:"tenantName"`
	ServiceName string   `json:"serviceName,omitempty"`
	Endpoints   []string `json:"endpoints,omitempty"`
}

// NetworkPolicyPort is a port ("443") or an inclusive range ("8000-8100").
// FM takes either a JSON number or a string, and answers a single port as a
// number and a range as a string; NetworkPolicyPort reads both and is sent as
// a string.
type NetworkPolicyPort string

// UnmarshalJSON accepts a string, a number or null.
func (p *NetworkPolicyPort) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "null" {
		s = ""
	}
	*p = NetworkPolicyPort(strings.Trim(s, `"`))
	return nil
}

// NetworkPolicyRule matches traffic by protocol and port, and allows or
// denies it. Protocol is required. An empty Port or SourcePort matches every
// port; an ICMP rule takes neither. An empty Action is "allow".
type NetworkPolicyRule struct {
	Protocol   string            `json:"protocol"`
	Port       NetworkPolicyPort `json:"port,omitempty"`
	SourcePort NetworkPolicyPort `json:"sourcePort,omitempty"`
	Action     string            `json:"action,omitempty"`
}

// NetworkPolicyTraffic holds a policy's traffic rules.
type NetworkPolicyTraffic struct {
	Rules []NetworkPolicyRule `json:"rules"`
}

// NetworkPolicySpec pairs the two ends of a policy. Traffic is nil on a
// policy without rules, which covers all traffic from source to destination.
type NetworkPolicySpec struct {
	Source      NetworkPolicySide     `json:"source"`
	Destination NetworkPolicySide     `json:"destination"`
	Traffic     *NetworkPolicyTraffic `json:"traffic,omitempty"`
}

// NetworkPolicyName carries the policy's own name.
type NetworkPolicyName struct {
	Name string `json:"name"`
}

// NetworkPolicy is a policy as FM stores and returns it.
type NetworkPolicy struct {
	Policy NetworkPolicyName `json:"policy"`
	Spec   NetworkPolicySpec `json:"spec"`
}

// NetworkPolicyList is the body of a List call. It is not wrapped in the
// usual status/message envelope.
type NetworkPolicyList struct {
	Status     string          `json:"status"`
	FabricName string          `json:"fabricName"`
	Count      int             `json:"count"`
	Policies   []NetworkPolicy `json:"policies"`
}

// NetworkPolicyRef names the policy a mutation acted on.
type NetworkPolicyRef struct {
	PolicyName string `json:"policyName"`
}

// NetworkPolicyRequest is the input of CreateWith and PatchWith.
type NetworkPolicyRequest struct {
	FabricName  string // required
	PolicyName  string // required
	Source      NetworkPolicySide
	Destination NetworkPolicySide

	// Rules limit the traffic the policy covers; with none it covers all
	// traffic. FM takes rules on DPU fabrics only, and rejects a rule that
	// repeats an earlier one.
	Rules []NetworkPolicyRule
}

// Validate reports the first problem with q as CreateWith checks it, without
// contacting the server. Rules are checked by FM.
func (q NetworkPolicyRequest) Validate() error {
	return firstErr(pathName("fabricName", q.FabricName), newPolicyName(q.PolicyName))
}

// body is the create and patch body. FM rejects a traffic block without
// rules, so a request without rules sends none.
func (q NetworkPolicyRequest) body() NetworkPolicy {
	spec := NetworkPolicySpec{Source: q.Source, Destination: q.Destination}
	if len(q.Rules) > 0 {
		spec.Traffic = &NetworkPolicyTraffic{Rules: q.Rules}
	}
	return NetworkPolicy{Policy: NetworkPolicyName{Name: q.PolicyName}, Spec: spec}
}

// List returns every network policy on the fabric.
// Maps to GET /fabrics/{fabricName}/networkpolicy.
// An unknown fabric answers 404.
func (r *NetworkPolicyResource) List(ctx context.Context, fabricName string, opts ...ones_gfx.CallOption) (*NetworkPolicyList, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	return ones_gfx.Call[NetworkPolicyList](r.transport, "GET", "fabrics/"+fabricName+"/networkpolicy", nil, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
}

// Create adds a network policy allowing traffic from source to destination.
// Maps to POST /fabrics/{fabricName}/networkpolicy.
//
// policyName is at most MaxNetworkPolicyNameLength characters. Config is
// pushed to the border/combined leaves and DPUs, so FM runs a device licence
// check first and answers 403 when it fails.
func (r *NetworkPolicyResource) Create(ctx context.Context, fabricName, policyName string, source, destination NetworkPolicySide, opts ...ones_gfx.CallOption) (*NetworkPolicyRef, error) {
	return r.CreateWith(ctx, NetworkPolicyRequest{FabricName: fabricName, PolicyName: policyName, Source: source, Destination: destination}, opts...)
}

// CreateWith is Create with traffic rules: the policy covers only the traffic
// req.Rules match.
func (r *NetworkPolicyResource) CreateWith(ctx context.Context, req NetworkPolicyRequest, opts ...ones_gfx.CallOption) (*NetworkPolicyRef, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	return ones_gfx.Call[NetworkPolicyRef](r.transport, "POST", "fabrics/"+req.FabricName+"/networkpolicy", req.body(), ones_gfx.OperationModeSynchronous, rc.ReqOpts())
}

// Patch adds endpoints to an existing policy, leaving the endpoints already
// configured on the devices untouched.
// Maps to PATCH /fabrics/{fabricName}/networkpolicy/{policyName}.
//
// Only endpoints may change: Type, TenantName and ServiceName on each side
// must match the existing policy exactly, and the Endpoints given are the NEW
// ones to add rather than the full set. A tenant-to-tenant policy has no
// endpoints and is rejected.
func (r *NetworkPolicyResource) Patch(ctx context.Context, fabricName, policyName string, source, destination NetworkPolicySide, opts ...ones_gfx.CallOption) (*NetworkPolicyRef, error) {
	return r.PatchWith(ctx, NetworkPolicyRequest{FabricName: fabricName, PolicyName: policyName, Source: source, Destination: destination}, opts...)
}

// PatchWith is Patch with traffic rules. FM adds req.Rules to the policy's
// existing rules; it never replaces or removes one, so to change a rule,
// delete the policy and create it again. A tenant-to-tenant policy takes a
// patch that adds rules only.
func (r *NetworkPolicyResource) PatchWith(ctx context.Context, req NetworkPolicyRequest, opts ...ones_gfx.CallOption) (*NetworkPolicyRef, error) {
	if err := firstErr(pathName("fabricName", req.FabricName), pathName("policyName", req.PolicyName)); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	// policy.name is echoed into the body as well as the path: FM validates a
	// patch with the same check it uses for a create, which rejects a body
	// without it ("policy.name is required.").
	return ones_gfx.Call[NetworkPolicyRef](r.transport, "PATCH", "fabrics/"+req.FabricName+"/networkpolicy/"+req.PolicyName, req.body(), ones_gfx.OperationModeSynchronous, rc.ReqOpts())
}

// Delete removes a policy and its config from the devices it was pushed to.
// Maps to DELETE /fabrics/{fabricName}/networkpolicy/{policyName}.
func (r *NetworkPolicyResource) Delete(ctx context.Context, fabricName, policyName string, opts ...ones_gfx.CallOption) (*NetworkPolicyRef, error) {
	if err := firstErr(pathName("fabricName", fabricName), pathName("policyName", policyName)); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	return ones_gfx.Call[NetworkPolicyRef](r.transport, "DELETE", "fabrics/"+fabricName+"/networkpolicy/"+policyName, nil, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
}
