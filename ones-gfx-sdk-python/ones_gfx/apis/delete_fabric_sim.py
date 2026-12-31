"""
DELETE /delFabricSim/{name}  ->  /api/fm/delFabricSim/{name}

Delete the simulation of fabric `name`. Returns FM's message
("Fabric simulation deleted successfully").
"""
from __future__ import annotations

from ..client import Client


def delete_fabric_sim(client: Client, name: str) -> str:
    return client.call_api("DELETE", f"delFabricSim/{name}")
