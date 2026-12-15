"""Unit tests for network policy create and patch with traffic rules.

No network: the client's requests session is replaced with a stub that
records each request and replies with a canned response.
"""
from __future__ import annotations

import json

import pytest
import requests

from ones_gfx import Client, create_network_policy, patch_network_policy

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

    def request(self, **kwargs):
        self.calls.append(kwargs)
        resp = requests.Response()
        resp.status_code = 200
        resp._content = json.dumps({"status": "success", "data": {"policyName": NAME}}).encode()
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
