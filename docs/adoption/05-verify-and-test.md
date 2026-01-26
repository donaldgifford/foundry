# Verify and Test

Final verification that your Foundry adoption is complete and working.

## Checklist

### 1. Foundry Running

```bash
# Pods healthy
kubectl get pods -n foundry
# All should be Running/Ready

# API responding
curl http://foundry.homelab.local:8080/health
# {"status": "ok"}

# UI accessible
open http://foundry.homelab.local:8080
```

✅ Foundry deployed and accessible

### 2. Existing Nodes Imported

Open Foundry UI → **Nodes**

You should see:
- All your existing Proxmox nodes listed
- State: `imported` or `ready`
- Hardware info populated (CPU, RAM, GPU, disks)
- Last seen: recent timestamp

```bash
# Via API
curl http://foundry.homelab.local:8080/api/v1/nodes \
  -H "X-API-Key: your-api-key" | jq '.data[] | {hostname: .hostname_current, state: .state}'
```

✅ All existing nodes visible in Foundry

### 3. Cluster Imported

Open Foundry UI → **Clusters**

You should see:
- Your cluster listed
- Master node identified
- All nodes associated with cluster
- Status: healthy

```bash
# Via API
curl http://foundry.homelab.local:8080/api/v1/clusters \
  -H "X-API-Key: your-api-key" | jq
```

✅ Cluster topology correct

### 4. Agents Reporting

On each Proxmox node:

```bash
systemctl status foundry-agent
# Should be active (running)

journalctl -u foundry-agent | tail -5
# Should show recent heartbeat/status messages
```

In Foundry UI, check "Last Seen" for each node — should be within the poll interval (default 30s).

✅ Agents connected and reporting

### 5. PXE Boot Chain

```bash
# Test TFTP
tftp foundry.homelab.local -c get undionly.kpxe && rm undionly.kpxe
# Should succeed

# Test boot endpoint
curl "http://foundry.homelab.local:8080/api/v1/boot/ipxe?mac=00:11:22:33:44:55"
# Should return iPXE script
```

✅ PXE components serving

### 6. DHCP Configuration

```bash
nmap --script broadcast-dhcp-discover -e eth0 2>/dev/null | grep -E "(Next|Boot)"
# Next Server: <foundry-ip>
# Boot Filename: undionly.kpxe
```

✅ DHCP advertising PXE

## Test New Node Provisioning

The real test — add new hardware:

### Option A: Real Hardware

1. Get a spare server (or one you're willing to reinstall)
2. Connect to the server VLAN
3. Enable PXE boot in BIOS
4. Power on
5. Watch it:
   - Get IP from DHCP
   - Load iPXE
   - Boot Proxmox installer
   - Install Proxmox
   - Agent registers

### Option B: Proxmox VM with PXE

Create a VM in your existing Proxmox to test PXE:

```bash
# On Proxmox
qm create 9999 \
  --name pxe-test \
  --memory 4096 \
  --cores 2 \
  --net0 virtio,bridge=vmbr0 \
  --boot order=net0 \
  --scsihw virtio-scsi-pci \
  --scsi0 local-zfs:32

qm start 9999
```

Open the console and watch it PXE boot.

**Note**: This VM won't join your Proxmox cluster (nested Proxmox is weird), but it validates the PXE → install → agent flow.

### What to Watch For

```
Timeline:
─────────

0:00  Power on
0:30  DHCP acquired, TFTP loading
1:00  iPXE loaded, chaining to Foundry
1:30  Proxmox installer starts
...   (5-15 min depending on hardware)
...   Proxmox installed, first boot
...   Agent starts, registers

In Foundry UI:
──────────────
• New node appears in Nodes list
• State: "discovered"
• Hardware info populated
• Waiting for approval
```

### Approve the Test Node

1. Click on the new node
2. Set hostname (e.g., `node-test`)
3. Select cluster to join
4. Click **Approve**

Watch the state progress:
```
discovered → approved → configuring → joining → ready
```

### Verify Cluster Join

On your Proxmox master:

```bash
pvecm status
# New node should appear in nodelist

pvecm nodes
# Should list all nodes including the new one
```

### Cleanup Test Node

If this was just a test:

```bash
# On Proxmox master
pvecm delnode node-test

# In Foundry UI
# Delete the node from inventory

# If it was a VM
qm destroy 9999
```

## Post-Adoption Tasks

### Enable LDAP (When Ready)

Once you've verified everything works:

1. Configure LDAP settings in Foundry (pointing to your LLDAP)
2. Enable LDAP
3. Reconfigure existing nodes to add LDAP realm
4. Future nodes will get LDAP automatically

See [Enabling LDAP Post-Bootstrap](../startup/07-enabling-ldap.md)

### Set Up Monitoring

Consider adding:
- Prometheus metrics from Foundry (endpoint TBD)
- Alerts for agent disconnection
- Dashboard for cluster health

### Document Your Setup

Record:
- Foundry URL
- API key location (secrets manager?)
- Agent secret
- Cluster join fingerprint
- Any customizations you made

## Success Criteria

Your adoption is complete when:

- [x] Foundry running on K8s
- [x] All existing nodes imported with agents
- [x] Cluster topology imported
- [x] PXE boot chain tested
- [x] New node successfully provisioned and joined cluster
- [ ] LDAP enabled (optional, can do later)

## What's Next

With adoption complete:

- **Day-to-day**: Plug in new hardware, approve in UI, done
- **v0.2**: Hardware-aware VM templates will auto-build
- **v0.3**: Create VMs through Foundry
- **v0.4**: Talos integration for K8s node provisioning

You've successfully adopted Foundry into your existing infrastructure. 🎉
