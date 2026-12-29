"""
DELETE /fabrics/{fabricName}/dot1x/config  ->  FM direct (the gateway does not proxy it)

Remove 802.1X from every east-west leaf, then the stored configuration
(GFX-7139).

`version` (If-Match) is required. FM refuses with 409
`DYNAMIC_TENANTS_EXIST` while any tenant is dynamic.
"""
from __future__ import annotations

from typing import Any

from .._types import OperationAccepted
from ..client import Client
from ._dot1x import config_path, webhook_fields, write_headers


def delete_dot1x_config(
    client: Client,
    fabricName: str,
    *,
    version: int | None = None,
    anyVersion: bool = False,
    onFailure: str | None = None,
    prefer: str | None = None,
    enableWebhook: bool | None = None,
    webhookUrl: str | None = None,
    webhookEvents: list[str] | None = None,
) -> dict[str, Any] | OperationAccepted:
    """Delete the 802.1X configuration of `fabricName`.

    Returns `{"config": None, "job"}`; with `prefer="respond-async"` FM answers
    202 at once with `operationId`.
    """
    body: dict[str, Any] = {}
    if onFailure is not None:
        body["onFailure"] = onFailure
    webhook_fields(body, enableWebhook, webhookUrl, webhookEvents)
    headers = write_headers(version=version, anyVersion=anyVersion, prefer=prefer)
    return client.call_api("DELETE", config_path(fabricName), json_body=body or None, extra_headers=headers)
