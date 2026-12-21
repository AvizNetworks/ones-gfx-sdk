"""
GET /getIntentValidation?intentName=  ->  /api/fm/getIntentValidation

Whether an intent parsed cleanly. FM returns a one-element list; this returns
that element, `{"status": bool, "logs": str}`. `status` is True when the
intent has no errors, otherwise `logs` holds them. While FM is still parsing a
just-uploaded file it reports False with a progress message, and an unknown
name is reported as False with a "not found" message rather than an error.
"""
from __future__ import annotations

from typing import TypedDict

from ..client import Client


class IntentValidationResult(TypedDict, total=False):
    status: bool
    logs: str


def get_intent_validation(client: Client, intentName: str) -> IntentValidationResult | None:
    if not intentName or not intentName.strip():
        raise ValueError("intentName is required.")
    result = client.call_api("GET", "getIntentValidation", params={"intentName": intentName})
    return result[0] if result else None
