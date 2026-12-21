"""
GET /uploadStatus  ->  /api/fm/uploadStatus

FM's handler for this route is a stub: it always answers the literal text
"uploadStatus" and says nothing about any upload. Use
`get_intent_validation` and `get_day1_config_status` to follow an upload.
"""
from __future__ import annotations

from ..client import Client


def get_upload_status(client: Client) -> str:
    result = client.call_api("GET", "uploadStatus")
    return "" if result is None else str(result)
