package ones

// types_fabrics.go re-exports the fabric lifecycle, fabric simulation,
// topology-check and NetOps types, so `ones` stays the only import needed.

import "github.com/aviznetworks/ones-gfx-sdk/ones-gfx-sdk-go/ones_gfx/resources"

type (
	Fabric              = resources.Fabric
	FabricSettings      = resources.FabricSettings
	AddFabricRequest    = resources.AddFabricRequest
	FabricStatusUpdate  = resources.FabricStatusUpdate
	FabricSim           = resources.FabricSim
	AddFabricSimRequest = resources.AddFabricSimRequest
	FabricSimsResource  = resources.FabricSimsResource
	TopologyCheckResult = resources.TopologyCheckResult
	TopologyLinkCheck   = resources.TopologyLinkCheck
	NetOpsRequest       = resources.NetOpsRequest
	NetOpsResult        = resources.NetOpsResult
	NetOpsDeviceOutcome = resources.NetOpsDeviceOutcome
)

// Fabric orchestration states (Fabric.OrchestrationStatus).
const (
	FabricOrchestrationNotStarted          = resources.FabricOrchestrationNotStarted
	FabricOrchestrationInProgress          = resources.FabricOrchestrationInProgress
	FabricOrchestrationConfigFailed        = resources.FabricOrchestrationConfigFailed
	FabricOrchestrationConfigSuccess       = resources.FabricOrchestrationConfigSuccess
	FabricOrchestrationVerificationFailed  = resources.FabricOrchestrationVerificationFailed
	FabricOrchestrationVerificationSuccess = resources.FabricOrchestrationVerificationSuccess
	FabricOrchestrationValidateOnlyFailed  = resources.FabricOrchestrationValidateOnlyFailed
	FabricOrchestrationValidateOnlySuccess = resources.FabricOrchestrationValidateOnlySuccess
)

// Fabric deployment types, GPU scale modes, east-west config managers and
// gateway writer modes.
const (
	DeploymentTypeDefault         = resources.DeploymentTypeDefault
	DeploymentTypeBrownfield      = resources.DeploymentTypeBrownfield
	DeploymentTypePartialConfig   = resources.DeploymentTypePartialConfig
	DeploymentTypeAlreadyDeployed = resources.DeploymentTypeAlreadyDeployed

	GpuScaleModeScaleOutEth        = resources.GpuScaleModeScaleOutEth
	GpuScaleModeScaleOutIB         = resources.GpuScaleModeScaleOutIB
	GpuScaleModeScaleOutScaleUpEth = resources.GpuScaleModeScaleOutScaleUpEth
	GpuScaleModeScaleOutScaleUpIB  = resources.GpuScaleModeScaleOutScaleUpIB
	GpuScaleModeScaleNone          = resources.GpuScaleModeScaleNone

	EwConfigManagerONES = resources.EwConfigManagerONES
	EwConfigManagerNVCM = resources.EwConfigManagerNVCM

	GatewayWriterModeExternal = resources.GatewayWriterModeExternal
	GatewayWriterModeONES     = resources.GatewayWriterModeONES
)

// NetOps actions.
const (
	NetOpsActionVlan       = resources.NetOpsActionVlan
	NetOpsActionPortChange = resources.NetOpsActionPortChange
	NetOpsActionVlanMember = resources.NetOpsActionVlanMember
)

// NetOps request constructors.
var (
	NewNetOpsVlanRequest       = resources.NewNetOpsVlanRequest
	NewNetOpsPortChangeRequest = resources.NewNetOpsPortChangeRequest
	NewNetOpsVlanMemberRequest = resources.NewNetOpsVlanMemberRequest
)
