"""Unit tests for the fabric record, fabric simulation, topology and
fabric-wide NetOps APIs."""
from __future__ import annotations

import json

import pytest
import requests

from ones_gfx import Client
from ones_gfx._fm_direct import is_direct_route
from ones_gfx.apis.add_fabric_data import add_fabric_data
from ones_gfx.apis.add_fabric_sim import add_fabric_sim
from ones_gfx.apis.check_topology import check_topology
from ones_gfx.apis.delete_fabric_data import delete_fabric_data
from ones_gfx.apis.delete_fabric_sim import delete_fabric_sim
from ones_gfx.apis.edit_fabric_data import edit_fabric_data
from ones_gfx.apis.get_all_fabric_sims import get_all_fabric_sims
from ones_gfx.apis.get_all_fabrics import get_all_fabrics
from ones_gfx.apis.get_fabric_by_name import get_fabric_by_name
from ones_gfx.apis.get_fabric_sim_by_name import get_fabric_sim_by_name
from ones_gfx.apis.netops_fabric import netops_fabric
from ones_gfx.apis.start_topology_audit import start_topology_audit
from ones_gfx.apis.update_fabric_sim_status import update_fabric_sim_status
from ones_gfx.apis.update_fabric_status import update_fabric_status

BASE_URL = "https://ones.example:8089"
FM_URL = "https://ones.example:8443"
GW = f"{BASE_URL}/api/fm"


def _response(status: int, body: object) -> requests.Response:
    resp = requests.Response()
    resp.status_code = status
    if isinstance(body, str):
        resp._content = body.encode()
        resp.headers["Content-Type"] = "text/plain"
    else:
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


def _stub(client: Client, status: int, body: object) -> StubSession:
    session = StubSession(_response(status, body))
    client._session = session
    return session


FABRIC = {
    "id": 7, "name": "Fab101", "type": "SPECTRUMX", "status": "Deployed", "cnpq": "ucq6",
    "orchestrationStatus": "VERIFICATION_SUCCESS", "numOfSus": 2, "isDPUFabric": True,
    "createdAt": 1766300000000,
}


def test_get_all_fabrics(client):
    session = _stub(client, 200, [FABRIC])
    assert get_all_fabrics(client) == [FABRIC]
    call = session.calls[0]
    assert (call["method"], call["url"], call["json"]) == ("GET", f"{GW}/getAllFabrics", None)


def test_get_fabric_by_name(client):
    session = _stub(client, 200, FABRIC)
    assert get_fabric_by_name(client, "Fab101")["cnpq"] == "ucq6"
    assert session.calls[0]["url"] == f"{GW}/getFabricByName/Fab101"


def test_get_fabric_by_name_404_raises(client):
    session = StubSession(requests.Response())
    session.response.status_code = 404
    session.response._content = b""
    client._session = session
    with pytest.raises(requests.HTTPError):
        get_fabric_by_name(client, "nope")


def test_add_fabric_data_sends_only_given_fields(client):
    session = _stub(client, 200, "Fabric Added")
    msg = add_fabric_data(client, name="Fab101", type="SPECTRUMX", maxNumOfSus=4, hybrid=False, ufmPassword="pw")
    assert msg == "Fabric Added"
    call = session.calls[0]
    assert call["method"] == "POST"
    assert call["url"] == f"{GW}/addFabricData"
    assert call["json"] == {
        "name": "Fab101", "type": "SPECTRUMX", "maxNumOfSus": 4, "hybrid": False, "ufmPasswordEncrypted": "pw",
    }


def test_edit_fabric_data_is_partial(client):
    session = _stub(client, 200, "Fabric updated successfully")
    assert edit_fabric_data(client, "Fab101", cnpq="ucq8") == "Fabric updated successfully"
    call = session.calls[0]
    assert (call["method"], call["url"], call["json"]) == ("PATCH", f"{GW}/fabrics/Fab101/editFabricData", {"cnpq": "ucq8"})


def test_delete_fabric_data(client):
    session = _stub(client, 200, "Fabric deleted successfully")
    assert delete_fabric_data(client, "Fab101") == "Fabric deleted successfully"
    call = session.calls[0]
    assert (call["method"], call["url"], call["json"]) == ("DELETE", f"{GW}/delFabricData/Fab101", None)


def test_update_fabric_status(client):
    session = _stub(client, 200, "Fabric Status Updated")
    update_fabric_status(client, name="Fab101", status="Deployed", intent="fab101.yaml")
    call = session.calls[0]
    assert call["url"] == f"{GW}/updateFabricStatus"
    assert call["json"] == {"name": "Fab101", "status": "Deployed", "intent": "fab101.yaml"}


SIM = {"id": 3, "fabricName": "Fab101", "simulationId": "sim-9", "status": "RUNNING", "uiLink": "https://air/x"}


def test_fabric_sims(client):
    session = _stub(client, 200, "Fabric Simulation Added")
    add_fabric_sim(client, fabricName="Fab101", simulationId="sim-9")
    assert session.calls[-1]["url"] == f"{GW}/addFabricSim"
    assert session.calls[-1]["json"] == {"fabricName": "Fab101", "simulationId": "sim-9"}

    session = _stub(client, 200, [SIM])
    assert get_all_fabric_sims(client) == [SIM]
    assert session.calls[-1]["url"] == f"{GW}/getAllFabricSims"

    session = _stub(client, 200, SIM)
    assert get_fabric_sim_by_name(client, "Fab101")["simulationId"] == "sim-9"
    assert session.calls[-1]["url"] == f"{GW}/getFabricSimByName/Fab101"

    session = _stub(client, 200, "Fabric simulation deleted successfully")
    delete_fabric_sim(client, "Fab101")
    assert (session.calls[-1]["method"], session.calls[-1]["url"]) == ("DELETE", f"{GW}/delFabricSim/Fab101")

    session = _stub(client, 200, "Fabric Simulation Status Updated")
    update_fabric_sim_status(client, name="Fab101", status="STOPPED")
    assert session.calls[-1]["url"] == f"{GW}/updateFabricSimStatus"
    assert session.calls[-1]["json"] == {"name": "Fab101", "status": "STOPPED"}


def test_start_topology_audit_unwraps_operation(client):
    session = _stub(client, 202, {
        "status": "success", "message": "Topology audit accepted.",
        "data": {"operationId": "op-1", "status": "PENDING"},
    })
    assert start_topology_audit(client, "Fab101") == {"operationId": "op-1", "status": "PENDING"}
    call = session.calls[0]
    assert (call["method"], call["url"]) == ("POST", f"{GW}/fabrics/Fab101/topology-audit")


def test_check_topology(client):
    body = {"success": True, "valid": False, "links": [{"device": "leaf1", "status": "FAIL", "message": "mismatch"}]}
    session = _stub(client, 200, body)
    assert check_topology(client, "Fab101") == body
    url = session.calls[0]["url"]
    # The gateway does not proxy this route; once _fm_direct lists it, the
    # call goes straight to FM.
    base = FM_URL if is_direct_route("POST", "fabrics/Fab101/checkTopology") else GW
    assert url == f"{base}/fabrics/Fab101/checkTopology"


def test_netops_fabric(client):
    result = {"success": True, "message": "done", "devices": [
        {"ipAddress": "10.0.0.1", "nos": "sonic", "success": True, "refused": False, "message": "ok"}]}
    session = _stub(client, 200, result)
    params = {"vlanId": 100, "operation": "create"}
    assert netops_fabric(client, "Fab101", action="vlan", params=params) == result
    call = session.calls[0]
    assert call["url"] == f"{GW}/netopsfabric/Fab101"
    assert call["json"] == {"action": "vlan", "params": params}


def test_netops_fabric_failure_carries_verdict(client):
    verdict = {"success": False, "message": "1 of 1 switches failed", "devices": [
        {"ipAddress": "10.0.0.2", "nos": None, "success": False, "refused": False, "message": "ssh timeout"}]}
    _stub(client, 502, verdict)
    with pytest.raises(requests.HTTPError) as exc:
        netops_fabric(client, "Fab101", action="portchange", params={"portList": "Ethernet0", "state": "down"})
    assert exc.value.response.json() == verdict
