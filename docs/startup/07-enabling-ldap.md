# Appendix: Enabling LDAP Post-Bootstrap

This guide covers enabling LDAP authentication after your initial bootstrap, typically once you have LLDAP running on a Kubernetes cluster.

## Prerequisites

Before enabling LDAP in Foundry, you need:

- LLDAP (or another LDAP server) running and accessible
- The following configured in LLDAP:
  - A group for Proxmox admins (e.g., `proxmox-admins`)
  - Your user account(s) in that group
  - A service account for Foundry/Proxmox to bind with

## LLDAP Configuration

If using LLDAP on Kubernetes, ensure:

1. **Service is exposed** to your homelab network (LoadBalancer, NodePort, or Ingress)
2. **DNS resolves** from Proxmox nodes (e.g., `lldap.k8s.homelab.local`)

### Create Required Groups

In LLDAP Admin UI:

1. Create group: `proxmox-admins`
2. Create group: `foundry-admins` (for future UI auth)

### Create Service Account

1. Create user: `svc-foundry`
2. Set a strong password
3. No group membership needed (just needs read access)

### Note Your Connection Details

```
Host:          lldap.k8s.homelab.local (or IP)
Port:          3890 (or your configured port)
Base DN:       dc=homelab,dc=local
Bind DN:       cn=svc-foundry,ou=people,dc=homelab,dc=local
Bind Password: (your service account password)
Admin Group:   proxmox-admins
```

## Update Foundry Settings

### Via UI

1. Open Foundry UI: `http://10.0.10.21:8080`
2. Go to **Settings**
3. Enable LDAP and fill in:

| Setting | Value |
|---------|-------|
| LDAP Enabled | ✓ |
| LDAP Host | `lldap.k8s.homelab.local` |
| LDAP Port | `3890` |
| Base DN | `dc=homelab,dc=local` |
| Bind DN | `cn=svc-foundry,ou=people,dc=homelab,dc=local` |
| Bind Password | (service account password) |
| Admin Group | `proxmox-admins` |

4. Click **Save**
5. Click **Test Connection** to verify

### Via API

```bash
curl -X PUT http://10.0.10.21:8080/api/v1/settings \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key" \
  -d '{
    "ldap_enabled": true,
    "ldap_host": "lldap.k8s.homelab.local",
    "ldap_port": 3890,
    "ldap_base_dn": "dc=homelab,dc=local",
    "ldap_bind_dn": "cn=svc-foundry,ou=people,dc=homelab,dc=local",
    "ldap_bind_password": "your-service-password",
    "ldap_admin_group": "proxmox-admins"
  }'
```

## Reconfigure Existing Nodes

Nodes provisioned before LDAP was enabled don't have LDAP configured. You have two options:

### Option 1: Reconfigure via Foundry (Recommended)

**Via UI:**
1. Go to **Nodes**
2. For each node, click **Actions → Reconfigure**
3. Check **Configure LDAP**
4. Click **Apply**

**Via API:**
```bash
# Single node
curl -X POST http://10.0.10.21:8080/api/v1/nodes/{node-id}/reconfigure \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key" \
  -d '{"commands": ["configure_ldap"]}'

# All nodes
curl -X POST http://10.0.10.21:8080/api/v1/nodes/reconfigure-all \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key" \
  -d '{"commands": ["configure_ldap"]}'
```

### Option 2: Manual Configuration

SSH to each Proxmox node and run:

```bash
# Add LDAP realm
pveum realm add lldap --type ldap \
  --base-dn "ou=people,dc=homelab,dc=local" \
  --user-attr "uid" \
  --server1 lldap.k8s.homelab.local \
  --port 3890 \
  --bind-dn "cn=svc-foundry,ou=people,dc=homelab,dc=local"

# Enter bind password when prompted

# Grant admin role to LDAP group
pveum acl modify / --roles Administrator --groups "proxmox-admins@lldap"
```

## Verify LDAP Works

### Test Login

1. Open Proxmox UI: `https://node-ip:8006`
2. Select realm: `lldap`
3. Login with your LDAP username and password

### Test from CLI

```bash
# On any Proxmox node
pveum user list | grep @lldap
```

## Future Nodes

After LDAP is enabled in Foundry, all newly provisioned nodes will automatically:

1. Have the LDAP realm configured
2. Have admin permissions granted to your LDAP group
3. Allow login with LDAP credentials immediately

No additional steps required.

## Troubleshooting

### "Invalid credentials" on login

```bash
# Verify LDAP connectivity from Proxmox node
apt install -y ldap-utils
ldapsearch -x -H ldap://lldap.k8s.homelab.local:3890 \
  -D "cn=your-user,ou=people,dc=homelab,dc=local" \
  -W \
  -b "dc=homelab,dc=local" \
  "(cn=your-user)"
```

### Realm not appearing in login dropdown

```bash
# Check realm was added
pveum realm list

# If missing, check Foundry agent logs
journalctl -u foundry-agent | grep -i ldap
```

### Group permissions not working

```bash
# Verify ACL was set
pveum acl list | grep proxmox-admins

# Check group name matches exactly (case-sensitive)
```

## Migrating from LXC LLDAP to K8s LLDAP

If you initially set up LLDAP on LXC and want to migrate to K8s:

1. Export users/groups from LXC LLDAP (or recreate in K8s LLDAP)
2. Deploy LLDAP to K8s
3. Update Foundry settings to point to K8s LLDAP
4. Reconfigure all nodes with new LDAP settings:
   ```bash
   # Remove old realm, add new one
   pveum realm remove lldap-old
   # Then reconfigure via Foundry
   ```
5. Verify login works
6. Decommission LXC LLDAP
