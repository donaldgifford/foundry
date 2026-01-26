# Network Configuration

This guide configures your network to support PXE booting from Foundry.

## Overview

For PXE boot to work, the DHCP server must tell booting clients:
1. Where to find the TFTP server (Foundry)
2. What file to load (iPXE)

```
New Server                    UniFi DHCP                    Foundry
    │                             │                            │
    │── DHCP Discover ───────────▶│                            │
    │◀── DHCP Offer ──────────────│                            │
    │   (IP + next-server=Foundry)│                            │
    │                             │                            │
    │── TFTP Request (ipxe) ──────────────────────────────────▶│
    │◀── iPXE Binary ─────────────────────────────────────────│
    │                             │                            │
    │── HTTP Request (boot.ipxe) ─────────────────────────────▶│
    │◀── Boot Instructions ───────────────────────────────────│
```

## UniFi Configuration

### Step 1: Access DHCP Settings

1. Open UniFi Network Controller
2. Go to **Settings → Networks**
3. Select your homelab network/VLAN
4. Scroll to **DHCP** section

### Step 2: Configure DHCP Options

You need to set DHCP Option 66 (TFTP Server) and Option 67 (Boot Filename).

**In UniFi Network Application (newer UI)**:

1. Under DHCP, find **Advanced** or **DHCP Options**
2. Enable **Network Boot**
3. Set:
   - **TFTP Server**: `10.0.10.21`
   - **Boot Filename**: `undionly.kpxe` (for BIOS) or `ipxe.efi` (for UEFI)

**In UniFi Controller (older UI)**:

1. Settings → Networks → Edit Network
2. Scroll to **DHCP Name Server** section
3. Click **Show Options**
4. Set:
   - **DHCP Boot Filename**: `undionly.kpxe`
   - **DHCP Network Boot**: Enable
   - **DHCP TFTP Server**: `10.0.10.21`

### Step 3: DHCP Reservations (Optional but Recommended)

For nodes you know about in advance, create DHCP reservations:

1. Go to **Client Devices** or **Insights → Known Clients**
2. Find the MAC address (from server documentation or BIOS)
3. Create a fixed IP assignment:
   - MAC: `AA:BB:CC:DD:EE:02`
   - IP: `10.0.10.11`
   - Name: `node-02`

This ensures nodes get consistent IPs even before Foundry configures them.

## Alternative: pfSense/OPNsense

If using pfSense instead of UniFi:

### pfSense DHCP Configuration

1. Services → DHCP Server → [Your Interface]
2. Scroll to **TFTP** section
3. Set:
   - **TFTP Server**: `10.0.10.21`
4. Scroll to **Network Booting** section
5. Enable **Network Booting**
6. Set:
   - **Next Server**: `10.0.10.21`
   - **Default BIOS filename**: `undionly.kpxe`
   - **UEFI 64-bit filename**: `ipxe.efi`

### OPNsense DHCP Configuration

1. Services → DHCPv4 → [Your Interface]
2. Scroll to **TFTP server** field
3. Set: `10.0.10.21`
4. Scroll to **Network Booting**
5. Enable and set:
   - **Next server**: `10.0.10.21`
   - **Filename**: `undionly.kpxe`
   - **Filename (UEFI 64-bit)**: `ipxe.efi`

## BIOS vs UEFI Boot

Different servers boot differently:

| Boot Mode | PXE File | Notes |
|-----------|----------|-------|
| Legacy BIOS | `undionly.kpxe` | Older servers, most reliable |
| UEFI | `ipxe.efi` | Newer servers, may need Secure Boot disabled |

**If you have mixed hardware**, configure DHCP to serve the right file:

### UniFi Limitations

UniFi's DHCP doesn't support conditional boot filenames based on architecture. Options:

1. **Use BIOS mode**: Most reliable, configure servers to boot Legacy/BIOS
2. **Run separate DHCP**: Use dnsmasq on Foundry for PXE-specific DHCP (see below)
3. **Use iPXE chainloading**: Boot UEFI servers to a generic file first

### Advanced: Conditional PXE with dnsmasq

For mixed BIOS/UEFI environments, you can run dnsmasq alongside your main DHCP:

```bash
# On Foundry container
apt install -y dnsmasq

cat > /etc/dnsmasq.d/pxe.conf << 'EOF'
# Only provide PXE/TFTP, not full DHCP
port=0                          # Disable DNS
dhcp-range=10.0.10.0,proxy      # Proxy DHCP only

# Architecture detection
dhcp-match=set:efi-x86_64,option:client-arch,7
dhcp-match=set:efi-x86_64,option:client-arch,9
dhcp-match=set:bios,option:client-arch,0

# Serve different files based on architecture
dhcp-boot=tag:efi-x86_64,ipxe.efi
dhcp-boot=tag:bios,undionly.kpxe

enable-tftp
tftp-root=/opt/foundry/data/tftp
EOF

systemctl enable dnsmasq
systemctl start dnsmasq
```

This runs as a "proxy DHCP" — it doesn't hand out IPs (your UniFi still does that), just adds PXE boot information.

## DNS Configuration (Optional)

For easier management, add DNS entries:

### UniFi DNS

If using UniFi's DNS:
1. Settings → Networks → (network) → DHCP Name Server
2. Or use Pi-hole/AdGuard if you have one

### Manual /etc/hosts (Quick Option)

On your workstation and the Foundry container:

```bash
cat >> /etc/hosts << 'EOF'
10.0.10.20 postgres.homelab.local postgres
10.0.10.21 lldap.homelab.local lldap
10.0.10.21 foundry.homelab.local foundry
10.0.10.10 node-01.homelab.local node-01
EOF
```

## Verify PXE Configuration

### Test DHCP Options

From a Linux machine on the network:

```bash
# Install dhcping or nmap
apt install -y nmap

# Check DHCP options being advertised
nmap --script broadcast-dhcp-discover -e eth0

# Look for:
# - Next Server (TFTP): 10.0.10.21
# - Boot Filename: undionly.kpxe
```

### Test TFTP Connectivity

```bash
# From any machine on the network
apt install -y tftp-hpa

# Try to fetch the boot file
tftp 10.0.10.21 -c get undionly.kpxe

# Check if file was downloaded
ls -la undionly.kpxe
rm undionly.kpxe
```

### Test HTTP Connectivity

```bash
# Fetch the iPXE script
curl http://10.0.10.21:8080/boot/ipxe

# Should return an iPXE script or redirect
```

## Server BIOS Configuration

On each server you want to PXE boot:

1. Enter BIOS/UEFI setup (usually F2, F10, F12, or Del during POST)
2. Find **Boot Options** or **Boot Order**
3. Enable **Network Boot** / **PXE Boot**
4. Set **Network** as first boot device (or at least before local disk)
5. If using UEFI:
   - Disable **Secure Boot** (iPXE isn't signed)
   - Enable **Legacy Boot** option if available (for compatibility)
6. Save and exit

### Dell PowerEdge Specific (like R640)

1. F2 during POST → System Setup
2. Device Settings → NIC in Slot X → NIC Configuration
3. Enable **PXE Boot**
4. F2 → System Setup → System BIOS → Boot Settings
5. Boot Mode: BIOS (recommended) or UEFI
6. Boot Sequence: Add NIC to first position

## Troubleshooting

### Server doesn't PXE boot at all

- Verify NIC has PXE enabled in BIOS
- Check network cable is connected
- Verify VLAN tagging if applicable
- Check DHCP server logs for requests from the MAC

### Server gets IP but no PXE file

```bash
# Check DHCP options are being sent
tcpdump -i any -n port 67 or port 68

# Look for Option 66/67 in the DHCP Offer
```

### TFTP transfer fails

```bash
# On Foundry, check TFTP logs
journalctl -u tftpd-hpa

# Common issues:
# - Firewall blocking UDP 69
# - Permissions on TFTP files
# - TFTP directory not set correctly
```

### iPXE loads but then fails

```bash
# Check Foundry API logs
tail -f /opt/foundry/data/logs/foundry.log

# Verify the boot endpoint works
curl "http://10.0.10.21:8080/api/v1/boot/ipxe?mac=AA:BB:CC:DD:EE:FF"
```

## Security Considerations

PXE boot is inherently insecure:
- TFTP has no authentication
- Boot files are served to anyone who asks
- DHCP can be spoofed

Mitigations:
1. **VLAN isolation**: Keep PXE traffic on a dedicated VLAN
2. **MAC filtering**: Only respond to known MACs (Foundry can do this)
3. **Physical security**: Servers on this VLAN should be in a secured area
4. **Monitor**: Log all PXE boot requests

## Summary

After this configuration:
- DHCP directs PXE clients to Foundry (10.0.10.21)
- TFTP serves iPXE boot loader
- iPXE chains to Foundry API for instructions
- Servers configured for network boot

## Next Step

Proceed to [Verification & First Node](./06-verification.md)
