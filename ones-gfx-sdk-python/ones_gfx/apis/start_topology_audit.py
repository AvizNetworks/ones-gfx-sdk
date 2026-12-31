"""
POST /fabrics/{fabricName}/topology-audit  ->  /api/fm/fabrics/{fabricName}/topology-audit

Start an asynchronous topology audit (live LLDP against the fabric's intent).
Always 202: poll the returned `operationId` with get_operation; the audit's
result is in the operation's `result`. 404 INVALID_FABRIC when the fabric or
its intent is unknown; 503 AUDIT_QUEUE_FULL when FM's audit queue is full.
"""
from __future__ import annotations

from .._types import OperationAccepted
from ..client import Client


def start_topology_audit(client: Client, fabricName: str) -> OperationAccepted:
    return client.call_api("POST", f"fabrics/{fabricName}/topology-audit")
