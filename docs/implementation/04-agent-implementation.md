# Agent Implementation

The Foundry Agent is a lightweight daemon that runs on each Proxmox node. It handles registration, command execution, and status reporting.

## Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                        Foundry Agent                            │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐            │
│  │ Registrar   │  │ Poller      │  │ Executor    │            │
│  │             │  │             │  │             │            │
│  │ - First run │  │ - Poll API  │  │ - Run cmds  │            │
│  │ - Get token │  │ - Heartbeat │  │ - Report    │            │
│  └─────────────┘  └─────────────┘  └─────────────┘            │
│                                                                 │
│  ┌─────────────┐  ┌─────────────┐                              │
│  │ Hardware    │  │ API Client  │                              │
│  │ Discovery   │  │             │                              │
│  │             │  │ - HTTP      │                              │
│  │ - CPU/GPU   │  │ - Auth      │                              │
│  │ - Memory    │  │ - Retry     │                              │
│  │ - Disks     │  │             │                              │
│  └─────────────┘  └─────────────┘                              │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

## Project Structure

```
cmd/foundry-agent/
├── main.go

internal/agent/
├── agent.go          # Main agent loop
├── client.go         # API client
├── config.go         # Configuration
├── executor.go       # Command execution
├── hardware.go       # Hardware discovery
└── commands/
    ├── hostname.go   # set_hostname command
    ├── ldap.go       # configure_ldap command
    └── cluster.go    # join_cluster command
```

## Configuration

Agent is configured via environment variables (12-factor style):

```bash
# Required
FOUNDRY_API_URL=http://10.0.10.22:8080
FOUNDRY_AGENT_SECRET=shared-secret-for-registration

# Optional
FOUNDRY_POLL_INTERVAL=30s
FOUNDRY_LOG_LEVEL=info
FOUNDRY_DATA_DIR=/var/lib/foundry-agent
```

After registration, the agent stores its token in `$FOUNDRY_DATA_DIR/agent.json`:

```json
{
  "node_id": "uuid",
  "agent_token": "token",
  "registered_at": "2024-01-15T10:00:00Z"
}
```

## Main Loop

```go
// internal/agent/agent.go

package agent

import (
    "context"
    "log/slog"
    "time"
)

type Agent struct {
    config   *Config
    client   *Client
    executor *Executor
    hardware *HardwareDiscovery
    
    nodeID string
    token  string
}

func (a *Agent) Run(ctx context.Context) error {
    // Step 1: Register or restore session
    if err := a.ensureRegistered(ctx); err != nil {
        return fmt.Errorf("registration failed: %w", err)
    }
    
    slog.Info("agent registered", "node_id", a.nodeID)
    
    // Step 2: Main poll loop
    ticker := time.NewTicker(a.config.PollInterval)
    defer ticker.Stop()
    
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        case <-ticker.C:
            a.poll(ctx)
        }
    }
}

func (a *Agent) ensureRegistered(ctx context.Context) error {
    // Try to load existing registration
    if a.loadStoredToken() {
        // Verify token still valid
        if err := a.client.Heartbeat(ctx, a.token); err == nil {
            return nil
        }
        slog.Warn("stored token invalid, re-registering")
    }
    
    // Discover hardware
    hw, err := a.hardware.Discover()
    if err != nil {
        return fmt.Errorf("hardware discovery: %w", err)
    }
    
    // Register with server
    resp, err := a.client.Register(ctx, RegisterRequest{
        MACAddress:   getPrimaryMAC(),
        Hostname:     getHostname(),
        IPAddress:    getPrimaryIP(),
        Hardware:     hw,
        AgentVersion: Version,
    })
    if err != nil {
        return fmt.Errorf("register: %w", err)
    }
    
    a.nodeID = resp.NodeID
    a.token = resp.AgentToken
    
    // Persist for restart
    a.saveToken()
    
    return nil
}

func (a *Agent) poll(ctx context.Context) {
    // Get pending commands
    commands, err := a.client.GetCommands(ctx, a.token)
    if err != nil {
        slog.Error("failed to get commands", "error", err)
        return
    }
    
    // Execute each command
    for _, cmd := range commands {
        slog.Info("executing command", "type", cmd.Type, "id", cmd.ID)
        
        result, err := a.executor.Execute(ctx, cmd)
        
        status := CommandStatus{
            CommandID: cmd.ID,
            State:     "success",
            Result:    result,
        }
        if err != nil {
            status.State = "failed"
            status.ErrorMessage = err.Error()
            slog.Error("command failed", "type", cmd.Type, "error", err)
        }
        
        // Report back
        if err := a.client.ReportStatus(ctx, a.token, status); err != nil {
            slog.Error("failed to report status", "error", err)
        }
    }
    
    // Heartbeat with updated hardware (less frequently)
    if time.Since(a.lastHardwareReport) > 5*time.Minute {
        hw, _ := a.hardware.Discover()
        a.client.Heartbeat(ctx, a.token, hw)
        a.lastHardwareReport = time.Now()
    }
}
```

## Hardware Discovery

```go
// internal/agent/hardware.go

package agent

import (
    "bufio"
    "os"
    "os/exec"
    "strings"
)

type HardwareDiscovery struct{}

func (h *HardwareDiscovery) Discover() (*HardwareProfile, error) {
    return &HardwareProfile{
        CPU:    h.discoverCPU(),
        Memory: h.discoverMemory(),
        GPU:    h.discoverGPU(),
        Disks:  h.discoverDisks(),
        NICs:   h.discoverNICs(),
    }, nil
}

func (h *HardwareDiscovery) discoverCPU() CPUInfo {
    info := CPUInfo{}
    
    f, err := os.Open("/proc/cpuinfo")
    if err != nil {
        return info
    }
    defer f.Close()
    
    scanner := bufio.NewScanner(f)
    for scanner.Scan() {
        line := scanner.Text()
        parts := strings.SplitN(line, ":", 2)
        if len(parts) != 2 {
            continue
        }
        
        key := strings.TrimSpace(parts[0])
        value := strings.TrimSpace(parts[1])
        
        switch key {
        case "vendor_id":
            if strings.Contains(strings.ToLower(value), "intel") {
                info.Vendor = "intel"
            } else if strings.Contains(strings.ToLower(value), "amd") {
                info.Vendor = "amd"
            }
        case "model name":
            info.Model = value
        case "cpu cores":
            fmt.Sscanf(value, "%d", &info.Cores)
        case "flags":
            info.Features = strings.Fields(value)
        }
    }
    
    // Thread count from /sys
    data, _ := os.ReadFile("/sys/devices/system/cpu/online")
    // Parse "0-31" format to get thread count
    info.Threads = parseOnlineCPUs(string(data))
    
    return info
}

func (h *HardwareDiscovery) discoverGPU() *GPUInfo {
    // Use lspci to find GPUs
    out, err := exec.Command("lspci", "-nn").Output()
    if err != nil {
        return nil
    }
    
    for _, line := range strings.Split(string(out), "\n") {
        lower := strings.ToLower(line)
        
        // Look for VGA or 3D controller
        if !strings.Contains(lower, "vga") && !strings.Contains(lower, "3d controller") {
            continue
        }
        
        info := &GPUInfo{}
        
        if strings.Contains(lower, "nvidia") {
            info.Vendor = "nvidia"
        } else if strings.Contains(lower, "amd") || strings.Contains(lower, "radeon") {
            info.Vendor = "amd"
        } else if strings.Contains(lower, "intel") {
            info.Vendor = "intel"
        }
        
        // Extract model and device ID
        // Line format: "00:02.0 VGA compatible controller [0300]: Intel Corporation ... [8086:1234]"
        info.Model = extractGPUModel(line)
        info.DeviceID = extractPCIDeviceID(line)
        
        return info
    }
    
    return nil
}

func (h *HardwareDiscovery) discoverDisks() []DiskInfo {
    var disks []DiskInfo
    
    out, err := exec.Command("lsblk", "-J", "-b", "-o", "NAME,SIZE,TYPE,MODEL,ROTA").Output()
    if err != nil {
        return disks
    }
    
    var result struct {
        BlockDevices []struct {
            Name  string `json:"name"`
            Size  int64  `json:"size"`
            Type  string `json:"type"`
            Model string `json:"model"`
            Rota  bool   `json:"rota"` // true = HDD, false = SSD
        } `json:"blockdevices"`
    }
    
    if err := json.Unmarshal(out, &result); err != nil {
        return disks
    }
    
    for _, bd := range result.BlockDevices {
        if bd.Type != "disk" {
            continue
        }
        
        diskType := "ssd"
        if bd.Rota {
            diskType = "hdd"
        }
        if strings.HasPrefix(bd.Name, "nvme") {
            diskType = "nvme"
        }
        
        disks = append(disks, DiskInfo{
            Name:   bd.Name,
            Type:   diskType,
            SizeGB: int(bd.Size / 1024 / 1024 / 1024),
            Model:  bd.Model,
        })
    }
    
    return disks
}

func (h *HardwareDiscovery) discoverMemory() MemoryInfo {
    info := MemoryInfo{}
    
    f, err := os.Open("/proc/meminfo")
    if err != nil {
        return info
    }
    defer f.Close()
    
    scanner := bufio.NewScanner(f)
    for scanner.Scan() {
        if strings.HasPrefix(scanner.Text(), "MemTotal:") {
            var kb int64
            fmt.Sscanf(scanner.Text(), "MemTotal: %d kB", &kb)
            info.TotalGB = int(kb / 1024 / 1024)
            break
        }
    }
    
    return info
}

func (h *HardwareDiscovery) discoverNICs() []NICInfo {
    var nics []NICInfo
    
    entries, err := os.ReadDir("/sys/class/net")
    if err != nil {
        return nics
    }
    
    for _, entry := range entries {
        name := entry.Name()
        if name == "lo" {
            continue
        }
        
        nic := NICInfo{Name: name}
        
        // Get MAC
        mac, _ := os.ReadFile(fmt.Sprintf("/sys/class/net/%s/address", name))
        nic.MAC = strings.TrimSpace(string(mac))
        
        // Get speed
        speed, _ := os.ReadFile(fmt.Sprintf("/sys/class/net/%s/speed", name))
        fmt.Sscanf(string(speed), "%d", &nic.SpeedMbps)
        
        // Get driver
        link, _ := os.Readlink(fmt.Sprintf("/sys/class/net/%s/device/driver", name))
        nic.Driver = filepath.Base(link)
        
        nics = append(nics, nic)
    }
    
    return nics
}
```

## Command Execution

```go
// internal/agent/executor.go

package agent

import (
    "context"
    "encoding/json"
    "fmt"
)

type Executor struct {
    handlers map[string]CommandHandler
}

type CommandHandler interface {
    Execute(ctx context.Context, payload json.RawMessage) (json.RawMessage, error)
}

func NewExecutor() *Executor {
    e := &Executor{
        handlers: make(map[string]CommandHandler),
    }
    
    e.handlers["set_hostname"] = &SetHostnameHandler{}
    e.handlers["configure_ldap"] = &ConfigureLDAPHandler{}
    e.handlers["join_cluster"] = &JoinClusterHandler{}
    
    return e
}

func (e *Executor) Execute(ctx context.Context, cmd Command) (json.RawMessage, error) {
    handler, ok := e.handlers[cmd.Type]
    if !ok {
        return nil, fmt.Errorf("unknown command type: %s", cmd.Type)
    }
    
    return handler.Execute(ctx, cmd.Payload)
}
```

### set_hostname Command

```go
// internal/agent/commands/hostname.go

package commands

type SetHostnameHandler struct{}

type SetHostnamePayload struct {
    Hostname string `json:"hostname"`
}

func (h *SetHostnameHandler) Execute(ctx context.Context, payload json.RawMessage) (json.RawMessage, error) {
    var p SetHostnamePayload
    if err := json.Unmarshal(payload, &p); err != nil {
        return nil, err
    }
    
    // Set hostname
    if err := exec.CommandContext(ctx, "hostnamectl", "set-hostname", p.Hostname).Run(); err != nil {
        return nil, fmt.Errorf("hostnamectl: %w", err)
    }
    
    // Update /etc/hosts
    // ... implementation ...
    
    return json.Marshal(map[string]string{
        "hostname": p.Hostname,
        "status":   "applied",
    })
}
```

### configure_ldap Command

```go
// internal/agent/commands/ldap.go

package commands

type ConfigureLDAPHandler struct{}

type ConfigureLDAPPayload struct {
    RealmName    string `json:"realm_name"`
    Host         string `json:"host"`
    Port         int    `json:"port"`
    BaseDN       string `json:"base_dn"`
    BindDN       string `json:"bind_dn"`
    BindPassword string `json:"bind_password"`
    AdminGroup   string `json:"admin_group"`
}

func (h *ConfigureLDAPHandler) Execute(ctx context.Context, payload json.RawMessage) (json.RawMessage, error) {
    var p ConfigureLDAPPayload
    if err := json.Unmarshal(payload, &p); err != nil {
        return nil, err
    }
    
    // Add LDAP realm to Proxmox
    args := []string{
        "realm", "add", p.RealmName,
        "--type", "ldap",
        "--base-dn", p.BaseDN,
        "--user-attr", "uid",
        "--server1", p.Host,
        "--port", fmt.Sprintf("%d", p.Port),
        "--bind-dn", p.BindDN,
    }
    
    cmd := exec.CommandContext(ctx, "pveum", args...)
    cmd.Env = append(os.Environ(), fmt.Sprintf("LDAP_BIND_PASSWORD=%s", p.BindPassword))
    
    output, err := cmd.CombinedOutput()
    if err != nil {
        return nil, fmt.Errorf("pveum realm add: %w: %s", err, output)
    }
    
    // Grant admin permissions to group
    aclArgs := []string{
        "acl", "modify", "/",
        "--roles", "Administrator",
        "--groups", fmt.Sprintf("%s@%s", p.AdminGroup, p.RealmName),
    }
    
    output, err = exec.CommandContext(ctx, "pveum", aclArgs...).CombinedOutput()
    if err != nil {
        return nil, fmt.Errorf("pveum acl modify: %w: %s", err, output)
    }
    
    return json.Marshal(map[string]string{
        "realm":  p.RealmName,
        "status": "configured",
    })
}
```

### join_cluster Command

```go
// internal/agent/commands/cluster.go

package commands

type JoinClusterHandler struct{}

type JoinClusterPayload struct {
    MasterIP    string `json:"master_ip"`
    Fingerprint string `json:"fingerprint"`
    Password    string `json:"password"` // Root password for master node
}

func (h *JoinClusterHandler) Execute(ctx context.Context, payload json.RawMessage) (json.RawMessage, error) {
    var p JoinClusterPayload
    if err := json.Unmarshal(payload, &p); err != nil {
        return nil, err
    }
    
    // Join cluster using pvecm
    // This requires SSH access to master, handled via expect or sshpass
    args := []string{
        "add", p.MasterIP,
        "--fingerprint", p.Fingerprint,
    }
    
    cmd := exec.CommandContext(ctx, "pvecm", args...)
    
    // pvecm add prompts for password, need to handle that
    // Option 1: Use SSH key auth (preferred)
    // Option 2: Use sshpass
    // Option 3: Use expect
    
    output, err := cmd.CombinedOutput()
    if err != nil {
        return nil, fmt.Errorf("pvecm add: %w: %s", err, output)
    }
    
    return json.Marshal(map[string]string{
        "cluster": p.MasterIP,
        "status":  "joined",
    })
}
```

## Installation

The agent is installed as part of the Proxmox post-install hook:

```bash
#!/bin/bash
# post-install.sh - Run after Proxmox installation

# Download agent
curl -L -o /usr/local/bin/foundry-agent \
  http://10.0.10.22:8081/agent/foundry-agent-linux-amd64

chmod +x /usr/local/bin/foundry-agent

# Create config directory
mkdir -p /etc/foundry-agent
mkdir -p /var/lib/foundry-agent

# Write config
cat > /etc/foundry-agent/agent.env << 'EOF'
FOUNDRY_API_URL=http://10.0.10.22:8080
FOUNDRY_AGENT_SECRET=shared-secret
FOUNDRY_LOG_LEVEL=info
FOUNDRY_DATA_DIR=/var/lib/foundry-agent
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
```

## Security Considerations

1. **Agent Secret**: Used only for initial registration. Should be rotated periodically.

2. **Agent Token**: Per-node token issued at registration. Scoped to that node's operations.

3. **Sensitive Payloads**: LDAP passwords, cluster credentials in command payloads. Consider:
   - TLS for API communication
   - Encrypting payloads at rest
   - Short-lived credentials

4. **Command Validation**: Agent should validate command types and refuse unknown commands.

5. **Privilege**: Agent runs as root (needed for pveum, hostnamectl). Minimize attack surface.
