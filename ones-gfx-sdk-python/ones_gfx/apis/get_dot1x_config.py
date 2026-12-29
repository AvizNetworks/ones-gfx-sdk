"""
GET /fabrics/{fabricName}/dot1x/config  ->  FM direct (the gateway does not proxy it)

The fabric's 802.1X configuration (GFX-7139).

Returns `radiusServer` (`address`, `sharedSecretSet`, `authPort`, `acctPort`,
`vrf`; never the secret itself), `reauthenticationInterval`,
`reauthTimeoutIgnore`, `txIdentityRequest` (`enabled`, `delay`, `interval`),
`preAuthLldp`, `version` (pass it as `version=` to the next write), `status`
(`state`, `leavesTotal`, `leavesApplied`, `lastJobId`, `lastAppliedAt`),
`tenantCount` and `dynamicTenantCount`.

A fabric without a configuration answers 404 `DOT1X_NOT_CONFIGURED`; an
unknown fabric answers 404 `NOT_FOUND`.
"""
from __future__ import annotations

from typing import Any

from ..client import Client
from ._dot1x import config_path


def get_dot1x_config(client: Client, fabricName: str) -> dict[str, Any]:
    """The 802.1X configuration of `fabricName`."""
    return client.call_api("GET", config_path(fabricName))
