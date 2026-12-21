"""
POST /addHostTenantData  ->  /api/fm/addHostTenantData

Create a host-based (HBN) tenant. FM assigns the VNI and starts it with no
hosts. Returns FM's confirmation text ("Tenant created successfully.");
a duplicate name is HTTP 409, a malformed name HTTP 400.
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def add_host_tenant(client: Client, fabricName: str, tenantName: str, *, description: str | None = None) -> str:
    body: dict[str, Any] = {"name": tenantName, "fabricName": fabricName}
    if description is not None:
        body["description"] = description
    return client.call_api("POST", "addHostTenantData", json_body=body)
