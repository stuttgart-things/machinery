# stuttgart-things/machinery

Kubernetes resource dashboard and gRPC service for monitoring [Crossplane](https://www.crossplane.io/)-managed custom resources. Watches any CR with configurable status/info field extraction and exposes results via gRPC API and an HTMX web frontend.

## Architecture

```
Browser (HTMX) ──> HTTP :8080 ──┐
                                 ├──> Machinery Server ──> Kubernetes API ──> CRDs
Client (gRPC)  ──> gRPC :50051 ─┘        (dynamic client)
```

**Endpoints:**

| Protocol | Port | Paths |
|----------|------|-------|
| gRPC | 50051 | `ResourceService.GetResources`, `.GetResourceDetail`, `.WatchResources` |
| HTTP | 8080 | `/` (dashboard), `/resources` (table), `/detail` (detail view), `/health`, `/api/v1/resources` (JSON) |

## JSON API

`GET /api/v1/resources` returns the watched objects as JSON, for programmatic
clients such as the Backstage claim picker. Same informer cache as the
dashboard; read-only. Each item carries the fleet annotations and labels
(`stuttgart-things.com/…` only) and, under `infoFields`, the kind's
configured `infoFields` by label -- the values the detail view shows (left
out when there are none). Backstage's resize form reads a VM's current
`CPU`, `Memory` and `Disk` from there (sthings-backstage#378).

| Query | Example | Effect |
|---|---|---|
| `kind` | `ClusterStack,NativeVsphereVM` | only these kinds (default: all watched) |
| `namespace` | `default` | only these namespaces (comma-separated) |
| `annotation` | `stuttgart-things.com/source-path` | only objects carrying this annotation |
| `annotation` | `stuttgart-things.com/order-id=ord-123` | only objects whose annotation has this value |
| `labelSelector` | `stuttgart-things.com/order-id=ord-123` | Kubernetes label selector (`=`, `!=`, `in`, `!key`, …); invalid is a `400` |

```bash
curl -s 'http://localhost:8080/api/v1/resources?annotation=stuttgart-things.com/source-path'
```

```json
{"items":[{"kind":"ClusterStack","apiVersion":"config.stuttgart-things.com/v1alpha1","name":"app-dev","namespace":"default","ready":true,"creationTimestamp":"2026-09-21T10:12:03Z","annotations":{"stuttgart-things.com/management-cluster":"machinery","stuttgart-things.com/source-path":"clusters/labda/vsphere/machinery-xrs/app-dev.yaml"}}]}
```

Only annotations and labels under `stuttgart-things.com/` are returned (never
`kubectl.kubernetes.io/last-applied-configuration`). `source-path` names the
file the XR lives in, so filtering on it yields exactly the ordered top-level
XRs, without the objects their compositions create
([design](docs/design/claim-scheduler.md), phase 1). An unknown `kind` is a
`400` with `{"error": "..."}`.

## Web Frontend

HTMX-based dashboard at `http://localhost:8080`:

- Auto-refreshing resource table (5s interval, stale-response guarded)
- Multi-select filters by resource kind and namespace
- Clickable rows for detail view with info fields
- Ready/Not Ready status badges
- Build info footer (version, commit, date)
- Dark theme

### Behind sthings-portal (`BASE_PATH`)

Set `BASE_PATH=/machinery` (KCL: `config.basePath`) to serve the dashboard
under that prefix, e.g. behind
[sthings-portal](https://github.com/stuttgart-things/homerun2-portal/issues/23).
The portal forwards the path unchanged (`/machinery/resources` reaches
machinery as `/machinery/resources`), so machinery answers under the prefix
and puts it on every URL it hands to the browser.

| Path | Without `BASE_PATH` | With `BASE_PATH=/machinery` |
|---|---|---|
| dashboard, `/resources`, `/detail` | `/…` | `/machinery/…` only |
| `/health` | `/health` | `/health` and `/machinery/health` |
| `/api/v1/resources` | `/api/v1/resources` | both — in-cluster clients keep the root URL |

The value must be empty or `/segment[/segment…]`; anything else fails
startup.

Inside the portal's frame the dashboard drops its title and footer and shows
one compact line (the portal names the service), with the refresh controls
on the right. A request through the portal (`X-Forwarded-Prefix`) links the
portal's design tokens (`/static/homerun2-tokens.css`), which the colours are
built on; opened on its own the page looks as before.

## gRPC API

```protobuf
service ResourceService {
  rpc GetResources(ResourceRequest) returns (ResourceListResponse);
  rpc GetResourceDetail(ResourceDetailRequest) returns (ResourceStatus);
  rpc WatchResources(ResourceRequest) returns (stream ResourceEvent);
}

message ResourceRequest {
  int32 count = 1;    // -1 for all, max 1000
  string kind = 2;    // e.g. "VsphereVM", comma-separated, or "*" for all
  string label_selector = 3; // e.g. "stuttgart-things.com/order-id=ord-123"; empty = all
}

message ResourceDetailRequest {
  string kind = 1;
  string name = 2;
  string namespace = 3;
}

message ResourceStatus {
  string name = 1;
  string kind = 2;
  bool ready = 3;
  string status_message = 4;
  string connection_details = 5;
  string namespace = 6;
  map<string, string> info_fields = 7;
  repeated Condition conditions = 8;  // status.conditions, original order
  int64 generation = 9;               // metadata.generation
  int64 observed_generation = 10;     // status.observedGeneration, 0 if absent
  string creation_timestamp = 11;     // metadata.creationTimestamp, RFC 3339
  map<string, string> annotations = 12; // only stuttgart-things.com/* keys
  map<string, string> labels = 13;      // only stuttgart-things.com/* keys
}

message Condition {
  string type = 1;
  string status = 2;                  // "True" | "False" | "Unknown"
  string reason = 3;
  string message = 4;                 // capped at 1 KiB, truncation ends in "…"
  string last_transition_time = 5;    // RFC 3339, empty if unset
}

enum EventType { ADDED = 0; MODIFIED = 1; DELETED = 2; }

message ResourceEvent {
  EventType type = 1;          // ADDED on subscribe (cache replay), then live
  ResourceStatus resource = 2;
}
```

`GetResources` / `GetResourceDetail` answer from a shared informer cache — one watch per configured kind, no per-request API-server calls. `WatchResources` is a server stream: the current state replays as `ADDED` events on subscribe, then live `ADDED` / `MODIFIED` / `DELETED` deltas follow.

`label_selector` (Kubernetes selector syntax) filters `GetResources` and `WatchResources`; a malformed one is `InvalidArgument`. The watch treats the selector like a Kubernetes watch does: an object whose labels change into it arrives as `ADDED`, one that changes out of it as `DELETED` (carrying its last matching state, so its labels still show the selection it left), a change while matching as `MODIFIED`. For example, all objects of one order:

```bash
machinery-client watch --kind='*' --selector=stuttgart-things.com/order-id=ord-123
```

All three RPCs carry the same `ResourceStatus` projection:

- **`ready` / `status_message`** are the condensed view: `Ready` / `Not Ready` from the `type: Ready` condition, or — for Gateway API kinds — the aggregation over `status.parents[*].conditions` (see [`examples/configs/README.md`](examples/configs/README.md#readiness)). A kind without a `Ready` condition always reports `ready=false`; check `conditions` to tell that apart from "not ready".
- **`conditions`** is `status.conditions` verbatim and in order (`type`, `status`, `reason`, `message`, `last_transition_time`), so clients can read e.g. Crossplane's `Synced` or the reason a resource is stuck, and detect hangs from `last_transition_time`. Messages are capped at 1 KiB. Gateway API per-parent conditions are not copied here; for those kinds `conditions` is empty unless the object also has a top-level `status.conditions`. Malformed entries are skipped.
- **`generation` / `observed_generation`** let a client see whether the controller has caught up with the latest spec (`observed_generation` is 0 when the resource does not publish it).
- **`creation_timestamp`** is RFC 3339 (UTC).

Fields 8–11 were added without renumbering 1–7; older clients simply ignore them.

## CLI client

[`machinery-client`](cmd/machinery-client/README.md) is the gRPC client for the service. Pre-built binaries for linux/darwin/windows (amd64/arm64) are attached to every [release](https://github.com/stuttgart-things/machinery/releases); or build from source with `go build -o machinery-client ./cmd/machinery-client`.

```bash
machinery-client list  --kind='*'                       # GetResources
machinery-client get   --kind=VsphereVM --name=demo-vm  # GetResourceDetail
machinery-client watch --kind='*'                       # WatchResources (live stream)
machinery-client health                                 # gRPC health probe
machinery-client version
```

Connection flags — `--server`, `--insecure`, `--ca-cert`, `--tls-skip-verify`, `--token`, `--token-file`, `--timeout`, `--json` — and their `MACHINERY_*` env-var equivalents are accepted on every subcommand. See [`cmd/machinery-client/README.md`](cmd/machinery-client/README.md) for the full reference, TLS/auth setup, and the `grpcurl` no-code path.

## Configuration

Resource types are configurable via JSON. Set `MACHINERY_CONFIG` to load a custom config file. Drop-in examples for common watch sets (VsphereVM, platform XRs, AnsibleRun, …) live in [`examples/configs/`](examples/configs/).

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `KUBECONFIG` | Path to kubeconfig file | in-cluster config |
| `MACHINERY_CONFIG` | Path to JSON config file | built-in defaults |
| `MACHINERY_AUTH_TOKEN` | Bearer token for the gRPC `auth` gate (see below); also picked up by `client/client.go` | unset |

### gRPC auth (opt-in)

The gRPC `ResourceService` runs anonymous by default — appropriate for in-cluster usage where access is gated at the network/Gateway layer. To require a bearer token on every network-side RPC, set:

```json
{
  "auth": {
    "enabled": true,
    "tokenFile": "/etc/machinery/auth-token"
  }
}
```

Token resolution order: `auth.token` (inline) → `auth.tokenFile` → `$auth.tokenEnvVar` → `$MACHINERY_AUTH_TOKEN`. Startup fails fast if `enabled: true` but no token resolves. `/grpc.health.v1.Health/*` stays anonymous so liveness/readiness probes keep working. In-process calls from the HTMX frontend (`web.go`) bypass the interceptor by construction. Pair this with the GRPCRoute (see [`kcl/README.md`](kcl/README.md)) when exposing the service beyond the pod network.

Caller side:

```bash
grpcurl -H 'authorization: Bearer <token>' \
  -authority machinery-grpc.example.com \
  machinery-grpc.example.com:443 resourceservice.ResourceService/GetResources
```

or via `client/client.go`: `MACHINERY_AUTH_TOKEN=<token> go run client/client.go`.

### Config File

Each resource kind supports:

- **`group`/`version`/`resource`** — GVR for the Kubernetes custom resource
- **`connectionField`** — dot-separated path to extract a primary connection value (e.g., `status.share.ip`)
- **`statusFields`** — dot-separated paths displayed as status indicators
- **`infoFields`** — labeled fields for the detail view, each with a `label` and `path`

Field extraction supports string, bool, and int64 scalars, plus slices: `[]string` joins comma-separated, `[]map` collapses to `namespace/name` pairs (useful for Gateway API's `spec.hostnames` and `spec.parentRefs`). For Gateway API kinds, readiness falls back from `status.conditions` to `status.parents[*].conditions[*]` automatically.

See [`examples/configs/`](examples/configs/) for drop-in JSON files, including a Gateway API example.

```json
{
  "port": 50051,
  "httpPort": 8080,
  "resources": {
    "VsphereVM": {
      "group": "resources.stuttgart-things.com",
      "version": "v1alpha1",
      "resource": "vspherevms",
      "connectionField": "status.share.ip",
      "statusFields": ["status.share.ip"],
      "infoFields": [
        {"label": "Datacenter", "path": "spec.vm.datacenter"},
        {"label": "Template", "path": "spec.vm.template"},
        {"label": "Network", "path": "spec.vm.network"}
      ]
    }
  }
}
```

## Deployment

### KCL Manifests

Machinery uses [KCL](https://www.kcl-lang.io/) for Kubernetes manifests (no Helm). The KCL manifests are also the source for OCI kustomize artifacts pushed by the CI release workflow to `ghcr.io/stuttgart-things/machinery-kustomize`.

```bash
# Render manifests
kcl run kcl/main.k -Y tests/kcl-deploy-profile.yaml

# Apply directly
kcl run kcl/main.k -Y tests/kcl-deploy-profile.yaml | kubectl apply -f -
```

Features: gRPC/HTTP health probes, hardened security context (non-root, read-only rootfs, drop all capabilities), pod anti-affinity, optional kubeconfig secret mount, Gateway API HTTPRoute and GRPCRoute (opt-in, see [`kcl/README.md`](kcl/README.md) for the gRPC-via-gateway profile).

See [`kcl/README.md`](kcl/README.md) for all configuration options and manifest structure.

### Flux CD

Machinery can be deployed via [Flux CD](https://fluxcd.io/) using OCI-based Kustomizations.

| Resource | Description |
|----------|-------------|
| [Flux app manifests](https://github.com/stuttgart-things/flux/tree/main/apps/machinery) | Upstream Flux Kustomization, OCIRepository, HTTPRoute, and Namespace |
| [Cluster config example](https://github.com/stuttgart-things/stuttgart-things/blob/main/clusters/labul/vsphere/cd-mgmt-1/apps/machinery.yaml) | Per-cluster Flux Kustomization with `postBuild` variable substitution and config injection patches |

The upstream app manifests define the base deployment, while per-cluster configs customize version, hostname, gateway, and resource configuration via `postBuild.substitute` and strategic merge patches.

### PR preview environments

Labelling a pull request with `preview` triggers `push-kustomize-pr.yaml` to publish `pr-<n>-<sha>`-tagged image and kustomize artifacts. An Argo `ApplicationSet` ([`stuttgart-things/argocd@platforms/machinery-pr-preview`](https://github.com/stuttgart-things/argocd/tree/main/platforms/machinery-pr-preview)) then deploys them onto opt-in clusters and posts the preview URL back on the PR. Closing the PR tears the environment down and `cleanup-pr-artifacts.yaml` removes the OCI tags.

### Container Image

Built with [ko](https://ko.build/) on `cgr.dev/chainguard/static:latest` (distroless). Version, commit, and date are injected via ldflags at build time.

```
ghcr.io/stuttgart-things/machinery:<tag>
```

## Development

### Prerequisites

- Go 1.27+
- [Task](https://taskfile.dev/) (optional, for task runner)
- [KCL](https://www.kcl-lang.io/) (for rendering deployment manifests)
- [protoc](https://grpc.io/docs/protoc-installation/) + Go plugins (for proto generation)

### Run Locally

```bash
# Server
export KUBECONFIG=~/.kube/config
go run main.go

# Client — the machinery-client CLI (see "CLI client" above)
go run ./cmd/machinery-client list  --kind='*'
go run ./cmd/machinery-client watch --kind='*'
```

`client/client.go` is a separate single-file smoke-test client driven by the
environment variables below; `task client` runs it.

### `client/client.go` environment variables

| Variable | Description | Default |
|----------|-------------|---------|
| `CLUSTERBOOK_SERVER` | Server address (host:port) | required |
| `SECURE_CONNECTION` | Enable TLS (`true`/`false`) | `false` |
| `TLS_CA_CERT` | Path to CA certificate | system CA pool |
| `TLS_SKIP_VERIFY` | Skip cert verification (dev only) | `false` |

### Tests

```bash
go test -v -race ./...
```

### Proto Generation

```bash
task proto
```

### Task Runner

```bash
task --list   # list available tasks
task server   # run server
task client   # run client
```

## Links

| Resource | URL |
|----------|-----|
| Documentation (GitHub Pages) | <https://stuttgart-things.github.io/machinery> |
| Container Image | `ghcr.io/stuttgart-things/machinery` |
| OCI Kustomize Artifacts | `ghcr.io/stuttgart-things/machinery-kustomize` |
| Changelog | [CHANGELOG.md](CHANGELOG.md) |

## License

Apache-2.0
