"""
PUT /fabrics/{fabricName}/nico/servers  ->  /api/fm/fabrics/{fabricName}/nico/servers

Map several ONES servers to their NICo machines at once, all or none: the
first refused entry rolls back the others.

Each entry is `{"serverName": ..., "machineId" | "serial" | "bmcMac": ...}`;
in `EXTERNAL` mode only `machineId` works. Returns the saved rows (see
`list_nico_servers`). 400 when a machine matches nothing, is already mapped to
another server, or a server is listed twice; 409 when a server holds a NICo
instance.
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def map_nico_servers(client: Client, fabricName: str, *, servers: list[dict[str, Any]]) -> list[dict[str, Any]]:
    """Map every server in `servers` on `fabricName`."""
    return client.call_api("PUT", f"fabrics/{fabricName}/nico/servers", json_body=list(servers))
