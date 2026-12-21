"""Unit tests for the GPU inventory, GPU auto-allocation and host-tenant APIs.

GET getAllGpusList / getGpusByHost / gpuAllocationHistory, POST
autoAllocateGpusToTenants, and the host-based (HBN) tenant routes. The gateway
proxies every one of them, so all go through /api/fm/.
"""
from __future__ import annotations

import json

import pytest
import requests

from ones_gfx import Client
from ones_gfx.apis.add_host_tenant import add_host_tenant
from ones_gfx.apis.auto_allocate_gpus import auto_allocate_gpus
from ones_gfx.apis.delete_host_tenant import delete_host_tenant
from ones_gfx.apis.get_all_gpus import get_all_gpus
from ones_gfx.apis.get_gpu_allocation_history import get_gpu_allocation_history
from ones_gfx.apis.get_gpus_by_host import get_gpus_by_host
from ones_gfx.apis.list_host_tenants import list_host_tenants
from ones_gfx.apis.update_hosts import update_hosts

BASE_URL = "https://ones.example:8089"
FM = f"{BASE_URL}/api/fm"


def _json(status: int, body: object) -> requests.Response:
    resp = requests.Response()
    resp.status_code = status
    resp._content = json.dumps(body).encode()
    resp.headers["Content-Type"] = "application/json"
    return resp


def _text(status: int, body: str) -> requests.Response:
    resp = requests.Response()
    resp.status_code = status
    resp._content = body.encode()
    resp.headers["Content-Type"] = "text/plain;charset=UTF-8"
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


def _stub(client: Client, response: requests.Response) -> StubSession:
    stub = StubSession(response)
    client._session = stub
    return stub


GPU_ROW = {
    "id": 7, "gpuPort": "G0", "gpuHostname": "hgx-su00-h01", "gpuStatus": "Allocated",
    "gpuLeafInt": "swp1", "suId": 0, "leafHostname": "leaf1", "leafIpAddress": "10.0.0.1",
    "tenantName": "t1", "fabricName": "Fab101", "config_status": "1",
    "lastConfiguredTenant": "t1", "isAnyTenantInDeletingState": False,
}


def test_get_all_gpus(client):
    stub = _stub(client, _json(200, [GPU_ROW]))
    assert get_all_gpus(client, "Fab101") == [GPU_ROW]
    call = stub.calls[0]
    assert call["method"] == "GET"
    assert call["url"] == f"{FM}/getAllGpusList/Fab101"


def test_get_gpus_by_host_puts_host_first_in_path(client):
    stub = _stub(client, _json(200, [GPU_ROW]))
    get_gpus_by_host(client, "Fab101", "hgx-su00-h01")
    assert stub.calls[0]["url"] == f"{FM}/getGpusByHost/hgx-su00-h01/Fab101"


def test_get_gpu_allocation_history(client):
    row = {"id": 1, "suNumber": 0, "hostName": "hgx-su00-h01", "gpusAdded": "G0,G1",
           "gpusRemoved": None, "tenantName": "t1", "fabricName": "Fab101"}
    stub = _stub(client, _json(200, [row]))
    assert get_gpu_allocation_history(client, "Fab101", "t1") == [row]
    assert stub.calls[0]["method"] == "GET"
    assert stub.calls[0]["url"] == f"{FM}/fabrics/Fab101/tenants/t1/gpuAllocationHistory"
    assert stub.calls[0]["params"] is None

    _stub(client, _json(200, []))
    assert get_gpu_allocation_history(client, "Fab101", "t1") == []


def test_auto_allocate_gpus(client):
    suid = {"0": {"hgx-su00-h01": {"gpus": ["G0"]}}}
    stub = _stub(client, _json(200, True))
    assert auto_allocate_gpus(client, "Fab101", "t1", autoAllocationDevicesNeed=8, suid=suid) is True
    call = stub.calls[0]
    assert call["method"] == "POST"
    assert call["url"] == f"{FM}/autoAllocateGpusToTenants"
    assert call["json"] == {"fabricName": "Fab101", "tenantName": "t1",
                            "autoAllocationDevicesNeed": 8, "suid": suid}

    _stub(client, _json(200, False))
    assert auto_allocate_gpus(client, "Fab101", "t1", autoAllocationDevicesNeed=8, suid=suid) is False


def test_auto_allocate_gateway_fabric_refused(client):
    _stub(client, _json(409, {"status": "error", "message": "ONES gateway fabric",
                              "error": {"code": "AUTO_ALLOCATION_REQUIRES_TENANT_LIFECYCLE"}}))
    with pytest.raises(requests.HTTPError):
        auto_allocate_gpus(client, "Fab101", "t1", autoAllocationDevicesNeed=8,
                           suid={"0": {"h": {"gpus": []}}})


def test_update_hosts(client):
    stub = _stub(client, _json(200, True))
    assert update_hosts(client, "Fab101", "ht1", hostAction="ADD", hostnames=["h1", "h2"]) is True
    call = stub.calls[0]
    assert call["method"] == "POST"
    assert call["url"] == f"{FM}/updateHosts"
    assert call["json"] == {"hostnames": ["h1", "h2"], "hostAction": "ADD",
                            "tenantName": "ht1", "fabricName": "Fab101"}


def test_add_host_tenant_returns_plain_text(client):
    stub = _stub(client, _text(201, "Tenant created successfully."))
    assert add_host_tenant(client, "Fab101", "ht1", description="web") == "Tenant created successfully."
    call = stub.calls[0]
    assert call["method"] == "POST"
    assert call["url"] == f"{FM}/addHostTenantData"
    assert call["json"] == {"name": "ht1", "fabricName": "Fab101", "description": "web"}

    stub = _stub(client, _text(201, "Tenant created successfully."))
    add_host_tenant(client, "Fab101", "ht1")
    assert "description" not in stub.calls[0]["json"]


def test_add_host_tenant_duplicate(client):
    _stub(client, _text(409, "Tenant with the same name already exists in this fabric."))
    with pytest.raises(requests.HTTPError):
        add_host_tenant(client, "Fab101", "ht1")


def test_delete_host_tenant(client):
    stub = _stub(client, _text(200, "Tenant deleted successfully."))
    assert delete_host_tenant(client, "Fab101", "ht1") == "Tenant deleted successfully."
    assert stub.calls[0]["method"] == "DELETE"
    assert stub.calls[0]["url"] == f"{FM}/delHostTenantData/Fab101/ht1"


def test_list_host_tenants(client):
    row = {"id": 3, "name": "ht1", "hostsAllocated": 0, "vniId": 4003,
           "fabricName": "Fab101", "config_status": "2"}
    stub = _stub(client, _json(200, [row]))
    assert list_host_tenants(client, "Fab101") == [row]
    assert stub.calls[0]["method"] == "GET"
    assert stub.calls[0]["url"] == f"{FM}/getHostTenantsList/Fab101"
