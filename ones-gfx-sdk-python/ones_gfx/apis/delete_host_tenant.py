"""
DELETE /delHostTenantData/{fabricName}/{tenantName}  ->  /api/fm/delHostTenantData/{fabricName}/{tenantName}

Delete a host-based (HBN) tenant. Returns FM's confirmation text; HTTP 409
while hosts are still allocated to it, HTTP 404 when it does not exist.
"""
from __future__ import annotations

from ..client import Client


def delete_host_tenant(client: Client, fabricName: str, tenantName: str) -> str:
    path = f"delHostTenantData/{fabricName}/{tenantName}"
    return client.call_api("DELETE", path)
