"""
GET /getFabricDevices/{fabricName}  ->  /api/fm/getFabricDevices/{fabricName}

The management IP of every orchestrated device on a fabric.
"""
from __future__ import annotations

from ..client import Client


def get_fabric_devices(client: Client, fabricName: str) -> list[str]:
    return client.call_api("GET", f"getFabricDevices/{fabricName}") or []
