"""
POST /updateFabricStatus  ->  /api/fm/updateFabricStatus

Set a fabric's status, intent, description and deployment type in one write
(Helper/FabricStatusUpdate.java).

FM writes every field: an `intent`, `description` or `deploymentType` left
out clears the stored value rather than keeping it, so pass the current
values of the fields you do not mean to change. FM answers 200 ("Fabric
Status Updated") even when no fabric has that name.
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def update_fabric_status(
    client: Client,
    *,
    name: str,
    status: str,
    intent: str | None = None,
    description: str | None = None,
    deploymentType: str | None = None,
) -> str:
    """`deploymentType` is DEFAULT, BROWNFIELD, PARTIAL_CONFIG or ALREADY_DEPLOYED."""
    body: dict[str, Any] = {"name": name, "status": status}
    if intent is not None:
        body["intent"] = intent
    if description is not None:
        body["description"] = description
    if deploymentType is not None:
        body["deploymentType"] = deploymentType
    return client.call_api("POST", "updateFabricStatus", json_body=body)
