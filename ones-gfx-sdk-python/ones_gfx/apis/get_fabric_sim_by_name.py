"""
GET /getFabricSimByName/{name}  ->  /api/fm/getFabricSimByName/{name}

The simulation of fabric `name`; 404 (empty body) when it has none.
"""
from __future__ import annotations

from ..client import Client
from ._fabric_types import FabricSim


def get_fabric_sim_by_name(client: Client, name: str) -> FabricSim:
    return client.call_api("GET", f"getFabricSimByName/{name}")
