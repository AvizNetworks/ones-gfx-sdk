"""
GET /fabrics/{fabricName}/dot1x/sessions  ->  FM direct (the gateway does not proxy it)
GET /fabrics/{fabricName}/tenants/{tenantName}/dot1x/sessions

The live 802.1X state of the fabric's dynamic ports, read from the leaves
(GFX-7139). Nothing is stored, so every call reads every leaf.

Each session has `hostname`, `interface`, `state` and, when known,
`serverName`, `tenantName`, `expectedVrf`, `actualVrf`, `username`,
`macAddress`, `authType` and `sessionId`. States: bound,
bound_radius_unreachable, awaiting_authentication, rejected, vrf_mismatch,
unallocated_bound, unallocated, unknown.
"""
from __future__ import annotations

from typing import Any

from ..client import Client
from ._dot1x import MAX_DOT1X_SESSION_PAGE_SIZE


def _params(**filters: Any) -> dict[str, Any] | None:
    params: dict[str, Any] = {}
    for key, value in filters.items():
        if value is None:
            continue
        params[key] = ("true" if value else "false") if isinstance(value, bool) else value
    return params or None


def list_dot1x_sessions(
    client: Client,
    fabricName: str,
    *,
    tenantName: str | None = None,
    hostname: str | None = None,
    serverName: str | None = None,
    state: str | None = None,
    includeUnallocated: bool | None = None,
    limit: int | None = None,
    cursor: str | None = None,
) -> dict[str, Any]:
    """One page of sessions on `fabricName`.

    `includeUnallocated=True` adds the dynamic ports no tenant owns. `limit`
    is 1-500 (FM default 100); pass the previous page's `nextCursor` as
    `cursor` for the next page.

    Returns `{"sessions", "total", "nextCursor"?, "unreachableLeaves"?}`.
    """
    params = _params(tenantName=tenantName, hostname=hostname, serverName=serverName, state=state,
                     includeUnallocated=includeUnallocated, limit=limit, cursor=cursor)
    return client.call_api("GET", f"fabrics/{fabricName}/dot1x/sessions", params=params)


def list_tenant_dot1x_sessions(
    client: Client,
    fabricName: str,
    tenantName: str,
    *,
    hostname: str | None = None,
    serverName: str | None = None,
    state: str | None = None,
    limit: int | None = None,
    cursor: str | None = None,
) -> dict[str, Any]:
    """One page of sessions on `tenantName`'s ports. As :func:`list_dot1x_sessions`."""
    params = _params(hostname=hostname, serverName=serverName, state=state, limit=limit, cursor=cursor)
    return client.call_api("GET", f"fabrics/{fabricName}/tenants/{tenantName}/dot1x/sessions", params=params)


def list_all_dot1x_sessions(
    client: Client,
    fabricName: str,
    *,
    tenantName: str | None = None,
    hostname: str | None = None,
    serverName: str | None = None,
    state: str | None = None,
    includeUnallocated: bool | None = None,
    limit: int = MAX_DOT1X_SESSION_PAGE_SIZE,
) -> dict[str, Any]:
    """Every session, following `nextCursor` to the last page.

    With `tenantName` it reads the tenant endpoint (where `includeUnallocated`
    does not apply). Returns `{"sessions", "total", "unreachableLeaves"}` with
    the sessions of every page joined.
    """
    sessions: list[Any] = []
    unreachable: list[str] = []
    total = 0
    cursor: str | None = None
    seen: set[str] = set()
    while True:
        if tenantName is not None:
            page = list_tenant_dot1x_sessions(client, fabricName, tenantName, hostname=hostname,
                                              serverName=serverName, state=state, limit=limit, cursor=cursor)
        else:
            page = list_dot1x_sessions(client, fabricName, hostname=hostname, serverName=serverName, state=state,
                                       includeUnallocated=includeUnallocated, limit=limit, cursor=cursor)
        page = page or {}
        sessions.extend(page.get("sessions") or [])
        total = page.get("total", total)
        for leaf in page.get("unreachableLeaves") or []:
            if leaf not in unreachable:
                unreachable.append(leaf)
        cursor = page.get("nextCursor")
        # A cursor seen before would loop forever; stop instead.
        if not cursor or cursor in seen:
            break
        seen.add(cursor)
    return {"sessions": sessions, "total": total, "unreachableLeaves": unreachable}
