"""
POST /addFabricSim  ->  /api/fm/addFabricSim

Record a fabric simulation (Models/Fabricsims.java). A simulation is keyed
by the name of the fabric it simulates. Returns FM's message
("Fabric Simulation Added").
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def add_fabric_sim(
    client: Client,
    *,
    fabricName: str,
    simulationId: str | None = None,
    username: str | None = None,
    token: str | None = None,
    orgUuid: str | None = None,
    status: str | None = None,
    uiLink: str | None = None,
) -> str:
    body: dict[str, Any] = {"fabricName": fabricName}
    optional = {
        "simulationId": simulationId,
        "username": username,
        "token": token,
        "orgUuid": orgUuid,
        "status": status,
        "uiLink": uiLink,
    }
    body.update({k: v for k, v in optional.items() if v is not None})
    return client.call_api("POST", "addFabricSim", json_body=body)
