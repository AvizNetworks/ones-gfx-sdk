package resources

import (
	"context"
	"fmt"
	"strings"

	"github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx"
)

// HostTenantsResource covers host-based tenants (HBN): tenants that own whole
// hosts rather than GPUs, kept in FM's Hosttenants table and served by
// FabricManagerExternal.java. They are separate from the GPU tenants of
// TenantsResource; a name can exist in both.
type HostTenantsResource struct {
	transport *ones_gfx.Transport
}

// NewHostTenantsResource constructs a HostTenantsResource.
func NewHostTenantsResource(transport *ones_gfx.Transport) *HostTenantsResource {
	return &HostTenantsResource{transport: transport}
}

// HostTenant mirrors Models/Hosttenants.java.
type HostTenant struct {
	ID             int    `json:"id,omitempty"`
	Description    string `json:"description,omitempty"`
	Name           string `json:"name,omitempty"`
	HostsAllocated *int   `json:"hostsAllocated,omitempty"`
	// VniID is assigned by FM on creation (4000 + id).
	VniID        *int                  `json:"vniId,omitempty"`
	FabricName   string                `json:"fabricName,omitempty"`
	ConfigStatus ones_gfx.ConfigStatus `json:"config_status"`
	CreatedAt    ones_gfx.Timestamp    `json:"createdAt,omitempty"`
	UpdatedAt    ones_gfx.Timestamp    `json:"updatedAt,omitempty"`
}

// HostAction is the ADD/DELETE discriminator of UpdateHosts
// (Helper/Enums.java HostAction).
type HostAction string

const (
	// HostActionAdd adds hosts to a host tenant.
	HostActionAdd HostAction = "ADD"

	// HostActionDelete removes hosts from a host tenant.
	HostActionDelete HostAction = "DELETE"
)

// Valid reports whether a is ADD or DELETE.
func (a HostAction) Valid() bool { return a == HostActionAdd || a == HostActionDelete }

// String returns the wire value.
func (a HostAction) String() string { return string(a) }

// ParseHostAction converts external input into a HostAction. It is
// case-insensitive; anything other than ADD or DELETE is an error.
func ParseHostAction(s string) (HostAction, error) {
	a := HostAction(strings.ToUpper(strings.TrimSpace(s)))
	if !a.Valid() {
		return "", fmt.Errorf("invalid host action %q: want %s or %s", s, HostActionAdd, HostActionDelete)
	}
	return a, nil
}

func hostAction(field string, a HostAction) error {
	if !a.Valid() {
		return invalid(field, "%q is not valid: want %s or %s", string(a), HostActionAdd, HostActionDelete)
	}
	return nil
}

// nonEmptyHosts requires at least one non-empty hostname.
func nonEmptyHosts(field string, names []string) error {
	if len(names) == 0 {
		return invalid(field, "must list at least one host")
	}
	for i, n := range names {
		if strings.TrimSpace(n) == "" {
			return invalid(fmt.Sprintf("%s[%d]", field, i), "must not be empty")
		}
	}
	return nil
}

// Add creates a host tenant on a fabric. FM assigns the VNI and starts it with
// no hosts. Returns FM's confirmation text ("Tenant created successfully.").
// FM rejects a duplicate name with a *ConflictError and a malformed name with
// a *BadRequestError. Maps to POST /addHostTenantData.
func (r *HostTenantsResource) Add(ctx context.Context, fabricName, tenantName string, description *string, opts ...ones_gfx.CallOption) (string, error) {
	if err := fabricTenant(fabricName, tenantName); err != nil {
		return "", err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	body := struct {
		Name        string  `json:"name"`
		FabricName  string  `json:"fabricName"`
		Description *string `json:"description,omitempty"`
	}{tenantName, fabricName, description}
	res, err := ones_gfx.Call[string](r.transport, "POST", "addHostTenantData", body, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
	if err != nil || res == nil {
		return "", err
	}
	return *res, nil
}

// Delete removes a host tenant. FM refuses with a *ConflictError while hosts
// are still allocated to it, and a *NotFoundError when it does not exist.
// Returns FM's confirmation text. Maps to
// DELETE /delHostTenantData/{fabricName}/{tenantName}.
func (r *HostTenantsResource) Delete(ctx context.Context, fabricName, tenantName string, opts ...ones_gfx.CallOption) (string, error) {
	if err := fabricTenant(fabricName, tenantName); err != nil {
		return "", err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	res, err := ones_gfx.Call[string](r.transport, "DELETE", "delHostTenantData/"+fabricName+"/"+tenantName, nil, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
	if err != nil || res == nil {
		return "", err
	}
	return *res, nil
}

// List returns the host tenants of a fabric.
// Maps to GET /getHostTenantsList/{fabricName}.
func (r *HostTenantsResource) List(ctx context.Context, fabricName string) ([]HostTenant, error) {
	if err := pathName("fabricName", fabricName); err != nil {
		return nil, err
	}
	res, err := ones_gfx.Call[[]HostTenant](r.transport, "GET", "getHostTenantsList/"+fabricName, nil, ones_gfx.OperationModeSynchronous, nil)
	if err != nil || res == nil {
		return nil, err
	}
	return *res, nil
}

// UpdateHosts adds hosts to, or removes them from, a host tenant and pushes
// the multi-tenancy configuration to the hosts' leaves and spines.
// Maps to POST /updateHosts.
//
// The call is synchronous. FM reports the outcome as a bare boolean: false
// means nothing was applied (unknown tenant, no eligible hosts, a device push
// failure) and the reason is only in FM's log and audit trail. On fabrics
// whose E-W leaves NVCM manages, FM refuses HostActionAdd; removal is never
// refused.
func (r *HostTenantsResource) UpdateHosts(ctx context.Context, fabricName, tenantName string, action HostAction, hostnames []string, opts ...ones_gfx.CallOption) (bool, error) {
	if err := firstErr(required("fabricName", fabricName), required("tenantName", tenantName), hostAction("hostAction", action), nonEmptyHosts("hostnames", hostnames)); err != nil {
		return false, err
	}
	rc := ones_gfx.ResolveCallOptions(opts...)
	body := struct {
		Hostnames  []string   `json:"hostnames"`
		HostAction HostAction `json:"hostAction"`
		TenantName string     `json:"tenantName"`
		FabricName string     `json:"fabricName"`
	}{hostnames, action, tenantName, fabricName}
	res, err := ones_gfx.Call[bool](r.transport, "POST", "updateHosts", body, ones_gfx.OperationModeSynchronous, rc.ReqOpts())
	if err != nil || res == nil {
		return false, err
	}
	return *res, nil
}
