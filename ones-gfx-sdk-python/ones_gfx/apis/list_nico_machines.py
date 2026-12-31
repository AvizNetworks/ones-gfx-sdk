"""
GET /fabrics/{fabricName}/nico/machines  ->  FM direct (the gateway does not proxy this route)

The NICo machines of the fabric's site, read from NICo, each joined with its
expected-machine identity and the ONES server it is mapped to.

Each entry: `machineId`, `status`, `free`, `hasDpu`, `serial`, `bmcMac`,
`name`, `nicoHostname`, `tenantId`, `mappedServer` (null when unmapped).
409 `NICO_MODE_MISMATCH` in `EXTERNAL` mode; 502 when NICo is not enabled for
the fabric or cannot be reached.
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def list_nico_machines(client: Client, fabricName: str) -> list[dict[str, Any]]:
    """NICo machines of `fabricName`'s site."""
    return client.call_api("GET", f"fabrics/{fabricName}/nico/machines")
