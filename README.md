# Foundry

**Homelab Infrastructure Control Plane**

Foundry is a self-hosted API and web application for automating bare-metal
provisioning, Proxmox cluster management, and VM lifecycle operations in homelab
environments.

## What It Does

- **Bare Metal Provisioning**: PXE boot servers, auto-install Proxmox, join
  clusters
- **Hardware Discovery**: Agents report hardware profiles, enabling smart
  automation
- **Centralized Auth**: LDAP integration for unified access across all nodes
- **VM Template Management**: Build and distribute templates based on hardware
  capabilities
- **VM Provisioning**: Create VMs with the right template on the right node
  automatically

## Project Status

🚧 **In Development** - Currently building v0.1

## Documentation

| Document                                                 | Description                                         |
| -------------------------------------------------------- | --------------------------------------------------- |
| [Project Summary](./docs/PROJECT_SUMMARY.md)             | Problem statement, goals, and design philosophy     |
| [Architecture Overview](./docs/architecture/OVERVIEW.md) | System components and how they interact             |
| [Startup Guide](./docs/startup/README.md)                | Bootstrap from scratch (greenfield)                 |
| [Adoption Guide](./docs/adoption/README.md)              | Add Foundry to existing infrastructure (brownfield) |
| [Implementation Guide](./docs/implementation/README.md)  | Technical details for building each component       |
| [Roadmap](./docs/ROADMAP.md)                             | Version plans and future features                   |

## Quick Links

- **v0.1 Goal**: Bare metal → Proxmox cluster with LDAP auth
- **Stack**: Go (Echo), React (Bun), PostgreSQL, LLDAP
- **Deployment**: Proxmox LXC containers

## Repository Structure

```
foundry/
├── cmd/
│   ├── foundry-server/     # API + PXE server
│   └── foundry-agent/      # Node agent
├── internal/
│   ├── api/                # HTTP handlers
│   ├── domain/             # Core types
│   ├── service/            # Business logic
│   └── store/              # Database layer
├── web/                    # React frontend
├── configs/                # Default configurations
├── scripts/                # Bootstrap and utility scripts
└── docs/                   # Documentation
```

## License

# Project Summary

## The Problem

Managing a homelab with multiple bare-metal servers involves a painful loop of
manual steps:

1. **Bare Metal Setup**: Boot each server with a USB/ISO, click through the
   Proxmox installer, manually configure networking, manually join the cluster.
   Repeat for every node.

2. **Template Sprawl**: Different hardware needs different VM templates. Intel
   vs AMD microcode, NVIDIA drivers vs none, gVisor vs standard runtime. This
   creates a combinatorial explosion of Packer files to maintain.

3. **VM Provisioning**: Creating a VM means knowing which node has the right
   template, manually selecting it, configuring cloud-init, and hoping you
   picked correctly.

4. **Configuration Drift**: Each node configured slightly differently over time.
   No single source of truth. Adding a user means SSH'ing to N machines.

The current workflow is a patchwork of Terraform, Packer, shell scripts, and
manual steps. It works, but it doesn't scale, it's error-prone, and it's
tedious.

## The Solution

**Foundry** is a unified control plane that automates the entire lifecycle:

```
Plug in server → PXE boot → Proxmox installed → Agent registers →
Cluster joined → LDAP configured → Templates built → VMs provisioned
```

One API. One UI. One source of truth.

## Design Philosophy

### 1. Agent-Driven Discovery

Instead of pre-configuring everything, let the infrastructure tell us what it
is:

- Server boots, installs Proxmox with a lightweight agent
- Agent reports hardware profile (CPU vendor, GPU, RAM, disks)
- Foundry decides what to do based on what it learns

This inverts the typical model. We don't maintain a CMDB that might be wrong —
we discover reality and react to it.

### 2. Tag-Based Configuration

Everything is driven by tags, and tags can be auto-generated from hardware:

```
Hardware: Intel Xeon + NVIDIA A4000 + 256GB RAM
     ↓ Auto-tags
Tags: [cpu:intel, gpu:nvidia, memory:256gb]
     ↓ Rules evaluate
Actions: Use nvidia schematic, apply high-memory config patches
```

This composable model eliminates the N×M template problem. Define rules once,
apply everywhere.

### 3. Progressive Automation

Start manual, automate incrementally:

- **v0.1**: Nodes auto-register, you approve and click "join cluster"
- **v0.2**: Templates auto-build based on hardware rules
- **v0.3**: VMs auto-provision with correct template selection
- **Future**: Full GitOps — desired state in git, Foundry reconciles

You don't need to automate everything on day one. Each version adds capability
without breaking what works.

### 4. Homelab-Appropriate Complexity

This isn't Kubernetes. It's not OpenStack. It's purpose-built for:

- 3-10 physical nodes (not 1000)
- One admin (not a platform team)
- Learning and experimentation (not five-nines SLA)

That means:

- SQLite would work, but Postgres gives room to grow
- LXC containers, not a distributed microservices mesh
- Simple polling agents, not a service mesh
- LLDAP, not FreeIPA or Active Directory

## Why This Architecture

### Why Go for the Server?

- Single binary deployment
- Excellent concurrency for background jobs (Packer builds, agent polling)
- Strong typing catches errors at compile time
- Native cross-compilation for the agent (Linux/amd64, arm64)

### Why React + Bun for the UI?

- Modern DX with fast iteration
- Rich ecosystem for dashboards and real-time updates
- Bun is fast for builds and has native TypeScript support

### Why PostgreSQL?

- JSONB for hardware profiles and flexible payloads
- Real query capabilities ("find nodes with NVIDIA GPUs")
- Foundation that won't need replacing as scope grows
- Standard tooling, easy backups

### Why LLDAP?

- Lightweight (single binary, ~50MB RAM)
- Simple admin UI for user management
- Standard LDAP protocol — Proxmox, Foundry, future services all speak it
- Avoids per-node user management

### Why LXC Containers?

- Native to Proxmox (no Docker dependency on the hypervisor)
- Lower overhead than VMs
- Easy backup/restore with Proxmox tools
- Good isolation without complexity

## What This Is Not

- **Not a cloud provider**: This manages your hardware, not AWS/GCP
- **Not a Kubernetes distribution**: Foundry can provision nodes that run
  Kubernetes, but it doesn't manage K8s itself
- **Not a monitoring system**: Use Prometheus/Grafana for that
- **Not a GitOps tool**: Though future versions may add desired-state
  reconciliation

## Target Use Cases

1. **Initial Lab Setup**: Go from bare hardware to working Proxmox cluster in
   hours, not days

2. **Hardware Refresh**: Add a new server, plug it in, approve it, done

3. **Template Management**: Update base images without manually rebuilding on
   every node

4. **VM Lifecycle**: Spin up dev VMs, test clusters, Talos nodes — all through
   one interface

5. **Disaster Recovery**: Node dies? Replace hardware, PXE boot, auto-rejoin

## Success Criteria

### v0.1 Success

> "I can plug in a new server, power it on, approve it in the UI, and it joins
> my Proxmox cluster with LDAP authentication configured. No SSH required."

### v0.2 Success

> "When I add a server with different hardware, the correct VM templates are
> automatically built and available on that node."

### v0.3 Success

> "I can request a VM through the API/UI, and Foundry picks the right node and
> template based on my requirements."

## Prior Art and Inspiration

- **MAAS (Canonical)**: Bare-metal provisioning, but heavy and Ubuntu-focused
- **Foreman**: Powerful but complex, designed for enterprise scale
- **Tinkerbell**: Cloud-native bare-metal provisioning, good ideas but different
  philosophy
- **Proxmox itself**: Great hypervisor, weak automation story

Foundry takes lessons from these but stays focused on the homelab scale.
