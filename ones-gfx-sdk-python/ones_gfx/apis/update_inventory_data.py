"""
POST /updateInventoryData  ->  /api/fm/updateInventoryData

Change the address, credentials or configure flag of devices already in the
inventory, found by `fabricName` + `hostname`.

`ipAddress`, `username` and `password` are required unless `configure` is
"no": FM rejects a blank password here instead of keeping the stored one. A
device FM cannot find is skipped silently, so the reply is "Inventory
updated" either way.
"""
from __future__ import annotations

from ..client import Client
from ._inventory_types import EXECUTE_CONFIG_NO, InventoryUpdate


def update_inventory_data(client: Client, updates: list[InventoryUpdate]) -> str:
    if not updates:
        raise ValueError("updates must list at least one inventory update.")
    for i, u in enumerate(updates):
        needed = ["fabricName", "hostname"]
        if str(u.get("configure") or "").strip().lower() != EXECUTE_CONFIG_NO:
            needed += ["ipAddress", "username", "password"]
        for field in needed:
            if not str(u.get(field) or "").strip():
                raise ValueError(f"updates[{i}].{field} is required.")
    return client.call_api("POST", "updateInventoryData", json_body=list(updates))
