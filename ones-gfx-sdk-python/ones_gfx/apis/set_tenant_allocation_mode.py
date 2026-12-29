"""
PATCH /fabrics/{fabricName}/tenants/{tenantName}/allocation-mode  ->  FM direct (the gateway does not proxy it)

Switch a tenant between "static" (servers allocated through the API) and
"dynamic" (servers join by authenticating with 802.1X) (GFX-7139).

Allowed only while no server is allocated to the tenant (409
`TENANT_HAS_ALLOCATED_SERVERS` otherwise). "dynamic" needs the fabric's
802.1X configuration (409 `DOT1X_NOT_CONFIGURED`).
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def set_tenant_allocation_mode(client: Client, fabricName: str, tenantName: str, *, allocationMode: str) -> dict[str, Any]:
    """Set `tenantName`'s allocation mode.

    Returns `{"fabricName", "tenantName", "allocationMode"}`.
    """
    path = f"fabrics/{fabricName}/tenants/{tenantName}/allocation-mode"
    return client.call_api("PATCH", path, json_body={"allocationMode": allocationMode})
