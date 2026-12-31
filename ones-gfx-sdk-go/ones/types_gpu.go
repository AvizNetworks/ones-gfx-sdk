package ones

// types_gpu.go re-exports the GPU inventory and host-tenant types, like
// types.go.

import "github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx/resources"

type (
	Gpu                       = resources.Gpu
	GpuAllocationHistoryEntry = resources.GpuAllocationHistoryEntry
	HostTenant                = resources.HostTenant
	HostAction                = resources.HostAction
)

const (
	HostActionAdd    = resources.HostActionAdd
	HostActionDelete = resources.HostActionDelete
)

// ParseHostAction converts external input into a HostAction.
var ParseHostAction = resources.ParseHostAction
