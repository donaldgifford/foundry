# API Design

## Overview

Foundry exposes a REST API for three audiences:

1. **Web UI** — Admin dashboard
2. **Agents** — Node registration and command polling
3. **Automation** — External scripts and integrations

Base URL: `http://foundry.homelab.local:8080/api/v1`

## Authentication

### Admin Endpoints

```
X-API-Key: <api-key>
```

API keys are configured in the server config. Future versions will support LDAP/OIDC.

### Agent Endpoints

```
X-Agent-Token: <agent-token>
```

Agents receive a token during registration. Initial registration uses a shared secret:

```
X-Agent-Secret: <shared-secret>
```

## Response Format

All responses use JSON with consistent structure:

**Success:**
```json
{
  "data": { ... }
}
```

**List:**
```json
{
  "data": [ ... ],
  "meta": {
    "total": 42,
    "page": 1,
    "per_page": 20
  }
}
```

**Error:**
```json
{
  "error": {
    "code": "not_found",
    "message": "Node not found",
    "details": { ... }
  }
}
```

## Endpoints

### Nodes

#### List Nodes

```
GET /nodes
```

Query parameters:
- `state` — Filter by state (discovered, ready, error, etc.)
- `cluster_id` — Filter by cluster
- `page` — Page number (default: 1)
- `per_page` — Items per page (default: 20, max: 100)

Response:
```json
{
  "data": [
    {
      "id": "uuid",
      "mac_address": "aa:bb:cc:dd:ee:ff",
      "hostname_current": "localhost",
      "hostname_desired": "node-02",
      "ip_address": "10.0.10.12",
      "state": "discovered",
      "hardware": {
        "cpu": { "vendor": "intel", "model": "...", "cores": 16 },
        "memory": { "total_gb": 256 },
        "gpu": { "vendor": "nvidia", "model": "A4000" },
        "disks": [ ... ],
        "nics": [ ... ]
      },
      "agent_version": "0.1.0",
      "last_seen": "2024-01-15T10:30:00Z",
      "cluster_id": null,
      "created_at": "2024-01-15T10:00:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "meta": {
    "total": 5,
    "page": 1,
    "per_page": 20
  }
}
```

#### Get Node

```
GET /nodes/:id
```

Response: Single node object (same structure as list item)

#### Approve Node

```
POST /nodes/:id/approve
```

Request:
```json
{
  "hostname": "node-02",
  "cluster_id": "uuid"
}
```

Response:
```json
{
  "data": {
    "id": "uuid",
    "state": "approved",
    "commands_queued": 3
  }
}
```

This endpoint:
1. Sets `hostname_desired`
2. Associates with cluster
3. Queues commands: `set_hostname`, `configure_ldap`, `join_cluster`
4. Transitions state to `approved`

#### Delete Node

```
DELETE /nodes/:id
```

Response: 204 No Content

#### Get Node Commands

```
GET /nodes/:id/commands
```

Response:
```json
{
  "data": [
    {
      "id": "uuid",
      "type": "set_hostname",
      "payload": { "hostname": "node-02" },
      "state": "success",
      "created_at": "...",
      "completed_at": "..."
    }
  ]
}
```

---

### Clusters

#### List Clusters

```
GET /clusters
```

Response:
```json
{
  "data": [
    {
      "id": "uuid",
      "name": "homelab",
      "master_ip": "10.0.10.10",
      "master_node_id": "uuid",
      "node_count": 5,
      "created_at": "..."
    }
  ]
}
```

#### Create Cluster

```
POST /clusters
```

Request:
```json
{
  "name": "homelab",
  "master_ip": "10.0.10.10",
  "join_fingerprint": "AA:BB:CC:..."
}
```

#### Get Cluster

```
GET /clusters/:id
```

#### Update Cluster

```
PUT /clusters/:id
```

#### Delete Cluster

```
DELETE /clusters/:id
```

---

### Settings

#### Get Settings

```
GET /settings
```

Response:
```json
{
  "data": {
    "default_domain": "homelab.local",
    "default_dns": "10.0.10.1",
    "default_gateway": "10.0.10.1",
    "ldap_host": "10.0.10.21",
    "ldap_port": 3890,
    "ldap_base_dn": "dc=homelab,dc=local",
    "ldap_bind_dn": "cn=svc-foundry,ou=people,dc=homelab,dc=local",
    "ldap_admin_group": "proxmox-admins"
  }
}
```

Note: Sensitive fields like passwords are not returned.

#### Update Settings

```
PUT /settings
```

Request: Same structure, partial updates supported.

---

### Agent Endpoints

#### Register

```
POST /agent/register
```

Headers:
```
X-Agent-Secret: <shared-secret>
```

Request:
```json
{
  "mac_address": "aa:bb:cc:dd:ee:ff",
  "hostname": "localhost",
  "ip_address": "10.0.10.12",
  "hardware": { ... },
  "agent_version": "0.1.0"
}
```

Response:
```json
{
  "data": {
    "node_id": "uuid",
    "agent_token": "token-for-future-requests",
    "poll_interval_seconds": 30
  }
}
```

#### Get Commands

```
GET /agent/commands
```

Headers:
```
X-Agent-Token: <agent-token>
```

Response:
```json
{
  "data": {
    "commands": [
      {
        "id": "uuid",
        "type": "set_hostname",
        "payload": { "hostname": "node-02" }
      },
      {
        "id": "uuid",
        "type": "configure_ldap",
        "payload": { ... }
      }
    ]
  }
}
```

Commands are returned in priority order. Agent should execute sequentially.

#### Report Status

```
POST /agent/status
```

Headers:
```
X-Agent-Token: <agent-token>
```

Request:
```json
{
  "command_id": "uuid",
  "state": "success",
  "result": { "output": "..." },
  "error_message": null
}
```

Or for heartbeat only:
```json
{
  "heartbeat": true,
  "hardware": { ... }
}
```

---

### PXE Boot Endpoints

#### iPXE Script

```
GET /boot/ipxe
```

Query parameters:
- `mac` — MAC address of booting node

Response (text/plain iPXE script):
```
#!ipxe

# Node: aa:bb:cc:dd:ee:ff
# State: unknown (new node)

kernel http://10.0.10.22:8081/iso/proxmox/vmlinuz ...
initrd http://10.0.10.22:8081/iso/proxmox/initrd.img
boot
```

The script varies based on:
- Known vs unknown MAC
- Node state (discovered needs install, ready boots from disk)
- Configuration in settings

#### Preseed/Answer File

```
GET /boot/preseed/:mac
```

Returns Proxmox autoinstall answer file customized for this node.

---

### Health

#### Health Check

```
GET /health
```

Response:
```json
{
  "status": "ok",
  "version": "0.1.0",
  "checks": {
    "database": "ok",
    "ldap": "ok"
  }
}
```

#### Readiness

```
GET /ready
```

Returns 200 if ready to serve traffic, 503 otherwise.

---

## Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `bad_request` | 400 | Invalid request body |
| `unauthorized` | 401 | Missing or invalid auth |
| `forbidden` | 403 | Insufficient permissions |
| `not_found` | 404 | Resource not found |
| `conflict` | 409 | Resource already exists |
| `internal_error` | 500 | Server error |

## Rate Limiting

No rate limiting in v0.1 (homelab scale).

Future consideration: Per-IP limits for agent endpoints.

## Versioning

API version is in the URL path: `/api/v1/...`

Breaking changes will increment the version. Old versions supported for at least one minor release.

## OpenAPI Spec

Full OpenAPI 3.0 specification available at:

```
GET /api/v1/openapi.json
GET /api/v1/openapi.yaml
```

Swagger UI (development only):

```
GET /api/v1/docs
```
