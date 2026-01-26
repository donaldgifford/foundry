# UI Implementation

The Foundry UI is a React application built with Bun, using TanStack Query for server state and shadcn/ui for components.

## Stack

| Technology | Purpose |
|------------|---------|
| Bun | Runtime, bundler, package manager |
| React 18 | UI framework |
| TanStack Router | Type-safe routing with loaders |
| TanStack Query | Server state management |
| OpenAPI Generator | Type-safe API client |
| shadcn/ui | Component library |
| Tailwind CSS | Styling |
| TypeScript | Type safety |

## Project Structure

```
web/
├── src/
│   ├── main.tsx              # Entry point
│   ├── routeTree.gen.ts      # Generated route tree (auto-generated)
│   │
│   ├── routes/               # File-based routing
│   │   ├── __root.tsx        # Root layout
│   │   ├── index.tsx         # Dashboard (/)
│   │   ├── nodes/
│   │   │   ├── index.tsx     # /nodes
│   │   │   └── $nodeId.tsx   # /nodes/:nodeId
│   │   ├── clusters/
│   │   │   ├── index.tsx     # /clusters
│   │   │   └── $clusterId.tsx # /clusters/:clusterId
│   │   └── settings.tsx      # /settings
│   │
│   ├── api/                  # Generated API client
│   │   ├── client.ts         # Configured client instance
│   │   ├── generated/        # OpenAPI generated types/client
│   │   └── queries.ts        # TanStack Query options
│   │
│   ├── components/           # Shared components
│   │   ├── ui/               # shadcn/ui components
│   │   ├── layout/           # Layout components
│   │   │   ├── Sidebar.tsx
│   │   │   └── Header.tsx
│   │   └── common/           # App-specific shared components
│   │       ├── NodeStateChip.tsx
│   │       ├── HardwareInfo.tsx
│   │       └── DataTable.tsx
│   │
│   ├── lib/                  # Utilities
│   │   └── utils.ts          # shadcn utils (cn function)
│   │
│   └── types/                # Additional TypeScript types
│       └── index.ts
│
├── public/                   # Static assets
├── index.html
├── package.json
├── bun.lockb
├── tsconfig.json
├── tailwind.config.ts
├── postcss.config.js
├── vite.config.ts
└── components.json           # shadcn/ui config
```

## Setup

### Initialize Project

```bash
# Create project with Bun
bun create vite web --template react-ts
cd web

# Install dependencies
bun add @tanstack/react-router @tanstack/react-query
bun add -D @tanstack/router-plugin @tanstack/router-devtools
bun add -D tailwindcss postcss autoprefixer
bun add -D @types/node

# Initialize Tailwind
bunx tailwindcss init -p

# Initialize shadcn/ui
bunx shadcn@latest init
```

### Configure Tailwind

```typescript
// tailwind.config.ts
import type { Config } from "tailwindcss";

export default {
  darkMode: ["class"],
  content: ["./index.html", "./src/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        border: "hsl(var(--border))",
        background: "hsl(var(--background))",
        foreground: "hsl(var(--foreground))",
        primary: {
          DEFAULT: "hsl(var(--primary))",
          foreground: "hsl(var(--primary-foreground))",
        },
        // ... rest of shadcn colors
      },
    },
  },
  plugins: [require("tailwindcss-animate")],
} satisfies Config;
```

### Configure Vite

```typescript
// vite.config.ts
import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import { TanStackRouterVite } from "@tanstack/router-plugin/vite";
import path from "path";

export default defineConfig({
  plugins: [
    TanStackRouterVite(),
    react(),
  ],
  resolve: {
    alias: {
      "@": path.resolve(__dirname, "./src"),
    },
  },
  server: {
    proxy: {
      "/api": {
        target: "http://localhost:8080",
        changeOrigin: true,
      },
    },
  },
});
```

## OpenAPI Client Generation

### Install Generator

```bash
bun add -D @openapitools/openapi-generator-cli
```

### Generator Config

```yaml
# openapi-generator-config.yaml
generatorName: typescript-fetch
inputSpec: ../docs/swagger.json
outputDir: ./src/api/generated
additionalProperties:
  supportsES6: true
  typescriptThreePlus: true
  enumPropertyNaming: UPPERCASE
  modelPropertyNaming: camelCase
```

### Generate Script

```json
// package.json
{
  "scripts": {
    "generate-api": "openapi-generator-cli generate -c openapi-generator-config.yaml",
    "dev": "vite",
    "build": "tsc && vite build",
    "preview": "vite preview"
  }
}
```

### Generated Client Usage

```typescript
// src/api/client.ts
import { Configuration, NodesApi, ClustersApi, SettingsApi } from "./generated";

const config = new Configuration({
  basePath: "",
  headers: {
    "X-API-Key": localStorage.getItem("apiKey") || "",
  },
});

export const nodesApi = new NodesApi(config);
export const clustersApi = new ClustersApi(config);
export const settingsApi = new SettingsApi(config);
```

## TanStack Router + Query Setup

### Entry Point

```tsx
// src/main.tsx
import React from "react";
import ReactDOM from "react-dom/client";
import { RouterProvider, createRouter } from "@tanstack/react-router";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { routeTree } from "./routeTree.gen";
import "./index.css";

// Create query client
const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 10 * 1000,
      retry: 1,
    },
  },
});

// Create router with query client in context
const router = createRouter({
  routeTree,
  context: { queryClient },
  defaultPreload: "intent",
});

// Type safety for router
declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </React.StrictMode>
);
```

### Root Layout

```tsx
// src/routes/__root.tsx
import { createRootRouteWithContext, Outlet } from "@tanstack/react-router";
import { TanStackRouterDevtools } from "@tanstack/router-devtools";
import { ReactQueryDevtools } from "@tanstack/react-query-devtools";
import type { QueryClient } from "@tanstack/react-query";
import { Sidebar } from "@/components/layout/Sidebar";
import { Header } from "@/components/layout/Header";

interface RouterContext {
  queryClient: QueryClient;
}

export const Route = createRootRouteWithContext<RouterContext>()({
  component: RootLayout,
});

function RootLayout() {
  return (
    <div className="flex h-screen bg-background">
      <Sidebar />
      <div className="flex flex-1 flex-col overflow-hidden">
        <Header />
        <main className="flex-1 overflow-auto p-6">
          <Outlet />
        </main>
      </div>
      <ReactQueryDevtools />
      <TanStackRouterDevtools />
    </div>
  );
}
```

## Query Options (for Loaders)

TanStack Router loaders work best with query options pattern:

```typescript
// src/api/queries.ts
import { queryOptions } from "@tanstack/react-query";
import { nodesApi, clustersApi, settingsApi } from "./client";

// Node queries
export const nodeQueries = {
  all: () => ["nodes"] as const,
  
  list: (filters?: { state?: string }) =>
    queryOptions({
      queryKey: [...nodeQueries.all(), "list", filters] as const,
      queryFn: () => nodesApi.listNodes(filters).then((r) => r.data),
    }),

  detail: (id: string) =>
    queryOptions({
      queryKey: [...nodeQueries.all(), "detail", id] as const,
      queryFn: () => nodesApi.getNode({ id }).then((r) => r.data),
      enabled: !!id,
    }),
};

// Cluster queries
export const clusterQueries = {
  all: () => ["clusters"] as const,
  
  list: () =>
    queryOptions({
      queryKey: [...clusterQueries.all(), "list"] as const,
      queryFn: () => clustersApi.listClusters().then((r) => r.data),
    }),

  detail: (id: string) =>
    queryOptions({
      queryKey: [...clusterQueries.all(), "detail", id] as const,
      queryFn: () => clustersApi.getCluster({ id }).then((r) => r.data),
      enabled: !!id,
    }),
};

// Settings queries
export const settingsQueries = {
  all: () => ["settings"] as const,
  
  get: () =>
    queryOptions({
      queryKey: settingsQueries.all(),
      queryFn: () => settingsApi.getSettings().then((r) => r.data),
    }),
};
```

## Routing

### Dashboard (Index Route)

```tsx
// src/routes/index.tsx
import { createFileRoute } from "@tanstack/react-router";
import { useSuspenseQuery } from "@tanstack/react-query";
import { nodeQueries, clusterQueries } from "@/api/queries";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { Server, Network, AlertCircle, CheckCircle } from "lucide-react";

export const Route = createFileRoute("/")({
  loader: ({ context: { queryClient } }) =>
    Promise.all([
      queryClient.ensureQueryData(nodeQueries.list()),
      queryClient.ensureQueryData(clusterQueries.list()),
    ]),
  component: Dashboard,
});

function Dashboard() {
  const { data: nodes } = useSuspenseQuery(nodeQueries.list());
  const { data: clusters } = useSuspenseQuery(clusterQueries.list());

  const pendingNodes = nodes?.filter((n) => n.state === "discovered").length ?? 0;
  const readyNodes = nodes?.filter((n) => n.state === "ready").length ?? 0;

  return (
    <div className="space-y-6">
      <h2 className="text-2xl font-bold">Dashboard</h2>
      <div className="grid gap-4 md:grid-cols-4">
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium">Total Nodes</CardTitle>
            <Server className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{nodes?.length ?? 0}</div>
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium">Ready</CardTitle>
            <CheckCircle className="h-4 w-4 text-green-500" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{readyNodes}</div>
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium">Pending Approval</CardTitle>
            <AlertCircle className="h-4 w-4 text-yellow-500" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{pendingNodes}</div>
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="flex flex-row items-center justify-between pb-2">
            <CardTitle className="text-sm font-medium">Clusters</CardTitle>
            <Network className="h-4 w-4 text-muted-foreground" />
          </CardHeader>
          <CardContent>
            <div className="text-2xl font-bold">{clusters?.length ?? 0}</div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
```

## Layout Components

```tsx
// src/components/layout/Sidebar.tsx
import { Link, useRouterState } from "@tanstack/react-router";
import { cn } from "@/lib/utils";
import {
  LayoutDashboard,
  Server,
  Network,
  Settings,
} from "lucide-react";

const navItems = [
  { href: "/", label: "Dashboard", icon: LayoutDashboard },
  { href: "/nodes", label: "Nodes", icon: Server },
  { href: "/clusters", label: "Clusters", icon: Network },
  { href: "/settings", label: "Settings", icon: Settings },
];

export function Sidebar() {
  const router = useRouterState();
  const pathname = router.location.pathname;

  return (
    <aside className="w-64 border-r bg-card">
      <div className="p-6">
        <h1 className="text-2xl font-bold">Foundry</h1>
        <p className="text-sm text-muted-foreground">Infrastructure Control Plane</p>
      </div>
      <nav className="space-y-1 px-3">
        {navItems.map((item) => {
          const Icon = item.icon;
          const isActive = 
            item.href === "/" 
              ? pathname === "/" 
              : pathname.startsWith(item.href);
          return (
            <Link
              key={item.href}
              to={item.href}
              className={cn(
                "flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition-colors",
                isActive
                  ? "bg-primary text-primary-foreground"
                  : "text-muted-foreground hover:bg-accent hover:text-accent-foreground"
              )}
            >
              <Icon className="h-4 w-4" />
              {item.label}
            </Link>
          );
        })}
      </nav>
    </aside>
  );
}
```

```tsx
// src/components/layout/Header.tsx
import { useRouterState } from "@tanstack/react-router";

export function Header() {
  const router = useRouterState();
  const pathname = router.location.pathname;
  
  // Derive page title from path
  const getTitle = () => {
    if (pathname === "/") return "Dashboard";
    if (pathname.startsWith("/nodes")) return "Nodes";
    if (pathname.startsWith("/clusters")) return "Clusters";
    if (pathname.startsWith("/settings")) return "Settings";
    return "Foundry";
  };

  return (
    <header className="border-b bg-card px-6 py-4">
      <h1 className="text-xl font-semibold">{getTitle()}</h1>
    </header>
  );
}
```

## Route Components

### Node List

```tsx
// src/routes/nodes/index.tsx
import { createFileRoute, Link } from "@tanstack/react-router";
import { useSuspenseQuery } from "@tanstack/react-query";
import { nodeQueries } from "@/api/queries";
import { Button } from "@/components/ui/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { NodeStateChip } from "@/components/common/NodeStateChip";

export const Route = createFileRoute("/nodes/")({
  loader: ({ context: { queryClient } }) =>
    queryClient.ensureQueryData(nodeQueries.list()),
  component: NodeList,
});

function NodeList() {
  const { data: nodes } = useSuspenseQuery(nodeQueries.list());

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h2 className="text-2xl font-bold">Nodes</h2>
      </div>

      <div className="rounded-md border">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Hostname</TableHead>
              <TableHead>IP Address</TableHead>
              <TableHead>State</TableHead>
              <TableHead>Last Seen</TableHead>
              <TableHead>Actions</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {nodes?.length === 0 ? (
              <TableRow>
                <TableCell colSpan={5} className="text-center text-muted-foreground">
                  No nodes found. Power on a server to start PXE provisioning.
                </TableCell>
              </TableRow>
            ) : (
              nodes?.map((node) => (
                <TableRow key={node.id}>
                  <TableCell className="font-medium">
                    <Link
                      to="/nodes/$nodeId"
                      params={{ nodeId: node.id }}
                      className="hover:underline"
                    >
                      {node.hostnameCurrent || node.macAddress}
                    </Link>
                  </TableCell>
                  <TableCell>{node.ipAddress || "—"}</TableCell>
                  <TableCell>
                    <NodeStateChip state={node.state} />
                  </TableCell>
                  <TableCell>
                    {node.lastSeen
                      ? new Date(node.lastSeen).toLocaleString()
                      : "Never"}
                  </TableCell>
                  <TableCell>
                    <Button variant="outline" size="sm" asChild>
                      <Link to="/nodes/$nodeId" params={{ nodeId: node.id }}>
                        View
                      </Link>
                    </Button>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>
    </div>
  );
}
```

### Node Detail

```tsx
// src/routes/nodes/$nodeId.tsx
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useSuspenseQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { nodeQueries, clusterQueries } from "@/api/queries";
import { nodesApi } from "@/api/client";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { NodeStateChip } from "@/components/common/NodeStateChip";
import { HardwareInfo } from "@/components/common/HardwareInfo";
import { useState } from "react";
import { toast } from "sonner";

export const Route = createFileRoute("/nodes/$nodeId")({
  loader: ({ context: { queryClient }, params: { nodeId } }) =>
    Promise.all([
      queryClient.ensureQueryData(nodeQueries.detail(nodeId)),
      queryClient.ensureQueryData(clusterQueries.list()),
    ]),
  component: NodeDetail,
});

function NodeDetail() {
  const { nodeId } = Route.useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();

  const { data: node } = useSuspenseQuery(nodeQueries.detail(nodeId));
  const { data: clusters } = useSuspenseQuery(clusterQueries.list());

  const [hostname, setHostname] = useState("");
  const [clusterId, setClusterId] = useState("");

  const approveNode = useMutation({
    mutationFn: (request: { hostname: string; clusterId?: string }) =>
      nodesApi.approveNode({ id: nodeId, approveNodeRequest: request }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: nodeQueries.all() });
      toast.success("Node approved and configuration started");
    },
    onError: () => toast.error("Failed to approve node"),
  });

  const deleteNode = useMutation({
    mutationFn: () => nodesApi.deleteNode({ id: nodeId }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: nodeQueries.all() });
      toast.success("Node deleted");
      navigate({ to: "/nodes" });
    },
    onError: () => toast.error("Failed to delete node"),
  });

  const canApprove = node.state === "discovered";

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold">
            {node.hostnameCurrent || node.macAddress}
          </h2>
          <p className="text-muted-foreground">{node.macAddress}</p>
        </div>
        <NodeStateChip state={node.state} />
      </div>

      <div className="grid gap-6 md:grid-cols-2">
        {/* Node Info */}
        <Card>
          <CardHeader>
            <CardTitle>Node Information</CardTitle>
          </CardHeader>
          <CardContent className="space-y-2">
            <div className="flex justify-between">
              <span className="text-muted-foreground">MAC Address</span>
              <span className="font-mono">{node.macAddress}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-muted-foreground">IP Address</span>
              <span>{node.ipAddress || "—"}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-muted-foreground">Agent Version</span>
              <span>{node.agentVersion || "—"}</span>
            </div>
            <div className="flex justify-between">
              <span className="text-muted-foreground">Last Seen</span>
              <span>
                {node.lastSeen ? new Date(node.lastSeen).toLocaleString() : "Never"}
              </span>
            </div>
          </CardContent>
        </Card>

        {/* Hardware Info */}
        <Card>
          <CardHeader>
            <CardTitle>Hardware</CardTitle>
          </CardHeader>
          <CardContent>
            {node.hardware ? (
              <HardwareInfo hardware={node.hardware} />
            ) : (
              <p className="text-muted-foreground">No hardware information available</p>
            )}
          </CardContent>
        </Card>

        {/* Approve Form */}
        {canApprove && (
          <Card className="md:col-span-2">
            <CardHeader>
              <CardTitle>Approve Node</CardTitle>
              <CardDescription>
                Configure and approve this node to join the cluster
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="grid gap-4 md:grid-cols-2">
                <div className="space-y-2">
                  <Label htmlFor="hostname">Hostname</Label>
                  <Input
                    id="hostname"
                    placeholder="node-02"
                    value={hostname}
                    onChange={(e) => setHostname(e.target.value)}
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="cluster">Cluster</Label>
                  <Select value={clusterId} onValueChange={setClusterId}>
                    <SelectTrigger>
                      <SelectValue placeholder="Select cluster" />
                    </SelectTrigger>
                    <SelectContent>
                      {clusters?.map((cluster) => (
                        <SelectItem key={cluster.id} value={cluster.id}>
                          {cluster.name}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
              </div>
              <Button
                onClick={() => approveNode.mutate({ hostname, clusterId: clusterId || undefined })}
                disabled={!hostname || approveNode.isPending}
              >
                {approveNode.isPending ? "Approving..." : "Approve & Configure"}
              </Button>
            </CardContent>
          </Card>
        )}
      </div>

      {/* Danger Zone */}
      <Card className="border-destructive">
        <CardHeader>
          <CardTitle className="text-destructive">Danger Zone</CardTitle>
        </CardHeader>
        <CardContent>
          <AlertDialog>
            <AlertDialogTrigger asChild>
              <Button variant="destructive">Delete Node</Button>
            </AlertDialogTrigger>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>Delete this node?</AlertDialogTitle>
                <AlertDialogDescription>
                  This will remove the node from Foundry's inventory.
                </AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel>Cancel</AlertDialogCancel>
                <AlertDialogAction onClick={() => deleteNode.mutate()}>
                  Delete
                </AlertDialogAction>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>
        </CardContent>
      </Card>
    </div>
  );
}
```

## Common Components

```tsx
// src/components/common/NodeStateChip.tsx
import { Badge } from "@/components/ui/badge";

const stateColors: Record<string, string> = {
  discovered: "bg-yellow-100 text-yellow-800",
  approved: "bg-blue-100 text-blue-800",
  configuring: "bg-blue-100 text-blue-800",
  joining: "bg-blue-100 text-blue-800",
  ready: "bg-green-100 text-green-800",
  imported: "bg-green-100 text-green-800",
  error: "bg-red-100 text-red-800",
};

export function NodeStateChip({ state }: { state: string }) {
  return (
    <Badge className={stateColors[state] || "bg-gray-100 text-gray-800"}>
      {state}
    </Badge>
  );
}
```

```tsx
// src/components/common/HardwareInfo.tsx
import { Cpu, HardDrive, MemoryStick, Monitor } from "lucide-react";

interface HardwareInfoProps {
  hardware: {
    cpu?: { vendor: string; model: string; cores: number };
    memory?: { totalGb: number };
    gpu?: { vendor: string; model: string };
    disks?: Array<{ name: string; type: string; sizeGb: number }>;
  };
}

export function HardwareInfo({ hardware }: HardwareInfoProps) {
  return (
    <div className="space-y-3">
      {hardware.cpu && (
        <div className="flex items-center gap-2">
          <Cpu className="h-4 w-4 text-muted-foreground" />
          <span>
            {hardware.cpu.model} ({hardware.cpu.cores} cores)
          </span>
        </div>
      )}
      {hardware.memory && (
        <div className="flex items-center gap-2">
          <MemoryStick className="h-4 w-4 text-muted-foreground" />
          <span>{hardware.memory.totalGb} GB RAM</span>
        </div>
      )}
      {hardware.gpu && (
        <div className="flex items-center gap-2">
          <Monitor className="h-4 w-4 text-muted-foreground" />
          <span>{hardware.gpu.model}</span>
        </div>
      )}
      {hardware.disks && (
        <div className="flex items-center gap-2">
          <HardDrive className="h-4 w-4 text-muted-foreground" />
          <span>
            {hardware.disks.length} disk(s) —{" "}
            {hardware.disks.reduce((sum, d) => sum + d.sizeGb, 0)} GB total
          </span>
        </div>
      )}
    </div>
  );
}
```

## API Key Authentication

Simple auth for v0.1 using localStorage:

```tsx
// src/api/client.ts
import { Configuration, NodesApi, ClustersApi, SettingsApi } from "./generated";

function createConfig() {
  const apiKey = localStorage.getItem("foundry_api_key");
  
  return new Configuration({
    basePath: "",
    headers: apiKey ? { "X-API-Key": apiKey } : {},
  });
}

export function setApiKey(key: string) {
  localStorage.setItem("foundry_api_key", key);
}

export function clearApiKey() {
  localStorage.removeItem("foundry_api_key");
}

export function hasApiKey() {
  return !!localStorage.getItem("foundry_api_key");
}

// Create API instances
const config = createConfig();
export const nodesApi = new NodesApi(config);
export const clustersApi = new ClustersApi(config);
export const settingsApi = new SettingsApi(config);
```

Login route for v0.1:

```tsx
// src/routes/login.tsx
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { setApiKey } from "@/api/client";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";

export const Route = createFileRoute("/login")({
  component: Login,
});

function Login() {
  const [key, setKey] = useState("");
  const navigate = useNavigate();

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setApiKey(key);
    navigate({ to: "/" });
  };

  return (
    <div className="flex h-screen items-center justify-center">
      <Card className="w-96">
        <CardHeader>
          <CardTitle>Foundry</CardTitle>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit} className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="apiKey">API Key</Label>
              <Input
                id="apiKey"
                type="password"
                value={key}
                onChange={(e) => setKey(e.target.value)}
                placeholder="Enter your API key"
              />
            </div>
            <Button type="submit" className="w-full">
              Login
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
```

### Protected Routes

Add a `beforeLoad` guard to the root route:

```tsx
// src/routes/__root.tsx (update beforeLoad)
import { createRootRouteWithContext, Outlet, redirect } from "@tanstack/react-router";
import { hasApiKey } from "@/api/client";
// ... other imports

export const Route = createRootRouteWithContext<RouterContext>()({
  beforeLoad: ({ location }) => {
    // Skip auth check for login page
    if (location.pathname === "/login") return;
    
    // Redirect to login if no API key
    if (!hasApiKey()) {
      throw redirect({ to: "/login" });
    }
  },
  component: RootLayout,
});
```
```

## Build and Serve

### Development

```bash
# Start dev server with HMR
bun run dev

# API proxy configured in vite.config.ts
# UI at http://localhost:5173
# API proxied to http://localhost:8080
```

### Production Build

```bash
# Build for production
bun run build

# Output in dist/
```

### Serve from Go

Embed the built UI in the Go binary:

```go
// internal/api/static.go
package api

import (
    "embed"
    "io/fs"
    "net/http"

    "github.com/labstack/echo/v4"
)

//go:embed dist/*
var staticFS embed.FS

func (r *Router) setupStaticFiles() {
    // Serve embedded static files
    distFS, _ := fs.Sub(staticFS, "dist")
    
    // Serve static assets
    r.echo.StaticFS("/assets", echo.MustSubFS(distFS, "assets"))
    
    // SPA fallback - serve index.html for all non-API routes
    r.echo.GET("/*", func(c echo.Context) error {
        // Skip API routes
        if len(c.Path()) > 4 && c.Path()[:4] == "/api" {
            return echo.ErrNotFound
        }
        
        data, _ := staticFS.ReadFile("dist/index.html")
        return c.HTMLBlob(http.StatusOK, data)
    })
}
```

## Future: OIDC Auth (v0.6)

When OIDC is added, the auth flow will change:

```tsx
// Future: src/auth/OIDCProvider.tsx
import { AuthProvider, useAuth } from "react-oidc-context";

const oidcConfig = {
  authority: "https://keycloak.homelab.local/realms/homelab",
  client_id: "foundry",
  redirect_uri: window.location.origin + "/callback",
  scope: "openid profile email",
};

export function OIDCProvider({ children }: { children: React.ReactNode }) {
  return <AuthProvider {...oidcConfig}>{children}</AuthProvider>;
}

// In API client, use OIDC token instead of API key
export function useAuthenticatedApi() {
  const auth = useAuth();
  
  const config = new Configuration({
    basePath: "",
    headers: {
      Authorization: `Bearer ${auth.user?.access_token}`,
    },
  });
  
  return {
    nodesApi: new NodesApi(config),
    clustersApi: new ClustersApi(config),
    settingsApi: new SettingsApi(config),
  };
}
```
