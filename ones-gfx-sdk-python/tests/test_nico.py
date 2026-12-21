"""Unit tests for the NICo (NVIDIA Infra Controller) APIs.

Every route of FM's NicoController under /fabrics/{f}/nico. Which of them go
through the gateway and which straight to FM is the routing table's concern
(``ones_gfx._fm_direct``), so these tests check only the path suffix, method,
query and body. The modules are called directly, not via package exports.
"""
from __future__ import annotations

import json

import pytest
import requests

from ones_gfx import Client
from ones_gfx.apis.check_nico_connection import check_nico_connection
from ones_gfx.apis.delete_nico_config import delete_nico_config
from ones_gfx.apis.get_nico_config import get_nico_config
from ones_gfx.apis.get_nico_status import get_nico_status
from ones_gfx.apis.get_nico_tenant import get_nico_tenant
from ones_gfx.apis.list_nico_machines import list_nico_machines
from ones_gfx.apis.list_nico_servers import list_nico_servers
from ones_gfx.apis.map_nico_server import map_nico_server
from ones_gfx.apis.map_nico_servers import map_nico_servers
from ones_gfx.apis.save_nico_config import save_nico_config
from ones_gfx.apis.sync_nico import sync_nico

BASE_URL = "https://ones.example:8089"


def _response(status: int, body: object) -> requests.Response:
    resp = requests.Response()
    resp.status_code = status
    resp._content = json.dumps(body).encode()
    resp.headers["Content-Type"] = "application/json"
    return resp


class StubSession:
    def __init__(self, response: requests.Response):
        self.response = response
        self.calls: list[dict] = []

    def request(self, **kwargs):
        self.calls.append(kwargs)
        return self.response

    def close(self) -> None:
        pass


@pytest.fixture
def client():
    return Client(baseUrl=BASE_URL, authToken="tok")


def _stub(client: Client, body: object, status: int = 200) -> StubSession:
    session = StubSession(_response(status, body))
    client._session = session
    return session


def _sent(session: StubSession, method: str, suffix: str) -> dict:
    call = session.calls[-1]
    assert call["method"] == method
    assert call["url"].endswith("/" + suffix), call["url"]
    return call


def test_get_nico_config(client):
    data = {"configured": True, "config": {"fabricName": "F", "mode": "ONES_DRIVEN", "clientSecretConfigured": True}}
    s = _stub(client, data)
    assert get_nico_config(client, "F") == data
    call = _sent(s, "GET", "fabrics/F/nico/config")
    assert call["json"] is None


def test_save_nico_config_external_sends_no_credentials(client):
    s = _stub(client, {"fabricName": "F", "mode": "EXTERNAL", "siteId": "s1"})
    out = save_nico_config(client, "F", mode="EXTERNAL", siteId="s1")
    assert out["mode"] == "EXTERNAL"
    assert _sent(s, "PUT", "fabrics/F/nico/config")["json"] == {"mode": "EXTERNAL", "siteId": "s1"}


def test_save_nico_config_ones_driven(client):
    s = _stub(client, {"fabricName": "F", "mode": "ONES_DRIVEN"})
    save_nico_config(
        client, "F", apiUrl="https://nico", tokenUrl="https://idp", clientId="c",
        clientSecret="s3cret", providerOrg="p", tenantOrg="t",
    )
    assert _sent(s, "PUT", "fabrics/F/nico/config")["json"] == {
        "apiUrl": "https://nico", "tokenUrl": "https://idp", "clientId": "c",
        "clientSecret": "s3cret", "providerOrg": "p", "tenantOrg": "t",
    }


def test_delete_nico_config(client):
    s = _stub(client, {"success": True})
    assert delete_nico_config(client, "F") == {"success": True}
    _sent(s, "DELETE", "fabrics/F/nico/config")


def test_check_nico_connection_omits_empty_secret(client):
    s = _stub(client, {"success": False, "message": "invalid_client"})
    out = check_nico_connection(
        client, "F", apiUrl="https://nico", tokenUrl="https://idp", clientId="c", providerOrg="p", tenantOrg="t",
    )
    assert out["success"] is False
    body = _sent(s, "POST", "fabrics/F/nico/test")["json"]
    assert "clientSecret" not in body and body["apiUrl"] == "https://nico"


def test_check_nico_connection_mode_mismatch_raises(client):
    _stub(client, {"success": False, "message": "EXTERNAL mode", "code": "NICO_MODE_MISMATCH"}, status=409)
    with pytest.raises(requests.HTTPError):
        check_nico_connection(client, "F", apiUrl="a", tokenUrl="b", clientId="c", providerOrg="p", tenantOrg="t")


def test_list_nico_machines_and_servers(client):
    machines = [{"machineId": "m1", "status": "Ready", "free": True, "hasDpu": True, "mappedServer": None}]
    s = _stub(client, machines)
    assert list_nico_machines(client, "F") == machines
    _sent(s, "GET", "fabrics/F/nico/machines")

    rows = [{"serverName": "server1", "machineId": "m1", "interfaceIps": '{"pf":"10.0.0.2"}'}]
    s = _stub(client, rows)
    assert list_nico_servers(client, "F") == rows
    _sent(s, "GET", "fabrics/F/nico/servers")


def test_map_nico_servers_bulk(client):
    entries = [{"serverName": "s1", "machineId": "m1"}, {"serverName": "s2", "serial": "SN2"}]
    s = _stub(client, entries)
    assert map_nico_servers(client, "F", servers=entries) == entries
    assert _sent(s, "PUT", "fabrics/F/nico/servers")["json"] == entries


def test_map_nico_server_sends_only_given_identifiers(client):
    s = _stub(client, {"serverName": "server1", "machineId": "m1"})
    map_nico_server(client, "F", "server1", bmcMac="AA:BB")
    assert _sent(s, "PUT", "fabrics/F/nico/servers/server1")["json"] == {"bmcMac": "AA:BB"}


def test_get_nico_tenant_and_status(client):
    view = {"mode": "EXTERNAL", "state": "ACTIVE", "tenant": {"vpcId": "v1"}, "servers": [], "borderSynced": True}
    s = _stub(client, view)
    assert get_nico_tenant(client, "F", "t1") == view
    _sent(s, "GET", "fabrics/F/nico/tenants/t1")

    status = {"fabric": "F", "mode": "EXTERNAL", "tenants": [], "servers": {"mapped": 0, "allocated": 0, "free": []}, "warnings": []}
    s = _stub(client, status)
    assert get_nico_status(client, "F") == status
    _sent(s, "GET", "fabrics/F/nico/status")


def test_sync_nico_is_always_dry_run_and_keeps_none_apart_from_empty(client):
    plan = {"dryRun": True, "inSync": False, "plan": [{"step": 1, "method": "DELETE", "path": "/fabrics/F/tenants/old", "reason": "not in the snapshot"}], "conflicts": []}
    s = _stub(client, plan)
    assert sync_nico(client, "F", tenants=[]) == plan
    call = _sent(s, "POST", "fabrics/F/nico/sync")
    # No dryRun query: FM defaults it to true, and the gateway would duplicate it.
    assert not call.get("params")
    # tenants=[] is compared (deletes every Mode A tenant); the None lists are left out.
    assert call["json"] == {"tenants": []}


def test_sync_nico_sends_a_body_even_when_empty(client):
    s = _stub(client, {"dryRun": True, "inSync": True, "plan": [], "conflicts": []})
    sync_nico(client, "F")
    # FM's @RequestBody is required: an empty snapshot is {} not no body.
    assert _sent(s, "POST", "fabrics/F/nico/sync")["json"] == {}
