"""Unit tests for the device inventory, operation webhook-status and Day-1
intent APIs. Functions are imported from their modules directly."""
from __future__ import annotations

import json

import pytest
import requests

from ones_gfx import Client
from ones_gfx.apis._inventory_types import redact
from ones_gfx.apis.add_inventory_data import add_inventory_data
from ones_gfx.apis.edit_inventory_data import edit_inventory_data
from ones_gfx.apis.get_all_inventory import get_all_inventory
from ones_gfx.apis.get_day1_config_status import get_day1_config_status, split_day1_config_status
from ones_gfx.apis.get_devices_by_layer import get_devices_by_layer
from ones_gfx.apis.get_fabric_devices import get_fabric_devices
from ones_gfx.apis.get_fabric_inventory import get_fabric_inventory
from ones_gfx.apis.get_fm_inventory import get_fm_inventory
from ones_gfx.apis.get_hosts_list import get_hosts_list
from ones_gfx.apis.get_intent_derivation_logs import get_intent_derivation_logs
from ones_gfx.apis.get_intent_validation import get_intent_validation
from ones_gfx.apis.get_last_orchestrated_intent_name import get_last_orchestrated_intent_name
from ones_gfx.apis.get_operation_webhook_status import get_operation_webhook_status
from ones_gfx.apis.get_ui_object import get_ui_object
from ones_gfx.apis.get_upload_status import get_upload_status
from ones_gfx.apis.update_inventory_data import update_inventory_data
from ones_gfx.apis.upload_day1_config import upload_day1_config
from ones_gfx.apis.upload_ui_object import upload_ui_object

BASE_URL = "https://ones.example:8089"
GW = f"{BASE_URL}/api/fm/"


def _response(status: int, body: object, content_type: str = "application/json") -> requests.Response:
    resp = requests.Response()
    resp.status_code = status
    if isinstance(body, str) and content_type.startswith("text/"):
        resp._content = body.encode()
    else:
        resp._content = json.dumps(body).encode()
    resp.headers["Content-Type"] = content_type
    return resp


class StubSession:
    def __init__(self, response: requests.Response):
        self.response = response
        self.calls: list[dict] = []

    def request(self, **kwargs):
        # Read file parts now: the caller closes the file after the call.
        files = kwargs.get("files")
        if files:
            kwargs = dict(kwargs)
            kwargs["files"] = {k: (v[0], v[1].read()) for k, v in files.items()}
        self.calls.append(kwargs)
        return self.response

    def close(self) -> None:
        pass


@pytest.fixture
def client(monkeypatch):
    # These tests check request shape on the gateway path; which routes go
    # straight to FM is _fm_direct's business and tested there.
    monkeypatch.setattr("ones_gfx.client.is_direct_route", lambda method, path: False)
    return Client(baseUrl=BASE_URL, authToken="tok")


def _stub(client: Client, status: int, body: object, content_type: str = "application/json") -> StubSession:
    session = StubSession(_response(status, body, content_type))
    client._session = session
    return session


# ── inventory ────────────────────────────────────────────────────────────────


def test_inventory_reads_go_through_gateway(client):
    rec = {"id": 7, "hostname": "leaf1", "ipAddress": "10.0.0.1", "fabricName": "f1", "executeConfig": "no"}
    s = _stub(client, 200, [rec])
    assert get_fabric_inventory(client, "f1") == [rec]
    assert s.calls[-1]["method"] == "GET"
    assert s.calls[-1]["url"] == GW + "getInventoryByFabricName/f1"
    get_all_inventory(client)
    assert s.calls[-1]["url"] == GW + "getAllInventory"


@pytest.mark.parametrize(
    "fn, url",
    [
        (lambda c: get_fabric_devices(c, "f1"), "getFabricDevices/f1"),
        (lambda c: get_hosts_list(c, "f1"), "getHostsList/f1"),
        (get_fm_inventory, "fm-Inventory"),
    ],
)
def test_list_reads(client, fn, url):
    s = _stub(client, 200, [])
    assert fn(client) == []
    assert s.calls[-1]["url"] == GW + url


def test_devices_by_layer_lowercases_and_validates(client):
    s = _stub(client, 200, ["10.0.0.1"])
    assert get_devices_by_layer(client, "Spine") == ["10.0.0.1"]
    assert s.calls[-1]["params"] == {"layer": "spine"}
    with pytest.raises(ValueError):
        get_devices_by_layer(client, "core")


def test_add_inventory_sends_list_and_returns_text(client):
    s = _stub(client, 200, "Inventory Added", "text/plain")
    recs = [{"fabricName": "f1", "hostname": "leaf1", "ipAddress": "10.0.0.1", "username": "u", "password": "pw"}]
    assert add_inventory_data(client, recs) == "Inventory Added"
    call = s.calls[-1]
    assert (call["method"], call["url"]) == ("POST", GW + "addInventoryData")
    assert call["json"] == recs


@pytest.mark.parametrize("recs", [[], [{"fabricName": "f1"}], [{"hostname": "h"}]])
def test_add_inventory_validation(client, recs):
    _stub(client, 200, "x", "text/plain")
    with pytest.raises(ValueError):
        add_inventory_data(client, recs)


def test_update_inventory_requires_credentials_unless_configure_no(client):
    s = _stub(client, 200, "Inventory updated", "text/plain")
    with pytest.raises(ValueError, match="password"):
        update_inventory_data(client, [{"fabricName": "f", "hostname": "h", "ipAddress": "1.1.1.1", "username": "u"}])
    assert update_inventory_data(client, [{"fabricName": "f", "hostname": "h", "configure": "NO"}]) == "Inventory updated"
    assert s.calls[-1]["url"] == GW + "updateInventoryData"


def test_edit_inventory_fills_fabric_and_keeps_input(client):
    s = _stub(client, 200, "Inventory updated successfully", "text/plain")
    recs = [{"hostname": "leaf1"}, {"hostname": "leaf2", "fabricName": "f1"}]
    edit_inventory_data(client, "f1", recs)
    call = s.calls[-1]
    assert (call["method"], call["url"]) == ("PATCH", GW + "fabrics/f1/editInventoryData")
    assert [r["fabricName"] for r in call["json"]] == ["f1", "f1"]
    assert "fabricName" not in recs[0]
    with pytest.raises(ValueError):
        edit_inventory_data(client, "f1", [{"hostname": "h", "fabricName": "f2"}])


def test_redact_hides_password():
    out = redact({"hostname": "h", "password": "s3cret"})
    assert out["password"] == "<redacted>" and "s3cret" not in repr(out)


# ── operations ───────────────────────────────────────────────────────────────


def test_operation_webhook_status(client):
    body = {"operationId": "op1", "deliveryStatus": "NO_WEBHOOK", "totalAttempts": 0}
    s = _stub(client, 200, body)
    assert get_operation_webhook_status(client, "op1") == body
    assert s.calls[-1]["url"] == GW + "operations/op1/webhook-status"


def test_operation_webhook_status_not_found(client):
    _stub(client, 404, {})
    with pytest.raises(requests.HTTPError):
        get_operation_webhook_status(client, "nope")


# ── intent ───────────────────────────────────────────────────────────────────


def test_upload_day1_config_multipart(client, tmp_path):
    f = tmp_path / "intent.yaml"
    f.write_text("fabric: f1\n")
    s = _stub(client, 200, "intent.yaml_20261221101010", "text/plain")
    assert upload_day1_config(client, str(f), validateOnly=True) == "intent.yaml_20261221101010"
    call = s.calls[-1]
    assert (call["method"], call["url"]) == ("POST", GW + "uploadDay1Config")
    assert call["files"] == {"file": ("intent.yaml", b"fabric: f1\n")}
    assert call["data"] == {"validateOnly": "true"}
    assert call["json"] is None


def test_upload_day1_config_default_sends_no_flag(client, tmp_path):
    f = tmp_path / "i.yaml"
    f.write_text("x")
    s = _stub(client, 200, "i.yaml_1", "text/plain")
    upload_day1_config(client, str(f))
    assert s.calls[-1]["data"] is None


def test_day1_config_status_and_split(client):
    items = [
        {"hostname": "leaf1", "ip": "10.0.0.1", "config_status": "1", "verification_status": "1"},
        {"isorchestrationover": True, "fabricName": "f1"},
    ]
    s = _stub(client, 200, items)
    got = get_day1_config_status(client, "i1")
    assert s.calls[-1]["params"] == {"intentName": "i1"}
    split = split_day1_config_status(got)
    assert split["isorchestrationover"] is True and split["fabricName"] == "f1"
    assert [d["hostname"] for d in split["devices"]] == ["leaf1"]
    with pytest.raises(ValueError):
        get_day1_config_status(client, " ")


def test_intent_validation_returns_single_result(client):
    _stub(client, 200, [{"status": False, "logs": "leaf count mismatch"}])
    assert get_intent_validation(client, "i1") == {"status": False, "logs": "leaf count mismatch"}


def test_derivation_logs(client):
    rows = [{"ip": "10.0.0.1", "orchestrated_config": "cfg", "derieved_config": "why"}]
    s = _stub(client, 200, rows)
    assert get_intent_derivation_logs(client, "10.0.0.1") == rows
    assert s.calls[-1]["params"] == {"device": "10.0.0.1"}


def test_ui_object_round_trip(client):
    intent = {"name": "i1", "devices": [{"devicefacts": {"ipAddress": "10.0.0.1"}}], "isBGP_U": True}
    s = _stub(client, 200, intent)
    assert get_ui_object(client, name="i1") == intent
    assert s.calls[-1]["params"] == {"name": "i1"}
    get_ui_object(client)
    assert s.calls[-1]["params"] is None

    s = _stub(client, 200, "Object stored successfully", "text/plain")
    assert upload_ui_object(client, intent) == "Object stored successfully"
    assert s.calls[-1]["json"] == intent
    with pytest.raises(ValueError):
        upload_ui_object(client, {"devices": []})


def test_plain_text_reads(client):
    s = _stub(client, 200, "intent.yaml_20261221101010", "text/plain")
    assert get_last_orchestrated_intent_name(client) == "intent.yaml_20261221101010"
    assert s.calls[-1]["url"] == GW + "getLastOrchestratedIntentName"
    _stub(client, 200, "uploadStatus", "text/plain")
    assert get_upload_status(client) == "uploadStatus"
