"""
POST /updateFabricSimStatus  ->  /api/fm/updateFabricSimStatus

Set the status of fabric `name`'s simulation (Helper/FabricsimstatusUpdate.java).
Returns FM's message ("Fabric Simulation Status Updated"); FM answers 200
even when the fabric has no simulation.
"""
from __future__ import annotations

from ..client import Client


def update_fabric_sim_status(client: Client, *, name: str, status: str) -> str:
    return client.call_api("POST", "updateFabricSimStatus", json_body={"name": name, "status": status})
