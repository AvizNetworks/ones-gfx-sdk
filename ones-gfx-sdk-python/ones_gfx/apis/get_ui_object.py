"""
GET /getUIObject?name=  ->  /api/fm/getUIObject

The orchestrated intent called `name` (Models/Intent.java), or the most
recently orchestrated one when `name` is None. 404 when there is none.

The object includes `devices[].devicefacts`, which carries each device's
stored credentials: do not log it.
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def get_ui_object(client: Client, *, name: str | None = None) -> dict[str, Any]:
    params = None
    if name is not None:
        if not name.strip():
            raise ValueError("name must not be blank; pass None for the latest intent.")
        params = {"name": name}
    return client.call_api("GET", "getUIObject", params=params)
