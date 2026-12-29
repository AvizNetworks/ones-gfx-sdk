"""
Shared helpers for the 802.1X (dot1x) API functions (GFX-7139).

Every 802.1X route but tenant create goes straight to Fabric Manager: the
gateway does not proxy them (see ``ones_gfx._fm_direct``).
"""
from __future__ import annotations

from typing import Any

import requests

#: The largest page of sessions FM serves; it serves 100 when no limit is given.
MAX_DOT1X_SESSION_PAGE_SIZE = 500


def config_path(fabricName: str) -> str:
    return f"fabrics/{fabricName}/dot1x/config"


def write_headers(
    *,
    version: int | None = None,
    anyVersion: bool = False,
    prefer: str | None = None,
    idempotency_key: str | None = None,
) -> dict[str, str] | None:
    """Headers of a configuration write: If-Match, Prefer, Idempotency-Key.

    `version` is sent as FM's ETag form, ``"7"``; `anyVersion` sends ``*``.
    """
    headers: dict[str, str] = {}
    if anyVersion:
        headers["If-Match"] = "*"
    elif version is not None:
        headers["If-Match"] = f'"{version}"'
    if prefer is not None:
        headers["Prefer"] = prefer
    if idempotency_key is not None:
        headers["Idempotency-Key"] = idempotency_key
    return headers or None


def webhook_fields(
    body: dict[str, Any],
    enableWebhook: bool | None,
    webhookUrl: str | None,
    webhookEvents: list[str] | None,
) -> None:
    """Add the webhook fields every configuration write accepts."""
    if enableWebhook is not None:
        body["enableWebhook"] = enableWebhook
    if webhookUrl is not None:
        body["webhookUrl"] = webhookUrl
    if webhookEvents is not None:
        body["webhookEvents"] = webhookEvents


def dot1x_error_code(exc: BaseException) -> str | None:
    """FM's error code from an exception a dot1x call raised.

    Returns ``error.code`` of the response body (for example
    ``"DOT1X_NOT_CONFIGURED"``, ``"DISRUPTION_NOT_ACKNOWLEDGED"`` or
    ``"PRECONDITION_FAILED"``), or ``None`` when there is none. The full body,
    with the job or per-port results of a failed write or re-authentication in
    its ``data``, is ``exc.response.json()``.
    """
    response = getattr(exc, "response", None)
    if not isinstance(response, requests.Response):
        return None
    try:
        body = response.json()
    except ValueError:
        return None
    if not isinstance(body, dict):
        return None
    error = body.get("error")
    if isinstance(error, dict) and isinstance(error.get("code"), str):
        return error["code"]
    if isinstance(error, str):
        return error
    return None
