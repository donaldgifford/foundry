# Prerequisites & Planning

## Hardware Requirements

### Bootstrap Node (R640 or similar)

Minimum specs for running the bootstrap services:

| Resource | Minimum | Recommended |
|----------|---------|-------------|
| CPU | 2 cores available | 4 cores |
| RAM | 4 GB available | 8 GB |
| Storage | 20 GB for LXCs | 50 GB (ZFS dataset) |

The two LXC containers have modest requirements:
- PostgreSQL: 512MB RAM, 1 vCPU
- Foundry: 512MB RAM, 1 vCPU

### Additional Nodes

Any x86_64 server with:
- PXE boot capability (virtually all servers)
- 1+ NIC on the homelab VLAN
- Sufficient resources to run Proxmox (4GB+ RAM recommended)

## Network Requirements

### VLAN Setup

All Foundry-managed infrastructure should be on a dedicated VLAN:

```
VLAN: Homelab/Server (e.g., VLAN 10)
├── Subnet: 10.0.10.0/24
├── Gateway: 10.0.10.1
├── DHCP: Managed by UniFi (or your router)
└── DNS: Your local DNS or 10.0.10.1
```

### Required Network Access

| From | To | Port | Purpose |
|------|-----|------|---------|
| Nodes | Foundry | 8080/tcp | API registration |
| Nodes | Foundry | 69/udp | TFTP (PXE) |
| Foundry | Postgres | 5432/tcp | Database |
| Foundry | Proxmox nodes | 8006/tcp | Proxmox API |
| Admin | Foundry | 8080/tcp | Web UI |
| Nodes | LLDAP | 3890/tcp | LDAP auth (after LDAP enabled) |

### Firewall Considerations

If running a firewall on the VLAN:
- Allow DHCP (67-68/udp) from all nodes
- Allow TFTP (69/udp) to Foundry
- Allow HTTP (8080/tcp) to Foundry

## Software Requirements

### On Bootstrap Node

Your Proxmox installation should have:

```bash
# Verify Proxmox version (7.x or 8.x)
pveversion

# Verify ZFS is available
zpool status
```

### Container Templates

Download the Debian 12 LXC template:

```bash
# Update template list
pveam update

# Download Debian 12 template
pveam download local debian-12-standard_12.2-1_amd64.tar.zst

# Verify
pveam list local
```

## Planning Checklist

Before proceeding, confirm:

- [ ] Bootstrap node running Proxmox VE 7.x or 8.x
- [ ] ZFS pool available (note the pool name: __________)
- [ ] Debian 12 LXC template downloaded
- [ ] Network VLAN configured
- [ ] IP addresses planned:
  - [ ] PostgreSQL: __________
  - [ ] Foundry: __________
- [ ] UniFi controller access (for DHCP config later)
- [ ] DNS entries planned (optional but recommended):
  - [ ] postgres.homelab.local
  - [ ] foundry.homelab.local

## Naming Conventions

Recommended naming scheme:

| Resource | Name | Notes |
|----------|------|-------|
| LXC containers | `postgres`, `foundry` | Lowercase, no prefix |
| LXC IDs | 100, 101 | Or your preferred range |
| ZFS datasets | `tank/lxc/<n>` | Under your pool |
| Hostnames | `<n>.homelab.local` | Your domain |

## Credentials to Generate

You'll need these credentials during setup. Generate them now:

```bash
# PostgreSQL password for foundry user
openssl rand -base64 24
# Save as: POSTGRES_PASSWORD=

# Foundry API key (for initial admin access)
openssl rand -hex 32
# Save as: FOUNDRY_API_KEY=

# Root password hash for Proxmox installs
openssl passwd -6 -salt $(openssl rand -hex 8) 'your-root-password'
# Save as: PROXMOX_ROOT_HASH=
```

**LDAP credentials** — generate these later when you enable LDAP:
```bash
# LLDAP admin password
# LLDAP service account password (for Foundry/Proxmox)
```

Store these securely. You'll reference them throughout the setup.

## Time Estimate

| Step | Duration |
|------|----------|
| Prerequisites (this doc) | 15 min |
| PostgreSQL setup | 20 min |
| Foundry deployment | 30 min |
| Network configuration | 30 min |
| Verification | 15 min |
| **Total** | **~1.5 hours** |

## Next Step

Proceed to [PostgreSQL LXC Setup](./02-postgres-setup.md)
