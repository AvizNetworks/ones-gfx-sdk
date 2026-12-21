"""
POST /uploadUIObject  ->  /api/fm/uploadUIObject

Store an intent in the UI's JSON form (Models/Intent.java) and start
orchestrating it. `intent` must have a `name`; each entry of `devices` needs a
`devicefacts` object with an `ipAddress` (and the device credentials).
An object read with `get_ui_object` can be modified and sent back.

Returns "Object stored successfully". FM answers 403 when the fabric's RA
licence or a device licence is missing.
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def upload_ui_object(client: Client, intent: dict[str, Any]) -> str:
    if not str(intent.get("name") or "").strip():
        raise ValueError("intent['name'] is required.")
    result = client.call_api("POST", "uploadUIObject", json_body=intent)
    return "" if result is None else str(result)
