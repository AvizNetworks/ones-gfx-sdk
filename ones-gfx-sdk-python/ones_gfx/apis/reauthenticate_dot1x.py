"""
POST /fabrics/{fabricName}/tenants/{tenantName}/dot1x/reauthenticate  ->  FM direct (the gateway does not proxy it)

End the authorized 802.1X sessions on a dynamic tenant's ports so that the
hosts log in again and pick up RADIUS changes now (GFX-7139).

When a port fails FM answers with the status and code of the first failure;
every port's result is in the error body's `data` (see `dot1x_error_code`).
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def reauthenticate_dot1x(
    client: Client,
    fabricName: str,
    tenantName: str,
    *,
    ports: list[dict[str, str]] | None = None,
    force: bool = False,
) -> dict[str, Any]:
    """Re-authenticate `tenantName`'s ports: all of them, or only `ports`
    (`[{"hostname", "interface"}]`). `force=True` skips FM's check that the
    RADIUS server is reachable.

    Returns `{"tenantName", "deauthenticated", "skipped", "failed", "ports"}`;
    each port's `result` is deauthenticated, no_session,
    skipped_radius_unreachable or failed.
    """
    path = f"fabrics/{fabricName}/tenants/{tenantName}/dot1x/reauthenticate"
    body = {"ports": ports} if ports else None
    params = {"force": "true"} if force else None
    return client.call_api("POST", path, params=params, json_body=body)
