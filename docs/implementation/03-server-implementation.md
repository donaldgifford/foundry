# Server Implementation

The Foundry server is a Go application using Cobra for CLI, Viper for configuration, and Echo for HTTP routing.

## Project Structure

```
cmd/
├── foundry-server/
│   └── main.go              # Entry point, Cobra root command
│
internal/
├── cmd/                     # Cobra commands
│   ├── root.go              # Root command, global flags
│   ├── serve.go             # `foundry-server serve`
│   ├── migrate.go           # `foundry-server migrate`
│   └── version.go           # `foundry-server version`
│
├── config/                  # Configuration loading
│   └── config.go            # Viper setup, config struct
│
├── logging/                 # Centralized logging
│   └── logger.go            # Zerolog wrapper
│
├── api/                     # HTTP layer
│   ├── router.go            # Echo setup, middleware
│   ├── middleware/
│   │   ├── auth.go          # API key / agent token auth
│   │   ├── logging.go       # Request logging
│   │   └── recovery.go      # Panic recovery
│   ├── handlers/
│   │   ├── nodes.go         # Node CRUD
│   │   ├── clusters.go      # Cluster CRUD
│   │   ├── settings.go      # Settings CRUD
│   │   ├── agent.go         # Agent registration/commands
│   │   ├── boot.go          # PXE boot endpoints
│   │   └── health.go        # Health checks
│   └── responses/
│       └── responses.go     # Standard response helpers
│
├── domain/                  # Core business types
│   ├── node.go
│   ├── cluster.go
│   ├── command.go
│   ├── settings.go
│   └── errors.go            # Domain errors
│
├── service/                 # Business logic
│   ├── node_service.go
│   ├── cluster_service.go
│   ├── command_service.go
│   ├── boot_service.go      # PXE/iPXE script generation
│   └── settings_service.go
│
├── store/                   # Data persistence
│   ├── store.go             # Interface definitions
│   └── postgres/
│       ├── postgres.go      # Connection setup
│       ├── node_store.go
│       ├── cluster_store.go
│       ├── command_store.go
│       ├── settings_store.go
│       └── migrations/
│           └── *.sql
│
└── boot/                    # PXE boot specific
    ├── ipxe.go              # iPXE script templates
    ├── preseed.go           # Proxmox answer file generation
    └── templates/
        ├── boot.ipxe.tmpl
        ├── proxmox-answer.toml.tmpl
        └── cloud-init/
```

## Entry Point and CLI

### main.go

```go
// cmd/foundry-server/main.go
package main

import (
    "os"

    "github.com/yourorg/foundry/internal/cmd"
)

func main() {
    if err := cmd.Execute(); err != nil {
        os.Exit(1)
    }
}
```

### Root Command

```go
// internal/cmd/root.go
package cmd

import (
    "github.com/spf13/cobra"
    "github.com/spf13/viper"

    "github.com/yourorg/foundry/internal/config"
    "github.com/yourorg/foundry/internal/logging"
)

var (
    cfgFile string
    cfg     *config.Config
    log     *logging.Logger
)

var rootCmd = &cobra.Command{
    Use:   "foundry-server",
    Short: "Foundry - Homelab Infrastructure Control Plane",
    Long:  `Foundry manages bare-metal provisioning, Proxmox clusters, and VM lifecycle.`,
    PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
        // Skip config loading for certain commands
        if cmd.Name() == "version" || cmd.Name() == "help" {
            return nil
        }

        // Load configuration
        var err error
        cfg, err = config.Load(cfgFile)
        if err != nil {
            return err
        }

        // Initialize logger
        log = logging.New(cfg.Logging.Level, cfg.Logging.Format)
        
        return nil
    },
}

func init() {
    rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "", "config file (default: /etc/foundry/config.yaml)")
    
    // Bind environment variables
    viper.SetEnvPrefix("FOUNDRY")
    viper.AutomaticEnv()
}

func Execute() error {
    return rootCmd.Execute()
}
```

### Serve Command

```go
// internal/cmd/serve.go
package cmd

import (
    "context"
    "os"
    "os/signal"
    "syscall"

    "github.com/spf13/cobra"

    "github.com/yourorg/foundry/internal/api"
    "github.com/yourorg/foundry/internal/service"
    "github.com/yourorg/foundry/internal/store/postgres"
)

var serveCmd = &cobra.Command{
    Use:   "serve",
    Short: "Start the Foundry API server",
    RunE: func(cmd *cobra.Command, args []string) error {
        ctx, cancel := context.WithCancel(context.Background())
        defer cancel()

        // Setup signal handling
        sigCh := make(chan os.Signal, 1)
        signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

        // Initialize database
        db, err := postgres.New(ctx, cfg.Database)
        if err != nil {
            return err
        }
        defer db.Close()

        // Run migrations
        if err := db.Migrate(ctx); err != nil {
            return err
        }

        // Initialize stores
        stores := postgres.NewStores(db)

        // Initialize services
        services := service.New(stores, cfg, log)

        // Initialize API router
        router := api.NewRouter(services, cfg, log)

        // Start server
        errCh := make(chan error, 1)
        go func() {
            log.Info("starting server", "addr", cfg.Server.Address())
            errCh <- router.Start(cfg.Server.Address())
        }()

        // Wait for shutdown signal or error
        select {
        case err := <-errCh:
            return err
        case sig := <-sigCh:
            log.Info("received signal, shutting down", "signal", sig)
            return router.Shutdown(ctx)
        }
    },
}

func init() {
    rootCmd.AddCommand(serveCmd)
}
```

### Migrate Command

```go
// internal/cmd/migrate.go
package cmd

import (
    "context"

    "github.com/spf13/cobra"

    "github.com/yourorg/foundry/internal/store/postgres"
)

var migrateCmd = &cobra.Command{
    Use:   "migrate",
    Short: "Run database migrations",
}

var migrateUpCmd = &cobra.Command{
    Use:   "up",
    Short: "Apply all pending migrations",
    RunE: func(cmd *cobra.Command, args []string) error {
        ctx := context.Background()
        
        db, err := postgres.New(ctx, cfg.Database)
        if err != nil {
            return err
        }
        defer db.Close()

        log.Info("running migrations")
        return db.Migrate(ctx)
    },
}

var migrateDownCmd = &cobra.Command{
    Use:   "down",
    Short: "Rollback the last migration",
    RunE: func(cmd *cobra.Command, args []string) error {
        ctx := context.Background()
        
        db, err := postgres.New(ctx, cfg.Database)
        if err != nil {
            return err
        }
        defer db.Close()

        log.Info("rolling back migration")
        return db.Rollback(ctx)
    },
}

func init() {
    migrateCmd.AddCommand(migrateUpCmd)
    migrateCmd.AddCommand(migrateDownCmd)
    rootCmd.AddCommand(migrateCmd)
}
```

## Configuration

### Config Structure

```go
// internal/config/config.go
package config

import (
    "fmt"
    "strings"

    "github.com/spf13/viper"
)

type Config struct {
    Server   ServerConfig   `mapstructure:"server"`
    Database DatabaseConfig `mapstructure:"database"`
    LDAP     LDAPConfig     `mapstructure:"ldap"`
    PXE      PXEConfig      `mapstructure:"pxe"`
    Proxmox  ProxmoxConfig  `mapstructure:"proxmox"`
    Cluster  ClusterConfig  `mapstructure:"cluster"`
    Logging  LoggingConfig  `mapstructure:"logging"`
    Agent    AgentConfig    `mapstructure:"agent"`
}

type ServerConfig struct {
    Host   string `mapstructure:"host"`
    Port   int    `mapstructure:"port"`
    APIKey string `mapstructure:"api_key"`
}

func (c ServerConfig) Address() string {
    return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

type DatabaseConfig struct {
    Host     string `mapstructure:"host"`
    Port     int    `mapstructure:"port"`
    User     string `mapstructure:"user"`
    Password string `mapstructure:"password"`
    Database string `mapstructure:"database"`
    SSLMode  string `mapstructure:"sslmode"`
}

func (c DatabaseConfig) DSN() string {
    return fmt.Sprintf(
        "postgres://%s:%s@%s:%d/%s?sslmode=%s",
        c.User, c.Password, c.Host, c.Port, c.Database, c.SSLMode,
    )
}

type LDAPConfig struct {
    Enabled      bool   `mapstructure:"enabled"`
    Host         string `mapstructure:"host"`
    Port         int    `mapstructure:"port"`
    BaseDN       string `mapstructure:"base_dn"`
    BindDN       string `mapstructure:"bind_dn"`
    BindPassword string `mapstructure:"bind_password"`
    UserDN       string `mapstructure:"user_dn"`
    GroupDN      string `mapstructure:"group_dn"`
    AdminGroup   string `mapstructure:"admin_group"`
}

type PXEConfig struct {
    TFTPRoot string `mapstructure:"tftp_root"`
    HTTPRoot string `mapstructure:"http_root"`
    HTTPURL  string `mapstructure:"http_url"`
}

type ProxmoxConfig struct {
    DefaultRootPasswordHash string `mapstructure:"default_root_password_hash"`
    DefaultDomain           string `mapstructure:"default_domain"`
    DefaultDNS              string `mapstructure:"default_dns"`
    DefaultGateway          string `mapstructure:"default_gateway"`
}

type ClusterConfig struct {
    Name     string `mapstructure:"name"`
    MasterIP string `mapstructure:"master_ip"`
}

type LoggingConfig struct {
    Level  string `mapstructure:"level"`
    Format string `mapstructure:"format"` // "json" or "console"
}

type AgentConfig struct {
    Secret       string `mapstructure:"secret"`
    PollInterval int    `mapstructure:"poll_interval"` // seconds
}

func Load(cfgFile string) (*Config, error) {
    if cfgFile != "" {
        viper.SetConfigFile(cfgFile)
    } else {
        viper.SetConfigName("config")
        viper.SetConfigType("yaml")
        viper.AddConfigPath("/etc/foundry")
        viper.AddConfigPath(".")
    }

    // Environment variable binding
    viper.SetEnvPrefix("FOUNDRY")
    viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
    viper.AutomaticEnv()

    // Set defaults
    setDefaults()

    if err := viper.ReadInConfig(); err != nil {
        if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
            return nil, fmt.Errorf("reading config: %w", err)
        }
        // Config file not found is OK if env vars are set
    }

    var cfg Config
    if err := viper.Unmarshal(&cfg); err != nil {
        return nil, fmt.Errorf("unmarshaling config: %w", err)
    }

    if err := cfg.Validate(); err != nil {
        return nil, fmt.Errorf("validating config: %w", err)
    }

    return &cfg, nil
}

func setDefaults() {
    viper.SetDefault("server.host", "0.0.0.0")
    viper.SetDefault("server.port", 8080)
    
    viper.SetDefault("database.host", "localhost")
    viper.SetDefault("database.port", 5432)
    viper.SetDefault("database.sslmode", "disable")
    
    viper.SetDefault("ldap.enabled", false)
    viper.SetDefault("ldap.port", 3890)
    
    viper.SetDefault("logging.level", "info")
    viper.SetDefault("logging.format", "json")
    
    viper.SetDefault("agent.poll_interval", 30)
}

func (c *Config) Validate() error {
    if c.Server.APIKey == "" {
        return fmt.Errorf("server.api_key is required")
    }
    if c.Database.Database == "" {
        return fmt.Errorf("database.database is required")
    }
    if c.Agent.Secret == "" {
        return fmt.Errorf("agent.secret is required")
    }
    return nil
}
```

### Example Config File

```yaml
# /etc/foundry/config.yaml

server:
  host: "0.0.0.0"
  port: 8080
  api_key: "${FOUNDRY_API_KEY}"  # Can reference env vars

database:
  host: "localhost"
  port: 5432
  user: "foundry"
  password: "${FOUNDRY_DB_PASSWORD}"
  database: "foundry"
  sslmode: "disable"

ldap:
  enabled: false
  host: "lldap.homelab.local"
  port: 3890
  base_dn: "dc=homelab,dc=local"
  bind_dn: "cn=svc-foundry,ou=people,dc=homelab,dc=local"
  bind_password: "${FOUNDRY_LDAP_PASSWORD}"
  admin_group: "proxmox-admins"

pxe:
  tftp_root: "/var/lib/foundry/tftp"
  http_root: "/var/lib/foundry/iso"
  http_url: "http://foundry.homelab.local:8080"

proxmox:
  default_root_password_hash: "${FOUNDRY_PROXMOX_ROOT_HASH}"
  default_domain: "homelab.local"
  default_dns: "10.0.10.1"
  default_gateway: "10.0.10.1"

cluster:
  name: "homelab"
  master_ip: "10.0.10.10"

agent:
  secret: "${FOUNDRY_AGENT_SECRET}"
  poll_interval: 30

logging:
  level: "info"
  format: "json"
```

## Centralized Logging

```go
// internal/logging/logger.go
package logging

import (
    "io"
    "os"
    "time"

    "github.com/rs/zerolog"
)

type Logger struct {
    zl zerolog.Logger
}

func New(level, format string) *Logger {
    var output io.Writer = os.Stdout

    if format == "console" {
        output = zerolog.ConsoleWriter{
            Out:        os.Stdout,
            TimeFormat: time.RFC3339,
        }
    }

    lvl, err := zerolog.ParseLevel(level)
    if err != nil {
        lvl = zerolog.InfoLevel
    }

    zl := zerolog.New(output).
        Level(lvl).
        With().
        Timestamp().
        Caller().
        Logger()

    return &Logger{zl: zl}
}

// Standard log methods
func (l *Logger) Debug(msg string, keysAndValues ...any) {
    l.log(l.zl.Debug(), msg, keysAndValues...)
}

func (l *Logger) Info(msg string, keysAndValues ...any) {
    l.log(l.zl.Info(), msg, keysAndValues...)
}

func (l *Logger) Warn(msg string, keysAndValues ...any) {
    l.log(l.zl.Warn(), msg, keysAndValues...)
}

func (l *Logger) Error(msg string, keysAndValues ...any) {
    l.log(l.zl.Error(), msg, keysAndValues...)
}

func (l *Logger) log(event *zerolog.Event, msg string, keysAndValues ...any) {
    if len(keysAndValues)%2 != 0 {
        l.zl.Error().Msg("odd number of key-value pairs in log call")
        return
    }

    for i := 0; i < len(keysAndValues); i += 2 {
        key, ok := keysAndValues[i].(string)
        if !ok {
            key = "invalid_key"
        }
        event = event.Interface(key, keysAndValues[i+1])
    }

    event.Msg(msg)
}

// WithFields returns a logger with persistent fields
func (l *Logger) WithFields(keysAndValues ...any) *Logger {
    ctx := l.zl.With()
    for i := 0; i < len(keysAndValues); i += 2 {
        if key, ok := keysAndValues[i].(string); ok {
            ctx = ctx.Interface(key, keysAndValues[i+1])
        }
    }
    return &Logger{zl: ctx.Logger()}
}

// For Echo middleware compatibility
func (l *Logger) Printf(format string, v ...any) {
    l.zl.Info().Msgf(format, v...)
}
```

## API Router

```go
// internal/api/router.go
package api

import (
    "net/http"

    "github.com/labstack/echo/v4"
    echomw "github.com/labstack/echo/v4/middleware"

    "github.com/yourorg/foundry/internal/api/handlers"
    "github.com/yourorg/foundry/internal/api/middleware"
    "github.com/yourorg/foundry/internal/config"
    "github.com/yourorg/foundry/internal/logging"
    "github.com/yourorg/foundry/internal/service"
)

type Router struct {
    echo     *echo.Echo
    services *service.Services
    config   *config.Config
    log      *logging.Logger
}

func NewRouter(services *service.Services, cfg *config.Config, log *logging.Logger) *Router {
    e := echo.New()
    e.HideBanner = true
    e.HidePort = true

    r := &Router{
        echo:     e,
        services: services,
        config:   cfg,
        log:      log,
    }

    r.setupMiddleware()
    r.setupRoutes()

    return r
}

func (r *Router) setupMiddleware() {
    // Recovery
    r.echo.Use(echomw.Recover())

    // Request logging
    r.echo.Use(middleware.RequestLogger(r.log))

    // CORS (for UI development)
    r.echo.Use(echomw.CORSWithConfig(echomw.CORSConfig{
        AllowOrigins: []string{"*"},
        AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete},
        AllowHeaders: []string{echo.HeaderContentType, echo.HeaderAuthorization, "X-API-Key", "X-Agent-Token"},
    }))

    // Request ID
    r.echo.Use(echomw.RequestID())
}

func (r *Router) setupRoutes() {
    // Health endpoints (no auth)
    r.echo.GET("/health", handlers.Health(r.services))
    r.echo.GET("/ready", handlers.Ready(r.services))

    // API v1
    v1 := r.echo.Group("/api/v1")

    // Admin endpoints (API key auth)
    admin := v1.Group("")
    admin.Use(middleware.APIKeyAuth(r.config.Server.APIKey))
    
    // Nodes
    admin.GET("/nodes", handlers.ListNodes(r.services))
    admin.GET("/nodes/:id", handlers.GetNode(r.services))
    admin.POST("/nodes/:id/approve", handlers.ApproveNode(r.services))
    admin.POST("/nodes/:id/reconfigure", handlers.ReconfigureNode(r.services))
    admin.DELETE("/nodes/:id", handlers.DeleteNode(r.services))

    // Clusters
    admin.GET("/clusters", handlers.ListClusters(r.services))
    admin.GET("/clusters/:id", handlers.GetCluster(r.services))
    admin.POST("/clusters", handlers.CreateCluster(r.services))
    admin.POST("/clusters/import", handlers.ImportCluster(r.services))
    admin.PUT("/clusters/:id", handlers.UpdateCluster(r.services))
    admin.DELETE("/clusters/:id", handlers.DeleteCluster(r.services))

    // Settings
    admin.GET("/settings", handlers.GetSettings(r.services))
    admin.PUT("/settings", handlers.UpdateSettings(r.services))

    // Agent endpoints (agent token auth)
    agent := v1.Group("/agent")
    
    // Registration uses shared secret
    agent.POST("/register", handlers.AgentRegister(r.services, r.config.Agent.Secret))
    
    // Other agent endpoints use agent token
    agentAuth := agent.Group("")
    agentAuth.Use(middleware.AgentTokenAuth(r.services))
    agentAuth.GET("/commands", handlers.AgentGetCommands(r.services))
    agentAuth.POST("/status", handlers.AgentReportStatus(r.services))

    // Boot endpoints (no auth - PXE clients can't authenticate)
    boot := v1.Group("/boot")
    boot.GET("/ipxe", handlers.BootIPXE(r.services))
    boot.GET("/preseed/:mac", handlers.BootPreseed(r.services))
    
    // Static file serving for assets
    r.echo.Static("/assets", r.config.PXE.HTTPRoot)

    // Agent binary download
    r.echo.GET("/agent/foundry-agent-linux-amd64", handlers.ServeAgentBinary(r.config))
    r.echo.GET("/install-agent.sh", handlers.ServeAgentInstallScript(r.config))
}

func (r *Router) Start(addr string) error {
    return r.echo.Start(addr)
}

func (r *Router) Shutdown(ctx context.Context) error {
    return r.echo.Shutdown(ctx)
}
```

## Middleware

### API Key Auth

```go
// internal/api/middleware/auth.go
package middleware

import (
    "net/http"

    "github.com/labstack/echo/v4"
)

func APIKeyAuth(validKey string) echo.MiddlewareFunc {
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            key := c.Request().Header.Get("X-API-Key")
            if key == "" {
                key = c.QueryParam("api_key")
            }

            if key == "" {
                return echo.NewHTTPError(http.StatusUnauthorized, "missing API key")
            }

            if key != validKey {
                return echo.NewHTTPError(http.StatusUnauthorized, "invalid API key")
            }

            return next(c)
        }
    }
}
```

### Agent Token Auth

```go
// internal/api/middleware/auth.go (continued)

func AgentTokenAuth(services *service.Services) echo.MiddlewareFunc {
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            token := c.Request().Header.Get("X-Agent-Token")
            if token == "" {
                return echo.NewHTTPError(http.StatusUnauthorized, "missing agent token")
            }

            node, err := services.Nodes.GetByToken(c.Request().Context(), token)
            if err != nil {
                return echo.NewHTTPError(http.StatusUnauthorized, "invalid agent token")
            }

            // Store node in context for handlers
            c.Set("node", node)
            
            return next(c)
        }
    }
}
```

### Request Logging

```go
// internal/api/middleware/logging.go
package middleware

import (
    "time"

    "github.com/labstack/echo/v4"

    "github.com/yourorg/foundry/internal/logging"
)

func RequestLogger(log *logging.Logger) echo.MiddlewareFunc {
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            start := time.Now()

            err := next(c)

            req := c.Request()
            res := c.Response()

            log.Info("request",
                "method", req.Method,
                "path", req.URL.Path,
                "status", res.Status,
                "latency_ms", time.Since(start).Milliseconds(),
                "request_id", c.Response().Header().Get(echo.HeaderXRequestID),
                "remote_ip", c.RealIP(),
            )

            return err
        }
    }
}
```

## Response Helpers

```go
// internal/api/responses/responses.go
package responses

import (
    "net/http"

    "github.com/labstack/echo/v4"
)

type Response struct {
    Data any `json:"data,omitempty"`
    Meta any `json:"meta,omitempty"`
}

type ErrorResponse struct {
    Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details any    `json:"details,omitempty"`
}

type ListMeta struct {
    Total   int `json:"total"`
    Page    int `json:"page"`
    PerPage int `json:"per_page"`
}

func OK(c echo.Context, data any) error {
    return c.JSON(http.StatusOK, Response{Data: data})
}

func Created(c echo.Context, data any) error {
    return c.JSON(http.StatusCreated, Response{Data: data})
}

func List(c echo.Context, data any, total, page, perPage int) error {
    return c.JSON(http.StatusOK, Response{
        Data: data,
        Meta: ListMeta{Total: total, Page: page, PerPage: perPage},
    })
}

func NoContent(c echo.Context) error {
    return c.NoContent(http.StatusNoContent)
}

func BadRequest(c echo.Context, message string) error {
    return c.JSON(http.StatusBadRequest, ErrorResponse{
        Error: ErrorDetail{Code: "bad_request", Message: message},
    })
}

func NotFound(c echo.Context, message string) error {
    return c.JSON(http.StatusNotFound, ErrorResponse{
        Error: ErrorDetail{Code: "not_found", Message: message},
    })
}

func InternalError(c echo.Context, message string) error {
    return c.JSON(http.StatusInternalServerError, ErrorResponse{
        Error: ErrorDetail{Code: "internal_error", Message: message},
    })
}
```

## Service Layer

```go
// internal/service/services.go
package service

import (
    "github.com/yourorg/foundry/internal/config"
    "github.com/yourorg/foundry/internal/logging"
    "github.com/yourorg/foundry/internal/store"
)

type Services struct {
    Nodes    *NodeService
    Clusters *ClusterService
    Commands *CommandService
    Settings *SettingsService
    Boot     *BootService
}

func New(stores *store.Stores, cfg *config.Config, log *logging.Logger) *Services {
    return &Services{
        Nodes:    NewNodeService(stores, log),
        Clusters: NewClusterService(stores, log),
        Commands: NewCommandService(stores, log),
        Settings: NewSettingsService(stores, log),
        Boot:     NewBootService(stores, cfg, log),
    }
}
```

## OpenAPI Generation

We'll generate OpenAPI spec from code annotations. Add this to the router:

```go
// internal/api/openapi.go
package api

import (
    "github.com/labstack/echo/v4"
    echoSwagger "github.com/swaggo/echo-swagger"
    
    _ "github.com/yourorg/foundry/docs" // Generated docs
)

func (r *Router) setupOpenAPI() {
    // Serve OpenAPI spec
    r.echo.GET("/api/v1/openapi.json", func(c echo.Context) error {
        return c.File("./docs/swagger.json")
    })
    
    // Swagger UI (dev only)
    if r.config.Server.DevMode {
        r.echo.GET("/api/v1/docs/*", echoSwagger.WrapHandler)
    }
}
```

Generate with swag:

```bash
# Install swag
go install github.com/swaggo/swag/cmd/swag@latest

# Generate docs
swag init -g internal/api/router.go -o docs/
```

Add annotations to handlers:

```go
// @Summary List all nodes
// @Description Get a paginated list of all nodes
// @Tags nodes
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Param state query string false "Filter by state"
// @Success 200 {object} responses.Response{data=[]domain.Node}
// @Failure 401 {object} responses.ErrorResponse
// @Security ApiKeyAuth
// @Router /nodes [get]
func ListNodes(services *service.Services) echo.HandlerFunc {
    // ...
}
```

## Build and Run

### Makefile

```makefile
.PHONY: build run test lint

VERSION ?= $(shell git describe --tags --always --dirty)
LDFLAGS := -ldflags "-X main.version=$(VERSION)"

build:
	go build $(LDFLAGS) -o bin/foundry-server ./cmd/foundry-server

build-agent:
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o bin/foundry-agent-linux-amd64 ./cmd/foundry-agent

run:
	go run ./cmd/foundry-server serve

test:
	go test -v ./...

lint:
	golangci-lint run

migrate-up:
	go run ./cmd/foundry-server migrate up

migrate-down:
	go run ./cmd/foundry-server migrate down

generate-openapi:
	swag init -g internal/api/router.go -o docs/

docker:
	docker build -t foundry-server:$(VERSION) .
```

### Dockerfile

```dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o foundry-server ./cmd/foundry-server

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /app/foundry-server /usr/local/bin/
EXPOSE 8080
ENTRYPOINT ["foundry-server"]
CMD ["serve"]
```
