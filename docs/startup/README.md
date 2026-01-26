# Startup Guide

This guide walks through bootstrapping the Foundry infrastructure from a single running Proxmox node.

## Bootstrap vs Steady-State

It's important to understand these are two different scenarios:

```
GREENFIELD (this guide)              STEADY-STATE (day-to-day)
───────────────────────              ────────────────────────
"I have bare metal and               "I have a working cluster
 nothing else"                        with K8s and LLDAP"

Foundry → Proxmox → K8s →            New server → Foundry →
LLDAP → Reconfigure nodes            Proxmox + LDAP auto-configured

One-time bootstrap pain              Zero-touch provisioning
```

**This guide covers greenfield bootstrap.** Once you have K8s running with LLDAP, future node additions are fully automatic.

## Prerequisites

Before starting, you need:

- **One Proxmox node running** (the "bootstrap node", e.g., R640)
- **ZFS storage configured** on that node (for LXC container data)
- **Network access** to the VLAN where new nodes will PXE boot
- **UniFi controller access** (or equivalent for DHCP configuration)

## Bootstrap Order

The services must come up in this order due to dependencies:

```
1. PostgreSQL   ← No dependencies
2. Foundry      ← Depends on PostgreSQL
3. Network      ← Configure DHCP/PXE after Foundry is serving
4. LLDAP        ← Optional: after K8s is running (see note below)
```

### A Note on LDAP

**LDAP is optional during bootstrap.** You'll likely want LLDAP running on your K8s cluster, which creates a chicken-and-egg problem: you need Proxmox to run K8s, but LLDAP runs on K8s.

The solution:
1. Bootstrap Proxmox cluster **without LDAP** (use local root access)
2. Deploy K8s cluster
3. Deploy LLDAP to K8s
4. Enable LDAP in Foundry settings
5. Reconfigure existing nodes to use LDAP

Future nodes added after step 5 will automatically get LDAP configured.

If you want LLDAP running before K8s (on an LXC), see [Appendix: LLDAP on LXC](./03-lldap-setup.md).

## Guides

| Step | Document | Time Estimate |
|------|----------|---------------|
| 1 | [Prerequisites & Planning](./01-prerequisites.md) | 15 min |
| 2 | [PostgreSQL LXC Setup](./02-postgres-setup.md) | 20 min |
| 3 | [Foundry LXC Deployment](./04-foundry-deployment.md) | 30 min |
| 4 | [Network Configuration](./05-network-configuration.md) | 30 min |
| 5 | [Verification & First Node](./06-verification.md) | 15 min |
| A | [Appendix: LLDAP on LXC](./03-lldap-setup.md) | 20 min (optional) |
| B | [Appendix: Enabling LDAP Post-Bootstrap](./07-enabling-ldap.md) | 15 min |

**Total estimated time**: ~1.5 hours for initial setup (without LLDAP)

## Quick Reference

After setup, your infrastructure will look like:

```
Bootstrap Node (R640)
├── Proxmox VE
├── ZFS Pool: tank
│   ├── tank/lxc/postgres
│   └── tank/lxc/foundry
│
├── LXC 100: postgres (10.0.10.20)
│   └── Port 5432
│
└── LXC 101: foundry (10.0.10.21)
    ├── Port 8080 (API + UI)
    └── Port 69 (TFTP)
```

## IP Address Planning

Reserve these IPs in your network plan:

| Service | IP | Purpose |
|---------|-----|---------|
| postgres | 10.0.10.20 | Database |
| foundry | 10.0.10.21 | Control plane API |
| lldap | (on K8s) | LDAP authentication (post-bootstrap) |
| (DHCP range) | 10.0.10.100-199 | New nodes during provisioning |
| node-01 | 10.0.10.10 | Bootstrap node (R640) |
| node-02 | 10.0.10.11 | First provisioned node |
| node-03 | 10.0.10.12 | ... |

Adjust these to match your network scheme.

## Troubleshooting

Common issues during bootstrap:

| Symptom | Likely Cause | Solution |
|---------|--------------|----------|
| LXC can't reach internet | DNS not configured | Check `/etc/resolv.conf` in LXC |
| Foundry can't connect to Postgres | Wrong IP or firewall | Verify connectivity with `psql` |
| PXE boot fails | DHCP next-server not set | Verify UniFi DHCP settings |

## Next Steps

After completing this guide:

1. Access Foundry UI at `http://10.0.10.21:8080`
2. Verify settings (cluster config)
3. Power on your first bare-metal node
4. Watch it appear in Foundry, approve it, and join the cluster
5. Build your K8s cluster
6. Deploy LLDAP to K8s
7. Enable LDAP in Foundry and reconfigure existing nodes

See the [Verification Guide](./06-verification.md) for detailed testing steps.
