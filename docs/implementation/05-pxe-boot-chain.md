# PXE Boot Chain Implementation

This guide covers the PXE boot flow, iPXE script generation, and Proxmox autoinstall.

## Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                        PXE Boot Flow                             │
└─────────────────────────────────────────────────────────────────┘

Server ─► DHCP (get IP + next-server) ─► TFTP (get iPXE binary)
       ─► iPXE chains to Foundry HTTP ─► Foundry returns boot script
       ─► Load kernel/initrd ─► Proxmox installer fetches answer file
       ─► Install completes ─► Agent registers with Foundry
```

## Boot Service

```go
// internal/service/boot_service.go
package service

import (
    "bytes"
    "context"
    "errors"
    "fmt"
    "strings"
    "text/template"

    "github.com/yourorg/foundry/internal/config"
    "github.com/yourorg/foundry/internal/domain"
    "github.com/yourorg/foundry/internal/logging"
    "github.com/yourorg/foundry/internal/store"
)

type BootService struct {
    stores    *store.Stores
    config    *config.Config
    log       *logging.Logger
    templates *template.Template
}

func NewBootService(stores *store.Stores, cfg *config.Config, log *logging.Logger) *BootService {
    tmpl := template.Must(template.ParseFS(bootTemplates, "templates/*.tmpl"))
    return &BootService{
        stores:    stores,
        config:    cfg,
        log:       log,
        templates: tmpl,
    }
}

type BootAction string

const (
    BootActionInstallProxmox BootAction = "install_proxmox"
    BootActionLocalBoot      BootAction = "local_boot"
)

// GetIPXEScript generates an iPXE script for the given MAC address
func (s *BootService) GetIPXEScript(ctx context.Context, mac string) (string, error) {
    mac = normalizeMac(mac)
    s.log.Debug("generating iPXE script", "mac", mac)

    // Look up node by MAC
    node, err := s.stores.Nodes.GetByMAC(ctx, mac)
    if err != nil && !errors.Is(err, store.ErrNotFound) {
        return "", fmt.Errorf("lookup node: %w", err)
    }

    // Determine boot action
    action := s.determineBootAction(node)
    
    return s.renderIPXE(ctx, action, mac, node)
}

func (s *BootService) determineBootAction(node *domain.Node) BootAction {
    if node == nil {
        // Unknown MAC - install Proxmox
        return BootActionInstallProxmox
    }

    switch node.State {
    case domain.NodeStateReady, domain.NodeStateImported:
        // Already provisioned - boot from disk
        return BootActionLocalBoot
    default:
        // All other states - boot from disk, let agent handle it
        return BootActionLocalBoot
    }
}

type IPXEData struct {
    MAC        string
    FoundryURL string
    Kernel     string
    Initrd     string
    KernelArgs string
    AnswerURL  string
    Node       *domain.Node
}

func (s *BootService) renderIPXE(ctx context.Context, action BootAction, mac string, node *domain.Node) (string, error) {
    data := IPXEData{
        MAC:        mac,
        FoundryURL: s.config.PXE.HTTPURL,
        Node:       node,
    }

    var tmplName string
    switch action {
    case BootActionInstallProxmox:
        tmplName = "install_proxmox.ipxe.tmpl"
        data.Kernel = fmt.Sprintf("%s/assets/proxmox/boot/linux26", s.config.PXE.HTTPURL)
        data.Initrd = fmt.Sprintf("%s/assets/proxmox/boot/initrd.img", s.config.PXE.HTTPURL)
        data.AnswerURL = fmt.Sprintf("%s/api/v1/boot/answer/%s", s.config.PXE.HTTPURL, mac)
    case BootActionLocalBoot:
        tmplName = "local_boot.ipxe.tmpl"
    default:
        tmplName = "local_boot.ipxe.tmpl"
    }

    var buf bytes.Buffer
    if err := s.templates.ExecuteTemplate(&buf, tmplName, data); err != nil {
        return "", fmt.Errorf("render template: %w", err)
    }
    return buf.String(), nil
}

// GetAnswerFile generates a Proxmox answer file for automated installation
func (s *BootService) GetAnswerFile(ctx context.Context, mac string) (string, error) {
    mac = normalizeMac(mac)
    s.log.Debug("generating answer file", "mac", mac)

    // Check if we know this node
    node, _ := s.stores.Nodes.GetByMAC(ctx, mac)

    // Get settings
    settings, err := s.stores.Settings.Get(ctx)
    if err != nil {
        return "", fmt.Errorf("get settings: %w", err)
    }

    data := AnswerData{
        Keyboard:         "en-us",
        Country:          "us",
        Timezone:         "UTC",
        RootPasswordHash: s.config.Proxmox.DefaultRootPasswordHash,
        FQDN:             s.generateFQDN(mac, node, settings),
        Gateway:          settings.DefaultGateway,
        DNS:              settings.DefaultDNS,
        DiskSetup:        "zfs",
        ZFSRaidLevel:     "raid0",
        FoundryURL:       s.config.PXE.HTTPURL,
        AgentSecret:      s.config.Agent.Secret,
        MAC:              mac,
    }

    // Determine IP configuration
    if node != nil && node.IPAddress.IsValid() {
        data.IPSource = "from-answer"
        data.CIDR = fmt.Sprintf("%s/24", node.IPAddress.String())
    } else {
        data.IPSource = "from-dhcp"
    }

    var buf bytes.Buffer
    if err := s.templates.ExecuteTemplate(&buf, "answer.toml.tmpl", data); err != nil {
        return "", fmt.Errorf("render template: %w", err)
    }
    return buf.String(), nil
}

type AnswerData struct {
    Keyboard         string
    Country          string
    Timezone         string
    RootPasswordHash string
    FQDN             string
    IPSource         string // "from-dhcp" or "from-answer"
    CIDR             string
    Gateway          string
    DNS              string
    DiskSetup        string
    ZFSRaidLevel     string
    FoundryURL       string
    AgentSecret      string
    MAC              string
}

func (s *BootService) generateFQDN(mac string, node *domain.Node, settings *domain.Settings) string {
    if node != nil && node.HostnameDesired != "" {
        return fmt.Sprintf("%s.%s", node.HostnameDesired, settings.DefaultDomain)
    }
    // Generate temp hostname from last 6 chars of MAC
    shortMac := strings.ReplaceAll(strings.ReplaceAll(mac, ":", ""), "-", "")
    if len(shortMac) >= 6 {
        shortMac = shortMac[len(shortMac)-6:]
    }
    return fmt.Sprintf("pve-%s.%s", strings.ToLower(shortMac), settings.DefaultDomain)
}

func normalizeMac(mac string) string {
    // Convert various MAC formats to lowercase colon-separated
    mac = strings.ToLower(mac)
    mac = strings.ReplaceAll(mac, "-", ":")
    return mac
}
```

## iPXE Templates

### install_proxmox.ipxe.tmpl

```
#!ipxe
# Foundry PXE Boot - Proxmox VE Installation
# MAC: {{ .MAC }}
# Generated by Foundry

echo ========================================
echo Foundry - Proxmox VE Installation
echo MAC: {{ .MAC }}
echo ========================================

echo Loading kernel...
kernel {{ .Kernel }} vga=791 video=vesafb:ywrap,mtrr:3 rw quiet splash=silent proxdebug auto=true url={{ .AnswerURL }}

echo Loading initrd...
initrd {{ .Initrd }}

echo Booting installer...
boot
```

### local_boot.ipxe.tmpl

```
#!ipxe
# Foundry PXE Boot - Local Boot
# MAC: {{ .MAC }}
{{ if .Node -}}
# Node: {{ .Node.HostnameCurrent }} (State: {{ .Node.State }})
{{ end -}}

echo ========================================
echo Foundry - Booting from local disk
echo MAC: {{ .MAC }}
echo ========================================

# Sanboot to first local disk
# If that fails, exit to let BIOS continue
sanboot --no-describe --drive 0x80 || exit
```

### answer.toml.tmpl

```toml
# Proxmox VE Automated Installation
# Generated by Foundry for MAC: {{ .MAC }}
# 
# Documentation: https://pve.proxmox.com/wiki/Automated_Installation

[global]
keyboard = "{{ .Keyboard }}"
country = "{{ .Country }}"
fqdn = "{{ .FQDN }}"
mailto = "root@localhost"
timezone = "{{ .Timezone }}"
root_password = "{{ .RootPasswordHash }}"

[network]
source = "{{ .IPSource }}"
{{ if eq .IPSource "from-answer" -}}
cidr = "{{ .CIDR }}"
gateway = "{{ .Gateway }}"
dns = "{{ .DNS }}"
{{ end }}

[disk-setup]
filesystem = "{{ .DiskSetup }}"
{{ if eq .DiskSetup "zfs" -}}
zfs.raid = "{{ .ZFSRaidLevel }}"
zfs.checksum = "on"
zfs.compress = "lz4"
{{ end -}}
# Auto-detect first disk
disk_list = [""]

# Post-installation commands
# Install the Foundry agent for registration
[post-commands]
commands = [
    "curl -fsSL '{{ .FoundryURL }}/install-agent.sh' -o /tmp/install-agent.sh",
    "FOUNDRY_API_URL='{{ .FoundryURL }}' FOUNDRY_AGENT_SECRET='{{ .AgentSecret }}' bash /tmp/install-agent.sh"
]
```

## Agent Install Script

Served at `/install-agent.sh`:

```bash
#!/bin/bash
# Foundry Agent Installation Script
#
# Environment variables:
#   FOUNDRY_API_URL     - Foundry server URL (required)
#   FOUNDRY_AGENT_SECRET - Shared secret for registration (required)
#   FOUNDRY_IMPORT_MODE  - Set to "true" for existing nodes (optional)

set -e

# Validate required vars
if [ -z "$FOUNDRY_API_URL" ]; then
    echo "ERROR: FOUNDRY_API_URL is required"
    exit 1
fi

if [ -z "$FOUNDRY_AGENT_SECRET" ]; then
    echo "ERROR: FOUNDRY_AGENT_SECRET is required"
    exit 1
fi

echo "Installing Foundry Agent..."
echo "  API URL: $FOUNDRY_API_URL"

# Create directories
mkdir -p /etc/foundry-agent
mkdir -p /var/lib/foundry-agent

# Download agent binary
ARCH=$(uname -m)
case $ARCH in
    x86_64) ARCH="amd64" ;;
    aarch64) ARCH="arm64" ;;
esac

echo "Downloading agent binary (linux-$ARCH)..."
curl -fsSL "$FOUNDRY_API_URL/agent/foundry-agent-linux-$ARCH" -o /usr/local/bin/foundry-agent
chmod +x /usr/local/bin/foundry-agent

# Create environment file
cat > /etc/foundry-agent/agent.env << EOF
FOUNDRY_API_URL=$FOUNDRY_API_URL
FOUNDRY_AGENT_SECRET=$FOUNDRY_AGENT_SECRET
FOUNDRY_LOG_LEVEL=${FOUNDRY_LOG_LEVEL:-info}
FOUNDRY_DATA_DIR=/var/lib/foundry-agent
FOUNDRY_IMPORT_MODE=${FOUNDRY_IMPORT_MODE:-false}
EOF

chmod 600 /etc/foundry-agent/agent.env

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

echo "Foundry Agent installed and started"
echo "Check status: systemctl status foundry-agent"
```

## HTTP Handlers

```go
// internal/api/handlers/boot.go
package handlers

import (
    "net/http"

    "github.com/labstack/echo/v4"

    "github.com/yourorg/foundry/internal/service"
)

func BootIPXE(services *service.Services) echo.HandlerFunc {
    return func(c echo.Context) error {
        // Get MAC from various possible sources
        mac := c.QueryParam("mac")
        if mac == "" {
            mac = c.QueryParam("MAC")
        }
        // iPXE may use different formats
        if mac == "" {
            mac = c.QueryParam("mac:hexhyp")
        }

        if mac == "" {
            script := `#!ipxe
echo ERROR: No MAC address provided
echo Dropping to iPXE shell for debugging
shell
`
            return c.String(http.StatusOK, script)
        }

        script, err := services.Boot.GetIPXEScript(c.Request().Context(), mac)
        if err != nil {
            script := `#!ipxe
echo ERROR: ` + err.Error() + `
shell
`
            return c.String(http.StatusOK, script)
        }

        c.Response().Header().Set("Content-Type", "text/plain")
        return c.String(http.StatusOK, script)
    }
}

func BootAnswer(services *service.Services) echo.HandlerFunc {
    return func(c echo.Context) error {
        mac := c.Param("mac")
        if mac == "" {
            return c.String(http.StatusBadRequest, "# ERROR: No MAC address")
        }

        answer, err := services.Boot.GetAnswerFile(c.Request().Context(), mac)
        if err != nil {
            return c.String(http.StatusInternalServerError, "# ERROR: "+err.Error())
        }

        c.Response().Header().Set("Content-Type", "application/toml")
        return c.String(http.StatusOK, answer)
    }
}

func ServeAgentInstallScript(cfg *config.Config) echo.HandlerFunc {
    return func(c echo.Context) error {
        c.Response().Header().Set("Content-Type", "text/x-shellscript")
        return c.File(filepath.Join(cfg.PXE.HTTPRoot, "install-agent.sh"))
    }
}

func ServeAgentBinary(cfg *config.Config) echo.HandlerFunc {
    return func(c echo.Context) error {
        arch := "amd64" // Default
        // Could parse from path if we support multiple
        
        binaryPath := filepath.Join(cfg.PXE.HTTPRoot, "agent", "foundry-agent-linux-"+arch)
        return c.File(binaryPath)
    }
}
```

## Proxmox ISO Preparation

The Proxmox ISO needs to be extracted for netboot. Create a setup script:

```bash
#!/bin/bash
# scripts/prepare-proxmox-iso.sh

ISO_URL="${1:-https://enterprise.proxmox.com/iso/proxmox-ve_8.2-1.iso}"
ASSETS_DIR="${2:-/var/lib/foundry/assets/proxmox}"

set -e

mkdir -p "$ASSETS_DIR"
cd "$ASSETS_DIR"

# Download ISO if not present
ISO_FILE=$(basename "$ISO_URL")
if [ ! -f "$ISO_FILE" ]; then
    echo "Downloading Proxmox ISO..."
    curl -LO "$ISO_URL"
fi

# Extract boot files
echo "Extracting boot files..."
mkdir -p boot
7z x -y "$ISO_FILE" boot/linux26 boot/initrd.img -o.

# Verify
if [ -f "boot/linux26" ] && [ -f "boot/initrd.img" ]; then
    echo "Proxmox boot files ready at $ASSETS_DIR/boot/"
    ls -la boot/
else
    echo "ERROR: Failed to extract boot files"
    exit 1
fi

echo "Done!"
```

## File Structure

```
/var/lib/foundry/
├── assets/
│   └── proxmox/
│       ├── proxmox-ve_8.2-1.iso
│       └── boot/
│           ├── linux26
│           └── initrd.img
├── tftp/
│   ├── undionly.kpxe       # BIOS PXE
│   ├── ipxe.efi            # UEFI PXE
│   └── boot.ipxe           # Initial chainload script
└── agent/
    ├── foundry-agent-linux-amd64
    └── install-agent.sh
```

## Initial boot.ipxe

The TFTP-served `boot.ipxe` that chains to Foundry:

```
#!ipxe

# Foundry Chainload Script
# This is served via TFTP and chains to Foundry HTTP

dhcp

# Chain to Foundry API
chain http://{{ FOUNDRY_IP }}:8080/api/v1/boot/ipxe?mac=${net0/mac}
```

Replace `{{ FOUNDRY_IP }}` with the actual Foundry IP during setup.

## Comparison with Matchbox

| Feature | Matchbox | Foundry |
|---------|----------|---------|
| Storage | File-based (JSON) | PostgreSQL |
| Config management | Terraform/gRPC | REST API + UI |
| Matching | Groups with selectors | Direct MAC lookup + rules |
| Templates | Static profiles | Dynamic generation |
| State tracking | None (stateless) | Full node lifecycle |
| Target OS | CoreOS/Flatcar | Proxmox (+ Talos future) |

**What we borrowed from Matchbox:**
- iPXE chainloading pattern
- Kernel args URL templating
- Separation of boot config from provisioning config

**What we do differently:**
- Database-backed for dynamic state
- REST-only API (no gRPC complexity)
- Node lifecycle tracking (discovered → ready)
- Agent-based registration instead of pure declaration
- Proxmox answer file instead of Ignition (for v0.1)

## Future: Talos Support (v0.4)

For Talos, the boot service will:

1. Compute schematic from hardware + tags
2. Generate Image Factory URLs or use cached images
3. Serve Talos-specific iPXE scripts
4. Serve machine config via HTTP endpoint

```go
// Future addition to boot_service.go

func (s *BootService) GetTalosIPXE(ctx context.Context, mac string, schematic string) (string, error) {
    // Image Factory URLs
    data := TalosIPXEData{
        MAC:       mac,
        Schematic: schematic,
        // Kernel/initrd from Image Factory or local cache
        Kernel: fmt.Sprintf("https://factory.talos.dev/image/%s/v1.6.0/kernel-amd64", schematic),
        Initrd: fmt.Sprintf("https://factory.talos.dev/image/%s/v1.6.0/initramfs-amd64.xz", schematic),
        // Machine config served by Foundry
        ConfigURL: fmt.Sprintf("%s/api/v1/boot/talos/config/%s", s.config.PXE.HTTPURL, mac),
    }
    
    return s.templates.Render("install_talos.ipxe.tmpl", data)
}
```
