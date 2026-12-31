package resources

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"

	"github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx"
)

// IntentResource covers Day-1 intent deployment: uploading an intent (as a
// YAML file or as the UI's JSON object), following its orchestration, and
// reading back what FM derived from it.
//
// An intent name is what UploadDay1Config returns (the uploaded file name
// plus a _yyyyMMddHHmmss suffix) or Intent.Name; the status calls take it.
type IntentResource struct {
	transport *ones_gfx.Transport
}

// NewIntentResource constructs an IntentResource.
func NewIntentResource(transport *ones_gfx.Transport) *IntentResource {
	return &IntentResource{transport: transport}
}

// Intent mirrors Models/Intent.java, the JSON object behind the UI's
// orchestration form (POST /uploadUIObject, GET /getUIObject).
//
// The scalar settings are typed. Everything else - the devices, QoS,
// schedulers, parameters, and the boolean flags whose JSON names Jackson
// derives inconsistently from Lombok getters - is kept verbatim: Devices as
// raw JSON, the rest in Extra. Marshalling writes Extra back, so an Intent
// read with UIObject can be changed and sent to UploadUIObject without losing
// anything.
//
// Devices[].devicefacts carries device credentials as FM stored them. Treat
// an Intent like a credential file: do not log it.
type Intent struct {
	ID                *int64 `json:"id,omitempty"`
	Name              string `json:"name,omitempty"`
	FabricID          *int64 `json:"fabricId,omitempty"`
	OrchestrationMode string `json:"orchestrationMode,omitempty"`
	SSpineCount       *int   `json:"sspineCount,omitempty"`
	SpineCount        *int   `json:"spineCount,omitempty"`
	LeafCount         *int   `json:"leafCount,omitempty"`
	FEC               string `json:"fec,omitempty"`
	MTU               string `json:"mtu,omitempty"`
	AdminStatus       string `json:"adminStatus,omitempty"`
	ASNSSpine         string `json:"asnSSpine,omitempty"`
	ASNSpine          string `json:"asnSpine,omitempty"`
	ASNLeaf           string `json:"asnLeaf,omitempty"`
	NTPServer         string `json:"ntpServer,omitempty"`
	Timezone          string `json:"timezone,omitempty"`
	SysLogServer      string `json:"sysLogServer,omitempty"`
	SNMPServer        string `json:"snmpServer,omitempty"`
	V4SpineLeafPool   string `json:"v4SpineLeafPool,omitempty"`
	V6SpineLeafPool   string `json:"v6SpineLeafPool,omitempty"`
	V4LoopbackPool    string `json:"v4LoopbackPool,omitempty"`
	V6LoopbackPool    string `json:"v6LoopbackPool,omitempty"`
	V4LeafTorPool     string `json:"v4LeafTorPool,omitempty"`
	V6LeafTorPool     string `json:"v6LeafTorPool,omitempty"`
	V4HostPool        string `json:"v4HostPool,omitempty"`
	V6HostPool        string `json:"v6HostPool,omitempty"`
	SflowCollector1   string `json:"sflowcollector1,omitempty"`
	SflowPort1        string `json:"sflowport1,omitempty"`
	SflowCollector2   string `json:"sflowcollector2,omitempty"`
	SflowPort2        string `json:"sflowport2,omitempty"`
	DHCPServerIPs     string `json:"dhcpServerIps,omitempty"`
	// DHCPRelaySrcInterface and DHCPRelaySrcInterfaceIP are the relay's
	// source interface and its address.
	DHCPRelaySrcInterface   string `json:"dhcpRelaySrcInterface,omitempty"`
	DHCPRelaySrcInterfaceIP string `json:"dhcpRelaySrcInterfaceIP,omitempty"`
	L2LSMode                string `json:"l2lsmode,omitempty"`
	// Logs holds the parse/derivation errors of the intent; empty when it
	// is valid.
	Logs           string             `json:"logs,omitempty"`
	CreateDateTime ones_gfx.Timestamp `json:"createdatetime,omitempty"`
	UpdateDateTime ones_gfx.Timestamp `json:"updatedatetime,omitempty"`

	// Devices are the intent's devices (Models/Device.java), verbatim. FM
	// needs a devicefacts object with an ipAddress on each one it is sent.
	Devices []json.RawMessage `json:"devices,omitempty"`

	// Extra holds every other top-level key, verbatim, and is written back
	// when the Intent is marshalled.
	Extra map[string]json.RawMessage `json:"-"`
}

var intentKeys = keySet("id", "name", "fabricId", "orchestrationMode", "sspineCount", "spineCount",
	"leafCount", "fec", "mtu", "adminStatus", "asnSSpine", "asnSpine", "asnLeaf", "ntpServer",
	"timezone", "sysLogServer", "snmpServer", "v4SpineLeafPool", "v6SpineLeafPool", "v4LoopbackPool",
	"v6LoopbackPool", "v4LeafTorPool", "v6LeafTorPool", "v4HostPool", "v6HostPool", "sflowcollector1",
	"sflowport1", "sflowcollector2", "sflowport2", "dhcpServerIps", "dhcpRelaySrcInterface",
	"dhcpRelaySrcInterfaceIP", "l2lsmode", "logs", "createdatetime", "updatedatetime", "devices")

// UnmarshalJSON decodes the intent and collects unmodelled keys into Extra.
func (in *Intent) UnmarshalJSON(data []byte) error {
	type alias Intent
	if err := json.Unmarshal(data, (*alias)(in)); err != nil {
		return err
	}
	in.Extra = extraKeys(data, intentKeys)
	return nil
}

// MarshalJSON encodes the typed fields and then every Extra key the typed
// fields did not already write.
func (in Intent) MarshalJSON() ([]byte, error) {
	type alias Intent
	typed, err := json.Marshal(alias(in))
	if err != nil || len(in.Extra) == 0 {
		return typed, err
	}
	merged := map[string]json.RawMessage{}
	if err := json.Unmarshal(typed, &merged); err != nil {
		return nil, err
	}
	for k, v := range in.Extra {
		if _, ok := merged[k]; !ok {
			merged[k] = v
		}
	}
	return json.Marshal(merged)
}

// IntentValidationResult is the one element of GET /getIntentValidation:
// whether the intent parsed cleanly, and if not, why.
type IntentValidationResult struct {
	// Status is true when the intent has no errors.
	Status bool `json:"status"`
	// Logs holds the errors; "" when Status is true. While FM is still
	// parsing a just-uploaded file it reports Status false with a progress
	// message here, so poll until the message changes.
	Logs string `json:"logs"`
}

// Day1DeviceStatus is one device row of GET /getDay1ConfigStatus.
//
// ConfigStatus and VerificationStatus are FM's numeric status codes as
// strings ("0", "1", ...), or "Skipped" for a device whose inventory record
// says not to configure it.
type Day1DeviceStatus struct {
	Hostname           string `json:"hostname,omitempty"`
	IP                 string `json:"ip,omitempty"`
	ConfigStatus       string `json:"config_status,omitempty"`
	VerificationStatus string `json:"verification_status,omitempty"`
	ConfigLogs         string `json:"config_logs,omitempty"`
	VerificationLogs   string `json:"verification_logs,omitempty"`
	// LastOrchestrated is a timestamp, or "Not Orchestrated Yet" /
	// "Not Orchestrated".
	LastOrchestrated ones_gfx.Timestamp `json:"last_orchestrated,omitempty"`
	// LastBackup is a date, or "Not Backed Up Yet".
	LastBackup string `json:"last_backup,omitempty"`
	// DeviceRole and DeviceType are set only on the rows FM adds for
	// devices it does not configure.
	DeviceRole string `json:"deviceRole,omitempty"`
	DeviceType string `json:"deviceType,omitempty"`

	// Extra holds any key this SDK does not model yet (FM also sends
	// device_role / device_type alongside the camelCase names).
	Extra map[string]json.RawMessage `json:"-"`
}

var day1DeviceKeys = keySet("hostname", "ip", "config_status", "verification_status", "config_logs",
	"verification_logs", "last_orchestrated", "last_backup", "deviceRole", "deviceType")

// UnmarshalJSON decodes the row and collects unmodelled keys into Extra.
func (d *Day1DeviceStatus) UnmarshalJSON(data []byte) error {
	type alias Day1DeviceStatus
	if err := json.Unmarshal(data, (*alias)(d)); err != nil {
		return err
	}
	d.Extra = extraKeys(data, day1DeviceKeys)
	return nil
}

// Day1ConfigStatus is the response of Intent.Day1ConfigStatus. FM sends a
// flat list - one object per device, then a summary object carrying
// isorchestrationover - which this splits apart.
type Day1ConfigStatus struct {
	Devices []Day1DeviceStatus
	// OrchestrationOver is true once every device has reached a terminal
	// state. It is false, with no Devices, while FM has not yet stored the
	// intent (just after an upload, or for an unknown name).
	OrchestrationOver bool
	// FabricName is the fabric the intent deploys, when FM can tell.
	FabricName string
}

// UnmarshalJSON splits FM's list into device rows and the summary.
func (s *Day1ConfigStatus) UnmarshalJSON(data []byte) error {
	var items []json.RawMessage
	if err := json.Unmarshal(data, &items); err != nil {
		return err
	}
	*s = Day1ConfigStatus{Devices: []Day1DeviceStatus{}}
	for _, raw := range items {
		var probe map[string]json.RawMessage
		if err := json.Unmarshal(raw, &probe); err != nil {
			return err
		}
		if _, ok := probe["isorchestrationover"]; ok {
			var summary struct {
				Over       bool   `json:"isorchestrationover"`
				FabricName string `json:"fabricName"`
			}
			if err := json.Unmarshal(raw, &summary); err != nil {
				return err
			}
			s.OrchestrationOver, s.FabricName = summary.Over, summary.FabricName
			continue
		}
		var d Day1DeviceStatus
		if err := json.Unmarshal(raw, &d); err != nil {
			return err
		}
		s.Devices = append(s.Devices, d)
	}
	return nil
}

// IntentDerivationLog is one element of GET /getIntentDerivationLogs.
type IntentDerivationLog struct {
	IP string `json:"ip,omitempty"`
	// OrchestratedConfig is the config FM pushed to the device.
	OrchestratedConfig string `json:"orchestrated_config,omitempty"`
	// DerivedConfig is the derivation log for leaf and ToR devices; "" for
	// other roles. The wire key is FM's spelling, "derieved_config".
	DerivedConfig string `json:"derieved_config,omitempty"`
}

// UploadDay1Config uploads an intent YAML file and starts orchestrating it.
// FM saves the file and processes it asynchronously; follow it with
// Validation and then Day1ConfigStatus, using the returned intent name (the
// file's base name plus a _yyyyMMddHHmmss suffix).
//
// validateOnly true runs the pre-deploy "Check Topology" (Day-0 bring-up and
// LLDP verification) and stops before GPU/tenant orchestration; nil leaves
// FM's default (false).
// Maps to POST /uploadDay1Config (multipart: file, validateOnly).
func (r *IntentResource) UploadDay1Config(ctx context.Context, filePath string, validateOnly *bool, opts ...ones_gfx.CallOption) (string, error) {
	if err := required("file", filePath); err != nil {
		return "", err
	}
	var fields map[string]string
	if validateOnly != nil {
		fields = map[string]string{"validateOnly": strconv.FormatBool(*validateOnly)}
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	res, err := ones_gfx.CallMultipart[string](r.transport, "POST", "uploadDay1Config", fields,
		map[string]string{"file": filePath}, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
	if err != nil || res == nil {
		return "", err
	}
	return *res, nil
}

// UploadStatus calls FM's upload-status route. FM's handler is a stub that
// always answers the literal text "uploadStatus"; it carries no information
// about any upload. Use Validation and Day1ConfigStatus instead.
// Maps to GET /uploadStatus.
func (r *IntentResource) UploadStatus(ctx context.Context) (string, error) {
	return callText(r.transport, "GET", "uploadStatus", nil, nil)
}

// Day1ConfigStatus reports the per-device orchestration status of an intent.
// Maps to GET /getDay1ConfigStatus?intentName=.
func (r *IntentResource) Day1ConfigStatus(ctx context.Context, intentName string) (*Day1ConfigStatus, error) {
	if err := required("intentName", intentName); err != nil {
		return nil, err
	}
	ro := &ones_gfx.ReqOpts{Query: url.Values{"intentName": []string{intentName}}}
	return ones_gfx.Call[Day1ConfigStatus](r.transport, "GET", "getDay1ConfigStatus", nil, ones_gfx.OperationModeSynchronous, ro)
}

// Validation reports whether an intent parsed cleanly. An unknown name is
// reported as Status false with a "not found" message, not as an error.
// Maps to GET /getIntentValidation?intentName=.
func (r *IntentResource) Validation(ctx context.Context, intentName string) (*IntentValidationResult, error) {
	if err := required("intentName", intentName); err != nil {
		return nil, err
	}
	ro := &ones_gfx.ReqOpts{Query: url.Values{"intentName": []string{intentName}}}
	res, err := callList[IntentValidationResult](r.transport, "GET", "getIntentValidation", ro)
	if err != nil || len(res) == 0 {
		return nil, err
	}
	return &res[0], nil
}

// UploadUIObject stores an intent built in the UI's JSON form and starts
// orchestrating it. Returns FM's confirmation text ("Object stored
// successfully"); FM answers 403 when the fabric or a device is unlicensed.
// Maps to POST /uploadUIObject.
func (r *IntentResource) UploadUIObject(ctx context.Context, intent Intent, opts ...ones_gfx.CallOption) (string, error) {
	if err := required("name", intent.Name); err != nil {
		return "", err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	return callText(r.transport, "POST", "uploadUIObject", intent, rc.ReqOpts())
}

// UIObject returns the orchestrated intent called name, or the most recently
// orchestrated one when name is nil. FM answers 404 when there is none.
// Maps to GET /getUIObject?name=.
func (r *IntentResource) UIObject(ctx context.Context, name *string) (*Intent, error) {
	var ro *ones_gfx.ReqOpts
	if name != nil {
		if err := required("name", *name); err != nil {
			return nil, err
		}
		ro = &ones_gfx.ReqOpts{Query: url.Values{"name": []string{*name}}}
	}
	return ones_gfx.Call[Intent](r.transport, "GET", "getUIObject", nil, ones_gfx.OperationModeSynchronous, ro)
}

// LastOrchestratedName returns the name of the most recently orchestrated
// intent. FM answers 404 when nothing has been orchestrated.
// Maps to GET /getLastOrchestratedIntentName.
func (r *IntentResource) LastOrchestratedName(ctx context.Context) (string, error) {
	return callText(r.transport, "GET", "getLastOrchestratedIntentName", nil, nil)
}

// DerivationLogs returns, for the device whose management IP is deviceIP, the
// config FM pushed and how it was derived. An unknown device gives an empty
// list.
// Maps to GET /getIntentDerivationLogs?device=.
func (r *IntentResource) DerivationLogs(ctx context.Context, deviceIP string) ([]IntentDerivationLog, error) {
	if err := required("device", deviceIP); err != nil {
		return nil, err
	}
	ro := &ones_gfx.ReqOpts{Query: url.Values{"device": []string{deviceIP}}}
	return callList[IntentDerivationLog](r.transport, "GET", "getIntentDerivationLogs", ro)
}
