"""
GET /getHostTenantsList/{fabricName}  ->  /api/fm/getHostTenantsList/{fabricName}

Host-based (HBN) tenants of a fabric.
"""
from __future__ import annotations

from typing import TypedDict

from ..client import Client


class HostTenantItem(TypedDict, total=False):
    """Models/Hosttenants.java JSON. ``vniId`` is assigned by FM (4000 + id)."""

    id: int
    description: str
    name: str
    hostsAllocated: int
    vniId: int
    fabricName: str
    config_status: str
    createdAt: str
    updatedAt: str


def list_host_tenants(client: Client, fabricName: str) -> list[HostTenantItem]:
    path = f"getHostTenantsList/{fabricName}"
    return client.call_api("GET", path)
