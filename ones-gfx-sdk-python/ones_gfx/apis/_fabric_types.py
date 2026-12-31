"""
Shared types for the fabric record, fabric simulation, topology-check and
fabric-wide NetOps endpoints.
"""
from __future__ import annotations

from typing import Any, Dict, List, Optional, TypedDict


class Fabric(TypedDict, total=False):
    """Models/Fabrics.java — GET /getAllFabrics, GET /getFabricByName/{name}.

    Nullable columns come back as None. FM also echoes the stored UFM
    password as `ufmPasswordEncrypted`; treat it as a credential.
    """

    id: int
    name: str
    type: str
    status: str
    description: str
    orchestrationStatus: str
    validateOnlyError: Optional[str]
    numOfSus: Optional[int]
    maxNumOfSus: Optional[int]
    dedicated: Optional[bool]
    hybrid: Optional[bool]
    isDPUFabric: Optional[bool]
    isEvpnMhFabric: Optional[bool]
    startingSubnetGpu: Optional[int]
    startingSubnetCpu: Optional[str]
    startingSubnetTenants: Optional[str]
    startingSubnetStorage: Optional[str]
    simulationId: Optional[int]
    intent: Optional[str]
    ewTenantAware: Optional[bool]
    storageTenantAware: Optional[bool]
    isOnesControlled: Optional[bool]
    suHostCnt: Optional[str]
    isVxlanFabric: Optional[bool]
    nodeType: Optional[str]
    deploymentType: Optional[str]
    spineEvpnConfigured: Optional[bool]
    isimported: bool
    gpuScaleMode: Optional[str]
    cnpq: str
    ufmUrl: Optional[str]
    ufmUsername: Optional[str]
    ufmPasswordEncrypted: Optional[str]
    ufmPasswordConfigured: bool
    borderLeafGatewayMode: Optional[bool]
    gatewayWriterMode: Optional[str]
    ewConfigManager: str
    nicoEnabled: bool
    nsSwitchNosType: Optional[str]
    ewSwitchNosType: Optional[str]
    createdAt: Any
    updatedAt: Any


class FabricSim(TypedDict, total=False):
    """Models/Fabricsims.java — GET /getAllFabricSims, GET /getFabricSimByName/{name}."""

    id: int
    fabricName: str
    simulationId: str
    username: str
    token: str
    orgUuid: str
    status: str
    uiLink: str
    createdAt: Any
    updatedAt: Any


class TopologyLinkCheck(TypedDict, total=False):
    """dto/TopologyCheckResult.LinkCheckResult.

    `status` is PASS, FAIL, SKIPPED or VALIDATION_ERROR; a VALIDATION_ERROR
    entry carries only `message`.
    """

    device: Optional[str]
    localInterface: Optional[str]
    remoteDevice: Optional[str]
    remoteInterface: Optional[str]
    observedRemoteDevice: Optional[str]
    observedRemoteInterface: Optional[str]
    status: str
    message: Optional[str]


class TopologyCheckResult(TypedDict, total=False):
    """POST /fabrics/{fabricName}/checkTopology (200)."""

    success: bool
    valid: bool
    links: List[TopologyLinkCheck]
    validationError: str


class NetOpsDeviceOutcome(TypedDict, total=False):
    """Helper/NetOpsResult.DeviceOutcome — one switch."""

    ipAddress: str
    nos: Optional[str]
    success: bool
    refused: bool
    message: str


class NetOpsResult(TypedDict, total=False):
    """Helper/NetOpsResult.java — `success` only when every switch succeeded."""

    success: bool
    message: str
    devices: List[NetOpsDeviceOutcome]


def fabric_settings_body(settings: Dict[str, Any]) -> Dict[str, Any]:
    """Build an addFabricData / editFabricData body from keyword arguments.

    None values are dropped (on an edit FM keeps the stored value), and
    `ufmPassword` is sent under FM's field name `ufmPasswordEncrypted` —
    FM takes and stores the password as given despite the name.
    """
    body: Dict[str, Any] = {}
    for key, value in settings.items():
        if value is None:
            continue
        body["ufmPasswordEncrypted" if key == "ufmPassword" else key] = value
    return body
