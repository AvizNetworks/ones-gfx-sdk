"""
GET /getGpusByHost/{hostName}/{fabricName}  ->  /api/fm/getGpusByHost/{hostName}/{fabricName}

GPU port rows of one host. Arguments are fabric first, like every other SDK
call; the route puts the host first.
"""
from __future__ import annotations

from ..client import Client
from .get_all_gpus import GpuItem


def get_gpus_by_host(client: Client, fabricName: str, hostName: str) -> list[GpuItem]:
    path = f"getGpusByHost/{hostName}/{fabricName}"
    return client.call_api("GET", path)
