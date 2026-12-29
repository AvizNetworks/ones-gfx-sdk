"""
PATCH /fabrics/{fabricName}/dot1x/config  ->  FM direct (the gateway does not proxy it)

Change some fields of the fabric's 802.1X configuration and push the result
to every east-west leaf (GFX-7139).

`version` (If-Match) is required: FM answers 428 `PRECONDITION_REQUIRED`
without it and 412 `PRECONDITION_FAILED` when it is stale.
"""
from __future__ import annotations

from typing import Any

from .._types import OperationAccepted
from ..client import Client
from ._dot1x import config_path, webhook_fields, write_headers


def patch_dot1x_config(
    client: Client,
    fabricName: str,
    *,
    version: int | None = None,
    anyVersion: bool = False,
    radiusServer: dict[str, Any] | None = None,
    reauthenticationInterval: int | None = None,
    reauthTimeoutIgnore: bool | None = None,
    txIdentityRequest: dict[str, Any] | None = None,
    preAuthLldp: str | None = None,
    onFailure: str | None = None,
    acknowledgeDisruption: bool = False,
    dryRun: bool = False,
    prefer: str | None = None,
    enableWebhook: bool | None = None,
    webhookUrl: str | None = None,
    webhookEvents: list[str] | None = None,
) -> dict[str, Any] | OperationAccepted:
    """Change the given fields of `fabricName`'s 802.1X configuration.

    Only the fields that are not `None` are sent; `radiusServer` and
    `txIdentityRequest` may carry only the keys that change. Changing
    `radiusServer.address` needs `sharedSecret` too. The other arguments are
    as for :func:`put_dot1x_config`.
    """
    body: dict[str, Any] = {}
    if radiusServer is not None:
        body["radiusServer"] = radiusServer
    if reauthenticationInterval is not None:
        body["reauthenticationInterval"] = reauthenticationInterval
    if reauthTimeoutIgnore is not None:
        body["reauthTimeoutIgnore"] = reauthTimeoutIgnore
    if txIdentityRequest is not None:
        body["txIdentityRequest"] = txIdentityRequest
    if preAuthLldp is not None:
        body["preAuthLldp"] = preAuthLldp
    if onFailure is not None:
        body["onFailure"] = onFailure
    webhook_fields(body, enableWebhook, webhookUrl, webhookEvents)
    params: dict[str, Any] = {}
    if acknowledgeDisruption:
        params["acknowledgeDisruption"] = "true"
    if dryRun:
        params["dry_run"] = "true"
    headers = write_headers(version=version, anyVersion=anyVersion, prefer=prefer)
    return client.call_api("PATCH", config_path(fabricName), params=params or None, json_body=body, extra_headers=headers)
