"""
POST /netopsfabric/{fabricName}  ->  /api/fm/netopsfabric/{fabricName}

Run a NetOps action on every switch of a fabric (Helper/NetOpsRequest.java):

- `vlan`: params `vlanId` (1-4094), `operation` ("create" | "delete")
- `portchange`: params `portList` (comma-separated), `state` ("up" | "down")
- `vlanmember`: params `vlanId`, `memberPorts` (comma-separated),
  `operation` ("add" | "remove" | "set"), `taggingMode` ("trunk" | "access");
  "set" with no ports empties the VLAN

FM answers 200 only when every switch succeeded; otherwise 400 (not run at
all), 422 (every failure was a refusal) or 502 (carrying it out failed).
Those raise `requests.HTTPError`, and the per-switch verdict is the error
response's JSON body (`err.response.json()`). NVCM-managed fabrics are
refused.
"""
from __future__ import annotations

from typing import Any

from ..client import Client
from ._fabric_types import NetOpsResult


def netops_fabric(client: Client, fabricName: str, *, action: str, params: dict[str, Any] | None = None) -> NetOpsResult:
    body: dict[str, Any] = {"action": action}
    if params is not None:
        body["params"] = params
    return client.call_api("POST", f"netopsfabric/{fabricName}", json_body=body)
