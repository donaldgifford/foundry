# Implementation Guide

Technical documentation for building Foundry.

## Overview

Foundry consists of three main components:

1. **Foundry Server**: Go API + React UI
2. **Foundry Agent**: Go binary running on Proxmox nodes  
3. **Bootstrap Scripts**: Automation for initial setup

## Guides

| Document | Description |
|----------|-------------|
| [Data Model](./01-data-model.md) | Database schema and Go types |
| [API Design](./02-api-design.md) | REST endpoints and contracts |
| [Server Implementation](./03-server-implementation.md) | Cobra CLI, Viper config, Echo router, Zerolog |
| [Agent Implementation](./04-agent-implementation.md) | Agent architecture and commands |
| [PXE Boot Chain](./05-pxe-boot-chain.md) | iPXE scripts, Proxmox answer files |
| [UI Implementation](./06-ui-implementation.md) | Bun, React, TanStack Query, shadcn/ui |

## Technology Stack

### Server

| Component | Technology | Notes |
|-----------|------------|-------|
| Language | Go 1.22+ | |
| CLI | Cobra | Command handling, flags |
| Config | Viper | YAML, env vars, defaults |
| Framework | Echo v4 | HTTP router and middleware |
| Database | PostgreSQL 15+ | via pgx driver |
| Logging | Zerolog | Structured JSON logging |
| OpenAPI | Swag | Generate spec from annotations |

### Agent

| Component | Technology | Notes |
|-----------|------------|-------|
| Language | Go 1.22+ | Single binary, cross-compile |
| HTTP Client | net/http | Standard library |
| Config | Environment | 12-factor style |

### Frontend

| Component | Technology | Notes |
|-----------|------------|-------|
| Runtime | Bun | Fast builds, native TypeScript |
| Framework | React 18 | |
| Routing | React Router v6 | |
| Server State | TanStack Query | Caching, invalidation |
| API Client | OpenAPI Generator | Type-safe from spec |
| Styling | Tailwind CSS | Utility-first |
| Components | shadcn/ui | Accessible, composable |

## Development Setup

### Prerequisites

```bash
# Go
go version  # 1.22+

# Bun
bun --version  # 1.0+

# Docker (for local Postgres)
docker --version
```

### Quick Start

```bash
# Clone repository
git clone https://github.com/you/foundry.git
cd foundry

# Start dependencies
docker compose up -d postgres

# Run database migrations
go run ./cmd/migrate up

# Start API server
go run ./cmd/foundry-server

# In another terminal, start UI dev server
cd web
bun install
bun dev
```

### Project Structure

```
foundry/
├── cmd/
│   ├── foundry-server/     # Server entrypoint
│   ├── foundry-agent/      # Agent entrypoint
│   └── migrate/            # Database migrations
│
├── internal/
│   ├── api/                # HTTP handlers
│   │   ├── router.go
│   │   ├── middleware/
│   │   ├── handlers/
│   │   └── responses/
│   │
│   ├── domain/             # Core business types
│   │   ├── node.go
│   │   ├── cluster.go
│   │   ├── command.go
│   │   └── settings.go
│   │
│   ├── service/            # Business logic
│   │   ├── node_service.go
│   │   ├── cluster_service.go
│   │   ├── command_service.go
│   │   └── boot_service.go
│   │
│   ├── store/              # Database access
│   │   ├── postgres/
│   │   │   ├── node_store.go
│   │   │   ├── cluster_store.go
│   │   │   └── migrations/
│   │   └── store.go        # Interface definitions
│   │
│   ├── agent/              # Agent-specific code
│   │   ├── client.go       # API client
│   │   ├── executor.go     # Command execution
│   │   └── hardware.go     # Hardware discovery
│   │
│   └── config/             # Configuration loading
│
├── web/                    # React frontend
│   ├── src/
│   │   ├── pages/
│   │   ├── components/
│   │   ├── api/
│   │   └── lib/
│   ├── package.json
│   └── bun.lockb
│
├── configs/                # Default configurations
│   ├── server.example.yaml
│   └── agent.example.env
│
├── scripts/                # Utility scripts
│   ├── bootstrap/
│   └── dev/
│
├── deployments/            # Deployment configs
│   ├── lxc/
│   └── docker/
│
├── docker-compose.yaml     # Local development
├── Makefile
└── README.md
```

## Build and Release

### Building Binaries

```bash
# Server (for current platform)
go build -o bin/foundry-server ./cmd/foundry-server

# Agent (cross-compile for Linux)
GOOS=linux GOARCH=amd64 go build -o bin/foundry-agent ./cmd/foundry-agent

# Frontend
cd web && bun run build
```

### Makefile Targets

```makefile
# Common targets
make build          # Build all binaries
make test           # Run tests
make lint           # Run linters
make dev            # Start development servers
make migrate        # Run database migrations
make docker         # Build Docker images
```

## Testing Strategy

### Unit Tests

```bash
go test ./internal/...
```

### Integration Tests

```bash
# Requires running Postgres
go test -tags=integration ./internal/store/...
```

### E2E Tests

```bash
# Requires full stack
go test -tags=e2e ./tests/...
```

## Debugging

### Server Logs

```bash
# Structured JSON logging
FOUNDRY_LOG_LEVEL=debug ./foundry-server

# Or in config.yaml
logging:
  level: debug
  format: json
```

### Agent Logs

```bash
# On Proxmox node
journalctl -u foundry-agent -f
```

### Database Queries

```bash
# Connect to local dev database
psql -h localhost -U foundry -d foundry

# See recent commands
SELECT * FROM commands ORDER BY created_at DESC LIMIT 10;
```

## Contributing

See [CONTRIBUTING.md](../CONTRIBUTING.md) for:
- Code style guidelines
- PR process
- Release procedures
