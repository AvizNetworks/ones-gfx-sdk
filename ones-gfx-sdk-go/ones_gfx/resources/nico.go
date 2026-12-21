package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx"
)

// NicoResource covers a fabric's NVIDIA Infra Controller (NICo) settings and
// state: the connection settings, the ONES-server-to-NICo-machine mapping, a
// tenant's NICo objects and, in EXTERNAL mode (NICo Mode A), the fabric status
// and the sync planner.
//
// A fabric runs NICo in one of two modes. In ONES_DRIVEN mode ONES calls NICo
// over REST with the connection saved here. In EXTERNAL mode an orchestrator
// owns NICo and passes ONES the NICo ids; ONES holds no NICo credentials and
// never calls NICo, so TestConnection and Machines answer 409
// NICO_MODE_MISMATCH, while Status and Sync work only in this mode.
//
// FM answers errors on these routes as {"success": false, "message": ...},
// plus "code" for a NICo refusal (NICO_MODE_MISMATCH, NICO_MODE_LOCKED,
// NICO_NOT_SUPPORTED, ...). A failure talking to NICo itself is 502.
type NicoResource struct {
	transport *ones_gfx.Transport
}

// NewNicoResource constructs a NicoResource.
func NewNicoResource(transport *ones_gfx.Transport) *NicoResource {
	return &NicoResource{transport: transport}
}

// NICo modes, the values of NicoConfig.Mode and NicoConfigRequest.Mode.
const (
	// NicoModeOnesDriven: ONES drives NICo with the stored connection.
	NicoModeOnesDriven = "ONES_DRIVEN"
	// NicoModeExternal: an orchestrator drives NICo (Mode A); ONES stores only
	// the site id and no credentials.
	NicoModeExternal = "EXTERNAL"
)

// NicoConfig is a fabric's stored NICo settings. The client secret is never
// returned: ClientSecretConfigured says whether one is stored. In EXTERNAL
// mode the connection fields are empty.
type NicoConfig struct {
	FabricName             string             `json:"fabricName,omitempty"`
	APIURL                 string             `json:"apiUrl,omitempty"`
	TokenURL               string             `json:"tokenUrl,omitempty"`
	ClientID               string             `json:"clientId,omitempty"`
	ProviderOrg            string             `json:"providerOrg,omitempty"`
	TenantOrg              string             `json:"tenantOrg,omitempty"`
	SiteID                 string             `json:"siteId,omitempty"`
	IpxeScript             string             `json:"ipxeScript,omitempty"`
	Mode                   string             `json:"mode,omitempty"`
	UpdatedAt              ones_gfx.Timestamp `json:"updatedAt,omitempty"`
	ClientSecretConfigured bool               `json:"clientSecretConfigured"`
}

// NicoConfigState is the response of GetConfig. A fabric with no NICo
// settings answers Configured false and a nil Config, not 404.
type NicoConfigState struct {
	Configured bool        `json:"configured"`
	Config     *NicoConfig `json:"config"`
}

// NicoConfigRequest is the body of SaveConfig and TestConnection. Empty
// fields are omitted.
//
// Mode is NicoModeOnesDriven (the default when empty) or NicoModeExternal.
//
// ONES_DRIVEN needs APIURL, TokenURL, ClientID, ProviderOrg and TenantOrg.
// ClientSecret is plain text and stored encrypted; leave it empty to keep the
// stored one (FM then requires one to be stored already). SiteID, when empty,
// is picked from NICo on a NICo-managed fabric; IpxeScript, when empty, keeps
// the stored script.
//
// EXTERNAL takes no NICo credentials: FM keeps only SiteID and clears any
// stored connection and secret, so leave the other fields empty.
//
// The SDK never logs this struct; ClientSecret travels only in the request
// body.
type NicoConfigRequest struct {
	Mode         string `json:"mode,omitempty"`
	APIURL       string `json:"apiUrl,omitempty"`
	TokenURL     string `json:"tokenUrl,omitempty"`
	ClientID     string `json:"clientId,omitempty"`
	ClientSecret string `json:"clientSecret,omitempty"`
	ProviderOrg  string `json:"providerOrg,omitempty"`
	TenantOrg    string `json:"tenantOrg,omitempty"`
	SiteID       string `json:"siteId,omitempty"`
	IpxeScript   string `json:"ipxeScript,omitempty"`
}

// String hides ClientSecret so a request printed with %v or %+v never leaks it.
func (q NicoConfigRequest) String() string {
	secret := ""
	if q.ClientSecret != "" {
		secret = "***"
	}
	return fmt.Sprintf("{Mode:%s APIURL:%s TokenURL:%s ClientID:%s ClientSecret:%s ProviderOrg:%s TenantOrg:%s SiteID:%s}",
		q.Mode, q.APIURL, q.TokenURL, q.ClientID, secret, q.ProviderOrg, q.TenantOrg, q.SiteID)
}

// GoString hides ClientSecret under %#v too.
func (q NicoConfigRequest) GoString() string { return "resources.NicoConfigRequest" + q.String() }

// NicoSuccess is the body of DeleteConfig.
type NicoSuccess struct {
	Success bool `json:"success"`
}

// NicoSite is one NICo site TestConnection found.
type NicoSite struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Status           string `json:"status"`
	NativeNetworking bool   `json:"nativeNetworking"`
}

// NicoTestResult is the response of TestConnection. A NICo that refuses the
// credentials still answers 200, with Success false and the reason in
// Message.
type NicoTestResult struct {
	Success      bool       `json:"success"`
	NicoVersion  string     `json:"nicoVersion,omitempty"`
	Sites        []NicoSite `json:"sites,omitempty"`
	MachineCount int        `json:"machineCount,omitempty"`
	Message      string     `json:"message,omitempty"`
}

// NicoMachine is one NICo machine of the site, with its expected-machine
// identity (Serial, BmcMac, Name, when NICo has one) and the ONES server it is
// mapped to (MappedServer, empty when unmapped).
type NicoMachine struct {
	MachineID    string `json:"machineId"`
	Status       string `json:"status"`
	Free         bool   `json:"free"`
	HasDpu       bool   `json:"hasDpu"`
	Serial       string `json:"serial,omitempty"`
	BmcMac       string `json:"bmcMac,omitempty"`
	Name         string `json:"name,omitempty"`
	NicoHostname string `json:"nicoHostname,omitempty"`
	TenantID     string `json:"tenantId,omitempty"`
	MappedServer string `json:"mappedServer,omitempty"`
}

// NicoServerInstance maps one ONES GPU server to its NICo machine and, while
// allocated, to the NICo instance on it.
//
// InterfaceIps is a JSON object as FM stores it, {"pf": ip, "vf0": ip, ...};
// Interfaces decodes it.
type NicoServerInstance struct {
	ID           int64              `json:"id,omitempty"`
	FabricName   string             `json:"fabricName,omitempty"`
	ServerName   string             `json:"serverName"`
	MachineID    string             `json:"machineId,omitempty"`
	TenantName   string             `json:"tenantName,omitempty"`
	InstanceID   string             `json:"instanceId,omitempty"`
	InterfaceIps string             `json:"interfaceIps,omitempty"`
	Generation   *int64             `json:"generation,omitempty"`
	Message      string             `json:"message,omitempty"`
	UpdatedAt    ones_gfx.Timestamp `json:"updatedAt,omitempty"`
}

// Interfaces decodes InterfaceIps. It returns nil when none are recorded.
func (s NicoServerInstance) Interfaces() (map[string]string, error) {
	if strings.TrimSpace(s.InterfaceIps) == "" {
		return nil, nil
	}
	var m map[string]string
	if err := json.Unmarshal([]byte(s.InterfaceIps), &m); err != nil {
		return nil, err
	}
	return m, nil
}

// NicoServerMapping is one entry of MapServers: a ONES server and the NICo
// machine it is, by MachineID, chassis Serial or BmcMac. Empty identifiers are
// omitted; at least one is required, and in EXTERNAL mode only MachineID
// works (matching the others needs NICo's machine list).
type NicoServerMapping struct {
	ServerName string `json:"serverName"`
	MachineID  string `json:"machineId,omitempty"`
	Serial     string `json:"serial,omitempty"`
	BmcMac     string `json:"bmcMac,omitempty"`
}

// NicoTenant is the NICo side of one ONES tenant as FM records it. Status is
// ONBOARDING, READY, OFFBOARDING or FAILED in ONES_DRIVEN mode, RESERVED or
// BOUND in EXTERNAL mode. Prefixes is the JSON array of CIDRs FM stores.
type NicoTenant struct {
	ID              int64              `json:"id,omitempty"`
	FabricName      string             `json:"fabricName,omitempty"`
	TenantName      string             `json:"tenantName,omitempty"`
	IPBlockID       string             `json:"ipBlockId,omitempty"`
	AllocationID    string             `json:"allocationId,omitempty"`
	VpcID           string             `json:"vpcId,omitempty"`
	VpcPrefixID     string             `json:"vpcPrefixId,omitempty"`
	VpcPrefixStatus string             `json:"vpcPrefixStatus,omitempty"`
	NsgID           string             `json:"nsgId,omitempty"`
	Status          string             `json:"status,omitempty"`
	VpcName         string             `json:"vpcName,omitempty"`
	Virt            string             `json:"virt,omitempty"`
	Internal        *bool              `json:"internal,omitempty"`
	Prefixes        string             `json:"prefixes,omitempty"`
	Generation      *int64             `json:"generation,omitempty"`
	CreatedAt       ones_gfx.Timestamp `json:"createdAt,omitempty"`
	UpdatedAt       ones_gfx.Timestamp `json:"updatedAt,omitempty"`
}

// NicoBorderLeafIntent is the border-leaf configuration a NICo tenant implies:
// the VRF joins NICo's FNN VPC with its L3 VNI and route target.
type NicoBorderLeafIntent struct {
	Vrf         string `json:"vrf"`
	L3Vni       int    `json:"l3Vni"`
	RouteTarget string `json:"routeTarget"`
	Note        string `json:"note,omitempty"`
}

// NicoPeering is one NICo VPC peering of a tenant (EXTERNAL mode).
type NicoPeering struct {
	Name          string `json:"name"`
	PeerVpc       string `json:"peerVpc"`
	NicoPeeringID string `json:"nicoPeeringId"`
}

// NicoTenantView is the response of Tenant. Mode is the fabric's NICo mode
// (empty when NICo is not configured); Tenant is nil when the tenant has no
// NICo row. State, BorderSynced, Peerings and Warnings are set in EXTERNAL
// mode only; State is RESERVED, BOUND or ACTIVE there.
type NicoTenantView struct {
	Mode             string                `json:"mode,omitempty"`
	State            string                `json:"state,omitempty"`
	Tenant           *NicoTenant           `json:"tenant"`
	Servers          []NicoServerInstance  `json:"servers"`
	BorderLeafIntent *NicoBorderLeafIntent `json:"borderLeafIntent,omitempty"`
	BorderSynced     *bool                 `json:"borderSynced,omitempty"`
	Peerings         []NicoPeering         `json:"peerings,omitempty"`
	Warnings         []string              `json:"warnings,omitempty"`

	// Extra holds any top-level key this SDK does not model yet.
	Extra map[string]json.RawMessage `json:"-"`
}

var nicoTenantViewKeys = keySet("mode", "state", "tenant", "servers", "borderLeafIntent", "borderSynced", "peerings", "warnings")

// UnmarshalJSON decodes the view and collects unmodelled keys into Extra.
func (v *NicoTenantView) UnmarshalJSON(data []byte) error {
	type alias NicoTenantView
	if err := json.Unmarshal(data, (*alias)(v)); err != nil {
		return err
	}
	v.Extra = extraKeys(data, nicoTenantViewKeys)
	return nil
}

// NicoInstance is one allocated server of a tenant in Status.
type NicoInstance struct {
	Server         string `json:"server"`
	MachineID      string `json:"machineId,omitempty"`
	NicoInstanceID string `json:"nicoInstanceId"`
	Generation     *int64 `json:"generation,omitempty"`
}

// NicoTenantStatus is one tenant in Status. The binding fields (VpcID through
// Generation) are set once the orchestrator's VPC is bound.
type NicoTenantStatus struct {
	Tenant       string         `json:"tenant"`
	State        string         `json:"state"`
	Prefixes     []string       `json:"prefixes"`
	VpcID        string         `json:"vpcId,omitempty"`
	VpcName      string         `json:"vpcName,omitempty"`
	Vrf          string         `json:"vrf,omitempty"`
	L3Vni        *int           `json:"l3Vni,omitempty"`
	RouteTarget  string         `json:"routeTarget,omitempty"`
	Generation   *int64         `json:"generation,omitempty"`
	BorderSynced bool           `json:"borderSynced"`
	Servers      []NicoInstance `json:"servers"`
	Peerings     []NicoPeering  `json:"peerings"`
	Warnings     []string       `json:"warnings"`
}

// NicoServerCounts is the fabric's server mapping in Status: how many servers
// are mapped to a NICo machine, how many hold an instance, and which mapped
// servers are free.
type NicoServerCounts struct {
	Mapped    int      `json:"mapped"`
	Allocated int      `json:"allocated"`
	Free      []string `json:"free"`
}

// NicoFabricStatus is the response of Status.
type NicoFabricStatus struct {
	Fabric   string             `json:"fabric"`
	Mode     string             `json:"mode"`
	Tenants  []NicoTenantStatus `json:"tenants"`
	Servers  NicoServerCounts   `json:"servers"`
	Warnings []string           `json:"warnings"`

	// Extra holds any top-level key this SDK does not model yet.
	Extra map[string]json.RawMessage `json:"-"`
}

var nicoFabricStatusKeys = keySet("fabric", "mode", "tenants", "servers", "warnings")

// UnmarshalJSON decodes the status and collects unmodelled keys into Extra.
func (s *NicoFabricStatus) UnmarshalJSON(data []byte) error {
	type alias NicoFabricStatus
	if err := json.Unmarshal(data, (*alias)(s)); err != nil {
		return err
	}
	s.Extra = extraKeys(data, nicoFabricStatusKeys)
	return nil
}

// NicoVpcBinding is the orchestrator's NICo VPC bound to a ONES tenant (FM's
// NicoBinding). RouteTarget is required by FM; nil/empty fields are omitted.
type NicoVpcBinding struct {
	VpcID       string   `json:"vpcId,omitempty"`
	VpcName     string   `json:"vpcName,omitempty"`
	Virt        string   `json:"virt,omitempty"`
	Internal    *bool    `json:"internal,omitempty"`
	L3Vni       *int     `json:"l3Vni,omitempty"`
	RouteTarget string   `json:"routeTarget,omitempty"`
	Prefixes    []string `json:"prefixes,omitempty"`
	Generation  *int64   `json:"generation,omitempty"`
}

// NicoSnapshotServer is a server in a sync snapshot: its NICo machine (in
// NicoSyncSnapshot.Servers) or its NICo instance (in a tenant's Servers).
type NicoSnapshotServer struct {
	ServerName     string `json:"serverName"`
	MachineID      string `json:"machineId,omitempty"`
	NicoInstanceID string `json:"nicoInstanceId,omitempty"`
}

// NicoSnapshotTenant is a tenant in a sync snapshot. A nil Servers leaves the
// tenant's servers out of the comparison; an empty, non-nil one releases them
// all.
type NicoSnapshotTenant struct {
	Name    string               `json:"name"`
	Nico    *NicoVpcBinding      `json:"nico,omitempty"`
	Servers []NicoSnapshotServer `json:"servers"`
}

// NicoSnapshotPeering is a tenant-to-tenant peering in a sync snapshot.
type NicoSnapshotPeering struct {
	Name          string `json:"name"`
	Vpcname       string `json:"vpcname"`
	Peervpcname   string `json:"peervpcname"`
	NicoPeeringID string `json:"nicoPeeringId,omitempty"`
}

// NicoSyncSnapshot is the orchestrator's full view of the fabric, the body of
// Sync.
//
// A nil list is left out of the comparison; an empty, non-nil list is
// compared, so it plans the deletion of everything ONES has of that kind:
// every Mode A tenant for Tenants, every Mode A peering for Peerings. Servers
// only ever maps the servers listed.
type NicoSyncSnapshot struct {
	Tenants  []NicoSnapshotTenant  `json:"tenants"`
	Peerings []NicoSnapshotPeering `json:"peerings"`
	Servers  []NicoSnapshotServer  `json:"servers"`
}

// NicoSyncCall is one planned call. Path is the FM path
// ("/fabrics/{f}/tenants/{t}", ...) and Body its JSON body, absent for a
// DELETE of a tenant.
type NicoSyncCall struct {
	Step   int             `json:"step"`
	Method string          `json:"method"`
	Path   string          `json:"path"`
	Body   json.RawMessage `json:"body,omitempty"`
	Reason string          `json:"reason"`
}

// NicoSyncPlan is the response of Sync: the calls that bring ONES in line
// with the snapshot, in the order to send them, and the conflicts no plain
// call can fix (a VPC or L3 VNI change while servers are allocated).
type NicoSyncPlan struct {
	DryRun    bool           `json:"dryRun"`
	InSync    bool           `json:"inSync"`
	Plan      []NicoSyncCall `json:"plan"`
	Conflicts []string       `json:"conflicts"`
}

// nicoMode checks an optional mode; FM trims and upper-cases it.
func nicoMode(mode string) (string, error) {
	m := strings.ToUpper(strings.TrimSpace(mode))
	switch m {
	case "", NicoModeOnesDriven, NicoModeExternal:
		return m, nil
	}
	return "", invalid("mode", "%q is not valid: want %s or %s", mode, NicoModeOnesDriven, NicoModeExternal)
}

// nicoConnection checks the connection fields FM requires to reach NICo.
func nicoConnection(q NicoConfigRequest) error {
	return firstErr(required("apiUrl", q.APIURL), required("tokenUrl", q.TokenURL), required("clientId", q.ClientID),
		required("providerOrg", q.ProviderOrg), required("tenantOrg", q.TenantOrg))
}

// nicoMachineRef requires at least one way to identify the NICo machine.
func nicoMachineRef(field, machineID, serial, bmcMac string) error {
	if strings.TrimSpace(machineID) == "" && strings.TrimSpace(serial) == "" && strings.TrimSpace(bmcMac) == "" {
		return invalid(field, "must give machineId, serial or bmcMac")
	}
	return nil
}

func nicoPath(fabricName, rest string) string {
	return "fabrics/" + fabricName + "/nico/" + rest
}

// GetConfig returns the fabric's NICo settings; the client secret is never
// returned. A fabric without settings answers Configured false, not 404.
// Maps to GET /fabrics/{fabricName}/nico/config.
func (r *NicoResource) GetConfig(ctx context.Context, fabricName string, opts ...ones_gfx.CallOption) (*NicoConfigState, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	return ones_gfx.Call[NicoConfigState](r.transport, "GET", nicoPath(fabricName, "config"), nil, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
}

// SaveConfig creates or updates the fabric's NICo settings and returns them as
// stored. See NicoConfigRequest for what each mode takes; EXTERNAL takes no
// credentials.
// Maps to PUT /fabrics/{fabricName}/nico/config.
//
// 404 for an unknown fabric; 409 NICO_MODE_LOCKED when the mode would change
// while the fabric has tenants, and 409 when IPAM is still enabled on a
// NICo-managed fabric (NICo assigns host addresses by its own DHCP).
func (r *NicoResource) SaveConfig(ctx context.Context, fabricName string, cfg NicoConfigRequest, opts ...ones_gfx.CallOption) (*NicoConfig, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	mode, err := nicoMode(cfg.Mode)
	if err != nil {
		return nil, err
	}
	if mode != NicoModeExternal {
		if err := nicoConnection(cfg); err != nil {
			return nil, err
		}
	}
	cfg.Mode = mode
	rc := ones_gfx.ResolveCallOptions(opts...)
	return ones_gfx.Call[NicoConfig](r.transport, "PUT", nicoPath(fabricName, "config"), cfg, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
}

// DeleteConfig removes the fabric's NICo settings; the fabric goes back to
// ONES-managed DPUs.
// Maps to DELETE /fabrics/{fabricName}/nico/config.
func (r *NicoResource) DeleteConfig(ctx context.Context, fabricName string, opts ...ones_gfx.CallOption) (*NicoSuccess, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	return ones_gfx.Call[NicoSuccess](r.transport, "DELETE", nicoPath(fabricName, "config"), nil, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
}

// TestConnection checks NICo credentials and access to both orgs without
// saving anything. It takes the SaveConfig body; an empty ClientSecret uses
// the fabric's stored one. Mode is ignored.
// Maps to POST /fabrics/{fabricName}/nico/test.
//
// Rejected credentials still answer 200 with Success false. 409
// NICO_MODE_MISMATCH when the fabric is in EXTERNAL mode.
func (r *NicoResource) TestConnection(ctx context.Context, fabricName string, cfg NicoConfigRequest, opts ...ones_gfx.CallOption) (*NicoTestResult, error) {
	if err := firstErr(pathName("fabricName", fabricName), nicoConnection(cfg)); err != nil {
		return nil, err
	}
	cfg.Mode = ""
	rc := ones_gfx.ResolveCallOptions(opts...)
	return ones_gfx.Call[NicoTestResult](r.transport, "POST", nicoPath(fabricName, "test"), cfg, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
}

// Machines lists the NICo machines of the fabric's site, each with the ONES
// server it is mapped to. FM reads them from NICo.
// Maps to GET /fabrics/{fabricName}/nico/machines.
//
// 409 NICO_MODE_MISMATCH in EXTERNAL mode; 502 when NICo is not enabled for
// the fabric or cannot be reached.
func (r *NicoResource) Machines(ctx context.Context, fabricName string, opts ...ones_gfx.CallOption) ([]NicoMachine, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	res, err := ones_gfx.Call[[]NicoMachine](r.transport, "GET", nicoPath(fabricName, "machines"), nil, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
	if err != nil || res == nil {
		return nil, err
	}
	return *res, nil
}

// Servers lists every ONES server FM has mapped to a NICo machine, with its
// instance while allocated. FM answers from its own records.
// Maps to GET /fabrics/{fabricName}/nico/servers.
func (r *NicoResource) Servers(ctx context.Context, fabricName string, opts ...ones_gfx.CallOption) ([]NicoServerInstance, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	res, err := ones_gfx.Call[[]NicoServerInstance](r.transport, "GET", nicoPath(fabricName, "servers"), nil, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
	if err != nil || res == nil {
		return nil, err
	}
	return *res, nil
}

// MapServers maps several servers to their NICo machines at once, all or
// none: the first refused entry rolls back the others.
// Maps to PUT /fabrics/{fabricName}/nico/servers.
//
// 400 when a machine matches nothing or is already mapped to another server;
// 409 when a server holds a NICo instance (deallocate it first).
func (r *NicoResource) MapServers(ctx context.Context, fabricName string, servers []NicoServerMapping, opts ...ones_gfx.CallOption) ([]NicoServerInstance, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	if len(servers) == 0 {
		return nil, invalid("servers", "must list at least one server")
	}
	seen := make(map[string]bool, len(servers))
	for i, s := range servers {
		field := fmt.Sprintf("servers[%d]", i)
		if err := pathName(field+".serverName", s.ServerName); err != nil {
			return nil, err
		}
		if seen[s.ServerName] {
			return nil, invalid(field+".serverName", "%q is listed more than once", s.ServerName)
		}
		seen[s.ServerName] = true
		if err := nicoMachineRef(field, s.MachineID, s.Serial, s.BmcMac); err != nil {
			return nil, err
		}
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	res, err := ones_gfx.Call[[]NicoServerInstance](r.transport, "PUT", nicoPath(fabricName, "servers"), servers, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
	if err != nil || res == nil {
		return nil, err
	}
	return *res, nil
}

// MapServer records which NICo machine a ONES server is, by machineID, chassis
// serial or bmcMac (nil = omit; at least one is required). In EXTERNAL mode
// only machineID works.
// Maps to PUT /fabrics/{fabricName}/nico/servers/{serverName}.
//
// 400 when nothing matches or the machine is mapped to another server; 409
// when the server holds a NICo instance.
func (r *NicoResource) MapServer(ctx context.Context, fabricName, serverName string, machineID, serial, bmcMac *string, opts ...ones_gfx.CallOption) (*NicoServerInstance, error) {
	if err := firstErr(pathName("fabricName", fabricName), pathName("serverName", serverName),
		nicoMachineRef("machineId", nicoStr(machineID), nicoStr(serial), nicoStr(bmcMac))); err != nil {
		return nil, err
	}
	payload := struct {
		MachineID string `json:"machineId,omitempty"`
		Serial    string `json:"serial,omitempty"`
		BmcMac    string `json:"bmcMac,omitempty"`
	}{nicoStr(machineID), nicoStr(serial), nicoStr(bmcMac)}
	rc := ones_gfx.ResolveCallOptions(opts...)
	return ones_gfx.Call[NicoServerInstance](r.transport, "PUT", nicoPath(fabricName, "servers/"+serverName), payload, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
}

// Tenant returns a tenant's NICo objects, its servers and the border-leaf
// configuration it implies; in EXTERNAL mode also its state, borderSynced,
// NICo peerings and warnings.
// Maps to GET /fabrics/{fabricName}/nico/tenants/{tenantName}.
func (r *NicoResource) Tenant(ctx context.Context, fabricName, tenantName string, opts ...ones_gfx.CallOption) (*NicoTenantView, error) {
	if err := fabricTenant(fabricName, tenantName); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	return ones_gfx.Call[NicoTenantView](r.transport, "GET", nicoPath(fabricName, "tenants/"+tenantName), nil, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
}

// Status returns, for an EXTERNAL-mode fabric, every tenant's binding,
// borderSynced and instances, the server mapping and warnings, from what ONES
// recorded. The switches are not queried.
// Maps to GET /fabrics/{fabricName}/nico/status.
//
// 404 for an unknown fabric; 409 NICO_MODE_MISMATCH unless the fabric is in
// EXTERNAL mode.
func (r *NicoResource) Status(ctx context.Context, fabricName string, opts ...ones_gfx.CallOption) (*NicoFabricStatus, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	return ones_gfx.Call[NicoFabricStatus](r.transport, "GET", nicoPath(fabricName, "status"), nil, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
}

// Sync compares the orchestrator's snapshot with what ONES recorded and
// returns the calls that reconcile them, in order. It is always a dry run:
// FM supports only dryRun=true (dryRun=false answers 422
// NICO_NOT_SUPPORTED), so ONES changes nothing and the orchestrator sends the
// planned calls itself. The SDK sends no dryRun parameter and relies on
// FM's default of true: the gateway forwards a query string twice, which
// would turn dryRun=true into the unparseable "true,true".
// Maps to POST /fabrics/{fabricName}/nico/sync.
//
// 404 for an unknown fabric; 409 NICO_MODE_MISMATCH unless the fabric is in
// EXTERNAL mode.
func (r *NicoResource) Sync(ctx context.Context, fabricName string, snapshot NicoSyncSnapshot, opts ...ones_gfx.CallOption) (*NicoSyncPlan, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	for i, t := range snapshot.Tenants {
		if err := required(fmt.Sprintf("tenants[%d].name", i), t.Name); err != nil {
			return nil, err
		}
	}
	for i, s := range snapshot.Servers {
		if err := required(fmt.Sprintf("servers[%d].serverName", i), s.ServerName); err != nil {
			return nil, err
		}
	}
	ro := ones_gfx.ResolveCallOptions(opts...).ReqOpts()
	return ones_gfx.Call[NicoSyncPlan](r.transport, "POST", nicoPath(fabricName, "sync"), snapshot, ones_gfx.OperationModeSynchronous, ro)
}

func nicoStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
