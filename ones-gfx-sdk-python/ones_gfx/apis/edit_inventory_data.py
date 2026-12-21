"""
PATCH /fabrics/{fabricName}/editInventoryData  ->  /api/fm/fabrics/{fabricName}/editInventoryData

REPLACE the whole inventory of a fabric. Despite the PATCH verb this is not a
partial update: FM deletes every inventory row of the fabric and inserts
`records`, so a device left out is removed. Send the full list, e.g. the
result of `get_fabric_inventory`, modified.

A record with no password keeps the password stored for its hostname, so a
list read back from FM can be sent as is. Records without `fabricName` are
sent with it filled in; one naming another fabric raises ValueError.
"""
from __future__ import annotations

from ..client import Client
from ._inventory_types import InventoryRecord, require_records


def edit_inventory_data(client: Client, fabricName: str, records: list[InventoryRecord]) -> str:
    if not fabricName or not fabricName.strip():
        raise ValueError("fabricName is required.")
    require_records(records, fabricName)
    body = [{**rec, "fabricName": rec.get("fabricName") or fabricName} for rec in records]
    return client.call_api("PATCH", f"fabrics/{fabricName}/editInventoryData", json_body=body)
