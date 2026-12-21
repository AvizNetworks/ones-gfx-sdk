"""
GET /getLastOrchestratedIntentName  ->  /api/fm/getLastOrchestratedIntentName

The name of the most recently orchestrated intent, as text. 404 when nothing
has been orchestrated.
"""
from __future__ import annotations

from ..client import Client


def get_last_orchestrated_intent_name(client: Client) -> str:
    result = client.call_api("GET", "getLastOrchestratedIntentName")
    return "" if result is None else str(result)
