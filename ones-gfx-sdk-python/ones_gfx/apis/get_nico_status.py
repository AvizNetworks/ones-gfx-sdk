"""
GET /fabrics/{fabricName}/nico/status  ->  /api/fm/fabrics/{fabricName}/nico/status

NICo Mode A (`EXTERNAL`) status of the fabric, from what ONES recorded; the
switches are not queried.

Returns `{"fabric", "mode", "tenants", "servers": {"mapped", "allocated",
"free"}, "warnings"}`. Each tenant carries `tenant`, `state`, `prefixes`,
once bound `vpcId`, `vpcName`, `vrf`, `l3Vni`, `routeTarget`, `generation`,
and `borderSynced`, `servers` (`[{"server", "machineId", "nicoInstanceId",
"generation"}]`), `peerings` and `warnings`. 404 for an unknown fabric; 409
`NICO_MODE_MISMATCH` unless the fabric is in `EXTERNAL` mode.
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def get_nico_status(client: Client, fabricName: str) -> dict[str, Any]:
    """Mode A NICo status of `fabricName`."""
    return client.call_api("GET", f"fabrics/{fabricName}/nico/status")
