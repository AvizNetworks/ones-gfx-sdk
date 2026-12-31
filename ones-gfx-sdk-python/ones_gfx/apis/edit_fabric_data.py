"""
PATCH /fabrics/{fabricName}/editFabricData  ->  /api/fm/fabrics/{fabricName}/editFabricData

Partially update a fabric: only the arguments given are changed. Returns
FM's message ("Fabric updated successfully"); 404 "Fabric not found". FM
refuses some changes depending on the fabric (licence, EVPN-MH once
deployed, 802.1X, gateway mode, NVCM / NICo ownership) with 400 / 409.

Enum-valued fields: `orchestrationStatus` (NOT_STARTED, IN_PROGRESS,
CONFIG_FAILED, CONFIG_SUCCESS, VERIFICATION_FAILED, VERIFICATION_SUCCESS,
VALIDATE_ONLY_FAILED, VALIDATE_ONLY_SUCCESS), `deploymentType` (DEFAULT,
BROWNFIELD, PARTIAL_CONFIG, ALREADY_DEPLOYED), `gpuScaleMode` (SCALE_OUT_ETH,
SCALE_OUT_IB, SCALE_OUT_SCALE_UP_ETH, SCALE_OUT_SCALE_UP_IB, SCALE_NONE),
`gatewayWriterMode` (EXTERNAL, ONES), `ewConfigManager` (ONES, NVCM) and the
lower-case NOS names for `nsSwitchNosType` / `ewSwitchNosType` (sonic,
cumulus, eos, ...). `ufmPassword` is sent as FM's `ufmPasswordEncrypted`.
`cnpq` is how a fabric's congestion-notification profile is set: FM has no
dedicated CNPQ route.
"""
from __future__ import annotations

from ..client import Client
from ._fabric_types import fabric_settings_body


def edit_fabric_data(
    client: Client,
    fabricName: str,
    *,
    type: str | None = None,
    description: str | None = None,
    status: str | None = None,
    orchestrationStatus: str | None = None,
    numOfSus: int | None = None,
    maxNumOfSus: int | None = None,
    dedicated: bool | None = None,
    hybrid: bool | None = None,
    isDPUFabric: bool | None = None,
    isEvpnMhFabric: bool | None = None,
    startingSubnetGpu: int | None = None,
    startingSubnetCpu: str | None = None,
    startingSubnetTenants: str | None = None,
    startingSubnetStorage: str | None = None,
    simulationId: int | None = None,
    intent: str | None = None,
    ewTenantAware: bool | None = None,
    storageTenantAware: bool | None = None,
    isOnesControlled: bool | None = None,
    suHostCnt: str | None = None,
    isVxlanFabric: bool | None = None,
    nodeType: str | None = None,
    deploymentType: str | None = None,
    gpuScaleMode: str | None = None,
    cnpq: str | None = None,
    ufmUrl: str | None = None,
    ufmUsername: str | None = None,
    ufmPassword: str | None = None,
    borderLeafGatewayMode: bool | None = None,
    gatewayWriterMode: str | None = None,
    ewConfigManager: str | None = None,
    nicoEnabled: bool | None = None,
    nsSwitchNosType: str | None = None,
    ewSwitchNosType: str | None = None,
) -> str:
    body = fabric_settings_body({
        "type": type,
        "description": description,
        "status": status,
        "orchestrationStatus": orchestrationStatus,
        "numOfSus": numOfSus,
        "maxNumOfSus": maxNumOfSus,
        "dedicated": dedicated,
        "hybrid": hybrid,
        "isDPUFabric": isDPUFabric,
        "isEvpnMhFabric": isEvpnMhFabric,
        "startingSubnetGpu": startingSubnetGpu,
        "startingSubnetCpu": startingSubnetCpu,
        "startingSubnetTenants": startingSubnetTenants,
        "startingSubnetStorage": startingSubnetStorage,
        "simulationId": simulationId,
        "intent": intent,
        "ewTenantAware": ewTenantAware,
        "storageTenantAware": storageTenantAware,
        "isOnesControlled": isOnesControlled,
        "suHostCnt": suHostCnt,
        "isVxlanFabric": isVxlanFabric,
        "nodeType": nodeType,
        "deploymentType": deploymentType,
        "gpuScaleMode": gpuScaleMode,
        "cnpq": cnpq,
        "ufmUrl": ufmUrl,
        "ufmUsername": ufmUsername,
        "ufmPassword": ufmPassword,
        "borderLeafGatewayMode": borderLeafGatewayMode,
        "gatewayWriterMode": gatewayWriterMode,
        "ewConfigManager": ewConfigManager,
        "nicoEnabled": nicoEnabled,
        "nsSwitchNosType": nsSwitchNosType,
        "ewSwitchNosType": ewSwitchNosType,
    })
    return client.call_api("PATCH", f"fabrics/{fabricName}/editFabricData", json_body=body)
