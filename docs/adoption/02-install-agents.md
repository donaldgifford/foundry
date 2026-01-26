# Install Agents on Existing Nodes

This guide installs the Foundry agent on your existing Proxmox nodes so they appear in Foundry's inventory.

## Overview

For existing nodes, the agent:
- Registers the node with Foundry
- Reports hardware profile
- Marks the node as "imported" (already configured)
- Enables future remote commands

**No PXE reboot required** — just install the agent on running nodes.

## Prerequisites

- SSH access to your Proxmox nodes
- Foundry API accessible from nodes
- Agent secret (from Foundry secrets)

## Installation Methods

### Method 1: Install Script (Recommended)

Foundry serves an install script that handles everything:

```bash
# SSH to each Proxmox node and run:
curl -fsSL http://foundry.homelab.local:8080/install-agent.sh | \
  FOUNDRY_API_URL=http://foundry.homelab.local:8080 \
  FOUNDRY_AGENT_SECRET=your-agent-secret \
  bash
```

The script:
1. Downloads the agent binary
2. Creates systemd service
3. Configures and starts the agent
4. Agent registers with Foundry

### Method 2: Manual Installation

If you prefer to see what's happening:

```bash
# SSH to Proxmox node

# Download agent binary
curl -L -o /usr/local/bin/foundry-agent \
  http://foundry.homelab.local:8080/agent/foundry-agent-linux-amd64
chmod +x /usr/local/bin/foundry-agent

# Create config directory
mkdir -p /etc/foundry-agent
mkdir -p /var/lib/foundry-agent

# Create environment file
cat > /etc/foundry-agent/agent.env << 'EOF'
FOUNDRY_API_URL=http://foundry.homelab.local:8080
FOUNDRY_AGENT_SECRET=your-agent-secret
FOUNDRY_LOG_LEVEL=info
FOUNDRY_DATA_DIR=/var/lib/foundry-agent
FOUNDRY_IMPORT_MODE=true
EOF

# Create systemd service
cat > /etc/systemd/system/foundry-agent.service << 'EOF'
[Unit]
Description=Foundry Agent
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
EnvironmentFile=/etc/foundry-agent/agent.env
ExecStart=/usr/local/bin/foundry-agent
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
EOF

# Enable and start
systemctl daemon-reload
systemctl enable foundry-agent
systemctl start foundry-agent

# Check status
systemctl status foundry-agent
journalctl -u foundry-agent -f
```

### Method 3: Your Own Automation

If you have existing automation (Ansible, Salt, Puppet, shell scripts, etc.), the key pieces are:

| Item | Value |
|------|-------|
| Binary URL | `http://foundry:8080/agent/foundry-agent-linux-amd64` |
| Install path | `/usr/local/bin/foundry-agent` |
| Config path | `/etc/foundry-agent/agent.env` |
| Data path | `/var/lib/foundry-agent` |
| Required env vars | `FOUNDRY_API_URL`, `FOUNDRY_AGENT_SECRET` |
| Optional env var | `FOUNDRY_IMPORT_MODE=true` (skips provisioning commands) |

## Import Mode

The key difference for existing nodes is `FOUNDRY_IMPORT_MODE=true`:

```
Regular mode (PXE provisioned):
  Agent registers → State: discovered → Waits for approval → Commands execute

Import mode (existing nodes):
  Agent registers → State: imported → Ready immediately → No commands needed
```

Imported nodes:
- Already have hostname configured
- Already in the cluster
- May or may not have LDAP (Foundry won't touch it unless you ask)
- Just sync inventory and report hardware

## Verify Installation

On the Proxmox node:

```bash
# Check agent is running
systemctl status foundry-agent

# Check logs
journalctl -u foundry-agent | tail -20

# You should see:
# "registered with foundry" or "connected to foundry"
# "hardware profile reported"
```

In Foundry UI:

1. Open `http://foundry.homelab.local:8080`
2. Go to **Nodes**
3. Your existing nodes should appear with state **imported**

## Bulk Installation

For multiple nodes, a simple loop works:

```bash
# From your workstation with SSH access

NODES="10.0.10.10 10.0.10.11 10.0.10.12 10.0.10.13"
FOUNDRY_URL="http://foundry.homelab.local:8080"
AGENT_SECRET="your-agent-secret"

for node in $NODES; do
  echo "Installing agent on $node..."
  ssh root@$node "curl -fsSL ${FOUNDRY_URL}/install-agent.sh | \
    FOUNDRY_API_URL=${FOUNDRY_URL} \
    FOUNDRY_AGENT_SECRET=${AGENT_SECRET} \
    bash"
done
```

Or use whatever automation you already have.

## Troubleshooting

### Agent can't reach Foundry

```bash
# Test connectivity from Proxmox node
curl http://foundry.homelab.local:8080/health

# If DNS fails, try IP directly
curl http://10.0.10.50:8080/health

# Check firewall
iptables -L -n | grep 8080
```

### Agent registration fails

```bash
# Check agent logs
journalctl -u foundry-agent -f

# Common issues:
# - Wrong FOUNDRY_API_URL
# - Wrong FOUNDRY_AGENT_SECRET
# - Network/firewall blocking
```

### Node doesn't appear in UI

```bash
# Verify agent is running
systemctl status foundry-agent

# Check if registered
cat /var/lib/foundry-agent/agent.json
# Should contain node_id and agent_token

# If empty, agent hasn't successfully registered yet
# Check logs for errors
```

## Uninstalling

If you need to remove the agent:

```bash
systemctl stop foundry-agent
systemctl disable foundry-agent
rm /etc/systemd/system/foundry-agent.service
rm /usr/local/bin/foundry-agent
rm -rf /etc/foundry-agent
rm -rf /var/lib/foundry-agent
systemctl daemon-reload
```

## Next Step

Proceed to [Import Existing Cluster](./03-import-cluster.md)
