"""
GET /fabrics/{fabricName}/nico/config  ->  /api/fm/fabrics/{fabricName}/nico/config

The fabric's NVIDIA Infra Controller (NICo) settings.

Returns `{"configured": bool, "config": {...} | None}`; a fabric without NICo
settings answers `configured: False`, not 404. `config` carries `fabricName`,
`mode` (`ONES_DRIVEN` or `EXTERNAL`), `apiUrl`, `tokenUrl`, `clientId`,
`providerOrg`, `tenantOrg`, `siteId`, `ipxeScript`, `updatedAt` and
`clientSecretConfigured`. The client secret itself is never returned. In
`EXTERNAL` mode the connection fields are null.
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def get_nico_config(client: Client, fabricName: str) -> dict[str, Any]:
    """NICo settings of `fabricName`."""
    return client.call_api("GET", f"fabrics/{fabricName}/nico/config")
