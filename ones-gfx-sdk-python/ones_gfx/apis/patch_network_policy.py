"""
PATCH /fabrics/{fabricName}/networkpolicy/{policyName}  ->  /api/fm/fabrics/{fabricName}/networkpolicy/{policyName}

Add endpoints or traffic rules to an existing network policy, leaving the
ones already on the devices untouched.

Only endpoints and rules may change: `type`, `tenantName` and `serviceName` on
each side must match the existing policy exactly. The endpoints and rules you
send are the NEW ones to add, not the full set. A tenant-to-tenant policy
carries no endpoints, so a patch to one must add rules.
"""
from __future__ import annotations

from typing import Any

from ..client import Client
from .create_network_policy import _policy_body


def patch_network_policy(
    client: Client,
    fabricName: str,
    policyName: str,
    *,
    source: dict[str, Any],
    destination: dict[str, Any],
    rules: list[dict[str, Any]] | None = None,
) -> dict[str, Any]:
    """Add endpoints or traffic rules to `policyName` on `fabricName`.

    `source` and `destination` mirror :func:`create_network_policy`, with
    `endpoints` holding only the additions. `rules`, in the form
    :func:`create_network_policy` takes, are added to the policy's existing
    rules; FM never replaces or removes one, so to change a rule, delete the
    policy and create it again.

    Returns `{"policyName": ...}` on success.
    """
    path = f"fabrics/{fabricName}/networkpolicy/{policyName}"
    # `policy.name` is echoed into the body as well as the path: FM validates
    # a patch with the same check it uses for a create, which rejects a body
    # without it ("policy.name is required.").
    return client.call_api("PATCH", path, json_body=_policy_body(policyName, source, destination, rules))
