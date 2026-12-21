"""
GET /fm-Inventory  ->  /api/fm/fm-Inventory

Every orchestrated device FM manages, with its layer and fabric
(Helper/DeviceInventory.java). FM answers an empty list, not an error, when
its own lookup fails.
"""
from __future__ import annotations

from typing import TypedDict

from ..client import Client


class DeviceInventorySummary(TypedDict, total=False):
    """Helper/DeviceInventory.java"""

    ipAddress: str
    hostname: str
    layer: str
    fabricName: str


def get_fm_inventory(client: Client) -> list[DeviceInventorySummary]:
    return client.call_api("GET", "fm-Inventory") or []
