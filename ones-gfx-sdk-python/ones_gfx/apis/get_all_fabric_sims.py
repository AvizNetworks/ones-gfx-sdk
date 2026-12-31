"""
GET /getAllFabricSims  ->  /api/fm/getAllFabricSims

Every fabric simulation record. FM returns each record's `token` as stored.
"""
from __future__ import annotations

from ..client import Client
from ._fabric_types import FabricSim


def get_all_fabric_sims(client: Client) -> list[FabricSim]:
    return client.call_api("GET", "getAllFabricSims")
