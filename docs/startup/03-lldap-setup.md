# Appendix: LLDAP LXC Setup

> **Note**: This is an optional setup for running LLDAP on LXC before you have a Kubernetes cluster. Most users will deploy LLDAP to Kubernetes later and skip this section. See [Enabling LDAP Post-Bootstrap](./07-enabling-ldap.md) for the recommended approach.

LLDAP is a lightweight LDAP server with a built-in web UI. It provides centralized authentication for Proxmox nodes and (eventually) the Foundry UI.

## Create the LXC Container

### Via Proxmox UI

1. **Datacenter → Create CT**
2. **General tab**:
   - CT ID: `101`
   - Hostname: `lldap`
   - Password: (set a root password)
3. **Template tab**:
   - Template: `debian-12-standard_12.2-1_amd64.tar.zst`
4. **Disks tab**:
   - Storage: Your ZFS pool
   - Disk size: `4 GiB`
5. **CPU tab**:
   - Cores: `1`
6. **Memory tab**:
   - Memory: `256 MiB`
   - Swap: `256 MiB`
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
  --hostname lldap \
  --memory 256 \
  --swap 256 \
  --cores 1 \
  --rootfs tank:4 \
  --net0 name=eth0,bridge=vmbr0,ip=10.0.10.21/24,gw=10.0.10.1 \
  --nameserver 10.0.10.1 \
  --searchdomain homelab.local \
  --unprivileged 1 \
  --onboot 1 \
  --start 1
```

## Start and Enter the Container

```bash
pct start 101
pct enter 101
```

## Install LLDAP

LLDAP is distributed as a single binary. We'll download and set it up as a systemd service.

```bash
# Install dependencies
apt update && apt install -y wget

# Create lldap user
useradd -r -s /bin/false lldap

# Create directories
mkdir -p /opt/lldap /var/lib/lldap

# Download LLDAP (check for latest version at https://github.com/lldap/lldap/releases)
cd /opt/lldap
wget https://github.com/lldap/lldap/releases/download/v0.5.0/lldap-v0.5.0-linux-x86_64.tar.gz

# Extract
tar -xzf lldap-v0.5.0-linux-x86_64.tar.gz
rm lldap-v0.5.0-linux-x86_64.tar.gz

# Set ownership
chown -R lldap:lldap /opt/lldap /var/lib/lldap
```

## Configure LLDAP

Create the configuration file:

```bash
cat > /opt/lldap/lldap_config.toml << 'EOF'
## LLDAP Configuration

# Listening port for LDAP
ldap_port = 3890

# Listening port for the web UI
http_port = 17170

# URL for the web UI (used in password reset emails, etc.)
http_url = "http://10.0.10.21:17170"

# LDAP Base DN
ldap_base_dn = "dc=homelab,dc=local"

# Admin username (will be: cn=admin,ou=people,dc=homelab,dc=local)
ldap_user_dn = "admin"

# Admin password (use your generated password)
ldap_user_pass = "YOUR_LLDAP_ADMIN_PASSWORD_HERE"

# Database location
database_url = "sqlite:///var/lib/lldap/users.db?mode=rwc"

# Secret key for JWT tokens (generate with: openssl rand -base64 32)
jwt_secret = "YOUR_JWT_SECRET_HERE"

# Bind address
ldap_host = "0.0.0.0"
http_host = "0.0.0.0"

# Logging
verbose = false
EOF
```

**Important**: Replace the placeholder values:
- `YOUR_LLDAP_ADMIN_PASSWORD_HERE`: Use the LLDAP admin password you generated
- `YOUR_JWT_SECRET_HERE`: Generate with `openssl rand -base64 32`

## Create Systemd Service

```bash
cat > /etc/systemd/system/lldap.service << 'EOF'
[Unit]
Description=LLDAP - Light LDAP Server
After=network.target

[Service]
Type=simple
User=lldap
Group=lldap
WorkingDirectory=/opt/lldap
ExecStart=/opt/lldap/lldap run --config-file /opt/lldap/lldap_config.toml
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF
```

## Start LLDAP

```bash
# Reload systemd
systemctl daemon-reload

# Enable and start
systemctl enable lldap
systemctl start lldap

# Check status
systemctl status lldap
```

## Access the Admin UI

Open in your browser: `http://10.0.10.21:17170`

Login with:
- Username: `admin`
- Password: (the LLDAP admin password you configured)

## Create Initial Users and Groups

### Via Web UI (Recommended for Initial Setup)

1. **Create Groups**:
   - Click "Groups" → "Create group"
   - Create: `proxmox-admins` (for Proxmox Administrator access)
   - Create: `foundry-admins` (for future Foundry UI access)

2. **Create Your User**:
   - Click "Users" → "Create user"
   - Username: (your preferred username)
   - Email: (your email)
   - Password: (your password)
   - Add to group: `proxmox-admins`

3. **Create Service Account** (for Foundry/Proxmox to query LDAP):
   - Click "Users" → "Create user"
   - Username: `svc-foundry`
   - Email: `svc-foundry@homelab.local`
   - Password: (use the LLDAP_SERVICE_PASSWORD you generated)
   - No group membership needed (just needs read access)

## LDAP Connection Details

For configuring other services to use LLDAP:

| Setting | Value |
|---------|-------|
| Server | `10.0.10.21` |
| Port | `3890` |
| Base DN | `dc=homelab,dc=local` |
| Bind DN | `cn=svc-foundry,ou=people,dc=homelab,dc=local` |
| Bind Password | (your svc-foundry password) |
| User DN | `ou=people,dc=homelab,dc=local` |
| Group DN | `ou=groups,dc=homelab,dc=local` |
| User attribute | `uid` |
| User filter | `(objectClass=person)` |
| Group filter | `(objectClass=groupOfUniqueNames)` |

## Verify LDAP Connectivity

From the Proxmox host or another machine:

```bash
# Install ldap-utils
apt install -y ldap-utils

# Test anonymous bind (should fail if anonymous disabled)
ldapsearch -x -H ldap://10.0.10.21:3890 -b "dc=homelab,dc=local"

# Test authenticated search
ldapsearch -x -H ldap://10.0.10.21:3890 \
  -D "cn=svc-foundry,ou=people,dc=homelab,dc=local" \
  -w "your-service-password" \
  -b "dc=homelab,dc=local" \
  "(objectClass=person)"
```

You should see your user entries returned.

## Test Proxmox LDAP Integration (Manual)

To verify LDAP works with Proxmox before Foundry automates it:

```bash
# On your bootstrap Proxmox node
pveum realm add lldap --type ldap \
  --base-dn "ou=people,dc=homelab,dc=local" \
  --user-attr "uid" \
  --server1 10.0.10.21 \
  --port 3890 \
  --bind-dn "cn=svc-foundry,ou=people,dc=homelab,dc=local" \
  --password "your-service-password" \
  --default 0

# Sync users
pveum realm sync lldap

# Grant admin rights to proxmox-admins group
pveum acl modify / --roles Administrator --groups "proxmox-admins@lldap"
```

Now try logging into Proxmox web UI with:
- Username: `youruser@lldap`
- Password: (your LDAP password)

## Backup Considerations

LLDAP uses SQLite, stored at `/var/lib/lldap/users.db`. 

```bash
# Quick backup
cp /var/lib/lldap/users.db /var/lib/lldap/users.db.backup

# Or use Proxmox container snapshots
pct snapshot 101 baseline --description "LLDAP configured with initial users"
```

## Troubleshooting

### LLDAP won't start

```bash
# Check logs
journalctl -u lldap -f

# Common issues:
# - Port already in use
# - Config file syntax error
# - Permissions on /var/lib/lldap
```

### Can't login to admin UI

```bash
# Verify the password in config matches what you're typing
cat /opt/lldap/lldap_config.toml | grep ldap_user_pass

# If you need to reset, stop LLDAP, delete the database, restart
# (This loses all users!)
systemctl stop lldap
rm /var/lib/lldap/users.db
systemctl start lldap
```

### LDAP search returns nothing

```bash
# Verify LLDAP is listening
ss -tlnp | grep 3890

# Check the base DN matches your config
# Common mistake: using "dc=homelab,dc=local" vs "ou=people,dc=homelab,dc=local"
```

## Summary

You now have:
- LLDAP running in LXC container (ID 101)
- Admin UI at: `http://10.0.10.21:17170`
- LDAP server at: `10.0.10.21:3890`
- Base DN: `dc=homelab,dc=local`
- Groups: `proxmox-admins`, `foundry-admins`
- Service account: `svc-foundry`

## Next Step

Proceed to [Foundry LXC Deployment](./04-foundry-deployment.md)
