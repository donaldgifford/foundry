# Foundry LXC Deployment

This guide deploys the Foundry server, which includes the API, web UI, and PXE boot services.

## Create the LXC Container

### Via Proxmox UI

1. **Datacenter → Create CT**
2. **General tab**:
   - CT ID: `101`
   - Hostname: `foundry`
   - Password: (set a root password)
3. **Template tab**:
   - Template: `debian-12-standard_12.2-1_amd64.tar.zst`
4. **Disks tab**:
   - Storage: Your ZFS pool
   - Disk size: `16 GiB` (room for Proxmox ISO cache, logs)
5. **CPU tab**:
   - Cores: `2`
6. **Memory tab**:
   - Memory: `512 MiB`
   - Swap: `512 MiB`
7. **Network tab**:
   - IPv4/CIDR: `10.0.10.21/24`
   - Gateway: `10.0.10.1`
8. **DNS tab**:
   - DNS domain: `homelab.local`
   - DNS servers: `10.0.10.1`
9. **Confirm** and create

### Via CLI

```bash
pct create 101 local:vztmpl/debian-12-standard_12.2-1_amd64.tar.zst \
  --hostname foundry \
  --memory 512 \
  --swap 512 \
  --cores 2 \
  --rootfs tank:16 \
  --net0 name=eth0,bridge=vmbr0,ip=10.0.10.21/24,gw=10.0.10.1 \
  --nameserver 10.0.10.1 \
  --searchdomain homelab.local \
  --unprivileged 1 \
  --features nesting=1 \
  --onboot 1 \
  --start 1
```

## Start and Enter the Container

```bash
pct start 101
pct enter 101
```

## Install Dependencies

```bash
# Update system
apt update && apt upgrade -y

# Install required packages
apt install -y \
  wget \
  curl \
  ca-certificates \
  postgresql-client \
  ldap-utils \
  tftpd-hpa \
  nginx-light \
  unzip
```

## Verify Connectivity to Dependencies

Before proceeding, verify Foundry can reach PostgreSQL:

```bash
# Test PostgreSQL
psql -h 10.0.10.20 -U foundry -d foundry -c "SELECT 1;"
```

This should succeed before continuing.

## Create Foundry Directory Structure

```bash
# Create foundry user
useradd -r -s /bin/false -d /opt/foundry foundry

# Create directories
mkdir -p /opt/foundry/{bin,config,data}
mkdir -p /opt/foundry/data/{iso,tftp,logs}

# Set ownership
chown -R foundry:foundry /opt/foundry
```

## Install Foundry Server

Once the Foundry binary is built, you'll deploy it here. For now, create a placeholder:

```bash
# This will be replaced with actual binary deployment
cat > /opt/foundry/bin/foundry-server << 'EOF'
#!/bin/bash
echo "Foundry server placeholder - replace with actual binary"
exit 1
EOF
chmod +x /opt/foundry/bin/foundry-server
```

**Deployment options** (choose one when ready):
1. Copy binary directly: `scp foundry-server root@10.0.10.22:/opt/foundry/bin/`
2. Build in container (if Go installed)
3. Download from releases (once published)

## Create Configuration File

```bash
cat > /opt/foundry/config/config.yaml << 'EOF'
# Foundry Server Configuration

server:
  host: "0.0.0.0"
  port: 8080
  api_key: "YOUR_FOUNDRY_API_KEY_HERE"

database:
  host: "10.0.10.20"
  port: 5432
  user: "foundry"
  password: "YOUR_POSTGRES_PASSWORD_HERE"
  database: "foundry"
  sslmode: "disable"

# LDAP is optional - leave disabled until you have LLDAP running
# See docs/startup/07-enabling-ldap.md for setup instructions
ldap:
  enabled: false
  # Uncomment and configure when enabling LDAP:
  # host: "lldap.k8s.homelab.local"
  # port: 3890
  # base_dn: "dc=homelab,dc=local"
  # bind_dn: "cn=svc-foundry,ou=people,dc=homelab,dc=local"
  # bind_password: "YOUR_LLDAP_SERVICE_PASSWORD_HERE"
  # user_dn: "ou=people,dc=homelab,dc=local"
  # group_dn: "ou=groups,dc=homelab,dc=local"
  # admin_group: "proxmox-admins"

pxe:
  tftp_root: "/opt/foundry/data/tftp"
  http_root: "/opt/foundry/data/iso"
  http_url: "http://10.0.10.21:8080/boot"

proxmox:
  default_root_password_hash: "YOUR_PROXMOX_ROOT_HASH_HERE"
  default_domain: "homelab.local"
  default_dns: "10.0.10.1"
  default_gateway: "10.0.10.1"

cluster:
  name: "homelab"
  master_ip: "10.0.10.10"
  # join_fingerprint will be auto-discovered or set manually

logging:
  level: "info"
  file: "/opt/foundry/data/logs/foundry.log"
EOF

# Secure the config file
chmod 600 /opt/foundry/config/config.yaml
chown foundry:foundry /opt/foundry/config/config.yaml
```

**Replace the placeholder values** with your actual credentials from the prerequisites step.

**Note**: LDAP is disabled by default. Enable it after you have LLDAP running (typically on Kubernetes). See [Enabling LDAP Post-Bootstrap](./07-enabling-ldap.md).

## Create Systemd Service

```bash
cat > /etc/systemd/system/foundry.service << 'EOF'
[Unit]
Description=Foundry - Homelab Infrastructure Control Plane
After=network.target

[Service]
Type=simple
User=foundry
Group=foundry
WorkingDirectory=/opt/foundry
ExecStart=/opt/foundry/bin/foundry-server --config /opt/foundry/config/config.yaml
Restart=always
RestartSec=5
StandardOutput=append:/opt/foundry/data/logs/foundry.log
StandardError=append:/opt/foundry/data/logs/foundry.log

# Security hardening
NoNewPrivileges=true
ProtectSystem=strict
ReadWritePaths=/opt/foundry/data

[Install]
WantedBy=multi-user.target
EOF
```

## Configure TFTP Server

TFTP is used for the initial PXE boot (before HTTP takes over).

```bash
# Edit TFTP configuration
cat > /etc/default/tftpd-hpa << 'EOF'
TFTP_USERNAME="tftp"
TFTP_DIRECTORY="/opt/foundry/data/tftp"
TFTP_ADDRESS="0.0.0.0:69"
TFTP_OPTIONS="--secure"
EOF

# Create TFTP directory structure
mkdir -p /opt/foundry/data/tftp/pxelinux.cfg

# Allow tftp user to read foundry files
usermod -a -G foundry tftp

# Restart TFTP
systemctl restart tftpd-hpa
systemctl enable tftpd-hpa
```

## Download PXE Boot Files

Download iPXE for chainloading:

```bash
cd /opt/foundry/data/tftp

# Download iPXE binary (undionly for BIOS, snponly for UEFI)
wget http://boot.ipxe.org/undionly.kpxe
wget http://boot.ipxe.org/ipxe.efi

# Set permissions
chown foundry:foundry *.kpxe *.efi
```

## Download Proxmox ISO

Download the Proxmox VE ISO for network installation:

```bash
cd /opt/foundry/data/iso

# Download Proxmox VE (check for latest version)
wget https://enterprise.proxmox.com/iso/proxmox-ve_8.1-1.iso

# Or use the non-enterprise mirror
# wget http://download.proxmox.com/iso/proxmox-ve_8.1-1.iso

chown foundry:foundry *.iso
```

## Configure Nginx (Static File Serving)

Nginx serves the ISO and boot files over HTTP:

```bash
cat > /etc/nginx/sites-available/foundry << 'EOF'
server {
    listen 8081;
    server_name _;

    # Serve ISO files
    location /iso/ {
        alias /opt/foundry/data/iso/;
        autoindex on;
    }

    # Serve TFTP files over HTTP (faster than TFTP)
    location /tftp/ {
        alias /opt/foundry/data/tftp/;
        autoindex on;
    }
}
EOF

# Enable the site
ln -s /etc/nginx/sites-available/foundry /etc/nginx/sites-enabled/
rm -f /etc/nginx/sites-enabled/default

# Test and reload
nginx -t
systemctl reload nginx
systemctl enable nginx
```

**Note**: The main Foundry API runs on port 8080. Nginx on 8081 is just for static file serving. The API will proxy or redirect as needed.

## Create iPXE Boot Script

This script tells booting nodes where to get their configuration:

```bash
cat > /opt/foundry/data/tftp/boot.ipxe << 'EOF'
#!ipxe

# Foundry PXE Boot Script

# Set Foundry server URL
set foundry-url http://10.0.10.21:8080

# Get MAC address for identification
set mac ${net0/mac}

# Chain to Foundry API for boot instructions
chain ${foundry-url}/api/v1/boot/ipxe?mac=${mac}
EOF

chown foundry:foundry /opt/foundry/data/tftp/boot.ipxe
```

## Enable and Start Services

```bash
# Reload systemd
systemctl daemon-reload

# Enable services
systemctl enable foundry
systemctl enable tftpd-hpa
systemctl enable nginx

# Start services (foundry will fail until binary is deployed)
systemctl start tftpd-hpa
systemctl start nginx

# Once the binary is deployed:
# systemctl start foundry
```

## Directory Structure Summary

After setup, the directory structure should be:

```
/opt/foundry/
├── bin/
│   └── foundry-server          # Main binary (to be deployed)
├── config/
│   └── config.yaml             # Configuration file
└── data/
    ├── iso/
    │   └── proxmox-ve_8.1-1.iso
    ├── tftp/
    │   ├── undionly.kpxe       # BIOS PXE
    │   ├── ipxe.efi            # UEFI PXE
    │   ├── boot.ipxe           # Boot script
    │   └── pxelinux.cfg/
    └── logs/
        └── foundry.log
```

## Verify Services

```bash
# Check TFTP is listening
ss -ulnp | grep 69

# Check Nginx is serving files
curl http://localhost:8081/iso/
curl http://localhost:8081/tftp/

# Check Foundry (once deployed)
curl http://localhost:8080/health
```

## Firewall Notes

If running a firewall in the container:

```bash
# Allow required ports
# 8080 - Foundry API
# 8081 - Nginx static files
# 69/udp - TFTP

apt install -y ufw
ufw allow 8080/tcp
ufw allow 8081/tcp
ufw allow 69/udp
ufw enable
```

## Troubleshooting

### TFTP not working

```bash
# Check TFTP is running
systemctl status tftpd-hpa

# Test TFTP locally
apt install -y tftp-hpa
tftp localhost -c get undionly.kpxe

# Check permissions
ls -la /opt/foundry/data/tftp/
```

### Can't reach Foundry from other machines

```bash
# Verify Foundry is listening on all interfaces
ss -tlnp | grep 8080

# Check if binding to 0.0.0.0 vs 127.0.0.1 in config
grep "host:" /opt/foundry/config/config.yaml
```

## Summary

You now have:
- Foundry LXC container (ID 101)
- Directory structure ready
- TFTP server configured and running
- Nginx serving static files
- Configuration file created (LDAP disabled by default)
- Systemd service ready

**Remaining**: Deploy the actual Foundry binary and start the service.

## Next Step

Proceed to [Network Configuration](./05-network-configuration.md)
