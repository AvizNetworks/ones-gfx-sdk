"""
GET /getAllInventory  ->  /api/fm/getAllInventory

Every device inventory record on every fabric. Passwords are never returned.
"""
from __future__ import annotations

from ..client import Client
from ._inventory_types import InventoryRecord


def get_all_inventory(client: Client) -> list[InventoryRecord]:
    return client.call_api("GET", "getAllInventory") or []
