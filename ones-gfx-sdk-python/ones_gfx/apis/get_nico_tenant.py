"""
GET /fabrics/{fabricName}/nico/tenants/{tenantName}  ->  /api/fm/fabrics/{fabricName}/nico/tenants/{tenantName}

A tenant's NICo side.

Returns `{"mode", "tenant", "servers", "borderLeafIntent"}`: `mode` is the
fabric's NICo mode (null when NICo is not configured), `tenant` the NICo
objects ONES recorded (null when none), `servers` its server rows (see
`list_nico_servers`) and `borderLeafIntent` `{"vrf", "l3Vni", "routeTarget",
"note"}` once a route target is known. In `EXTERNAL` mode also `state`
(`RESERVED`, `BOUND` or `ACTIVE`), `borderSynced`, `peerings` (`[{"name",
"peerVpc", "nicoPeeringId"}]`) and `warnings`.
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def get_nico_tenant(client: Client, fabricName: str, tenantName: str) -> dict[str, Any]:
    """NICo view of `tenantName` on `fabricName`."""
    return client.call_api("GET", f"fabrics/{fabricName}/nico/tenants/{tenantName}")
