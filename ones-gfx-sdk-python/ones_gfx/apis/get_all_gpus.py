"""
GET /getAllGpusList/{fabricName}  ->  /api/fm/getAllGpusList/{fabricName}

Every GPU port row of a fabric.
"""
from __future__ import annotations

from typing import TypedDict

from ..client import Client


class GpuItem(TypedDict, total=False):
    """Models/Gpus.java JSON. ``config_status`` is FM's string status ("0".."5")."""

    id: int
    gpuPort: str
    gpuHostname: str
    gpuStatus: str
    gpuLeafInt: str
    bf3Port: str  # RTX Pro converged leaf only
    bf3LeafInt: str  # RTX Pro converged leaf only
    suId: int
    leafHostname: str
    leafIpAddress: str
    tenantName: str
    fabricName: str
    config_status: str
    lastConfiguredTenant: str
    isAnyTenantInDeletingState: bool
    createdAt: str
    updatedAt: str


def get_all_gpus(client: Client, fabricName: str) -> list[GpuItem]:
    path = f"getAllGpusList/{fabricName}"
    return client.call_api("GET", path)
