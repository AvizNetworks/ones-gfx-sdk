"""
GET /fabrics/{fabricName}/dot1x/radius-export  ->  FM direct (the gateway does not proxy it)

The data a RADIUS server needs to authorize the fabric's dynamic ports
(GFX-7139): the leaves as RADIUS clients and one port-to-VRF rule per
dynamic-tenant port. Never the shared secret.
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def get_dot1x_radius_export(client: Client, fabricName: str) -> dict[str, Any]:
    """RADIUS export of `fabricName` as JSON.

    Returns `{"vendor", "clients", "portMappings"}`: `vendor` names the
    vendor-specific attribute carrying the VRF, each client has `hostname`,
    `nasIpAddress` and `nasIdentifier`, and each port mapping has
    `nasIdentifier`, `nasPortId`, `vrfName`, `tenantName` and `serverName`.
    """
    return client.call_api("GET", f"fabrics/{fabricName}/dot1x/radius-export")


def get_dot1x_radius_export_freeradius(client: Client, fabricName: str) -> str:
    """The same export rendered as FreeRADIUS configuration text."""
    return client.call_api(
        "GET",
        f"fabrics/{fabricName}/dot1x/radius-export",
        params={"format": "freeradius"},
        # FM answers text/plain; an Accept of only application/json gets 406.
        extra_headers={"Accept": "text/plain, */*"},
    )
