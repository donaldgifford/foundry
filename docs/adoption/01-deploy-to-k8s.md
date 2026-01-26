# Deploy Foundry to Kubernetes

This guide deploys Foundry to your existing Kubernetes cluster.

## Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                    Foundry on K8s                                │
└─────────────────────────────────────────────────────────────────┘

Namespace: foundry
├── Deployment: foundry-server
│   └── Service: foundry (LoadBalancer or ClusterIP + Ingress)
├── StatefulSet: foundry-postgres (or use existing/managed)
├── ConfigMap: foundry-config
├── Secret: foundry-secrets
└── PersistentVolumeClaim: foundry-data (ISO cache, TFTP files)
```

## Prerequisites

- Kubernetes cluster with:
  - LoadBalancer support (MetalLB, Cilium LB, cloud LB) OR Ingress
  - PersistentVolume provisioner
  - Network access to Proxmox nodes
- For PXE boot: TFTP needs UDP, which complicates ingress — LoadBalancer recommended

## Namespace Setup

```bash
kubectl create namespace foundry
```

## Option A: Full Manifests

### PostgreSQL

If you don't have an existing Postgres or prefer in-cluster:

```yaml
# postgres.yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: foundry-postgres
  namespace: foundry
spec:
  accessModes: [ReadWriteOnce]
  resources:
    requests:
      storage: 10Gi
---
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: foundry-postgres
  namespace: foundry
spec:
  serviceName: foundry-postgres
  replicas: 1
  selector:
    matchLabels:
      app: foundry-postgres
  template:
    metadata:
      labels:
        app: foundry-postgres
    spec:
      containers:
        - name: postgres
          image: postgres:15
          env:
            - name: POSTGRES_USER
              value: foundry
            - name: POSTGRES_PASSWORD
              valueFrom:
                secretKeyRef:
                  name: foundry-secrets
                  key: postgres-password
            - name: POSTGRES_DB
              value: foundry
          ports:
            - containerPort: 5432
          volumeMounts:
            - name: data
              mountPath: /var/lib/postgresql/data
      volumes:
        - name: data
          persistentVolumeClaim:
            claimName: foundry-postgres
---
apiVersion: v1
kind: Service
metadata:
  name: foundry-postgres
  namespace: foundry
spec:
  selector:
    app: foundry-postgres
  ports:
    - port: 5432
```

### Secrets

```yaml
# secrets.yaml
apiVersion: v1
kind: Secret
metadata:
  name: foundry-secrets
  namespace: foundry
type: Opaque
stringData:
  postgres-password: "your-postgres-password"
  api-key: "your-foundry-api-key"
  agent-secret: "your-agent-shared-secret"
  # Add when LDAP enabled:
  # ldap-bind-password: "your-ldap-password"
```

### ConfigMap

```yaml
# configmap.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: foundry-config
  namespace: foundry
data:
  config.yaml: |
    server:
      host: "0.0.0.0"
      port: 8080
    
    database:
      host: "foundry-postgres"
      port: 5432
      user: "foundry"
      database: "foundry"
      sslmode: "disable"
    
    ldap:
      enabled: false
      # Enable and configure when ready:
      # host: "lldap.auth.svc.cluster.local"
      # port: 3890
      # base_dn: "dc=homelab,dc=local"
      # bind_dn: "cn=svc-foundry,ou=people,dc=homelab,dc=local"
      # admin_group: "proxmox-admins"
    
    pxe:
      tftp_root: "/data/tftp"
      http_root: "/data/iso"
      # Update this to your Foundry external IP/hostname
      http_url: "http://foundry.homelab.local:8080/boot"
    
    proxmox:
      default_domain: "homelab.local"
      default_dns: "10.0.10.1"
      default_gateway: "10.0.10.1"
    
    cluster:
      name: "homelab"
      master_ip: "10.0.10.10"
    
    logging:
      level: "info"
```

### Foundry Deployment

```yaml
# deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: foundry-server
  namespace: foundry
spec:
  replicas: 1
  selector:
    matchLabels:
      app: foundry-server
  template:
    metadata:
      labels:
        app: foundry-server
    spec:
      containers:
        - name: foundry
          image: ghcr.io/yourorg/foundry-server:latest  # Update when published
          ports:
            - name: http
              containerPort: 8080
            - name: tftp
              containerPort: 69
              protocol: UDP
          env:
            - name: FOUNDRY_DB_PASSWORD
              valueFrom:
                secretKeyRef:
                  name: foundry-secrets
                  key: postgres-password
            - name: FOUNDRY_API_KEY
              valueFrom:
                secretKeyRef:
                  name: foundry-secrets
                  key: api-key
            - name: FOUNDRY_AGENT_SECRET
              valueFrom:
                secretKeyRef:
                  name: foundry-secrets
                  key: agent-secret
          volumeMounts:
            - name: config
              mountPath: /etc/foundry
            - name: data
              mountPath: /data
          livenessProbe:
            httpGet:
              path: /health
              port: 8080
            initialDelaySeconds: 10
          readinessProbe:
            httpGet:
              path: /ready
              port: 8080
      volumes:
        - name: config
          configMap:
            name: foundry-config
        - name: data
          persistentVolumeClaim:
            claimName: foundry-data
---
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: foundry-data
  namespace: foundry
spec:
  accessModes: [ReadWriteOnce]
  resources:
    requests:
      storage: 20Gi  # For ISO cache
```

### Service

```yaml
# service.yaml
apiVersion: v1
kind: Service
metadata:
  name: foundry
  namespace: foundry
  annotations:
    # If using Cilium BGP, add your annotations here
    # io.cilium/lb-ipam-ips: "10.0.10.50"
spec:
  type: LoadBalancer
  selector:
    app: foundry-server
  ports:
    - name: http
      port: 8080
      targetPort: 8080
    - name: tftp
      port: 69
      targetPort: 69
      protocol: UDP
```

### Apply All

```bash
kubectl apply -f secrets.yaml
kubectl apply -f configmap.yaml
kubectl apply -f postgres.yaml
kubectl apply -f deployment.yaml
kubectl apply -f service.yaml
```

## Option B: Using Existing PostgreSQL

If you have CloudNativePG, an external Postgres, or a managed database:

1. Skip the PostgreSQL manifests
2. Update `configmap.yaml` with your Postgres connection details
3. Add credentials to `secrets.yaml`

Example for CloudNativePG:

```yaml
# In configmap.yaml
database:
  host: "foundry-cluster-rw.database.svc.cluster.local"
  port: 5432
  user: "foundry"
  database: "foundry"
  sslmode: "require"
```

## Networking Considerations

### Cilium BGP

If you're using Cilium with BGP peering to UniFi:

```yaml
# Ensure Foundry gets a routable IP
apiVersion: v1
kind: Service
metadata:
  name: foundry
  namespace: foundry
  annotations:
    io.cilium/lb-ipam-ips: "10.0.10.50"  # Pick an IP in your BGP range
spec:
  type: LoadBalancer
  # ...
```

Your Proxmox nodes need to reach this IP for:
- Agent registration (HTTP 8080)
- PXE boot (TFTP 69, HTTP 8080)

### TFTP Challenges

TFTP uses UDP and doesn't work well with typical ingress controllers. Options:

1. **LoadBalancer with UDP support** (recommended) — Cilium, MetalLB
2. **NodePort** — Expose TFTP on a fixed port across nodes
3. **Host network** — Run Foundry pod with `hostNetwork: true` (not ideal)
4. **Separate TFTP server** — Run TFTP outside K8s, point to Foundry HTTP for files

### DNS

Ensure Proxmox nodes can resolve `foundry.homelab.local` (or your chosen hostname):

```bash
# Test from a Proxmox node
curl http://foundry.homelab.local:8080/health
```

## Download PXE Assets

After deployment, exec into the pod to download boot files:

```bash
kubectl exec -it -n foundry deploy/foundry-server -- sh

# Inside pod
cd /data/tftp
wget http://boot.ipxe.org/undionly.kpxe
wget http://boot.ipxe.org/ipxe.efi

# Download Proxmox ISO
cd /data/iso
wget https://enterprise.proxmox.com/iso/proxmox-ve_8.1-1.iso
```

Or create an init container to do this automatically.

## Verify Deployment

```bash
# Check pods
kubectl get pods -n foundry

# Check service got an IP
kubectl get svc -n foundry

# Test API
curl http://<foundry-ip>:8080/health

# Check logs
kubectl logs -n foundry deploy/foundry-server
```

## Next Step

Proceed to [Install Agents on Existing Nodes](./02-install-agents.md)
