"""
GET /getDay1ConfigStatus?intentName=  ->  /api/fm/getDay1ConfigStatus

Per-device orchestration status of an intent.

FM sends a flat list: one object per device (`hostname`, `ip`,
`config_status`, `verification_status`, `config_logs`, `verification_logs`,
`last_orchestrated`, `last_backup`), then a summary object
`{"isorchestrationover": bool, "fabricName"?: str}`. This returns that list
unchanged; `split_day1_config_status` separates the two.

Status codes are strings ("0", "1", ...), or "Skipped" for a device whose
inventory record says not to configure it. While FM has not stored the intent
yet (just after an upload, or for an unknown name) the list is only
`[{"isorchestrationover": false}]`.
"""
from __future__ import annotations

from typing import Any

from ..client import Client


def get_day1_config_status(client: Client, intentName: str) -> list[dict[str, Any]]:
    if not intentName or not intentName.strip():
        raise ValueError("intentName is required.")
    return client.call_api("GET", "getDay1ConfigStatus", params={"intentName": intentName}) or []


def split_day1_config_status(items: list[dict[str, Any]]) -> dict[str, Any]:
    """`{"devices": [...], "isorchestrationover": bool, "fabricName": str | None}`."""
    out: dict[str, Any] = {"devices": [], "isorchestrationover": False, "fabricName": None}
    for item in items:
        if "isorchestrationover" in item:
            out["isorchestrationover"] = bool(item["isorchestrationover"])
            out["fabricName"] = item.get("fabricName")
        else:
            out["devices"].append(item)
    return out
