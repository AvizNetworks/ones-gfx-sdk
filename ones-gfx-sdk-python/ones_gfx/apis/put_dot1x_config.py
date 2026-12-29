"""
PUT /fabrics/{fabricName}/dot1x/config  ->  FM direct (the gateway does not proxy it)

Create the fabric's 802.1X configuration, or replace it whole, and push it to
every east-west leaf (GFX-7139).

The fabric must be deployed, east-west tenant-aware and have Cumulus
east-west leaves; FM refuses otherwise (409 `FABRIC_NOT_DEPLOYED`,
`NO_EW_LEAVES`, ...). Replacing an existing configuration needs `version`
(If-Match): FM answers 428 `PRECONDITION_REQUIRED` without it and 412
`PRECONDITION_FAILED` when it is stale.
"""
from __future__ import annotations

from typing import Any

from .._types import OperationAccepted
from ..client import Client
from ._dot1x import config_path, webhook_fields, write_headers


def put_dot1x_config(
    client: Client,
    fabricName: str,
    *,
    radiusServer: dict[str, Any],
    reauthenticationInterval: int | None = None,
    reauthTimeoutIgnore: bool | None = None,
    txIdentityRequest: dict[str, Any] | None = None,
    preAuthLldp: str | None = None,
    onFailure: str | None = None,
    version: int | None = None,
    anyVersion: bool = False,
    acknowledgeDisruption: bool = False,
    dryRun: bool = False,
    prefer: str | None = None,
    idempotency_key: str | None = None,
    enableWebhook: bool | None = None,
    webhookUrl: str | None = None,
    webhookEvents: list[str] | None = None,
) -> dict[str, Any] | OperationAccepted:
    """Set the 802.1X configuration of `fabricName`.

    `radiusServer` is `{"address", "sharedSecret"}` plus optional `authPort`
    (FM default 1812), `acctPort` (1813) and `vrf` ("mgmt"). Fields left as
    `None` are not sent and FM applies its defaults:
    `reauthenticationInterval` 60 (seconds, 0-86640), `reauthTimeoutIgnore`
    True, `txIdentityRequest` `{"enabled": True, "delay": 1, "interval": 1}`,
    `preAuthLldp` "both" (none, ingress, egress or both).

    `onFailure` is "stop" (FM default) or "continue". `version` is the
    configuration version being replaced (If-Match); `anyVersion=True` sends
    `If-Match: *`. `acknowledgeDisruption=True` allows a change that makes the
    hosts of dynamic tenants authenticate again; without it FM answers 409
    `DISRUPTION_NOT_ACKNOWLEDGED`. `dryRun=True` returns the per-leaf `plan`
    and changes nothing.

    Returns `{"config", "warnings"?, "job"}` (`"plan"` for a dry run). With
    `prefer="respond-async"` FM answers 202 at once with `operationId`; follow
    it with `get_operation`.
    """
    body: dict[str, Any] = {"radiusServer": radiusServer}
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
    headers = write_headers(version=version, anyVersion=anyVersion, prefer=prefer, idempotency_key=idempotency_key)
    return client.call_api("PUT", config_path(fabricName), params=params or None, json_body=body, extra_headers=headers)
