package ones

// types_nico.go re-exports the NICo (NVIDIA Infra Controller) types, so
// `ones` stays the only import a caller needs.

import "github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx/resources"

// NICo settings, connection test and machine mapping.
type (
	NicoConfig         = resources.NicoConfig
	NicoConfigState    = resources.NicoConfigState
	NicoConfigRequest  = resources.NicoConfigRequest
	NicoSuccess        = resources.NicoSuccess
	NicoSite           = resources.NicoSite
	NicoTestResult     = resources.NicoTestResult
	NicoMachine        = resources.NicoMachine
	NicoServerInstance = resources.NicoServerInstance
	NicoServerMapping  = resources.NicoServerMapping
)

// NICo tenant view and EXTERNAL-mode (Mode A) status and sync.
type (
	NicoTenant           = resources.NicoTenant
	NicoBorderLeafIntent = resources.NicoBorderLeafIntent
	NicoPeering          = resources.NicoPeering
	NicoTenantView       = resources.NicoTenantView
	NicoInstance         = resources.NicoInstance
	NicoTenantStatus     = resources.NicoTenantStatus
	NicoServerCounts     = resources.NicoServerCounts
	NicoFabricStatus     = resources.NicoFabricStatus
	NicoVpcBinding       = resources.NicoVpcBinding
	NicoSnapshotServer   = resources.NicoSnapshotServer
	NicoSnapshotTenant   = resources.NicoSnapshotTenant
	NicoSnapshotPeering  = resources.NicoSnapshotPeering
	NicoSyncSnapshot     = resources.NicoSyncSnapshot
	NicoSyncCall         = resources.NicoSyncCall
	NicoSyncPlan         = resources.NicoSyncPlan
)

// NICo modes.
const (
	NicoModeOnesDriven = resources.NicoModeOnesDriven
	NicoModeExternal   = resources.NicoModeExternal
)
