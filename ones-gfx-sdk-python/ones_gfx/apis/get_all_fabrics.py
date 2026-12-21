"""
GET /getAllFabrics  ->  /api/fm/getAllFabrics

Every fabric record (Models/Fabrics.java). GET /fabrics (get_fabrics) returns
the smaller FabricDto projection instead.
"""
from __future__ import annotations

from ..client import Client
from ._fabric_types import Fabric


def get_all_fabrics(client: Client) -> list[Fabric]:
    return client.call_api("GET", "getAllFabrics")
