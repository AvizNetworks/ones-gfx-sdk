"""
GET /operations/{operationId}/webhook-status  ->  /api/fm/operations/{operationId}/webhook-status

How the completion webhook of an async operation was delivered
(Helper/WebhookDeliveryStatusResponse.java).

`deliveryStatus` is PENDING, SUCCESS, FAILED or EXHAUSTED for the latest
attempt, or NO_WEBHOOK (with `totalAttempts` 0 and no `attempts`) when the
operation had no webhook. `attempts` is newest first. 404 for an unknown
operation.
"""
from __future__ import annotations

from typing import Any, TypedDict

from ..client import Client


class WebhookDeliveryAttempt(TypedDict, total=False):
    attemptNumber: int
    status: str
    statusCode: int
    errorMessage: str
    attemptedAt: Any


class WebhookDeliveryStatus(TypedDict, total=False):
    operationId: str
    deliveryStatus: str
    totalAttempts: int
    lastStatusCode: int
    lastErrorMessage: str
    lastAttemptedAt: Any
    nextRetryAt: Any
    attempts: list[WebhookDeliveryAttempt]


def get_operation_webhook_status(client: Client, operationId: str) -> WebhookDeliveryStatus:
    return client.call_api("GET", f"operations/{operationId}/webhook-status")
