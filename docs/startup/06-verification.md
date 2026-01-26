# Verification & First Node

This guide verifies your setup and walks through provisioning your first node.

## Pre-Flight Checklist

Before testing with a real server, verify all components:

### 1. PostgreSQL

```bash
# From Foundry container (or any machine)
psql -h 10.0.10.20 -U foundry -d foundry -c "SELECT version();"

# Expected: PostgreSQL version string
```

✅ PostgreSQL accessible and foundry database exists

### 2. Foundry API

```bash
# Health check (adjust once API is running)
curl http://10.0.10.21:8080/health

# Expected: {"status": "ok"} or similar
```

✅ Foundry API responding

### 3. Foundry UI

Open `http://10.0.10.21:8080` in browser

✅ Web interface loads

### 4. TFTP

```bash
# From any machine on the network
apt install -y tftp-hpa
tftp 10.0.10.21 -c get undionly.kpxe
ls -la undionly.kpxe
rm undionly.kpxe

# Expected: File downloads successfully
```

✅ TFTP serving boot files

### 5. Static File Server

```bash
# Check ISO is accessible
curl -I http://10.0.10.21:8081/iso/proxmox-ve_8.1-1.iso

# Expected: HTTP 200, Content-Length shows file size
```

✅ Proxmox ISO accessible over HTTP

### 6. DHCP PXE Options

```bash
# Using nmap
nmap --script broadcast-dhcp-discover -e eth0 2>/dev/null | grep -E "(Next|Boot)"

# Expected:
# Next Server (TFTP): 10.0.10.21
# Boot Filename: undionly.kpxe
```

✅ DHCP advertising PXE settings

### 7. LLDAP (Optional - Skip if LDAP not yet enabled)

If you have LLDAP running (on K8s or LXC):

```bash
# Test LDAP search
ldapsearch -x -H ldap://lldap.k8s.homelab.local:3890 \
  -D "cn=svc-foundry,ou=people,dc=homelab,dc=local" \
  -w "your-service-password" \
  -b "ou=people,dc=homelab,dc=local" \
  "(objectClass=person)" cn

# Expected: Your user entries
```

✅ LLDAP accessible (if configured)

## Configure Foundry Settings

Before your first node, configure defaults in Foundry:

### Via UI

1. Open Foundry UI: `http://10.0.10.21:8080`
2. Go to **Settings**
3. Configure:

| Setting | Value | Notes |
|---------|-------|-------|
| Default Domain | `homelab.local` | |
| Default DNS | `10.0.10.1` | Your DNS server |
| Default Gateway | `10.0.10.1` | |

**LDAP settings** (configure later when LLDAP is running):

| Setting | Value | Notes |
|---------|-------|-------|
| LDAP Enabled | ☐ (unchecked) | Enable after LLDAP is deployed |
| LDAP Host | (leave empty) | |

### Via API

```bash
curl -X PUT http://10.0.10.21:8080/api/v1/settings \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key" \
  -d '{
    "default_domain": "homelab.local",
    "default_dns": "10.0.10.1",
    "default_gateway": "10.0.10.1"
  }'
```

## Register Your Cluster

Tell Foundry about the existing Proxmox cluster:

### Get Cluster Fingerprint

On your bootstrap node (R640):

```bash
# Get the cluster fingerprint
pvecm status | grep -i fingerprint

# Or
cat /etc/pve/corosync.conf | grep -A5 "nodelist"
```

### Create Cluster in Foundry

**Via UI**:
1. Go to **Clusters**
2. Click **Add Cluster**
3. Enter:
   - Name: `homelab`
   - Master IP: `10.0.10.10` (your R640)
   - Join Fingerprint: (from above)

**Via API**:
```bash
curl -X POST http://10.0.10.21:8080/api/v1/clusters \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key" \
  -d '{
    "name": "homelab",
    "master_ip": "10.0.10.10",
    "join_fingerprint": "AA:BB:CC:..."
  }'
```

## Boot Your First Node

Now the real test — provisioning an actual server.

### Step 1: Identify the Server

Get the MAC address of the server's primary NIC. Options:
- Check server documentation
- Check BIOS during POST
- Check switch port after plugging in

### Step 2: Prepare the Server

1. **Physical setup**: Plug into network (homelab VLAN), connect power
2. **BIOS configuration** (if not already done):
   - Enable PXE boot on primary NIC
   - Set network boot first in boot order
   - Disable Secure Boot if UEFI

### Step 3: Power On and Watch

Power on the server. You should see:

```
1. POST / BIOS
2. "Initializing Network..." or similar
3. DHCP: Obtaining IP address
4. TFTP: Loading undionly.kpxe
5. iPXE: Starting
6. iPXE: Chaining to http://10.0.10.21:8080/api/v1/boot/ipxe?mac=...
7. Proxmox installer starts (or waits for approval)
```

### Step 4: Monitor in Foundry

Open the Foundry UI and watch the **Nodes** page:

1. New node should appear in **Discovered** state
2. Hardware info populated (after agent runs)
3. Click on the node to see details

### Step 5: Approve the Node

1. Click on the discovered node
2. Set configuration:
   - Hostname: `node-02`
   - IP Address: (if static) or leave for DHCP
   - Cluster: `homelab`
3. Click **Approve & Configure**

### Step 6: Watch It Join

After approval, Foundry queues commands for the agent:

1. **set_hostname**: Changes hostname to `node-02`
2. **configure_ldap**: Adds LDAP realm to Proxmox
3. **join_cluster**: Runs `pvecm add` to join

Monitor progress in the UI or via:

```bash
# Check node status
curl http://10.0.10.21:8080/api/v1/nodes/NODE_ID

# Watch commands
curl http://10.0.10.21:8080/api/v1/nodes/NODE_ID/commands
```

### Step 7: Verify in Proxmox

Once status shows **Ready**:

1. Open Proxmox UI: `https://10.0.10.10:8006`
2. Check **Datacenter → Cluster** — new node should appear
3. Check **Datacenter → Permissions → Realms** — LDAP realm configured
4. Try logging in with your LDAP credentials: `username@lldap`

## Troubleshooting

### Node doesn't PXE boot

| Symptom | Check |
|---------|-------|
| No network activity | Is PXE enabled in BIOS? |
| Gets IP but stops | Is DHCP returning next-server? |
| TFTP timeout | Is port 69/udp open to Foundry? |
| iPXE error | Check Foundry logs |

```bash
# Watch TFTP requests
tcpdump -i any port 69

# Watch Foundry API requests  
tail -f /opt/foundry/data/logs/foundry.log
```

### Node installs but agent doesn't register

- Check network connectivity from new node
- Verify Foundry API is accessible from node network
- Check agent logs on the node: `/var/log/foundry-agent.log`

### Cluster join fails

```bash
# On the new node, try manually:
pvecm add 10.0.10.10

# Common issues:
# - Firewall blocking corosync ports (5405-5412)
# - SSH key issues
# - Hostname resolution problems
```

### LDAP configuration fails

```bash
# On the new node, test LDAP manually:
pveum realm add test --type ldap \
  --base-dn "ou=people,dc=homelab,dc=local" \
  --user-attr "uid" \
  --server1 10.0.10.21 \
  --port 3890

# Check Proxmox auth log
tail -f /var/log/pve/pvedaemon.log
```

## Success Criteria

Your first node is successfully provisioned when:

- [ ] Node PXE booted automatically
- [ ] Proxmox installed without manual intervention
- [ ] Node appeared in Foundry UI
- [ ] You approved and configured it
- [ ] Node joined the Proxmox cluster
- [ ] You can login via local root user

**After enabling LDAP** (see [Enabling LDAP Post-Bootstrap](./07-enabling-ldap.md)):
- [ ] LDAP authentication works on all nodes
- [ ] You can login with your LDAP user

## Next Nodes

For additional nodes, the process is:

1. Plug in and power on
2. Watch it appear in Foundry
3. Approve with hostname
4. Wait for Ready state

That's it. No USB drives, no clicking through installers, no SSH commands.

## What's Next

With v0.1 complete, you have:
- Automated bare-metal Proxmox provisioning
- Centralized LDAP authentication
- Single pane of glass for node management

Next versions will add:
- **v0.2**: Automated VM template builds based on hardware
- **v0.3**: VM provisioning through the API
- **v0.4+**: GitOps, Talos support, and more

See the [Roadmap](../ROADMAP.md) for details.
