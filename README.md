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
