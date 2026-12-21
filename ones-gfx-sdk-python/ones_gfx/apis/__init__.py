"""Fabric Manager API functions — one module per endpoint.

Every function routes through ONESClient.call_api, which enforces the
auth guard (login required) and the /api/fm/ path prefix.
"""
from __future__ import annotations

from .create_tenant import create_tenant
from .list_tenants import list_tenants
from .get_tenant import get_tenant
from .update_tenant import update_tenant
from .delete_tenant import delete_tenant
from .get_operation import get_operation
from .get_fabrics import get_fabrics
from .get_inventory_ports import get_inventory_ports
from .get_inventory_hosts import get_inventory_hosts
from .inventory_sync import inventory_sync
from .validate_ufm_creds import validate_ufm_creds
from .update_nmxc_domains import update_nmxc_domains
from .probe_nmxc_domains import probe_nmxc_domains
from .get_nmxc_inventory import get_nmxc_inventory
from .create_vpc_peering import create_vpc_peering
from .delete_vpc_peering import delete_vpc_peering
from .get_fabric_ns_interfaces import get_fabric_ns_interfaces, get_fabric_yaml
from .get_vpc_peering import get_vpc_peering
from .list_tenant_vpc_peerings import list_tenant_vpc_peerings
from .list_vpc_peerings import list_vpc_peerings
from .modify_gpu_allocations import modify_gpu_allocations
from .assign_gpu_ports import assign_gpu_ports
from .get_available_servers import get_available_servers
from .reset_nmxc_domain import reset_nmxc_domain
from .factory_reset_nmxc_domain import factory_reset_nmxc_domain

from .create_shared_services import create_shared_services
from .get_shared_services import get_shared_services
from .delete_shared_services import delete_shared_services
from .list_vf_interfaces import list_vf_interfaces
from .assign_vf_interface import assign_vf_interface
from .unassign_vf_interface import unassign_vf_interface

# --- Network policy (GFX-4721 / GFX-5327 / GFX-5394 / GFX-5536) ---
from .list_network_policies import list_network_policies
from .create_network_policy import create_network_policy
from .patch_network_policy import patch_network_policy
from .delete_network_policy import delete_network_policy
# --- Webhook registration: global, fabric and tenant scopes ---
from .register_webhook import register_webhook
from .list_webhooks import list_webhooks
from .get_webhook import get_webhook
from .update_webhook import update_webhook
from .delete_webhook import delete_webhook
from .register_fabric_webhook import register_fabric_webhook
from .get_fabric_webhook import get_fabric_webhook
from .update_fabric_webhook import update_fabric_webhook
from .delete_fabric_webhook import delete_fabric_webhook
from .register_tenant_webhook import register_tenant_webhook
from .get_tenant_webhook import get_tenant_webhook
from .update_tenant_webhook import update_tenant_webhook
from .delete_tenant_webhook import delete_tenant_webhook
# --- IPAM address queries (GFX-5504) ---
from .get_server_ips import get_server_ips
from .get_tenant_ips import get_tenant_ips
from .get_tenant_compute_ip import get_tenant_compute_ip
# --- Tenant DHCP (GFX-5504 / GFX-5611) ---
from .reconcile_fabric_dhcp import reconcile_fabric_dhcp
from .get_tenant_dhcp import get_tenant_dhcp
from .retry_tenant_dhcp import retry_tenant_dhcp
# --- IPAM configuration (GFX-5229 / GFX-5449) ---
from .get_ipam_config import get_ipam_config
from .update_ipam_config import update_ipam_config
# --- Rail CIDRPools (GFX-5264) ---
from .get_rail_cidr_pools import get_rail_cidr_pools
from .get_rail_cidr_pool import get_rail_cidr_pool
# --- Inventory delete by hostname (GFX-5012) ---

# --- GPU inventory / auto-allocation and host-based (HBN) tenants ---
from .get_all_gpus import get_all_gpus
from .get_gpus_by_host import get_gpus_by_host
from .get_gpu_allocation_history import get_gpu_allocation_history
from .auto_allocate_gpus import auto_allocate_gpus
from .update_hosts import update_hosts
from .add_host_tenant import add_host_tenant
from .delete_host_tenant import delete_host_tenant
from .list_host_tenants import list_host_tenants

# --- NICo integration ---
from .get_nico_config import get_nico_config
from .save_nico_config import save_nico_config
from .delete_nico_config import delete_nico_config
from .check_nico_connection import check_nico_connection
from .list_nico_machines import list_nico_machines
from .list_nico_servers import list_nico_servers
from .map_nico_servers import map_nico_servers
from .map_nico_server import map_nico_server
from .get_nico_tenant import get_nico_tenant
from .get_nico_status import get_nico_status
from .sync_nico import sync_nico

# --- Fabric records, simulations, topology checks, fabric NetOps ---
from .get_all_fabrics import get_all_fabrics
from .get_fabric_by_name import get_fabric_by_name
from .add_fabric_data import add_fabric_data
from .edit_fabric_data import edit_fabric_data
from .delete_fabric_data import delete_fabric_data
from .update_fabric_status import update_fabric_status
from .add_fabric_sim import add_fabric_sim
from .get_all_fabric_sims import get_all_fabric_sims
from .get_fabric_sim_by_name import get_fabric_sim_by_name
from .delete_fabric_sim import delete_fabric_sim
from .update_fabric_sim_status import update_fabric_sim_status
from .start_topology_audit import start_topology_audit
from .check_topology import check_topology
from .netops_fabric import netops_fabric

# --- Inventory records, devices, operation webhook status, Day-1 intent ---
from .get_all_inventory import get_all_inventory
from .get_fabric_inventory import get_fabric_inventory
from .add_inventory_data import add_inventory_data
from .update_inventory_data import update_inventory_data
from .edit_inventory_data import edit_inventory_data
from .get_fabric_devices import get_fabric_devices
from .get_devices_by_layer import get_devices_by_layer
from .get_hosts_list import get_hosts_list
from .get_fm_inventory import get_fm_inventory
from .get_operation_webhook_status import get_operation_webhook_status
from .upload_day1_config import upload_day1_config
from .get_upload_status import get_upload_status
from .get_day1_config_status import get_day1_config_status, split_day1_config_status
from .get_intent_validation import get_intent_validation
from .upload_ui_object import upload_ui_object
from .get_ui_object import get_ui_object
from .get_last_orchestrated_intent_name import get_last_orchestrated_intent_name
from .get_intent_derivation_logs import get_intent_derivation_logs

__all__ = [
    "create_shared_services",
    "get_shared_services",
    "delete_shared_services",
    "list_vf_interfaces",
    "assign_vf_interface",
    "unassign_vf_interface",

    "create_tenant",
    "list_tenants",
    "get_tenant",
    "update_tenant",
    "delete_tenant",
    "get_operation",
    "get_fabrics",
    "get_inventory_ports",
    "get_inventory_hosts",
    "inventory_sync",
    "validate_ufm_creds",
    "update_nmxc_domains",
    "probe_nmxc_domains",
    "get_nmxc_inventory",
    "create_vpc_peering",
    "delete_vpc_peering",
    "get_fabric_ns_interfaces",
    "get_fabric_yaml",
    "get_vpc_peering",
    "list_tenant_vpc_peerings",
    "list_vpc_peerings",
    "modify_gpu_allocations",
    "assign_gpu_ports",
    "get_available_servers",
    "reset_nmxc_domain",
    "factory_reset_nmxc_domain",
    # Network policy (GFX-4721 / GFX-5327 / GFX-5394 / GFX-5536)
    "list_network_policies",
    "create_network_policy",
    "patch_network_policy",
    "delete_network_policy",
    # Webhook registration: global, fabric and tenant scopes
    "register_webhook",
    "list_webhooks",
    "get_webhook",
    "update_webhook",
    "delete_webhook",
    "register_fabric_webhook",
    "get_fabric_webhook",
    "update_fabric_webhook",
    "delete_fabric_webhook",
    "register_tenant_webhook",
    "get_tenant_webhook",
    "update_tenant_webhook",
    "delete_tenant_webhook",
    # IPAM address queries (GFX-5504)
    "get_server_ips",
    "get_tenant_ips",
    "get_tenant_compute_ip",
    # Tenant DHCP (GFX-5504 / GFX-5611)
    "reconcile_fabric_dhcp",
    "get_tenant_dhcp",
    "retry_tenant_dhcp",
    # IPAM configuration (GFX-5229 / GFX-5449)
    "get_ipam_config",
    "update_ipam_config",
    # Rail CIDRPools (GFX-5264)
    "get_rail_cidr_pools",
    "get_rail_cidr_pool",
    # Inventory delete by hostname (GFX-5012)
    # GPU inventory / auto-allocation and host-based (HBN) tenants
    "get_all_gpus",
    "get_gpus_by_host",
    "get_gpu_allocation_history",
    "auto_allocate_gpus",
    "update_hosts",
    "add_host_tenant",
    "delete_host_tenant",
    "list_host_tenants",
    # NICo integration
    "get_nico_config",
    "save_nico_config",
    "delete_nico_config",
    "check_nico_connection",
    "list_nico_machines",
    "list_nico_servers",
    "map_nico_servers",
    "map_nico_server",
    "get_nico_tenant",
    "get_nico_status",
    "sync_nico",
    # Fabric records, simulations, topology checks, fabric NetOps
    "get_all_fabrics",
    "get_fabric_by_name",
    "add_fabric_data",
    "edit_fabric_data",
    "delete_fabric_data",
    "update_fabric_status",
    "add_fabric_sim",
    "get_all_fabric_sims",
    "get_fabric_sim_by_name",
    "delete_fabric_sim",
    "update_fabric_sim_status",
    "start_topology_audit",
    "check_topology",
    "netops_fabric",
    # Inventory records, devices, operation webhook status, Day-1 intent
    "get_all_inventory",
    "get_fabric_inventory",
    "add_inventory_data",
    "update_inventory_data",
    "edit_inventory_data",
    "get_fabric_devices",
    "get_devices_by_layer",
    "get_hosts_list",
    "get_fm_inventory",
    "get_operation_webhook_status",
    "upload_day1_config",
    "get_upload_status",
    "get_day1_config_status",
    "split_day1_config_status",
    "get_intent_validation",
    "upload_ui_object",
    "get_ui_object",
    "get_last_orchestrated_intent_name",
    "get_intent_derivation_logs",
]
