"""
GET /getDevicesByLayer?layer=  ->  /api/fm/getDevicesByLayer

The management IP of every orchestrated device in one layer - spine, leaf,
tor or host - across ALL fabrics: FM does not filter this by fabric.
"""
from __future__ import annotations

from ..client import Client
from ._inventory_types import DEVICE_LAYERS, DeviceLayer


def get_devices_by_layer(client: Client, layer: DeviceLayer) -> list[str]:
    value = str(layer or "").strip().lower()
    if value not in DEVICE_LAYERS:
        raise ValueError(f"layer {layer!r} is not valid: want one of {', '.join(DEVICE_LAYERS)}.")
    return client.call_api("GET", "getDevicesByLayer", params={"layer": value}) or []
