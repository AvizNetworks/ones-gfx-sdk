"""
POST /fabrics/{fabricName}/checkTopology  ->  Fabric Manager directly

Synchronous topology check: FM re-collects live LLDP from the fabric's
devices and compares it with the deployed intent. No configuration is
pushed. The ONES gateway does not proxy this route under /api/fm/, so it goes
straight to FM (see ones_gfx._fm_direct). For a large fabric prefer
start_topology_audit, which is not bound by an HTTP timeout.

Errors carry FM's code: 404 FABRIC_NOT_FOUND / INTENT_NOT_FOUND, 409
CHECK_IN_PROGRESS (an audit or another check is running), 500
TOPOLOGY_CHECK_FAILED.
"""
from __future__ import annotations

from ..client import Client
from ._fabric_types import TopologyCheckResult


def check_topology(client: Client, fabricName: str) -> TopologyCheckResult:
    return client.call_api("POST", f"fabrics/{fabricName}/checkTopology")
