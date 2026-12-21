"""
GET /getFabricByName/{name}  ->  /api/fm/getFabricByName/{name}

One fabric record. FM answers 404 with an empty body when there is no fabric
of that name; that surfaces as `requests.HTTPError`.
"""
from __future__ import annotations

from ..client import Client
from ._fabric_types import Fabric


def get_fabric_by_name(client: Client, name: str) -> Fabric:
    return client.call_api("GET", f"getFabricByName/{name}")
