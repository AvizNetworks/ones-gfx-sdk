"""
GET /getIntentDerivationLogs?device=  ->  /api/fm/getIntentDerivationLogs

For the device whose management IP is `device`: the config FM pushed
(`orchestrated_config`) and, for leaf and ToR devices, how it was derived
(`derieved_config` - FM's spelling). An unknown device gives an empty list.
"""
from __future__ import annotations

from typing import TypedDict

from ..client import Client


class IntentDerivationLog(TypedDict, total=False):
    ip: str
    orchestrated_config: str
    derieved_config: str


def get_intent_derivation_logs(client: Client, device: str) -> list[IntentDerivationLog]:
    if not device or not device.strip():
        raise ValueError("device is required.")
    return client.call_api("GET", "getIntentDerivationLogs", params={"device": device}) or []
