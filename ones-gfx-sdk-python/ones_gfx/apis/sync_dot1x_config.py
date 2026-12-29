"""
POST /fabrics/{fabricName}/dot1x/config/sync  ->  FM direct (the gateway does not proxy it)

Push the stored 802.1X configuration to every east-west leaf again,
repairing drift and covering leaves added since (GFX-7139).
"""
from __future__ import annotations

from typing import Any

from .._types import OperationAccepted
from ..client import Client
from ._dot1x import config_path, webhook_fields, write_headers


def sync_dot1x_config(
    client: Client,
    fabricName: str,
    *,
    onFailure: str | None = None,
    prefer: str | None = None,
    enableWebhook: bool | None = None,
    webhookUrl: str | None = None,
    webhookEvents: list[str] | None = None,
) -> dict[str, Any] | OperationAccepted:
    """Sync the 802.1X configuration of `fabricName` to its leaves.

    `onFailure` is "stop" (FM default) or "continue". Returns
    `{"config", "job"}`; with `prefer="respond-async"` FM answers 202 at once
    with `operationId`.
    """
    body: dict[str, Any] = {}
    if onFailure is not None:
        body["onFailure"] = onFailure
    webhook_fields(body, enableWebhook, webhookUrl, webhookEvents)
    headers = write_headers(prefer=prefer)
    return client.call_api("POST", f"{config_path(fabricName)}/sync", json_body=body or None, extra_headers=headers)
