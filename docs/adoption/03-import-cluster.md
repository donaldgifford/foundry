# Import Existing Cluster

After agents are installed, Foundry knows about your nodes but not your cluster topology. This guide imports your existing Proxmox cluster.

## What Import Does

```
Before import:
─────────────
Foundry sees:
├── node-01 (imported, standalone)
├── node-02 (imported, standalone)
├── node-03 (imported, standalone)
└── node-04 (imported, standalone)

After import:
──────────────
Foundry sees:
└── Cluster: homelab
    ├── node-01 (master)
    ├── node-02 (member)
    ├── node-03 (member)
    └── node-04 (member)
```

This enables:
- New nodes can auto-join the cluster
- Cluster health monitoring
- Proper inventory organization

## Get Cluster Info

On your existing Proxmox cluster master node:

```bash
# Get cluster status
pvecm status

# Sample output:
# Cluster information
# -------------------
# Name:             homelab
# Config Version:   4
# Transport:        knet
# Secure auth:      on
# 
# Quorum information
# ------------------
# ...

# Get fingerprint for cluster joins
pvecm expected 1  # Temporarily, to get fingerprint
cat /etc/pve/corosync.conf | grep -A5 nodelist

# Or get the join info directly
pvecm add --help  # Shows expected format
```

Note down:
- **Cluster name**: `homelab` (or whatever yours is called)
- **Master node IP**: The node you'd point `pvecm add` at
- **Join fingerprint**: For future nodes to join securely

## Register Cluster in Foundry

### Via UI

1. Open Foundry UI
2. Go to **Clusters**
3. Click **Import Cluster**
4. Fill in:
   - Name: `homelab`
   - Master IP: `10.0.10.10`
   - Join fingerprint: (from `pvecm status`)
5. Click **Import**

Foundry will:
- Query the master node's Proxmox API
- Discover all cluster members
- Match them to registered agents
- Update node states to show cluster membership

### Via API

```bash
curl -X POST http://foundry.homelab.local:8080/api/v1/clusters/import \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key" \
  -d '{
    "name": "homelab",
    "master_ip": "10.0.10.10",
    "join_fingerprint": "AA:BB:CC:DD:EE:FF:...",
    "discover_members": true
  }'
```

## Associate Nodes with Cluster

If auto-discovery doesn't work (network issues, API access), manually associate:

### Via UI

1. Go to **Nodes**
2. Click on an imported node
3. Click **Edit**
4. Set **Cluster**: `homelab`
5. Save

### Via API

```bash
# For each node
curl -X PATCH http://foundry.homelab.local:8080/api/v1/nodes/{node-id} \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key" \
  -d '{
    "cluster_id": "cluster-uuid"
  }'
```

## Designate Master Node

Tell Foundry which node is the cluster master:

### Via UI

1. Go to **Clusters → homelab**
2. Click **Settings**
3. Set **Master Node**: `node-01`
4. Save

### Via API

```bash
curl -X PATCH http://foundry.homelab.local:8080/api/v1/clusters/{cluster-id} \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key" \
  -d '{
    "master_node_id": "node-01-uuid"
  }'
```

## Verify Import

After import, your cluster view should show:

```
Clusters
────────
homelab
├── Status: healthy
├── Nodes: 4
├── Master: node-01 (10.0.10.10)
└── Members:
    ├── node-01 ● ready (master)
    ├── node-02 ● ready
    ├── node-03 ● ready
    └── node-04 ● ready
```

Check via API:

```bash
curl http://foundry.homelab.local:8080/api/v1/clusters \
  -H "X-API-Key: your-api-key" | jq
```

## Enable LDAP (Optional)

If your existing nodes already have LDAP configured, great — Foundry won't touch it.

If you want Foundry to manage LDAP configuration:

1. Go to **Settings**
2. Enable LDAP and configure connection to your LLDAP
3. For each node, use **Actions → Reconfigure → Configure LDAP**

Or let Foundry handle LDAP automatically for future nodes only.

See [Enabling LDAP Post-Bootstrap](../startup/07-enabling-ldap.md) for details.

## What About Existing VMs?

v0.1 focuses on node management. VM inventory import is planned for v0.3.

For now, existing VMs continue to work — Foundry doesn't touch them. You'll manage new VMs through Foundry once that feature ships.

## Next Step

Proceed to [Configure PXE for New Nodes](./04-configure-pxe.md)
