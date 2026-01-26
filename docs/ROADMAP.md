# Roadmap

## Version Overview

| Version | Theme | Status |
|---------|-------|--------|
| v0.1 | Bare Metal → Proxmox Cluster | 🚧 In Progress |
| v0.2 | Hardware-Aware VM Templates | 📋 Planned |
| v0.3 | VM Provisioning | 📋 Planned |
| v0.4 | Talos Integration | 📋 Planned |
| v0.5 | GitOps & Automation | 💭 Future |
| v0.6 | OIDC / OAuth2 (Keycloak) | 💭 Future |

---

## v0.1 — Bare Metal to Proxmox Cluster

**Goal**: Plug in a server, power it on, approve it in UI, and it joins the Proxmox cluster with LDAP configured.

### Features

- [x] Project design and documentation
- [ ] Bootstrap infrastructure
  - [ ] PostgreSQL LXC setup
  - [ ] LLDAP LXC setup
  - [ ] Foundry LXC deployment
- [ ] Foundry Server
  - [ ] API framework (Go/Echo)
  - [ ] Database layer (PostgreSQL/pgx)
  - [ ] Node management endpoints
  - [ ] Cluster management endpoints
  - [ ] Settings management
  - [ ] Agent endpoints (register, commands, status)
  - [ ] PXE boot endpoint (iPXE script generation)
- [ ] Foundry Agent
  - [ ] Registration flow
  - [ ] Hardware discovery
  - [ ] Command polling
  - [ ] Command execution
    - [ ] set_hostname
    - [ ] configure_ldap
    - [ ] join_cluster
- [ ] PXE Boot Chain
  - [ ] TFTP server configuration
  - [ ] iPXE chainloading
  - [ ] Proxmox autoinstall
  - [ ] Agent installation hook
- [ ] Web UI
  - [ ] Dashboard (node overview)
  - [ ] Nodes list and detail
  - [ ] Node approval workflow
  - [ ] Cluster management
  - [ ] Settings page

### Success Criteria

> A new server can be provisioned from bare metal to cluster member without SSH access or manual commands.

---

## v0.2 — Hardware-Aware VM Templates

**Goal**: Automatically build the right VM templates based on discovered hardware.

### Features

- [ ] Hardware-based tagging
  - [ ] Auto-tag nodes based on CPU vendor, GPU, features
  - [ ] Manual tag management
- [ ] Template management
  - [ ] Template definitions (Packer source, variables)
  - [ ] Template versions
  - [ ] Template-tag associations
- [ ] Packer integration
  - [ ] Job queue for Packer builds
  - [ ] Build status tracking
  - [ ] Build logs
- [ ] Extension rules (for Talos)
  - [ ] Define extension sets
  - [ ] Tag-based rule matching
  - [ ] Schematic computation
- [ ] Template distribution
  - [ ] Build once, store on shared ZFS
  - [ ] Track which templates exist where
- [ ] UI additions
  - [ ] Templates list and detail
  - [ ] Build trigger and status
  - [ ] Extension rules editor
  - [ ] Tag management

### Success Criteria

> When a new node with different hardware joins, the appropriate templates are automatically built and available.

---

## v0.3 — VM Provisioning

**Goal**: Create VMs through API/UI with automatic template and node selection.

### Features

- [ ] VM management
  - [ ] VM definitions (name, resources, tags)
  - [ ] VM state tracking
- [ ] Provisioning logic
  - [ ] Template selection based on tags
  - [ ] Node selection (capacity, affinity)
  - [ ] Proxmox API integration
- [ ] Cloud-init / configuration
  - [ ] Cloud-init template management
  - [ ] Tag-based config resolution
  - [ ] Cloud-init server endpoint
- [ ] VM lifecycle
  - [ ] Create, start, stop, delete
  - [ ] Status monitoring
- [ ] UI additions
  - [ ] VM list and detail
  - [ ] Create VM wizard
  - [ ] VM actions (start, stop, etc.)

### Success Criteria

> Request a VM with tags `[os:ubuntu, role:webserver]` and Foundry creates it on the right node with the right template and configuration.

---

## v0.4 — Talos Integration

**Goal**: First-class support for Talos Linux Kubernetes nodes.

### Inspiration

[JYSK's 3000+ Clusters series](https://jysk.tech/) documents their journey running Talos at scale:
- Config generation API pattern (exactly what Foundry does for Proxmox)
- Talos Image Factory for custom schematics with extensions
- NoCloud datasource simpler than PXE for VMs
- At scale: image caching prevents registry DDoS

### Features

- [ ] Talos Image Factory integration
  - [ ] Schematic storage (extensions, kernel args, overlays)
  - [ ] Image URL generation from schematic ID
  - [ ] Hardware-aware defaults (qemu-guest-agent for VMs, iscsi-tools for Longhorn)
  - [ ] Optional local image caching
- [ ] Machine config management
  - [ ] Config templates with cluster endpoint, node role
  - [ ] Store configs in Postgres (generate on demand or cache)
  - [ ] Secrets handling (encrypt at rest)
  - [ ] Config serving endpoint for NoCloud/PXE
- [ ] Boot methods
  - [ ] NoCloud datasource for VMs (preferred, simpler)
  - [ ] PXE boot for bare metal Talos
  - [ ] Pre-built templates via Packer (optional)
- [ ] Cluster lifecycle
  - [ ] Bootstrap new cluster (first controlplane)
  - [ ] Add controlplane/worker nodes
  - [ ] VIP management for control plane endpoint
  - [ ] Upgrade orchestration (rolling, health-gated)
- [ ] Integration with Proxmox
  - [ ] Talos VMs on Proxmox nodes from v0.1
  - [ ] Node selection based on capacity/affinity
  - [ ] GPU passthrough via schematic extensions
- [ ] UI additions
  - [ ] Schematic builder (pick extensions visually)
  - [ ] Machine config editor
  - [ ] Kubernetes cluster view

### API Design

```
POST /api/v1/talos/schematics
  → Create schematic (extensions, overlays)
  → Returns schematic ID + Image Factory URLs

GET /api/v1/talos/config/{node-id}
  → Returns machine config YAML
  → Talos fetches via NoCloud or kernel arg
```

### Success Criteria

> Define a Talos cluster with 3 control planes + 2 workers, Foundry creates VMs on Proxmox, boots Talos with correct extensions, and bootstraps Kubernetes.

---

## v0.5 — GitOps & Automation

**Goal**: Declarative infrastructure state with automatic reconciliation.

### Features

- [ ] Desired state definitions
  - [ ] YAML/JSON format for nodes, VMs, clusters
  - [ ] Git repository integration
- [ ] Reconciliation engine
  - [ ] Detect drift from desired state
  - [ ] Plan changes
  - [ ] Apply changes (with approval gates)
- [ ] Webhooks and events
  - [ ] Outgoing webhooks (Slack, Discord, etc.)
  - [ ] Incoming webhooks (CI/CD triggers)
- [ ] API enhancements
  - [ ] Bulk operations
  - [ ] Dry-run mode
  - [ ] Change previews
- [ ] UI additions
  - [ ] Git sync status
  - [ ] Change queue and approval
  - [ ] Drift detection dashboard

### Success Criteria

> Define infrastructure in git, push changes, and Foundry reconciles reality to match.

---

## v0.6 — OIDC / OAuth2 Authentication

**Goal**: Integrate with identity providers like Keycloak for SSO.

### Features

- [ ] OIDC provider configuration
  - [ ] Support Keycloak, Authentik, Auth0, etc.
  - [ ] Auto-discovery via `.well-known/openid-configuration`
- [ ] Foundry UI authentication
  - [ ] Login via OIDC redirect flow
  - [ ] Session management
  - [ ] Logout / token refresh
- [ ] Role mapping
  - [ ] Map OIDC groups/claims to Foundry roles
  - [ ] Admin vs read-only access
- [ ] API authentication
  - [ ] Bearer token support (JWT from OIDC)
  - [ ] API keys remain for automation
- [ ] Proxmox OIDC passthrough (stretch)
  - [ ] Configure Proxmox to use same OIDC provider
  - [ ] Or continue with LDAP (LLDAP behind Keycloak)

### Success Criteria

> Login to Foundry UI via Keycloak SSO, with roles derived from OIDC groups.

### Notes

This pairs well with existing LLDAP + Keycloak setups:
```
Users → Keycloak → OIDC → Foundry UI
                ↘ LDAP → LLDAP → Proxmox nodes
```

Keycloak federates LLDAP, so one user directory serves both flows.

---

## Future Ideas (v0.7+)

### UniFi Integration
- Auto-configure DHCP reservations
- Create VLANs for new clusters
- Switch port profiles

### Monitoring Integration
- Prometheus metrics endpoint
- Grafana dashboard templates
- Alert rules for common issues

### Backup Integration
- Proxmox Backup Server awareness
- Automated backup policies
- Restore workflows

### Multi-Site
- Multiple Proxmox clusters
- Cross-site networking
- Geo-aware placement

### Cost Tracking
- Power usage estimation
- Resource utilization reports
- Capacity planning

---

## Release Cadence

- **v0.1**: Foundation release when core provisioning works
- **v0.x**: Incremental releases as features complete
- **v1.0**: When the system is production-stable for typical homelab use

No fixed timeline — this is a homelab project built incrementally.

---

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) for:
- How to propose features
- Development workflow
- Code review process
