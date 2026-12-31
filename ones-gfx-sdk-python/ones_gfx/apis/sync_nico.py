"""
POST /fabrics/{fabricName}/nico/sync  ->  /api/fm/fabrics/{fabricName}/nico/sync

NICo Mode A: compare the orchestrator's full snapshot with what ONES recorded
and return the calls that reconcile them, in order.

Always a dry run. FM supports only `dryRun=true` (`dryRun=false` answers 422
`NICO_NOT_SUPPORTED`), so ONES changes nothing and the orchestrator sends the
planned calls itself. No `dryRun` parameter is sent: FM defaults it to true,
and the gateway forwards a query string twice, which would turn `dryRun=true`
into the unparseable `true,true`.

The snapshot has three optional lists, and **None differs from []**: a list
left as None is not compared, while an empty list is, so `tenants=[]` plans
the deletion of every Mode A tenant and `peerings=[]` of every Mode A peering.
`servers` only ever maps the servers listed.

* `tenants`: `[{"name", "nico": {"vpcId", "vpcName", "virt", "internal",
  "l3Vni", "routeTarget", "prefixes", "generation"}, "servers":
  [{"serverName", "nicoInstanceId"}]}]`
* `peerings`: `[{"name", "vpcname", "peervpcname", "nicoPeeringId"}]`
* `servers`: `[{"serverName", "machineId"}]`

Returns `{"dryRun": True, "inSync", "plan": [{"step", "method", "path",
"body", "reason"}], "conflicts": [str]}`. 404 for an unknown fabric; 409
`NICO_MODE_MISMATCH` unless the fabric is in `EXTERNAL` mode.
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def sync_nico(
    client: Client,
    fabricName: str,
    *,
    tenants: list[dict[str, Any]] | None = None,
    peerings: list[dict[str, Any]] | None = None,
    servers: list[dict[str, Any]] | None = None,
) -> dict[str, Any]:
    """Plan the calls that bring `fabricName` in line with the snapshot."""
    # Only the lists given are sent: FM leaves an absent list out of the
    # comparison, and the body itself is required, so it is sent even empty.
    body: dict[str, Any] = {}
    if tenants is not None:
        body["tenants"] = tenants
    if peerings is not None:
        body["peerings"] = peerings
    if servers is not None:
        body["servers"] = servers
    return client.call_api(
        "POST",
        f"fabrics/{fabricName}/nico/sync",
        json_body=body,
    )
