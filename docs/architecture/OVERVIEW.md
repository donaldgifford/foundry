# Architecture Overview

## System Components

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           Foundry Architecture                               │
└─────────────────────────────────────────────────────────────────────────────┘

                              ┌─────────────────┐
                              │    Admin        │
                              │    Browser      │
                              └────────┬────────┘
                                       │ HTTPS
                                       ▼
┌─────────────────────────────────────────────────────────────────────────────┐
│                           Foundry Server (LXC)                               │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐    │
│  │   React UI   │  │   Go API     │  │   TFTP       │  │   HTTP       │    │
│  │   (Bun)      │  │   (Echo)     │  │   Server     │  │   (Nginx)    │    │
│  │   :8080      │  │   :8080      │  │   :69        │  │   :8081      │    │
│  └──────────────┘  └──────┬───────┘  └──────────────┘  └──────────────┘    │
│                           │                                                  │
└───────────────────────────┼──────────────────────────────────────────────────┘
                            │
          ┌─────────────────┼─────────────────┐
          │                 │                 │
          ▼                 ▼                 ▼
┌──────────────┐  ┌──────────────┐  ┌──────────────┐
│  PostgreSQL  │  │    LLDAP     │  │   Proxmox    │
│    (LXC)     │  │    (LXC)     │  │   Nodes      │
│   :5432      │  │   :3890      │  │   :8006      │
└──────────────┘  └──────────────┘  └──────┬───────┘
                                           │
                                           │ Agent
                                           ▼
                                   ┌──────────────┐
                                   │   Foundry    │
                                   │   Agent      │
                                   │  (per node)  │
                                   └──────────────┘
```

## Component Responsibilities

### Foundry Server

The central control plane, responsible for:

| Function | Description |
|----------|-------------|
| **API** | REST endpoints for UI, agents, and automation |
| **PXE Boot** | Serve iPXE scripts tailored to each MAC address |
| **Node Registry** | Track discovered nodes, their state, and configuration |
| **Command Queue** | Queue and track commands for agents to execute |
| **Cluster Management** | Coordinate cluster joins, track membership |

### Foundry Agent

Lightweight daemon running on each Proxmox node:

| Function | Description |
|----------|-------------|
| **Registration** | Report MAC, IP, and hardware to server |
| **Command Execution** | Poll for and execute commands |
| **Status Reporting** | Report command results and health |
| **Hardware Discovery** | Gather CPU, GPU, RAM, disk information |

### PostgreSQL

Persistent storage for all Foundry state:

| Data | Purpose |
|------|---------|
| Nodes | Inventory of all discovered/managed nodes |
| Clusters | Cluster definitions and join credentials |
| Commands | Command queue and execution history |
| Settings | Global configuration |

### LLDAP

Centralized authentication:

| Function | Description |
|----------|-------------|
| **User Directory** | Store user accounts |
| **Group Management** | Define groups (proxmox-admins, etc.) |
| **Authentication** | LDAP bind for Proxmox and Foundry |

## Data Flow

### PXE Boot Flow

```
┌─────────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐
│ Server  │     │  DHCP   │     │ Foundry │     │ Foundry │
│ (bare)  │     │ (UniFi) │     │  TFTP   │     │   API   │
└────┬────┘     └────┬────┘     └────┬────┘     └────┬────┘
     │               │               │               │
     │──DHCP Disc.──▶│               │               │
     │◀──Offer+PXE───│               │               │
     │               │               │               │
     │───────────TFTP Request───────▶│               │
     │◀──────────undionly.kpxe───────│               │
     │               │               │               │
     │──────────────HTTP Request─────────────────────▶
     │              (boot.ipxe)      │               │
     │◀─────────────iPXE Script──────────────────────│
     │               │               │               │
     │──────────────HTTP Request─────────────────────▶
     │          (/api/v1/boot/ipxe?mac=...)          │
     │◀────────Boot Instructions─────────────────────│
     │    (Proxmox installer + answer file URL)      │
```

### Agent Registration Flow

```
┌─────────┐                              ┌─────────┐     ┌─────────┐
│  Agent  │                              │   API   │     │   DB    │
│ (node)  │                              │         │     │         │
└────┬────┘                              └────┬────┘     └────┬────┘
     │                                        │               │
     │──POST /api/v1/agent/register──────────▶│               │
     │  {mac, ip, hostname, hardware}         │               │
     │                                        │──INSERT node──▶│
     │                                        │◀──────────────│
     │◀──{node_id, poll_interval}─────────────│               │
     │                                        │               │
     │  ... later ...                         │               │
     │                                        │               │
     │──GET /api/v1/agent/commands───────────▶│               │
     │                                        │──SELECT cmds──▶│
     │                                        │◀──────────────│
     │◀──{commands: [...]}────────────────────│               │
     │                                        │               │
     │  ... execute commands ...              │               │
     │                                        │               │
     │──POST /api/v1/agent/status────────────▶│               │
     │  {command_id, status, result}          │               │
     │                                        │──UPDATE cmd───▶│
     │◀──{ack}────────────────────────────────│               │
```

### Admin Workflow

```
┌─────────┐     ┌─────────┐     ┌─────────┐     ┌─────────┐
│  Admin  │     │   UI    │     │   API   │     │  Agent  │
│         │     │         │     │         │     │         │
└────┬────┘     └────┬────┘     └────┬────┘     └────┬────┘
     │               │               │               │
     │──View nodes──▶│               │               │
     │               │──GET /nodes──▶│               │
     │               │◀──[nodes]─────│               │
     │◀──Node list───│               │               │
     │               │               │               │
     │──Approve node─▶               │               │
     │  (set hostname,│               │               │
     │   join cluster)│               │               │
     │               │──POST /nodes/:id/approve─────▶│
     │               │               │──Queue cmds───│
     │               │◀──{ok}────────│               │
     │◀──Success─────│               │               │
     │               │               │               │
     │               │               │   ... agent polls ...
     │               │               │               │
     │               │               │◀──GET /cmds───│
     │               │               │──[set_hostname,
     │               │               │   join_cluster]▶
     │               │               │               │
     │               │               │◀──Status updates
     │               │               │    as executed │
```

## Security Model

### Agent Authentication

For v0.1, agents use a shared secret:

```
Agent                                     Server
  │                                         │
  │──POST /register + X-Agent-Secret───────▶│
  │                                         │──Verify secret
  │◀──{node_id, agent_token}────────────────│
  │                                         │
  │──GET /commands + X-Agent-Token─────────▶│
  │                                         │──Verify token
```

Future versions may use:
- Per-node certificates (PKI)
- mTLS
- Hardware attestation

### Admin Authentication

For v0.1, API key authentication:

```
X-API-Key: your-generated-key
```

Future versions:
- LDAP authentication for UI login
- OIDC integration (via Authentik)
- Role-based access control

### Network Security

Assumptions:
- All Foundry components on trusted VLAN
- No public internet exposure
- Firewall restricts access to management ports

## Scalability Considerations

v0.1 targets homelab scale (3-10 nodes). Design choices that support growth:

| Aspect | Current | Path to Scale |
|--------|---------|---------------|
| Database | Single Postgres | Read replicas, connection pooling |
| API | Single instance | Load balancer + multiple instances |
| Agent polling | 30s interval | WebSocket for real-time, or longer intervals |
| Command queue | In-database | Dedicated queue (Redis, NATS) if needed |

For most homelabs, a single Foundry instance will handle hundreds of nodes without issue.

## Failure Modes

### Foundry Server Down

- **Impact**: No new registrations, no command execution
- **Mitigation**: Existing nodes continue operating normally
- **Recovery**: Restart Foundry, agents will reconnect

### PostgreSQL Down

- **Impact**: API errors, no state persistence
- **Mitigation**: Container auto-restart
- **Recovery**: Restore from backup if data lost

### LLDAP Down

- **Impact**: No new LDAP logins (existing sessions work)
- **Mitigation**: Local root access still works
- **Recovery**: Restart LLDAP container

### Agent Can't Reach Foundry

- **Impact**: Commands don't execute
- **Mitigation**: Agent retries with backoff
- **Recovery**: Fix network, agent catches up

## Integration Points

### Proxmox API

Foundry interacts with Proxmox for:
- Cluster status queries
- (Future) VM creation
- (Future) Template management

Uses Proxmox API at `:8006` with API tokens or PAM authentication.

### UniFi (Future)

Potential integrations:
- Auto-configure DHCP reservations
- Create port profiles for new nodes
- Network isolation policies

### External Systems (Future)

Webhook support for:
- Slack/Discord notifications
- CI/CD pipelines
- Monitoring integration
