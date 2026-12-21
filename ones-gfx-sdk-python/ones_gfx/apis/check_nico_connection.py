"""
POST /fabrics/{fabricName}/nico/test  ->  FM direct (the gateway does not proxy this route)

Validate NICo credentials and provider/tenant org access without saving.

Takes the `ONES_DRIVEN` fields of `save_nico_config`; omit `clientSecret` to
use the fabric's stored secret. Returns `{"success", "nicoVersion", "sites":
[{"id", "name", "status", "nativeNetworking"}], "machineCount", "message"}`.
Rejected credentials still answer 200 with `success: False` and the reason in
`message`. 409 `NICO_MODE_MISMATCH` when the fabric is in `EXTERNAL` mode,
where ONES holds no NICo credentials.

The secret is sent only in the request body; this module never logs it.
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def check_nico_connection(
    client: Client,
    fabricName: str,
    *,
    apiUrl: str,
    tokenUrl: str,
    clientId: str,
    providerOrg: str,
    tenantOrg: str,
    clientSecret: str | None = None,
) -> dict[str, Any]:
    """Test a NICo connection for `fabricName` without saving it."""
    body: dict[str, Any] = {
        "apiUrl": apiUrl,
        "tokenUrl": tokenUrl,
        "clientId": clientId,
        "providerOrg": providerOrg,
        "tenantOrg": tenantOrg,
    }
    if clientSecret is not None:
        body["clientSecret"] = clientSecret
    return client.call_api("POST", f"fabrics/{fabricName}/nico/test", json_body=body)
