"""
PUT /fabrics/{fabricName}/nico/config  ->  /api/fm/fabrics/{fabricName}/nico/config

Create or update the fabric's NICo settings.

`mode` is `ONES_DRIVEN` (the default: ONES calls NICo over REST) or `EXTERNAL`
(NICo Mode A: an orchestrator drives NICo and passes ONES the NICo ids).

* `ONES_DRIVEN` needs `apiUrl`, `tokenUrl`, `clientId`, `providerOrg` and
  `tenantOrg`. `clientSecret` is plain text and stored encrypted; omit it to
  keep the stored one. `siteId`, when omitted, is picked from NICo on a
  NICo-managed fabric; `ipxeScript`, when omitted, keeps the stored script.
* `EXTERNAL` takes **no NICo credentials**: FM keeps only `siteId` and clears
  any stored connection and secret.

Returns the stored settings (secret never included). 404 for an unknown
fabric; 409 `NICO_MODE_LOCKED` when the mode would change while the fabric has
tenants, and 409 while IPAM is enabled on a NICo-managed fabric.

The secret is sent only in the request body; this module never logs it.
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def save_nico_config(
    client: Client,
    fabricName: str,
    *,
    mode: str | None = None,
    apiUrl: str | None = None,
    tokenUrl: str | None = None,
    clientId: str | None = None,
    clientSecret: str | None = None,
    providerOrg: str | None = None,
    tenantOrg: str | None = None,
    siteId: str | None = None,
    ipxeScript: str | None = None,
) -> dict[str, Any]:
    """Save NICo settings for `fabricName`. Fields left as None are omitted."""
    fields = {
        "mode": mode,
        "apiUrl": apiUrl,
        "tokenUrl": tokenUrl,
        "clientId": clientId,
        "clientSecret": clientSecret,
        "providerOrg": providerOrg,
        "tenantOrg": tenantOrg,
        "siteId": siteId,
        "ipxeScript": ipxeScript,
    }
    body: dict[str, Any] = {k: v for k, v in fields.items() if v is not None}
    return client.call_api("PUT", f"fabrics/{fabricName}/nico/config", json_body=body)
