"""
PUT /fabrics/{fabricName}/nico/servers/{serverName}  ->  /api/fm/fabrics/{fabricName}/nico/servers/{serverName}

Record which NICo machine a ONES server is, by `machineId`, chassis `serial`
or `bmcMac` (at least one). In `EXTERNAL` mode only `machineId` works:
matching the others needs NICo's machine list, which only the orchestrator
reads.

Returns the saved row (see `list_nico_servers`). 400 when nothing matches or
the machine is mapped to another server; 409 when the server holds a NICo
instance (deallocate it first).
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def map_nico_server(
    client: Client,
    fabricName: str,
    serverName: str,
    *,
    machineId: str | None = None,
    serial: str | None = None,
    bmcMac: str | None = None,
) -> dict[str, Any]:
    """Map `serverName` on `fabricName` to a NICo machine."""
    body: dict[str, Any] = {}
    if machineId is not None:
        body["machineId"] = machineId
    if serial is not None:
        body["serial"] = serial
    if bmcMac is not None:
        body["bmcMac"] = bmcMac
    return client.call_api("PUT", f"fabrics/{fabricName}/nico/servers/{serverName}", json_body=body)
