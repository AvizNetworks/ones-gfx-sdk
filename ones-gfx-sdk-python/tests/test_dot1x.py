"""Unit tests for the 802.1X (dot1x) APIs (GFX-7139).

The gateway does not proxy the 802.1X routes, so they go straight to Fabric
Manager; tenant create keeps going through the gateway.

No network: the client's requests session is replaced with a stub that
records each request and replies with a canned response (or one computed from
the request, for session paging).
"""
from __future__ import annotations

import json
from typing import Callable

import pytest
import requests

from ones_gfx import (
    MAX_DOT1X_SESSION_PAGE_SIZE,
    Client,
    Tenant,
    create_tenant,
    delete_dot1x_config,
    dot1x_error_code,
    get_dot1x_config,
    get_dot1x_drift,
    get_dot1x_radius_export,
    get_dot1x_radius_export_freeradius,
    is_direct_route,
    list_all_dot1x_sessions,
    list_dot1x_sessions,
    list_tenant_dot1x_sessions,
    patch_dot1x_config,
    put_dot1x_config,
    reauthenticate_dot1x,
    set_tenant_allocation_mode,
    sync_dot1x_config,
)

BASE_URL = "https://ones.example:8089"
FM_URL = "https://ones.example:8443"  # derived FM-direct base

CONFIG = {
    "radiusServer": {"address": "10.0.0.5", "sharedSecretSet": True, "authPort": 1812, "acctPort": 1813, "vrf": "mgmt"},
    "reauthenticationInterval": 60,
    "reauthTimeoutIgnore": True,
    "txIdentityRequest": {"enabled": True, "delay": 1, "interval": 1},
    "preAuthLldp": "both",
    "version": 7,
    "status": {"state": "applied", "leavesTotal": 2, "leavesApplied": 2, "lastJobId": "job-1",
               "lastAppliedAt": "2026-12-28T10:00:00Z"},
    "tenantCount": 3,
    "dynamicTenantCount": 1,
}
JOB = {"id": "job-2", "type": "dot1x_config.apply", "state": "succeeded",
       "progress": {"total": 2, "succeeded": 1, "noChange": 1, "failed": 0, "skipped": 0, "pending": 0},
       "leaves": [{"hostname": "leaf1", "state": "applied"}, {"hostname": "leaf2", "state": "no_change"}]}
WRITE = {"config": CONFIG, "job": JOB}


def _response(status: int, body: object, content_type: str = "application/json") -> requests.Response:
    resp = requests.Response()
    resp.status_code = status
    if isinstance(body, str):
        resp._content = body.encode()
    else:
        resp._content = json.dumps(body).encode() if body is not None else b""
    resp.headers["Content-Type"] = content_type
    return resp


def _ok(data: object, message: str = "done") -> dict:
    return {"status": "success", "message": message, "data": data}


def _err(code: str, message: str, data: object = None) -> dict:
    return {"status": "error", "message": message, "error": {"code": code, "detail": message}, "data": data}


class StubSession:
    """Records every request; answers with `respond(kwargs)`."""

    def __init__(self, respond: Callable[[dict], requests.Response]):
        self.respond = respond
        self.calls: list[dict] = []

    def request(self, **kwargs):
        self.calls.append(kwargs)
        return self.respond(kwargs)

    def close(self) -> None:
        pass


@pytest.fixture
def client():
    return Client(baseUrl=BASE_URL, authToken="tok")


def _stub(client: Client, status: int, body: object, content_type: str = "application/json") -> StubSession:
    session = StubSession(lambda _: _response(status, body, content_type))
    client._session = session
    return session


# --- routing -----------------------------------------------------------------


@pytest.mark.parametrize(
    "method, path",
    [
        ("GET", "fabrics/F/dot1x/config"),
        ("PUT", "fabrics/F/dot1x/config"),
        ("PATCH", "fabrics/F/dot1x/config"),
        ("DELETE", "fabrics/F/dot1x/config"),
        ("POST", "fabrics/F/dot1x/config/sync"),
        ("GET", "fabrics/F/dot1x/config/drift"),
        ("PATCH", "fabrics/F/tenants/t1/allocation-mode"),
        ("GET", "fabrics/F/dot1x/sessions?limit=500"),
        ("GET", "fabrics/F/tenants/t1/dot1x/sessions"),
        ("POST", "fabrics/F/tenants/t1/dot1x/reauthenticate"),
        ("GET", "fabrics/F/dot1x/radius-export"),
    ],
)
def test_dot1x_routes_go_direct(method, path):
    assert is_direct_route(method, path)


def test_tenant_create_stays_on_gateway():
    assert not is_direct_route("POST", "fabrics/F/tenants")


# --- configuration -------------------------------------------------------------


def test_get_dot1x_config(client):
    session = _stub(client, 200, _ok(CONFIG))
    assert get_dot1x_config(client, "F") == CONFIG
    call = session.calls[0]
    assert call["method"] == "GET"
    assert call["url"] == f"{FM_URL}/fabrics/F/dot1x/config"
    assert call["json"] is None
    assert call["headers"]["authorization"] == "tok"
    assert "If-Match" not in call["headers"]


def test_put_dot1x_config_create_sends_only_what_is_set(client):
    session = _stub(client, 201, _ok(WRITE))
    result = put_dot1x_config(client, "F", radiusServer={"address": "10.0.0.5", "sharedSecret": "s3cret"},
                              preAuthLldp="egress", onFailure="continue")
    assert result == WRITE
    call = session.calls[0]
    assert call["method"] == "PUT"
    assert call["url"] == f"{FM_URL}/fabrics/F/dot1x/config"
    assert call["params"] is None
    assert call["json"] == {
        "radiusServer": {"address": "10.0.0.5", "sharedSecret": "s3cret"},
        "preAuthLldp": "egress",
        "onFailure": "continue",
    }
    assert "If-Match" not in call["headers"]


def test_put_dot1x_config_replace_with_every_option(client):
    session = _stub(client, 200, _ok(WRITE))
    put_dot1x_config(
        client, "F",
        radiusServer={"address": "10.0.0.6", "sharedSecret": "x", "authPort": 1645, "acctPort": 1646, "vrf": "default"},
        reauthenticationInterval=0,
        reauthTimeoutIgnore=False,
        txIdentityRequest={"enabled": False, "delay": 5, "interval": 30},
        preAuthLldp="none",
        version=7,
        acknowledgeDisruption=True,
        dryRun=True,
        idempotency_key="k1",
    )
    call = session.calls[0]
    assert call["headers"]["If-Match"] == '"7"'  # FM's ETag form
    assert call["headers"]["Idempotency-Key"] == "k1"
    assert call["params"] == {"acknowledgeDisruption": "true", "dry_run": "true"}
    # Zero values set explicitly are sent.
    assert call["json"]["reauthenticationInterval"] == 0
    assert call["json"]["reauthTimeoutIgnore"] is False
    assert call["json"]["txIdentityRequest"] == {"enabled": False, "delay": 5, "interval": 30}


def test_put_dot1x_config_any_version(client):
    session = _stub(client, 200, _ok(WRITE))
    put_dot1x_config(client, "F", radiusServer={"address": "a", "sharedSecret": "b"}, version=3, anyVersion=True)
    assert session.calls[0]["headers"]["If-Match"] == "*"


def test_patch_dot1x_config_sends_only_changes(client):
    session = _stub(client, 200, _ok(WRITE))
    patch_dot1x_config(client, "F", version=7, reauthenticationInterval=120, acknowledgeDisruption=True)
    call = session.calls[0]
    assert call["method"] == "PATCH"
    assert call["url"] == f"{FM_URL}/fabrics/F/dot1x/config"
    assert call["headers"]["If-Match"] == '"7"'
    assert call["params"] == {"acknowledgeDisruption": "true"}
    assert call["json"] == {"reauthenticationInterval": 120}


def test_delete_dot1x_config(client):
    removed = {"config": None, "job": {**JOB, "type": "dot1x_config.delete"}}
    session = _stub(client, 200, _ok(removed))
    assert delete_dot1x_config(client, "F", version=9, onFailure="continue") == removed
    call = session.calls[0]
    assert call["method"] == "DELETE"
    assert call["url"] == f"{FM_URL}/fabrics/F/dot1x/config"
    assert call["headers"]["If-Match"] == '"9"'
    assert call["json"] == {"onFailure": "continue"}

    delete_dot1x_config(client, "F", version=9)
    assert session.calls[1]["json"] is None


def test_sync_dot1x_config(client):
    session = _stub(client, 200, _ok(WRITE))
    sync_dot1x_config(client, "F")
    call = session.calls[0]
    assert call["method"] == "POST"
    assert call["url"] == f"{FM_URL}/fabrics/F/dot1x/config/sync"
    assert call["json"] is None
    assert "If-Match" not in call["headers"]

    sync_dot1x_config(client, "F", onFailure="stop")
    assert session.calls[1]["json"] == {"onFailure": "stop"}


def test_async_write_with_webhook(client):
    accepted = {"config": CONFIG, "job": {**JOB, "state": "queued"}, "operationId": "job-2", "webhookRegistered": True}
    session = _stub(client, 202, _ok(accepted, "802.1X configuration job accepted."))
    result = sync_dot1x_config(client, "F", prefer="respond-async", enableWebhook=True,
                               webhookUrl="http://hook:8000/x", webhookEvents=["dot1x_config.sync"])
    assert result["operationId"] == "job-2"
    call = session.calls[0]
    assert call["headers"]["Prefer"] == "respond-async"
    assert call["json"] == {"enableWebhook": True, "webhookUrl": "http://hook:8000/x",
                            "webhookEvents": ["dot1x_config.sync"]}


def test_get_dot1x_drift(client):
    drift = {"leaves": [{"hostname": "leaf1", "state": "in_sync"},
                        {"hostname": "leaf2", "state": "drifted", "differences": ["reauth-period: 30 != 60"]}]}
    session = _stub(client, 200, _ok(drift, "Drift checked."))
    assert get_dot1x_drift(client, "F") == drift
    assert session.calls[0]["url"] == f"{FM_URL}/fabrics/F/dot1x/config/drift"


# --- errors ----------------------------------------------------------------------


@pytest.mark.parametrize(
    "status, code, call",
    [
        (404, "DOT1X_NOT_CONFIGURED", lambda c: get_dot1x_config(c, "F")),
        (412, "PRECONDITION_FAILED", lambda c: patch_dot1x_config(c, "F", version=1, preAuthLldp="none")),
        (428, "PRECONDITION_REQUIRED", lambda c: delete_dot1x_config(c, "F")),
        (409, "DISRUPTION_NOT_ACKNOWLEDGED", lambda c: patch_dot1x_config(c, "F", version=1, reauthenticationInterval=5)),
        (409, "FABRIC_NOT_DEPLOYED", lambda c: sync_dot1x_config(c, "F")),
        (409, "DYNAMIC_TENANTS_EXIST", lambda c: delete_dot1x_config(c, "F", version=1)),
        (400, "VALIDATION_FAILED", lambda c: list_dot1x_sessions(c, "F", state="up")),
        (502, "SWITCH_UNREACHABLE", lambda c: get_dot1x_drift(c, "F")),
    ],
)
def test_errors_carry_fm_code(client, status, code, call):
    _stub(client, status, _err(code, "nope"))
    with pytest.raises(requests.HTTPError) as excinfo:
        call(client)
    assert excinfo.value.response.status_code == status
    assert dot1x_error_code(excinfo.value) == code


def test_failed_job_keeps_data(client):
    data = {"config": CONFIG, "job": {**JOB, "state": "failed",
            "leaves": [{"hostname": "leaf2", "state": "failed", "errorCode": "NVUE_APPLY_FAILED", "message": "rejected"}]}}
    _stub(client, 502, _err("NVUE_APPLY_FAILED", "1 of 2 leaf(s) failed.", data))
    with pytest.raises(requests.HTTPError) as excinfo:
        sync_dot1x_config(client, "F")
    assert dot1x_error_code(excinfo.value) == "NVUE_APPLY_FAILED"
    assert excinfo.value.response.json()["data"]["job"]["leaves"][0]["hostname"] == "leaf2"


def test_dot1x_error_code_without_api_body():
    assert dot1x_error_code(ValueError("x")) is None
    assert dot1x_error_code(requests.HTTPError(response=_response(500, "oops", "text/plain"))) is None


# --- tenant allocation mode -------------------------------------------------------


def test_set_tenant_allocation_mode(client):
    data = {"fabricName": "F", "tenantName": "t1", "allocationMode": "dynamic"}
    session = _stub(client, 200, _ok(data, "Tenant allocation mode set."))
    assert set_tenant_allocation_mode(client, "F", "t1", allocationMode="dynamic") == data
    call = session.calls[0]
    assert call["method"] == "PATCH"
    assert call["url"] == f"{FM_URL}/fabrics/F/tenants/t1/allocation-mode"
    assert call["json"] == {"allocationMode": "dynamic"}


def test_create_tenant_allocation_mode(client):
    session = _stub(client, 200, _ok("tenant t1 created"))
    create_tenant(client, "F", tenantName="t1", allocationMode="dynamic")
    call = session.calls[0]
    assert call["url"] == f"{BASE_URL}/api/fm/fabrics/F/tenants"  # still through the gateway
    assert call["json"] == {"tenantName": "t1", "allocationMode": "dynamic"}

    create_tenant(client, "F", tenantName="t1")
    assert "allocationMode" not in session.calls[1]["json"]


def test_tenant_model_allocation_mode():
    assert Tenant.from_api({"name": "t1", "allocationMode": "dynamic"}).allocation_mode == "dynamic"
    assert Tenant.from_api({"name": "t1"}).allocation_mode is None


# --- sessions -----------------------------------------------------------------------


SESSION = {"hostname": "leaf1", "interface": "swp1", "serverName": "srv1", "tenantName": "t1",
           "expectedVrf": "t1-vrf", "state": "bound", "actualVrf": "t1-vrf", "macAddress": "aa:bb:cc:dd:ee:ff"}


def test_list_dot1x_sessions_filters(client):
    page = {"sessions": [SESSION], "total": 1, "unreachableLeaves": ["leaf9"]}
    session = _stub(client, 200, _ok(page))
    assert list_dot1x_sessions(client, "F", tenantName="t1", hostname="leaf1", serverName="srv1", state="bound",
                               includeUnallocated=True, limit=50, cursor="c1") == page
    call = session.calls[0]
    assert call["url"] == f"{FM_URL}/fabrics/F/dot1x/sessions"
    assert call["params"] == {"tenantName": "t1", "hostname": "leaf1", "serverName": "srv1", "state": "bound",
                              "includeUnallocated": "true", "limit": 50, "cursor": "c1"}

    list_dot1x_sessions(client, "F", includeUnallocated=False)
    assert session.calls[1]["params"] == {"includeUnallocated": "false"}

    list_dot1x_sessions(client, "F")
    assert session.calls[2]["params"] is None


def test_list_tenant_dot1x_sessions(client):
    session = _stub(client, 200, _ok({"sessions": [], "total": 0}))
    list_tenant_dot1x_sessions(client, "F", "t1", state="rejected")
    call = session.calls[0]
    assert call["url"] == f"{FM_URL}/fabrics/F/tenants/t1/dot1x/sessions"
    assert call["params"] == {"state": "rejected"}


def test_list_all_dot1x_sessions_follows_cursor(client):
    nxt = {None: "c1", "c1": "c2", "c2": None}

    def respond(kwargs):
        cursor = (kwargs["params"] or {}).get("cursor")
        page = {"sessions": [{**SESSION, "hostname": f"leaf-{cursor}"}], "total": 3, "unreachableLeaves": ["leaf9"]}
        if nxt[cursor]:
            page["nextCursor"] = nxt[cursor]
        return _response(200, _ok(page))

    session = StubSession(respond)
    client._session = session
    result = list_all_dot1x_sessions(client, "F")
    assert [s["hostname"] for s in result["sessions"]] == ["leaf-None", "leaf-c1", "leaf-c2"]
    assert result["total"] == 3
    assert result["unreachableLeaves"] == ["leaf9"]
    assert len(session.calls) == 3
    assert all(c["params"]["limit"] == MAX_DOT1X_SESSION_PAGE_SIZE for c in session.calls)


def test_list_all_dot1x_sessions_stops_on_repeated_cursor(client):
    session = _stub(client, 200, _ok({"sessions": [], "total": 0, "nextCursor": "same"}))
    list_all_dot1x_sessions(client, "F", tenantName="t1", limit=10)
    assert len(session.calls) == 2
    assert session.calls[0]["url"] == f"{FM_URL}/fabrics/F/tenants/t1/dot1x/sessions"


# --- re-authentication ---------------------------------------------------------------


def test_reauthenticate_dot1x(client):
    result = {"tenantName": "t1", "deauthenticated": 1, "skipped": 0, "failed": 0,
              "ports": [{"hostname": "leaf1", "interface": "swp1", "result": "deauthenticated"}]}
    session = _stub(client, 200, _ok(result))
    ports = [{"hostname": "leaf1", "interface": "swp1"}]
    assert reauthenticate_dot1x(client, "F", "t1", ports=ports, force=True) == result
    call = session.calls[0]
    assert call["method"] == "POST"
    assert call["url"] == f"{FM_URL}/fabrics/F/tenants/t1/dot1x/reauthenticate"
    assert call["params"] == {"force": "true"}
    assert call["json"] == {"ports": ports}

    reauthenticate_dot1x(client, "F", "t1")
    assert session.calls[1]["params"] is None
    assert session.calls[1]["json"] is None


def test_reauthenticate_failure_keeps_port_results(client):
    data = {"tenantName": "t1", "deauthenticated": 0, "skipped": 0, "failed": 1,
            "ports": [{"hostname": "leaf1", "interface": "swp1", "result": "failed", "errorCode": "SWITCH_UNREACHABLE"}]}
    _stub(client, 502, _err("SWITCH_UNREACHABLE", "1 session(s) or port(s) could not be re-authenticated.", data))
    with pytest.raises(requests.HTTPError) as excinfo:
        reauthenticate_dot1x(client, "F", "t1")
    assert dot1x_error_code(excinfo.value) == "SWITCH_UNREACHABLE"
    assert excinfo.value.response.json()["data"]["ports"][0]["result"] == "failed"


# --- RADIUS export ---------------------------------------------------------------------


def test_get_dot1x_radius_export(client):
    export = {"vendor": {"name": "Nvidia", "id": 5703, "attribute": "Nvidia-VRF-Name", "attributeId": 2, "type": "string"},
              "clients": [{"hostname": "leaf1", "nasIpAddress": "10.1.1.1", "nasIdentifier": "leaf1"}],
              "portMappings": [{"nasIdentifier": "leaf1", "nasPortId": "swp1", "vrfName": "t1-vrf",
                                "tenantName": "t1", "serverName": "srv1"}]}
    session = _stub(client, 200, _ok(export, "RADIUS export retrieved."))
    assert get_dot1x_radius_export(client, "F") == export
    call = session.calls[0]
    assert call["url"] == f"{FM_URL}/fabrics/F/dot1x/radius-export"
    assert call["params"] is None


def test_get_dot1x_radius_export_freeradius(client):
    text = "# FreeRADIUS export for F\nclient leaf1 {\n  ipaddr = 10.1.1.1\n}\n"
    session = _stub(client, 200, text, "text/plain")
    assert get_dot1x_radius_export_freeradius(client, "F") == text
    call = session.calls[0]
    assert call["params"] == {"format": "freeradius"}
    assert "text/plain" in call["headers"]["Accept"]
