# Configure PXE for New Nodes

Now that Foundry knows about your existing infrastructure, configure PXE boot so new hardware automatically provisions.

## Overview

The PXE flow for new nodes:

```
New server → DHCP (your router) → PXE (Foundry on K8s) → 
Proxmox install → Agent → Register → Approve → Join cluster
```

The key is pointing your DHCP server at Foundry.

## Get Foundry's Address

Find your Foundry service IP:

```bash
kubectl get svc -n foundry foundry

# Example output:
# NAME      TYPE           CLUSTER-IP     EXTERNAL-IP   PORT(S)
# foundry   LoadBalancer   10.96.100.50   10.0.10.50    8080:30080/TCP,69:30069/UDP
```

Note the **EXTERNAL-IP** — this is what DHCP needs to point to.

If using Cilium BGP, this should be a routable IP from your Proxmox/server VLAN.

## Verify Foundry is Serving PXE

```bash
# Test TFTP (from a machine on the same network)
apt install -y tftp-hpa
tftp 10.0.10.50 -c get undionly.kpxe
ls -la undionly.kpxe

# Test HTTP boot endpoint
curl "http://10.0.10.50:8080/api/v1/boot/ipxe?mac=aa:bb:cc:dd:ee:ff"
```

If TFTP times out, check:
- UDP port 69 is exposed through your LoadBalancer
- No firewall blocking UDP
- Cilium/MetalLB is advertising the service

## Configure DHCP

### UniFi

1. Open UniFi Network Controller
2. **Settings → Networks → (your server network)**
3. Under **DHCP**:
   - Enable **Network Boot**
   - **TFTP Server**: `10.0.10.50` (Foundry's IP)
   - **Boot Filename**: `undionly.kpxe`
4. Save

### pfSense / OPNsense

1. **Services → DHCP Server → (interface)**
2. Scroll to **Network Booting**
3. Enable and set:
   - **Next Server**: `10.0.10.50`
   - **Default BIOS filename**: `undionly.kpxe`
   - **UEFI 64-bit filename**: `ipxe.efi`

### Other DHCP Servers

Set DHCP options:
- **Option 66 (TFTP Server)**: `10.0.10.50`
- **Option 67 (Bootfile)**: `undionly.kpxe`

## TFTP Challenges with Kubernetes

TFTP over UDP through Kubernetes can be tricky. If you have issues:

### Option 1: Verify LoadBalancer UDP Support

Cilium and MetalLB both support UDP LoadBalancers. Ensure your service exposes port 69/UDP:

```yaml
apiVersion: v1
kind: Service
metadata:
  name: foundry
spec:
  type: LoadBalancer
  ports:
    - name: http
      port: 8080
      protocol: TCP
    - name: tftp
      port: 69
      protocol: UDP  # Explicitly UDP
```

### Option 2: NodePort for TFTP

If LoadBalancer UDP doesn't work:

```yaml
apiVersion: v1
kind: Service
metadata:
  name: foundry-tftp
  namespace: foundry
spec:
  type: NodePort
  selector:
    app: foundry-server
  ports:
    - name: tftp
      port: 69
      targetPort: 69
      nodePort: 30069
      protocol: UDP
```

Then point DHCP at any K8s node IP on port 30069. (Some DHCP servers don't support non-standard TFTP ports though.)

### Option 3: Separate TFTP Server

Run a minimal TFTP server outside K8s (LXC or VM) that:
1. Serves the iPXE binary
2. iPXE then chains to Foundry's HTTP endpoint

```bash
# On a small LXC/VM
apt install -y tftpd-hpa

# Configure to serve iPXE files
cat > /etc/default/tftpd-hpa << 'EOF'
TFTP_DIRECTORY="/srv/tftp"
TFTP_ADDRESS="0.0.0.0:69"
EOF

# Download iPXE
mkdir -p /srv/tftp
cd /srv/tftp
wget http://boot.ipxe.org/undionly.kpxe
wget http://boot.ipxe.org/ipxe.efi

# Create boot script that chains to Foundry
cat > /srv/tftp/boot.ipxe << 'EOF'
#!ipxe
chain http://10.0.10.50:8080/api/v1/boot/ipxe?mac=${net0/mac}
EOF

systemctl restart tftpd-hpa
```

Point DHCP at this TFTP server. iPXE will chain to Foundry's HTTP API for the actual boot instructions.

## Test the Full Chain

1. **Verify DHCP options**:
   ```bash
   nmap --script broadcast-dhcp-discover -e eth0
   # Should show next-server and boot filename
   ```

2. **Boot a test server** (or VM with PXE enabled):
   - Should get IP from DHCP
   - Should load iPXE from TFTP
   - iPXE should chain to Foundry
   - Should see Proxmox installer (or Foundry discovery menu)

3. **Check Foundry logs**:
   ```bash
   kubectl logs -n foundry deploy/foundry-server -f
   # Look for boot requests from the MAC address
   ```

## Boot Behavior for Unknown MACs

When a new (unknown) MAC PXE boots:

```
Unknown MAC boots
       │
       ▼
Foundry returns Proxmox installer iPXE script
       │
       ▼
Proxmox installs (with agent in post-install)
       │
       ▼
Agent registers with Foundry
       │
       ▼
Node appears as "discovered" in UI
       │
       ▼
You approve → commands run → node joins cluster
```

## Security Note

PXE boot is inherently trusting — any machine on the VLAN can boot and install. Consider:

- **VLAN isolation**: Only servers on the server VLAN can PXE boot
- **Physical security**: Control what gets plugged in
- **Approval step**: Foundry requires manual approval before cluster join

## Next Step

Proceed to [Verify and Test](./05-verify-and-test.md)
