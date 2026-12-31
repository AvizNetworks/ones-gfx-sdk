"""
POST /uploadDay1Config  (multipart: file, validateOnly)  ->  /api/fm/uploadDay1Config

Upload an intent YAML file and start orchestrating it. FM saves the file and
processes it asynchronously; it returns the intent name (the file's base name
plus a `_yyyyMMddHHmmss` suffix). Follow it with `get_intent_validation` and
then `get_day1_config_status` using that name.

`validateOnly=True` runs the pre-deploy "Check Topology" (Day-0 bring-up and
LLDP verification) and stops before GPU/tenant orchestration; None leaves
FM's default (False).
"""
from __future__ import annotations

import os

from ..client import Client


def upload_day1_config(client: Client, file_path: str, *, validateOnly: bool | None = None) -> str:
    if not file_path or not str(file_path).strip():
        raise ValueError("file_path is required.")
    data = None
    if validateOnly is not None:
        data = {"validateOnly": "true" if validateOnly else "false"}
    with open(file_path, "rb") as fh:
        files = {"file": (os.path.basename(file_path), fh)}
        result = client.call_api("POST", "uploadDay1Config", files=files, data=data)
    return "" if result is None else str(result)
