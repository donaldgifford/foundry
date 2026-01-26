# PostgreSQL LXC Setup

This guide creates a PostgreSQL container to serve as the database for Foundry.

## Create the LXC Container

### Via Proxmox UI

1. **Datacenter → Create CT**
2. **General tab**:
   - CT ID: `100` (or your preferred ID)
   - Hostname: `postgres`
   - Password: (set a root password for the container)
   - SSH public key: (optional, add your key)
3. **Template tab**:
   - Storage: `local`
   - Template: `debian-12-standard_12.2-1_amd64.tar.zst`
4. **Disks tab**:
   - Storage: Your ZFS pool (e.g., `tank`)
   - Disk size: `8 GiB` (plenty for Foundry's data)
5. **CPU tab**:
   - Cores: `1`
6. **Memory tab**:
   - Memory: `512 MiB`
   - Swap: `512 MiB`
7. **Network tab**:
   - Name: `eth0`
   - Bridge: `vmbr0` (or your VLAN bridge)
   - IPv4: `Static`
   - IPv4/CIDR: `10.0.10.20/24`
   - Gateway: `10.0.10.1`
8. **DNS tab**:
   - DNS domain: `homelab.local`
   - DNS servers: `10.0.10.1` (or your DNS)
9. **Confirm** and create

### Via CLI

```bash
# Create container
pct create 100 local:vztmpl/debian-12-standard_12.2-1_amd64.tar.zst \
  --hostname postgres \
  --memory 512 \
  --swap 512 \
  --cores 1 \
  --rootfs tank:8 \
  --net0 name=eth0,bridge=vmbr0,ip=10.0.10.20/24,gw=10.0.10.1 \
  --nameserver 10.0.10.1 \
  --searchdomain homelab.local \
  --unprivileged 1 \
  --features nesting=1 \
  --onboot 1 \
  --start 1
```

## Start and Enter the Container

```bash
# Start if not already running
pct start 100

# Enter the container
pct enter 100
```

## Install PostgreSQL

Inside the container:

```bash
# Update package list
apt update && apt upgrade -y

# Install PostgreSQL
apt install -y postgresql postgresql-contrib

# Verify it's running
systemctl status postgresql
```

## Configure PostgreSQL

### Allow Network Connections

```bash
# Edit postgresql.conf
nano /etc/postgresql/15/main/postgresql.conf
```

Find and modify:
```
# Change from localhost to all interfaces
listen_addresses = '*'
```

### Configure Authentication

```bash
# Edit pg_hba.conf
nano /etc/postgresql/15/main/pg_hba.conf
```

Add this line (adjust the IP range to match your network):
```
# Allow connections from homelab network
host    all             all             10.0.10.0/24            scram-sha-256
```

### Restart PostgreSQL

```bash
systemctl restart postgresql
```

## Create Foundry Database and User

```bash
# Switch to postgres user
sudo -u postgres psql
```

In the PostgreSQL prompt:

```sql
-- Create the foundry user (use your generated password)
CREATE USER foundry WITH PASSWORD 'your-postgres-password-here';

-- Create the database
CREATE DATABASE foundry OWNER foundry;

-- Grant privileges
GRANT ALL PRIVILEGES ON DATABASE foundry TO foundry;

-- Connect to foundry database to set up extensions
\c foundry

-- Enable UUID extension (owned by foundry user)
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Verify
\du
\l

-- Exit
\q
```

## Verify Remote Connectivity

From the Proxmox host (or another machine on the network):

```bash
# Install psql client if needed
apt install -y postgresql-client

# Test connection
psql -h 10.0.10.20 -U foundry -d foundry -c "SELECT version();"
```

You should see the PostgreSQL version output.

## Enable Automatic Start

The container should already be set to start on boot (--onboot 1), but verify:

```bash
# From Proxmox host
pct config 100 | grep onboot
```

## Backup Considerations

For ZFS-backed containers, snapshots are easy:

```bash
# Create a snapshot
pct snapshot 100 baseline --description "Fresh PostgreSQL install"

# List snapshots
pct listsnapshot 100
```

For PostgreSQL-specific backups, you can later set up:
- `pg_dump` cron jobs inside the container
- Proxmox Backup Server for full container backups

## Troubleshooting

### Can't connect remotely

```bash
# Check PostgreSQL is listening
ss -tlnp | grep 5432

# Should show:
# LISTEN 0 244 0.0.0.0:5432 0.0.0.0:* users:(("postgres",pid=XXX,fd=X))

# Check pg_hba.conf has the right network range
cat /etc/postgresql/15/main/pg_hba.conf | grep "10.0.10"
```

### Authentication failed

```bash
# Verify password is set correctly
sudo -u postgres psql -c "SELECT usename FROM pg_user WHERE usename='foundry';"

# Reset password if needed
sudo -u postgres psql -c "ALTER USER foundry PASSWORD 'new-password';"
```

## Summary

You now have:
- PostgreSQL running in LXC container (ID 100)
- Database: `foundry`
- User: `foundry` with password
- Accessible at: `10.0.10.20:5432`

## Next Step

Proceed to [LLDAP LXC Setup](./03-lldap-setup.md)
