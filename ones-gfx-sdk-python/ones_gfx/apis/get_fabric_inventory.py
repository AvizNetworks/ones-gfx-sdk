"""
GET /getInventoryByFabricName/{name}  ->  /api/fm/getInventoryByFabricName/{name}

The device inventory records of one fabric; an unknown fabric gives an empty
list. Passwords are never returned.
"""
from __future__ import annotations

from ..client import Client
from ._inventory_types import InventoryRecord


def get_fabric_inventory(client: Client, fabricName: str) -> list[InventoryRecord]:
    return client.call_api("GET", f"getInventoryByFabricName/{fabricName}") or []
