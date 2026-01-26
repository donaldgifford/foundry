# Data Model

## Overview

Foundry uses PostgreSQL for persistent storage. This document describes the schema for v0.1.

## Entity Relationship

```
┌─────────────┐       ┌─────────────┐
│   Cluster   │       │  Settings   │
│             │       │  (singleton)│
└──────┬──────┘       └─────────────┘
       │
       │ 1:N
       │
┌──────▼──────┐
│    Node     │
│             │
└──────┬──────┘
       │
       │ 1:N
       │
┌──────▼──────┐
│   Command   │
│             │
└─────────────┘
```

## Tables

### nodes

The primary inventory table for all discovered and managed hosts.

```sql
CREATE TABLE nodes (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    mac_address     TEXT UNIQUE NOT NULL,
    
    -- Current state (reported by agent)
    hostname_current    TEXT,
    ip_address          INET,
    agent_version       TEXT,
    last_seen           TIMESTAMPTZ,
    
    -- Desired state (set by admin)
    hostname_desired    TEXT,
    
    -- State machine
    state               TEXT NOT NULL DEFAULT 'discovered',
    error_message       TEXT,
    
    -- Hardware profile (JSON from agent)
    hardware            JSONB,
    
    -- Relationships
    cluster_id          UUID REFERENCES clusters(id),
    
    -- Timestamps
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Indexes
CREATE INDEX idx_nodes_state ON nodes(state);
CREATE INDEX idx_nodes_cluster ON nodes(cluster_id);
CREATE INDEX idx_nodes_last_seen ON nodes(last_seen);

-- Hardware JSON queries (GIN index for JSONB)
CREATE INDEX idx_nodes_hardware ON nodes USING GIN (hardware);
```

**Node States:**

| State | Description |
|-------|-------------|
| `discovered` | Agent registered, awaiting admin approval |
| `approved` | Admin configured, commands queued |
| `configuring` | Agent executing setup commands |
| `joining` | Cluster join in progress |
| `ready` | Fully provisioned and healthy |
| `error` | Something failed, see error_message |

**Hardware JSONB Structure:**

```json
{
  "cpu": {
    "vendor": "intel",
    "model": "Intel(R) Xeon(R) Gold 6226R",
    "cores": 16,
    "threads": 32,
    "features": ["avx2", "avx512", "aes"]
  },
  "memory": {
    "total_gb": 256,
    "dimms": [
      {"slot": "A1", "size_gb": 32, "speed_mhz": 2933}
    ]
  },
  "gpu": {
    "vendor": "nvidia",
    "model": "NVIDIA A4000",
    "device_id": "10de:24b0",
    "memory_gb": 16
  },
  "disks": [
    {"name": "nvme0n1", "type": "nvme", "size_gb": 1000, "model": "Samsung 980 Pro"},
    {"name": "sda", "type": "ssd", "size_gb": 4000, "model": "Samsung 870 EVO"}
  ],
  "nics": [
    {"name": "eth0", "mac": "aa:bb:cc:dd:ee:ff", "speed_mbps": 10000, "driver": "i40e"}
  ]
}
```

### clusters

Proxmox cluster definitions.

```sql
CREATE TABLE clusters (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                TEXT UNIQUE NOT NULL,
    
    -- Connection info
    master_ip           INET NOT NULL,
    master_node_id      UUID REFERENCES nodes(id),
    
    -- Cluster join credentials
    join_fingerprint    TEXT,
    
    -- Timestamps
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

### commands

Command queue for agent execution.

```sql
CREATE TABLE commands (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    node_id         UUID NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
    
    -- Command details
    type            TEXT NOT NULL,
    payload         JSONB NOT NULL DEFAULT '{}',
    priority        INTEGER NOT NULL DEFAULT 100,
    
    -- Execution state
    state           TEXT NOT NULL DEFAULT 'pending',
    result          JSONB,
    error_message   TEXT,
    
    -- Timestamps
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    sent_at         TIMESTAMPTZ,
    started_at      TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ
);

-- Indexes
CREATE INDEX idx_commands_node ON commands(node_id);
CREATE INDEX idx_commands_state ON commands(state);
CREATE INDEX idx_commands_pending ON commands(node_id, state) WHERE state = 'pending';
```

**Command Types (v0.1):**

| Type | Payload | Description |
|------|---------|-------------|
| `set_hostname` | `{"hostname": "node-02"}` | Change node hostname |
| `configure_ldap` | `{"realm": "lldap", "host": "...", ...}` | Add LDAP realm to Proxmox |
| `join_cluster` | `{"master_ip": "...", "fingerprint": "..."}` | Join Proxmox cluster |

**Command States:**

| State | Description |
|-------|-------------|
| `pending` | Queued, not yet sent to agent |
| `sent` | Delivered to agent |
| `running` | Agent is executing |
| `success` | Completed successfully |
| `failed` | Execution failed |
| `cancelled` | Manually cancelled |

### settings

Global configuration (singleton pattern).

```sql
CREATE TABLE settings (
    id                      INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    
    -- Network defaults
    default_domain          TEXT NOT NULL DEFAULT 'homelab.local',
    default_dns             TEXT NOT NULL DEFAULT '10.0.10.1',
    default_gateway         TEXT NOT NULL DEFAULT '10.0.10.1',
    
    -- Proxmox defaults
    proxmox_root_password_hash  TEXT,
    proxmox_iso_url             TEXT,
    
    -- LDAP configuration
    ldap_host               TEXT,
    ldap_port               INTEGER DEFAULT 3890,
    ldap_base_dn            TEXT,
    ldap_bind_dn            TEXT,
    ldap_bind_password      TEXT,  -- Consider encrypting
    ldap_user_dn            TEXT,
    ldap_group_dn           TEXT,
    ldap_admin_group        TEXT DEFAULT 'proxmox-admins',
    
    -- Timestamps
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Ensure only one row
INSERT INTO settings (id) VALUES (1) ON CONFLICT DO NOTHING;
```

## Go Domain Types

```go
// internal/domain/node.go

package domain

import (
    "time"
    "net/netip"
    
    "github.com/google/uuid"
)

type NodeState string

const (
    NodeStateDiscovered  NodeState = "discovered"
    NodeStateApproved    NodeState = "approved"
    NodeStateConfiguring NodeState = "configuring"
    NodeStateJoining     NodeState = "joining"
    NodeStateReady       NodeState = "ready"
    NodeStateError       NodeState = "error"
)

type Node struct {
    ID              uuid.UUID
    MACAddress      string
    
    HostnameCurrent string
    HostnameDesired string
    IPAddress       netip.Addr
    
    State           NodeState
    ErrorMessage    string
    
    Hardware        *HardwareProfile
    AgentVersion    string
    LastSeen        time.Time
    
    ClusterID       *uuid.UUID
    
    CreatedAt       time.Time
    UpdatedAt       time.Time
}

type HardwareProfile struct {
    CPU     CPUInfo      `json:"cpu"`
    Memory  MemoryInfo   `json:"memory"`
    GPU     *GPUInfo     `json:"gpu,omitempty"`
    Disks   []DiskInfo   `json:"disks"`
    NICs    []NICInfo    `json:"nics"`
}

type CPUInfo struct {
    Vendor   string   `json:"vendor"`
    Model    string   `json:"model"`
    Cores    int      `json:"cores"`
    Threads  int      `json:"threads"`
    Features []string `json:"features"`
}

type MemoryInfo struct {
    TotalGB int        `json:"total_gb"`
    DIMMs   []DIMMInfo `json:"dimms,omitempty"`
}

type GPUInfo struct {
    Vendor   string `json:"vendor"`
    Model    string `json:"model"`
    DeviceID string `json:"device_id"`
    MemoryGB int    `json:"memory_gb"`
}

type DiskInfo struct {
    Name   string `json:"name"`
    Type   string `json:"type"` // nvme, ssd, hdd
    SizeGB int    `json:"size_gb"`
    Model  string `json:"model"`
}

type NICInfo struct {
    Name     string `json:"name"`
    MAC      string `json:"mac"`
    SpeedMbps int   `json:"speed_mbps"`
    Driver   string `json:"driver"`
}
```

```go
// internal/domain/command.go

package domain

import (
    "encoding/json"
    "time"
    
    "github.com/google/uuid"
)

type CommandType string

const (
    CommandSetHostname   CommandType = "set_hostname"
    CommandConfigureLDAP CommandType = "configure_ldap"
    CommandJoinCluster   CommandType = "join_cluster"
)

type CommandState string

const (
    CommandStatePending   CommandState = "pending"
    CommandStateSent      CommandState = "sent"
    CommandStateRunning   CommandState = "running"
    CommandStateSuccess   CommandState = "success"
    CommandStateFailed    CommandState = "failed"
    CommandStateCancelled CommandState = "cancelled"
)

type Command struct {
    ID           uuid.UUID
    NodeID       uuid.UUID
    
    Type         CommandType
    Payload      json.RawMessage
    Priority     int
    
    State        CommandState
    Result       json.RawMessage
    ErrorMessage string
    
    CreatedAt    time.Time
    SentAt       *time.Time
    StartedAt    *time.Time
    CompletedAt  *time.Time
}

// Typed payloads

type SetHostnamePayload struct {
    Hostname string `json:"hostname"`
}

type ConfigureLDAPPayload struct {
    RealmName    string `json:"realm_name"`
    Host         string `json:"host"`
    Port         int    `json:"port"`
    BaseDN       string `json:"base_dn"`
    BindDN       string `json:"bind_dn"`
    BindPassword string `json:"bind_password"`
    AdminGroup   string `json:"admin_group"`
}

type JoinClusterPayload struct {
    MasterIP    string `json:"master_ip"`
    Fingerprint string `json:"fingerprint"`
}
```

## Migrations

Migrations are stored in `internal/store/postgres/migrations/` using golang-migrate format.

```
migrations/
├── 000001_initial_schema.up.sql
├── 000001_initial_schema.down.sql
├── 000002_add_hardware_index.up.sql
└── 000002_add_hardware_index.down.sql
```

**000001_initial_schema.up.sql:**

```sql
-- Clusters table
CREATE TABLE clusters (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name                TEXT UNIQUE NOT NULL,
    master_ip           INET NOT NULL,
    master_node_id      UUID,
    join_fingerprint    TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Nodes table
CREATE TABLE nodes (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    mac_address         TEXT UNIQUE NOT NULL,
    hostname_current    TEXT,
    hostname_desired    TEXT,
    ip_address          INET,
    state               TEXT NOT NULL DEFAULT 'discovered',
    error_message       TEXT,
    hardware            JSONB,
    agent_version       TEXT,
    last_seen           TIMESTAMPTZ,
    cluster_id          UUID REFERENCES clusters(id),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Add foreign key for cluster master node
ALTER TABLE clusters 
    ADD CONSTRAINT fk_master_node 
    FOREIGN KEY (master_node_id) REFERENCES nodes(id);

-- Commands table
CREATE TABLE commands (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    node_id         UUID NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
    type            TEXT NOT NULL,
    payload         JSONB NOT NULL DEFAULT '{}',
    priority        INTEGER NOT NULL DEFAULT 100,
    state           TEXT NOT NULL DEFAULT 'pending',
    result          JSONB,
    error_message   TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    sent_at         TIMESTAMPTZ,
    started_at      TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ
);

-- Settings table
CREATE TABLE settings (
    id                          INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    default_domain              TEXT NOT NULL DEFAULT 'homelab.local',
    default_dns                 TEXT NOT NULL DEFAULT '10.0.10.1',
    default_gateway             TEXT NOT NULL DEFAULT '10.0.10.1',
    proxmox_root_password_hash  TEXT,
    proxmox_iso_url             TEXT,
    ldap_host                   TEXT,
    ldap_port                   INTEGER DEFAULT 3890,
    ldap_base_dn                TEXT,
    ldap_bind_dn                TEXT,
    ldap_bind_password          TEXT,
    ldap_user_dn                TEXT,
    ldap_group_dn               TEXT,
    ldap_admin_group            TEXT DEFAULT 'proxmox-admins',
    updated_at                  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Initialize settings
INSERT INTO settings (id) VALUES (1);

-- Indexes
CREATE INDEX idx_nodes_state ON nodes(state);
CREATE INDEX idx_nodes_cluster ON nodes(cluster_id);
CREATE INDEX idx_nodes_last_seen ON nodes(last_seen);
CREATE INDEX idx_commands_node ON commands(node_id);
CREATE INDEX idx_commands_state ON commands(state);
CREATE INDEX idx_commands_pending ON commands(node_id, state) WHERE state = 'pending';
```

## Future Schema (v0.2+)

### templates (v0.2)

```sql
CREATE TABLE templates (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            TEXT UNIQUE NOT NULL,
    os_type         TEXT NOT NULL,
    
    -- Packer configuration
    packer_source   JSONB NOT NULL,  -- {type: "git", repo: "...", path: "..."}
    variables       JSONB DEFAULT '{}',
    
    -- Template metadata
    current_version_id  UUID,
    default_tags    JSONB DEFAULT '[]',
    
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE template_versions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id     UUID NOT NULL REFERENCES templates(id),
    version         TEXT NOT NULL,
    proxmox_vmid    INTEGER,
    build_job_id    UUID,
    
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

### extension_rules (v0.2 - Talos)

```sql
CREATE TABLE extension_rules (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            TEXT UNIQUE NOT NULL,
    description     TEXT,
    priority        INTEGER NOT NULL DEFAULT 100,
    
    -- Conditions (JSONB for flexibility)
    conditions      JSONB NOT NULL,
    
    -- What to add
    extensions      JSONB DEFAULT '[]',
    kernel_args     JSONB DEFAULT '[]',
    
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

### vms (v0.3)

```sql
CREATE TABLE vms (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            TEXT NOT NULL,
    proxmox_vmid    INTEGER NOT NULL,
    
    node_id         UUID NOT NULL REFERENCES nodes(id),
    template_id     UUID REFERENCES templates(id),
    
    state           TEXT NOT NULL DEFAULT 'creating',
    tags            JSONB DEFAULT '[]',
    
    -- Resource allocation
    cpu_cores       INTEGER NOT NULL,
    memory_mb       INTEGER NOT NULL,
    disk_gb         INTEGER NOT NULL,
    
    ip_address      INET,
    
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    
    UNIQUE(node_id, proxmox_vmid)
);
```
