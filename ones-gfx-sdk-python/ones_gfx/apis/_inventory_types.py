"""
Shared types for the device inventory and Day-1 intent endpoints.

Inventory records carry device credentials. FM never returns a password
(the field is write-only), but the records you send do contain one, and an
`Intent` read back from `get_ui_object` carries each device's stored
credentials under `devices[].devicefacts`. Do not log either.
"""
from __future__ import annotations

from typing import Any, Literal, TypedDict

#: `executeConfig` / `configure` value for a device listed for topology and UI
#: visibility only: FM never configures it, and its address and credentials
#: become optional.
EXECUTE_CONFIG_NO = "no"

#: Layers `get_devices_by_layer` filters on. FM answers an empty list for
#: anything else.
DEVICE_LAYERS = ("spine", "leaf", "tor", "host")

DeviceLayer = Literal["spine", "leaf", "tor", "host"]


class InventoryRecord(TypedDict, total=False):
    """Models/Inventory.java. `password` is write-only: send it, never read it."""

    id: int
    ipAddress: str
    username: str
    password: str
    hostname: str
    deviceType: str
    deviceRole: str
    sku: str
    interfaceData: str
    status: str
    fabricName: str
    executeConfig: str
    ufmSystemName: str
    createdAt: Any
    updatedAt: Any


class InventoryUpdate(TypedDict, total=False):
    """Helper/FabricInventoryUpdate.java.

    `fabricName` and `hostname` are required; `ipAddress`, `username` and
    `password` are required unless `configure` is "no".
    """

    fabricName: str
    hostname: str
    ipAddress: str
    username: str
    password: str
    configure: str


def redact(record: dict[str, Any]) -> dict[str, Any]:
    """A copy of an inventory record or update that is safe to log."""
    out = dict(record)
    if out.get("password"):
        out["password"] = "<redacted>"
    return out


def require_records(records: list[InventoryRecord], fabricName: str | None = None) -> None:
    """Raise ValueError unless every record has a hostname and a fabric.

    With `fabricName` (edit), a record may omit `fabricName` but must not name
    another fabric.
    """
    if not records:
        raise ValueError("records must list at least one inventory record.")
    for i, rec in enumerate(records):
        if not str(rec.get("hostname") or "").strip():
            raise ValueError(f"records[{i}].hostname is required.")
        fab = rec.get("fabricName")
        if fabricName is None and not str(fab or "").strip():
            raise ValueError(f"records[{i}].fabricName is required.")
        if fabricName is not None and fab and fab != fabricName:
            raise ValueError(
                f"records[{i}].fabricName {fab!r} does not match the fabric being edited ({fabricName!r})."
            )
