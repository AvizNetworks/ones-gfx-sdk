package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx"
)

// InventoryResource covers inventory CRUD and UFM sync/query endpoints.
type InventoryResource struct {
	transport *ones_gfx.Transport
}

// NewInventoryResource constructs an InventoryResource.
func NewInventoryResource(transport *ones_gfx.Transport) *InventoryResource {
	return &InventoryResource{transport: transport}
}

// InventoryPort is one InfiniBand port as UfmServiceProvider.getInventoryPortsByHost
// reports it. TenantID and TenantName are set only while the port is allocated.
type InventoryPort struct {
	PortGUID        string             `json:"portGuid,omitempty"`
	DName           string             `json:"dname,omitempty"`
	PortName        string             `json:"portName,omitempty"`
	PortState       string             `json:"portState,omitempty"`
	LinkSpeedActive string             `json:"linkSpeedActive,omitempty"`
	TenantID        *int               `json:"tenantId,omitempty"`
	TenantName      string             `json:"tenantName,omitempty"`
	PkeyValue       string             `json:"pkeyValue,omitempty"`
	Allocated       bool               `json:"allocated"`
	AllocatedAt     ones_gfx.Timestamp `json:"allocatedAt,omitempty"`
	LastSyncedAt    ones_gfx.Timestamp `json:"lastSyncedAt,omitempty"`
}

// InventoryHost groups a host's ports. Hostname is the north-south hostname
// when FM can map it, otherwise the UFM system name; UFMSystemName is always
// the UFM one.
type InventoryHost struct {
	Hostname             string          `json:"hostname,omitempty"`
	UFMSystemName        string          `json:"ufmSystemName,omitempty"`
	IPAddress            string          `json:"ipAddress,omitempty"`
	SystemGUID           string          `json:"systemGuid,omitempty"`
	PortCount            int             `json:"portCount"`
	AvailableCount       int             `json:"availableCount"`
	AllocatedCount       int             `json:"allocatedCount"`
	LastConfiguredTenant string          `json:"lastConfiguredTenant,omitempty"`
	Ports                []InventoryPort `json:"ports"`
}

// InventoryPortsResult is the response of Inventory.Ports.
//
// A failed lookup (unknown fabric, non-UFM fabric) arrives as an HTTP error
// and is returned as one, so Success is true on every value you receive.
type InventoryPortsResult struct {
	FabricName         string          `json:"fabricName,omitempty"`
	Success            bool            `json:"success"`
	HostCount          int             `json:"hostCount"`
	TotalPortCount     int             `json:"totalPortCount"`
	AvailablePortCount int             `json:"availablePortCount"`
	AllocatedPortCount int             `json:"allocatedPortCount"`
	Hosts              []InventoryHost `json:"hosts"`

	// Extra holds any top-level key this SDK does not model yet.
	Extra map[string]json.RawMessage `json:"-"`
}

var inventoryPortsKeys = keySet("fabricName", "success", "hostCount", "totalPortCount",
	"availablePortCount", "allocatedPortCount", "hosts")

// UnmarshalJSON decodes the result and collects unmodelled keys into Extra.
func (r *InventoryPortsResult) UnmarshalJSON(data []byte) error {
	type alias InventoryPortsResult
	if err := json.Unmarshal(data, (*alias)(r)); err != nil {
		return err
	}
	r.Extra = extraKeys(data, inventoryPortsKeys)
	return nil
}

// Host returns the host whose Hostname or UFMSystemName is name.
func (r *InventoryPortsResult) Host(name string) (*InventoryHost, bool) {
	for i := range r.Hosts {
		if r.Hosts[i].Hostname == name || r.Hosts[i].UFMSystemName == name {
			return &r.Hosts[i], true
		}
	}
	return nil, false
}

// UFMHost is one host as UFM reports it live.
type UFMHost struct {
	SystemGUID string `json:"systemGuid,omitempty"`
	Hostname   string `json:"hostname,omitempty"`
	IPAddress  string `json:"ipAddress,omitempty"`
	State      string `json:"state,omitempty"`
	Vendor     string `json:"vendor,omitempty"`
	Role       string `json:"role,omitempty"`
	Type       string `json:"type,omitempty"`
	PortCount  int    `json:"portCount"`
}

// UFMHostsResult is the response of Inventory.UFMHosts.
type UFMHostsResult struct {
	FabricName string             `json:"fabricName,omitempty"`
	Timestamp  ones_gfx.Timestamp `json:"timestamp,omitempty"`
	Success    bool               `json:"success"`
	HostCount  int                `json:"hostCount"`
	Hosts      []UFMHost          `json:"hosts"`
	// Source is "UFM_LIVE": the list comes straight from UFM, not FM's cache.
	Source string `json:"source,omitempty"`

	// Extra holds any top-level key this SDK does not model yet.
	Extra map[string]json.RawMessage `json:"-"`
}

var ufmHostsKeys = keySet("fabricName", "timestamp", "success", "hostCount", "hosts", "source")

// UnmarshalJSON decodes the result and collects unmodelled keys into Extra.
func (r *UFMHostsResult) UnmarshalJSON(data []byte) error {
	type alias UFMHostsResult
	if err := json.Unmarshal(data, (*alias)(r)); err != nil {
		return err
	}
	r.Extra = extraKeys(data, ufmHostsKeys)
	return nil
}

// InventorySyncResult is the response of Inventory.Sync.
type InventorySyncResult struct {
	FabricName string             `json:"fabricName,omitempty"`
	Timestamp  ones_gfx.Timestamp `json:"timestamp,omitempty"`
	Success    bool               `json:"success"`
	Message    string             `json:"message,omitempty"`

	// Extra holds any top-level key this SDK does not model yet.
	Extra map[string]json.RawMessage `json:"-"`
}

var inventorySyncKeys = keySet("fabricName", "timestamp", "success", "message")

// UnmarshalJSON decodes the result and collects unmodelled keys into Extra.
func (r *InventorySyncResult) UnmarshalJSON(data []byte) error {
	type alias InventorySyncResult
	if err := json.Unmarshal(data, (*alias)(r)); err != nil {
		return err
	}
	r.Extra = extraKeys(data, inventorySyncKeys)
	return nil
}

// Ports returns UFM inventory ports grouped by host.
// Maps to GET /fabrics/{fabricName}/inventoryPorts.
func (r *InventoryResource) Ports(ctx context.Context, fabricName string) (*InventoryPortsResult, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	return ones_gfx.Call[InventoryPortsResult](r.transport, "GET", "fabrics/"+fabricName+"/inventoryPorts", nil, ones_gfx.OperationModeSynchronous, nil)
}

// PortsRaw returns the inventoryPorts response exactly as FM sent it.
// Prefer Ports; this is the pre-typed behaviour, kept for migration.
func (r *InventoryResource) PortsRaw(ctx context.Context, fabricName string) (map[string]interface{}, error) {
	return r.raw("GET", fabricName, "inventoryPorts")
}

// UFMHosts lists hosts directly from UFM.
// Maps to GET /fabrics/{fabricName}/inventoryHosts.
func (r *InventoryResource) UFMHosts(ctx context.Context, fabricName string) (*UFMHostsResult, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	return ones_gfx.Call[UFMHostsResult](r.transport, "GET", "fabrics/"+fabricName+"/inventoryHosts", nil, ones_gfx.OperationModeSynchronous, nil)
}

// UFMHostsRaw returns the inventoryHosts response exactly as FM sent it.
// Prefer UFMHosts; this is the pre-typed behaviour, kept for migration.
func (r *InventoryResource) UFMHostsRaw(ctx context.Context, fabricName string) (map[string]interface{}, error) {
	return r.raw("GET", fabricName, "inventoryHosts")
}

// Sync forces an immediate UFM inventory sync.
// Maps to POST /fabrics/{fabricName}/inventorySync.
func (r *InventoryResource) Sync(ctx context.Context, fabricName string) (*InventorySyncResult, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	return ones_gfx.Call[InventorySyncResult](r.transport, "POST", "fabrics/"+fabricName+"/inventorySync", nil, ones_gfx.OperationModeSynchronous, nil)
}

// SyncRaw returns the inventorySync response exactly as FM sent it.
// Prefer Sync; this is the pre-typed behaviour, kept for migration.
func (r *InventoryResource) SyncRaw(ctx context.Context, fabricName string) (map[string]interface{}, error) {
	return r.raw("POST", fabricName, "inventorySync")
}

func (r *InventoryResource) raw(method, fabricName, endpoint string) (map[string]interface{}, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	res, err := ones_gfx.Call[map[string]interface{}](r.transport, method, "fabrics/"+fabricName+"/"+endpoint, nil, ones_gfx.OperationModeSynchronous, nil)
	if err != nil || res == nil {
		return nil, err
	}
	return *res, nil
}

// keySet builds a lookup of the wire keys a type models.
func keySet(keys ...string) map[string]struct{} {
	m := make(map[string]struct{}, len(keys))
	for _, k := range keys {
		m[k] = struct{}{}
	}
	return m
}

// extraKeys returns the top-level keys of data that are not in known, or nil
// when there are none.
func extraKeys(data []byte, known map[string]struct{}) map[string]json.RawMessage {
	var all map[string]json.RawMessage
	if err := json.Unmarshal(data, &all); err != nil {
		return nil
	}
	var extra map[string]json.RawMessage
	for k, v := range all {
		if _, ok := known[k]; ok {
			continue
		}
		if extra == nil {
			extra = map[string]json.RawMessage{}
		}
		extra[k] = v
	}
	return extra
}

// ─── Device inventory records ───────────────────────────────────────────────
//
// The routes below manage the device inventory FM orchestrates from (the
// Models/Inventory rows), as opposed to the UFM port/host views above. They
// are not fabric-type specific.

// InventoryExecuteConfigNo is the Configure / ExecuteConfig value that lists a
// device for topology and UI visibility only: FM never pushes config to it,
// and its IP address and credentials become optional.
const InventoryExecuteConfigNo = "no"

// InventoryRecord mirrors Models/Inventory.java: one device FM knows how to
// reach.
//
// Password is write-only: send it on Add and Edit, but FM never returns it, so
// it is always empty on a record you read. String redacts it so a record can
// be logged safely; avoid printing it with %#v, which bypasses String.
type InventoryRecord struct {
	ID            *int64 `json:"id,omitempty"`
	IPAddress     string `json:"ipAddress,omitempty"`
	Username      string `json:"username,omitempty"`
	Password      string `json:"password,omitempty"`
	Hostname      string `json:"hostname,omitempty"`
	DeviceType    string `json:"deviceType,omitempty"`
	DeviceRole    string `json:"deviceRole,omitempty"`
	SKU           string `json:"sku,omitempty"`
	InterfaceData string `json:"interfaceData,omitempty"`
	Status        string `json:"status,omitempty"`
	FabricName    string `json:"fabricName,omitempty"`
	// ExecuteConfig is InventoryExecuteConfigNo for a device FM must not
	// configure; empty or "yes" otherwise.
	ExecuteConfig string `json:"executeConfig,omitempty"`
	// UFMSystemName is the UFM system_name, which can differ from Hostname
	// on UFM fabrics. FM fills it during the UFM inventory sync.
	UFMSystemName string             `json:"ufmSystemName,omitempty"`
	CreatedAt     ones_gfx.Timestamp `json:"createdAt,omitempty"`
	UpdatedAt     ones_gfx.Timestamp `json:"updatedAt,omitempty"`
}

// String describes the record without its password.
func (r InventoryRecord) String() string {
	pw := ""
	if r.Password != "" {
		pw = " password=<redacted>"
	}
	return fmt.Sprintf("InventoryRecord{fabric=%s hostname=%s ip=%s role=%s type=%s user=%s%s}",
		r.FabricName, r.Hostname, r.IPAddress, r.DeviceRole, r.DeviceType, r.Username, pw)
}

// InventoryUpdate mirrors Helper/FabricInventoryUpdate.java: new address and
// credentials for a device already in the inventory, found by FabricName and
// Hostname.
//
// IPAddress, Username and Password are required unless Configure is
// InventoryExecuteConfigNo. FM rejects a blank password rather than keeping
// the stored one, so a credential update always resends it. String redacts
// Password.
type InventoryUpdate struct {
	FabricName string `json:"fabricName"`
	Hostname   string `json:"hostname"`
	IPAddress  string `json:"ipAddress,omitempty"`
	Username   string `json:"username,omitempty"`
	Password   string `json:"password,omitempty"`
	// Configure is empty to keep the stored setting, "yes", or
	// InventoryExecuteConfigNo.
	Configure string `json:"configure,omitempty"`
}

// String describes the update without its password.
func (u InventoryUpdate) String() string {
	pw := ""
	if u.Password != "" {
		pw = " password=<redacted>"
	}
	return fmt.Sprintf("InventoryUpdate{fabric=%s hostname=%s ip=%s user=%s configure=%s%s}",
		u.FabricName, u.Hostname, u.IPAddress, u.Username, u.Configure, pw)
}

func (u InventoryUpdate) minimal() bool {
	return strings.EqualFold(strings.TrimSpace(u.Configure), InventoryExecuteConfigNo)
}

// FabricHost mirrors Models/Hosts.java: a compute host FM tracks on a fabric
// and the tenant it is configured into.
type FabricHost struct {
	ID           *int64             `json:"id,omitempty"`
	Hostname     string             `json:"hostname,omitempty"`
	HostStatus   string             `json:"hostStatus,omitempty"`
	TenantName   string             `json:"tenantName,omitempty"`
	FabricName   string             `json:"fabricName,omitempty"`
	ConfigStatus string             `json:"config_status,omitempty"`
	CreatedAt    ones_gfx.Timestamp `json:"createdAt,omitempty"`
	UpdatedAt    ones_gfx.Timestamp `json:"updatedAt,omitempty"`
}

// DeviceInventorySummary mirrors Helper/DeviceInventory.java: one orchestrated
// device as GET /fm-Inventory lists it.
type DeviceInventorySummary struct {
	IPAddress  string `json:"ipAddress,omitempty"`
	Hostname   string `json:"hostname,omitempty"`
	Layer      string `json:"layer,omitempty"`
	FabricName string `json:"fabricName,omitempty"`
}

// DeviceLayer is the layer filter of Inventory.DevicesByLayer.
type DeviceLayer string

const (
	DeviceLayerSpine DeviceLayer = "spine"
	DeviceLayerLeaf  DeviceLayer = "leaf"
	DeviceLayerTor   DeviceLayer = "tor"
	DeviceLayerHost  DeviceLayer = "host"
)

// Valid reports whether l is one of the four layers FM filters on. FM matches
// case-insensitively and answers an empty list for anything else.
func (l DeviceLayer) Valid() bool {
	switch DeviceLayer(strings.ToLower(string(l))) {
	case DeviceLayerSpine, DeviceLayerLeaf, DeviceLayerTor, DeviceLayerHost:
		return true
	}
	return false
}

// String returns the wire value.
func (l DeviceLayer) String() string { return string(l) }

// All lists every inventory record on every fabric. Passwords are never
// returned.
// Maps to GET /getAllInventory.
func (r *InventoryResource) All(ctx context.Context) ([]InventoryRecord, error) {
	return callList[InventoryRecord](r.transport, "GET", "getAllInventory", nil)
}

// ByFabric lists the inventory records of one fabric. An unknown fabric
// returns an empty list. Passwords are never returned.
// Maps to GET /getInventoryByFabricName/{name}.
func (r *InventoryResource) ByFabric(ctx context.Context, fabricName string) ([]InventoryRecord, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	return callList[InventoryRecord](r.transport, "GET", "getInventoryByFabricName/"+fabricName, nil)
}

// Add inserts inventory records. Each needs FabricName and Hostname; FM
// checks the RA licence of the first record's fabric. Returns FM's
// confirmation text ("Inventory Added").
// Maps to POST /addInventoryData.
func (r *InventoryResource) Add(ctx context.Context, records []InventoryRecord, opts ...ones_gfx.CallOption) (string, error) {
	if err := inventoryRecords(records, ""); err != nil {
		return "", err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	return callText(r.transport, "POST", "addInventoryData", records, rc.ReqOpts())
}

// Update changes the address, credentials or configure flag of devices
// already in the inventory. A device FM cannot find by fabric and hostname is
// skipped without an error, so FM answers "Inventory updated" regardless.
// Maps to POST /updateInventoryData.
func (r *InventoryResource) Update(ctx context.Context, updates []InventoryUpdate, opts ...ones_gfx.CallOption) (string, error) {
	if err := inventoryUpdates(updates); err != nil {
		return "", err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	return callText(r.transport, "POST", "updateInventoryData", updates, rc.ReqOpts())
}

// Edit REPLACES the whole inventory of fabricName with records: FM deletes
// every existing row of the fabric and inserts these. Despite the PATCH verb
// it is not a partial update - a device left out is removed. Send the full
// list (e.g. ByFabric, modified).
//
// A record with no password keeps the password stored for its hostname, so a
// list read back from ByFabric can be sent as is. A record whose FabricName
// is empty is sent with fabricName filled in (records itself is not
// modified); one naming a different fabric is rejected.
// Maps to PATCH /fabrics/{fabricName}/editInventoryData.
func (r *InventoryResource) Edit(ctx context.Context, fabricName string, records []InventoryRecord, opts ...ones_gfx.CallOption) (string, error) {
	if err := firstErr(pathName("fabricName", fabricName), inventoryRecords(records, fabricName)); err != nil {
		return "", err
	}
	body := make([]InventoryRecord, len(records))
	for i, rec := range records {
		if rec.FabricName == "" {
			rec.FabricName = fabricName
		}
		body[i] = rec
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	return callText(r.transport, "PATCH", "fabrics/"+fabricName+"/editInventoryData", body, rc.ReqOpts())
}

// FabricDevices lists the management IP of every orchestrated device on
// fabricName.
// Maps to GET /getFabricDevices/{fabricName}.
func (r *InventoryResource) FabricDevices(ctx context.Context, fabricName string) ([]string, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	return callList[string](r.transport, "GET", "getFabricDevices/"+fabricName, nil)
}

// DevicesByLayer lists the management IP of every orchestrated device in
// layer, across all fabrics: FM does not filter this by fabric.
// Maps to GET /getDevicesByLayer?layer=.
func (r *InventoryResource) DevicesByLayer(ctx context.Context, layer DeviceLayer) ([]string, error) {
	if err := deviceLayer(layer); err != nil {
		return nil, err
	}
	ro := &ones_gfx.ReqOpts{Query: url.Values{"layer": []string{strings.ToLower(string(layer))}}}
	return callList[string](r.transport, "GET", "getDevicesByLayer", ro)
}

// Hosts lists the compute hosts FM tracks on fabricName, with the tenant each
// is configured into.
// Maps to GET /getHostsList/{fabricName}.
func (r *InventoryResource) Hosts(ctx context.Context, fabricName string) ([]FabricHost, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	return callList[FabricHost](r.transport, "GET", "getHostsList/"+fabricName, nil)
}

// Summary lists every orchestrated device FM manages, with its layer and
// fabric. FM answers an empty list, not an error, when its lookup fails.
// Maps to GET /fm-Inventory.
func (r *InventoryResource) Summary(ctx context.Context) ([]DeviceInventorySummary, error) {
	return callList[DeviceInventorySummary](r.transport, "GET", "fm-Inventory", nil)
}

// callList decodes a JSON array response, turning an empty body into an
// empty (non-nil) slice.
func callList[T any](tr *ones_gfx.Transport, method, path string, ro *ones_gfx.ReqOpts) ([]T, error) {
	res, err := ones_gfx.Call[[]T](tr, method, path, nil, ones_gfx.OperationModeSynchronous, ro)
	if err != nil {
		return nil, err
	}
	if res == nil || *res == nil {
		return []T{}, nil
	}
	return *res, nil
}

// callText sends body and returns FM's plain-text reply.
func callText(tr *ones_gfx.Transport, method, path string, body any, ro *ones_gfx.ReqOpts) (string, error) {
	res, err := ones_gfx.Call[string](tr, method, path, body, ones_gfx.OperationModeSynchronous, ro)
	if err != nil || res == nil {
		return "", err
	}
	return *res, nil
}

// inventoryRecords requires at least one record, each with a hostname and a
// fabric. With fabricName set (Edit), a record may leave FabricName empty but
// must not name another fabric.
func inventoryRecords(records []InventoryRecord, fabricName string) error {
	if len(records) == 0 {
		return invalid("records", "must list at least one inventory record")
	}
	for i, rec := range records {
		if strings.TrimSpace(rec.Hostname) == "" {
			return invalid(fmt.Sprintf("records[%d].hostname", i), "must not be empty")
		}
		field := fmt.Sprintf("records[%d].fabricName", i)
		switch {
		case fabricName == "" && strings.TrimSpace(rec.FabricName) == "":
			return invalid(field, "must not be empty")
		case fabricName != "" && rec.FabricName != "" && rec.FabricName != fabricName:
			return invalid(field, "%q does not match the fabric being edited (%q)", rec.FabricName, fabricName)
		}
	}
	return nil
}

// inventoryUpdates mirrors the FabricInventoryUpdate constructor: fabric and
// hostname always, address and credentials unless configure is "no".
func inventoryUpdates(updates []InventoryUpdate) error {
	if len(updates) == 0 {
		return invalid("updates", "must list at least one inventory update")
	}
	for i, u := range updates {
		f := func(name string) string { return fmt.Sprintf("updates[%d].%s", i, name) }
		if err := firstErr(required(f("fabricName"), u.FabricName), required(f("hostname"), u.Hostname)); err != nil {
			return err
		}
		if u.minimal() {
			continue
		}
		if err := firstErr(required(f("ipAddress"), u.IPAddress), required(f("username"), u.Username),
			required(f("password"), u.Password)); err != nil {
			return err
		}
	}
	return nil
}

// deviceLayer checks the DevicesByLayer filter.
func deviceLayer(l DeviceLayer) error {
	if !l.Valid() {
		return invalid("layer", "%q is not valid: want %s, %s, %s or %s", string(l),
			DeviceLayerSpine, DeviceLayerLeaf, DeviceLayerTor, DeviceLayerHost)
	}
	return nil
}
