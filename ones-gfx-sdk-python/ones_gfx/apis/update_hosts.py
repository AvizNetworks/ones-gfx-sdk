"""
POST /updateHosts  ->  /api/fm/updateHosts

Add hosts to, or remove them from, a host-based (HBN) tenant and push the
multi-tenancy configuration to the hosts' leaves and spines.

Synchronous. FM returns a bare boolean: ``False`` means nothing was applied
and the reason is only in FM's log/audit trail. On fabrics whose E-W leaves
NVCM manages, FM refuses ``ADD``; removal is never refused.
"""
from __future__ import annotations

from typing import Any, Literal

from ..client import Client

#: Helper/Enums.java HostAction
HostAction = Literal["ADD", "DELETE"]


def update_hosts(client: Client, fabricName: str, tenantName: str, *, hostAction: HostAction, hostnames: list[str]) -> bool:
    body: dict[str, Any] = {
        "hostnames": hostnames,
        "hostAction": hostAction,
        "tenantName": tenantName,
        "fabricName": fabricName,
    }
    return client.call_api("POST", "updateHosts", json_body=body)
