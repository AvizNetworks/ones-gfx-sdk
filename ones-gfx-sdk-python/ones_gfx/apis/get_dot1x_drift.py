"""
GET /fabrics/{fabricName}/dot1x/config/drift  ->  FM direct (the gateway does not proxy it)

Read every east-west leaf and report how each compares with the 802.1X
configuration (GFX-7139).
"""
from __future__ import annotations

from typing import Any

from ..client import Client
from ._dot1x import config_path


def get_dot1x_drift(client: Client, fabricName: str) -> dict[str, Any]:
    """Drift of `fabricName`'s leaves.

    Returns `{"leaves": [...]}`; each leaf has `hostname`, `state` (`in_sync`,
    `drifted` or `unreachable`) and, when relevant, `differences` and
    `message`.
    """
    return client.call_api("GET", f"{config_path(fabricName)}/drift")
