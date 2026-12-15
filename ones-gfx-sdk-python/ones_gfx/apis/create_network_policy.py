"""
POST /fabrics/{fabricName}/networkpolicy  ->  /api/fm/fabrics/{fabricName}/networkpolicy

Create a network policy: allow traffic from one source to one destination.

Works on VXLAN (Cumulus, SONiC and DPU) and VRF-LITE (Cumulus and SONiC).
Config is pushed to the border/combined leaves and DPUs, so FM runs a device
licence check first and answers 403 when it fails.
"""
from __future__ import annotations

from typing import Any

from ..client import Client

#: Accepted values for a source/destination ``type`` (FM matches case-insensitively).
NETWORK_POLICY_TYPES = ("tenant", "service")

#: Accepted values for a rule's ``protocol`` and ``action``. FM lowercases both
#: and reads ``permit`` as ``allow``.
NETWORK_POLICY_PROTOCOLS = ("tcp", "udp", "icmp")
NETWORK_POLICY_ACTIONS = ("allow", "deny")


def create_network_policy(
    client: Client,
    fabricName: str,
    *,
    policyName: str,
    source: dict[str, Any],
    destination: dict[str, Any],
    rules: list[dict[str, Any]] | None = None,
) -> dict[str, Any]:
    """Create network policy `policyName` on `fabricName`.

    `policyName` is at most 24 characters. `source` and `destination` are each
    `{"type", "tenantName"}` plus an optional `"serviceName"` and a list of
    `"endpoints"`; `type` is `"tenant"` or `"service"`.

    `rules` limit the traffic the policy covers; without them it covers all
    traffic. Each rule is `{"protocol"}` plus an optional `"port"` and
    `"sourcePort"` (a port such as `"443"` or a range such as `"8000-8100"`;
    an `icmp` rule takes neither) and `"action"` (`"allow"`, the default, or
    `"deny"`). FM takes rules on DPU fabrics only, and rejects a rule that
    repeats an earlier one.

    Returns `{"policyName": ...}` on success.
    """
    path = f"fabrics/{fabricName}/networkpolicy"
    return client.call_api("POST", path, json_body=_policy_body(policyName, source, destination, rules))


def _policy_body(
    policyName: str,
    source: dict[str, Any],
    destination: dict[str, Any],
    rules: list[dict[str, Any]] | None,
) -> dict[str, Any]:
    """The create and patch body. FM rejects a `traffic` block without rules,
    so none is sent when there are no rules."""
    spec: dict[str, Any] = {"source": source, "destination": destination}
    if rules:
        spec["traffic"] = {"rules": rules}
    return {"policy": {"name": policyName}, "spec": spec}
