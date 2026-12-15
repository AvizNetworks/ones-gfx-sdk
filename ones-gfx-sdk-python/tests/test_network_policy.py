"""Unit tests for network policy create, patch (with traffic rules) and delete.

No network: the client's requests session is replaced with a stub that
records each request and replies with a canned response.
"""
from __future__ import annotations

import json

import pytest
import requests

from ones_gfx import (
    Client,
    NotAuthenticatedError,
    create_network_policy,
    delete_network_policy,
    patch_network_policy,
)

FABRIC = "Fab101"
NAME = "a-to-b"
SOURCE = {"type": "tenant", "tenantName": "tenant-a"}
DEST = {"type": "service", "tenantName": "tenant-b", "serviceName": "db", "endpoints": ["10.20.1.21"]}
RULES = [
    {"protocol": "tcp", "port": "5432"},
    {"protocol": "udp", "port": "8000-8100", "sourcePort": "53", "action": "deny"},
    {"protocol": "icmp"},
]


class StubSession:
    def __init__(self):
        self.calls: list[dict] = []
        self.status = 200
        self.body: dict = {"status": "success", "data": {"policyName": NAME}}

    def request(self, **kwargs):
        self.calls.append(kwargs)
        resp = requests.Response()
        resp.status_code = self.status
        resp._content = json.dumps(self.body).encode()
        resp.headers["Content-Type"] = "application/json"
        return resp

    def close(self) -> None:
        pass


@pytest.fixture
def stub():
    client = Client(baseUrl="https://ones.example", authToken="tok")
    session = StubSession()
    client._session = session
    return client, session


def test_create_network_policy_sends_rules(stub):
    client, session = stub
    create_network_policy(client, FABRIC, policyName=NAME, source=SOURCE, destination=DEST, rules=RULES)

    call = session.calls[-1]
    assert call["method"] == "POST"
    assert call["url"].endswith(f"/fabrics/{FABRIC}/networkpolicy")
    assert call["json"] == {
        "policy": {"name": NAME},
        "spec": {"source": SOURCE, "destination": DEST, "traffic": {"rules": RULES}},
    }


def test_patch_network_policy_sends_rules(stub):
    client, session = stub
    patch_network_policy(client, FABRIC, NAME, source=SOURCE, destination=DEST, rules=RULES[:1])

    call = session.calls[-1]
    assert call["method"] == "PATCH"
    assert call["url"].endswith(f"/fabrics/{FABRIC}/networkpolicy/{NAME}")
    assert call["json"]["spec"]["traffic"] == {"rules": RULES[:1]}


# FM rejects a traffic block with no rules, and callers that pass no rules
# must send what they sent before.
@pytest.mark.parametrize("rules", [None, []])
def test_no_rules_sends_no_traffic_block(stub, rules):
    client, session = stub
    create_network_policy(client, FABRIC, policyName=NAME, source=SOURCE, destination=DEST, rules=rules)
    patch_network_policy(client, FABRIC, NAME, source=SOURCE, destination=DEST, rules=rules)

    for call in session.calls:
        assert call["json"] == {"policy": {"name": NAME}, "spec": {"source": SOURCE, "destination": DEST}}


def test_delete_network_policy_sends_request(stub):
    client, session = stub
    assert delete_network_policy(client, FABRIC, NAME) == {"policyName": NAME}

    assert len(session.calls) == 1
    call = session.calls[0]
    assert call["method"] == "DELETE"
    assert call["url"].endswith(f"/fabrics/{FABRIC}/networkpolicy/{NAME}")
    assert call["json"] is None


# A caller cleaning up must be able to tell "already gone" (404) from a
# failed delete.
@pytest.mark.parametrize(
    "status, code",
    [(404, "NETWORK_POLICY_NOT_FOUND"), (404, "FABRIC_NOT_FOUND"), (500, None)],
)
def test_delete_network_policy_raises_on_error(stub, status, code):
    client, session = stub
    session.status = status
    session.body = {"status": "error", "message": "delete failed"}
    if code:
        session.body["error"] = {"code": code}

    with pytest.raises(requests.HTTPError) as excinfo:
        delete_network_policy(client, FABRIC, NAME)
    assert excinfo.value.response.status_code == status
    assert excinfo.value.response.json().get("error", {}).get("code") == code


def test_delete_network_policy_requires_authentication():
    client = Client(baseUrl="https://ones.example")
    session = StubSession()
    client._session = session

    with pytest.raises(NotAuthenticatedError):
        delete_network_policy(client, FABRIC, NAME)
    assert session.calls == []


# Cleanup: the name create returns is the one delete removes, rules included.
def test_create_then_delete_cleans_up(stub):
    client, session = stub
    ref = create_network_policy(client, FABRIC, policyName=NAME, source=SOURCE, destination=DEST, rules=RULES)
    delete_network_policy(client, FABRIC, ref["policyName"])

    assert [(c["method"], c["url"].split("/fabrics/", 1)[1]) for c in session.calls] == [
        ("POST", f"{FABRIC}/networkpolicy"),
        ("DELETE", f"{FABRIC}/networkpolicy/{NAME}"),
    ]
