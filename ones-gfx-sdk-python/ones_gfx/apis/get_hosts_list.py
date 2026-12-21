"""
GET /getHostsList/{fabricName}  ->  /api/fm/getHostsList/{fabricName}

The compute hosts FM tracks on a fabric (Models/Hosts.java), with the tenant
each is configured into.
"""
from __future__ import annotations

from typing import Any, TypedDict

from ..client import Client


class FabricHost(TypedDict, total=False):
    """Models/Hosts.java"""

    id: int
    hostname: str
    hostStatus: str
    tenantName: str
    fabricName: str
    config_status: str
    createdAt: Any
    updatedAt: Any


def get_hosts_list(client: Client, fabricName: str) -> list[FabricHost]:
    return client.call_api("GET", f"getHostsList/{fabricName}") or []
