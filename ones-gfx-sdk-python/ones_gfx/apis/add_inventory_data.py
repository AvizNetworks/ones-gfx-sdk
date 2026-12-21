"""
POST /addInventoryData  ->  /api/fm/addInventoryData

Insert device inventory records. Each needs `fabricName` and `hostname`; FM
checks the RA licence of the first record's fabric (403 when missing).

Returns FM's confirmation text, "Inventory Added". The records carry device
passwords: do not log them (see `_inventory_types.redact`).
"""
from __future__ import annotations

from ..client import Client
from ._inventory_types import InventoryRecord, require_records


def add_inventory_data(client: Client, records: list[InventoryRecord]) -> str:
    require_records(records)
    return client.call_api("POST", "addInventoryData", json_body=list(records))
