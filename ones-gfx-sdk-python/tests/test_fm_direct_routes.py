"""Pins the routes the gateway proxies under some methods but not others."""
from __future__ import annotations

import pytest

from ones_gfx._fm_direct import is_direct_route


@pytest.mark.parametrize(
    "method,path,want",
    [
        # NICo: GET/PUT config via the gateway, DELETE direct.
        ("GET", "fabrics/F/nico/config", False),
        ("PUT", "fabrics/F/nico/config", False),
        ("DELETE", "fabrics/F/nico/config", True),
        ("delete", "fabrics/F/nico/config", True),
        # NICo routes the gateway does not proxy at all.
        ("POST", "fabrics/F/nico/test", True),
        ("GET", "fabrics/F/nico/machines", True),
        ("GET", "fabrics/F/nico/servers", False),
        ("POST", "fabrics/F/nico/sync", False),
        # FM's own topology check.
        ("POST", "fabrics/F/checkTopology", True),
        # Multipart upload direct; the rest of intent via the gateway.
        ("POST", "uploadDay1Config", True),
        ("GET", "uploadStatus", False),
        # Query-string GETs direct, the query itself ignored when matching.
        ("GET", "getDevicesByLayer?layer=spine", True),
        ("GET", "getDay1ConfigStatus", True),
        ("GET", "getIntentValidation", True),
        ("GET", "getIntentDerivationLogs", True),
        ("GET", "getUIObject", True),
        ("POST", "uploadUIObject", False),
        # Unchanged: GET-only VPC peering reads, gateway-proxied fabric CRUD.
        ("GET", "fabrics/F/vpcpeering", True),
        ("POST", "fabrics/F/vpcpeering", False),
        ("GET", "getAllFabrics", False),
        ("POST", "addFabricData", False),
    ],
)
def test_is_direct_route(method: str, path: str, want: bool) -> None:
    assert is_direct_route(method, path) is want
