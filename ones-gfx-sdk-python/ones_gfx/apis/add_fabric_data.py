"""
POST /addFabricData  ->  /api/fm/addFabricData

Create a fabric record (Models/Fabrics.java). Returns FM's message
("Fabric Added"). A name already in use is 409 FABRIC_ALREADY_EXISTS; FM
also checks licence tier, EVPN-MH, NVCM and NICo rules (400 / 403 / 409).
FM stores cnpq "ucq6" when none is given.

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

from typing import Any

from ..client import Client
from ._fabric_types import fabric_settings_body


def add_fabric_data(
    client: Client,
    *,
    name: str,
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
    spineEvpnConfigured: bool | None = None,
    isimported: bool | None = None,
) -> str:
    body: dict[str, Any] = {"name": name}
    body.update(
        fabric_settings_body({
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
            "spineEvpnConfigured": spineEvpnConfigured,
            "isimported": isimported,
        })
    )
    return client.call_api("POST", "addFabricData", json_body=body)
