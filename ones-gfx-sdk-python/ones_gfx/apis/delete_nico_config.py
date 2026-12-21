"""
DELETE /fabrics/{fabricName}/nico/config  ->  FM direct (the gateway does not proxy this method)

Remove the fabric's NICo settings; the fabric goes back to ONES-managed DPUs.

Returns `{"success": True}`.
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def delete_nico_config(client: Client, fabricName: str) -> dict[str, Any]:
    """Delete the NICo settings of `fabricName`."""
    return client.call_api("DELETE", f"fabrics/{fabricName}/nico/config")
