"""
POST /autoAllocateGpusToTenants  ->  /api/fm/autoAllocateGpusToTenants

Let FM pick servers for a tenant from a candidate pool and allocate them.

``autoAllocationDevicesNeed`` is the number of GPUs wanted; FM requires a
positive multiple of the fabric's GPUs per server. ``suid`` is the candidate
pool (server index -> hostname -> {"gpus": [...]}), taken in hostname order
until enough servers are eligible.

Synchronous and can run for minutes. FM returns a bare boolean: ``False``
means nothing was allocated and the reason is only in FM's log/audit trail.
ONES gateway fabrics are refused with HTTP 409
(AUTO_ALLOCATION_REQUIRES_TENANT_LIFECYCLE); use ``update_tenant`` there.
"""
from __future__ import annotations

from typing import Any

from .._types import SuidMap
from ..client import Client


def auto_allocate_gpus(client: Client, fabricName: str, tenantName: str, *, autoAllocationDevicesNeed: int, suid: SuidMap) -> bool:
    body: dict[str, Any] = {
        "fabricName": fabricName,
        "tenantName": tenantName,
        "autoAllocationDevicesNeed": autoAllocationDevicesNeed,
        "suid": suid,
    }
    return client.call_api("POST", "autoAllocateGpusToTenants", json_body=body)
