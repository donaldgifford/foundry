# Adoption Guide

**Already have Proxmox and K8s running? Start here.**

This guide is for the common scenario: you have existing infrastructure and want Foundry to manage future additions without rebuilding what you already have.

## Who This Is For

```
You have:
├── Proxmox cluster (manually installed)
├── K8s cluster (Talos, k3s, whatever)
├── LLDAP or other auth (maybe behind Keycloak)
├── Networking sorted (Cilium, BGP, VLANs, etc.)
└── Pain adding new bare metal nodes

You want:
├── Foundry managing node provisioning
├── PXE boot automation for new hardware
├── Single inventory for all nodes
└── Without rebuilding existing infra
```

## Adoption vs Greenfield

| Greenfield | Brownfield (Adoption) |
|------------|----------------------|
| No existing infra | Existing Proxmox + K8s |
| Deploy Foundry on LXC | Deploy Foundry on K8s |
| PXE boot everything | Install agents on existing nodes |
| Build cluster from scratch | Import existing cluster |

## Guides

| Step | Document | Time Estimate |
|------|----------|---------------|
| 1 | [Deploy Foundry to K8s](./01-deploy-to-k8s.md) | 30 min |
| 2 | [Install Agents on Existing Nodes](./02-install-agents.md) | 15 min |
| 3 | [Import Existing Cluster](./03-import-cluster.md) | 15 min |
| 4 | [Configure PXE for New Nodes](./04-configure-pxe.md) | 20 min |
| 5 | [Verify and Test](./05-verify-and-test.md) | 15 min |

**Total estimated time**: ~1.5 hours

## Architecture After Adoption

```
┌─────────────────────────────────────────────────────────────────┐
│                     Your Existing Setup                          │
└─────────────────────────────────────────────────────────────────┘

Proxmox Cluster (existing)
├── node-01 ─────┐
├── node-02 ─────┼── Agents installed, reporting to Foundry
├── node-03 ─────┤
└── node-04 ─────┘

K8s Cluster (existing, on Proxmox or bare metal)
├── Foundry (new)
│   ├── API + UI
│   ├── PostgreSQL (in-cluster or managed)
│   └── Accessible via Cilium BGP / LoadBalancer
├── LLDAP (existing)
├── Keycloak (existing, optional)
└── Your other workloads

Network (existing)
├── UniFi / your router
├── DHCP configured for PXE → Foundry
└── Cilium BGP peering (if applicable)

┌─────────────────────────────────────────────────────────────────┐
│                      New Hardware Flow                           │
└─────────────────────────────────────────────────────────────────┘

New server → PXE boot → Foundry → Proxmox installed → 
Agent registers → Approve in UI → Joins cluster → LDAP configured → Ready
```

## Prerequisites

Before starting:

- [ ] K8s cluster with ingress or LoadBalancer capability
- [ ] `kubectl` access to your cluster
- [ ] Proxmox cluster API access (for cluster operations)
- [ ] Network access between K8s and Proxmox nodes
- [ ] DHCP server you can configure (for PXE)

## Next Step

Proceed to [Deploy Foundry to K8s](./01-deploy-to-k8s.md)
