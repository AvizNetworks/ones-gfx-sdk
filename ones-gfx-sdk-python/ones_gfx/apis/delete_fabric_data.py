"""
DELETE /delFabricData/{name}  ->  /api/fm/delFabricData/{name}

Delete a fabric record and everything FM keeps for it. Returns FM's message
("Fabric deleted successfully"). FM refuses (409) a fabric whose managed
gateway it cannot decommission.
"""
from __future__ import annotations

from ..client import Client


def delete_fabric_data(client: Client, name: str) -> str:
    return client.call_api("DELETE", f"delFabricData/{name}")
