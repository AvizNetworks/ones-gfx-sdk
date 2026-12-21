"""
GET /fabrics/{fabricName}/nico/servers  ->  /api/fm/fabrics/{fabricName}/nico/servers

Every ONES server FM has mapped to a NICo machine, from FM's own records.

Each row: `id`, `fabricName`, `serverName`, `machineId`, and while allocated
`tenantName`, `instanceId`, `interfaceIps` (a JSON string such as
`'{"pf": "10.0.0.2", "vf0": "10.0.0.3"}'`) and `generation`; plus `message`
and `updatedAt`.
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def list_nico_servers(client: Client, fabricName: str) -> list[dict[str, Any]]:
    """Server-to-NICo-machine rows of `fabricName`."""
    return client.call_api("GET", f"fabrics/{fabricName}/nico/servers")
