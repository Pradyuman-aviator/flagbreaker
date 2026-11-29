# Architecture

Flagbreaker is one Go binary: a Kubernetes controller built on controller-runtime, with one custom resource. The decision rules are in [docs/design.md](docs/design.md); this page is the map.

## Components

```mermaid
flowchart TB
  subgraph Binary["flagbreaker (cmd/flagbreaker)"]
    R[FlagGuard reconciler<br/>internal/controller]
    A[Annotation reconciler<br/>internal/controller/annotations.go]
    D[breaker.Decide<br/>pure function]
    W[workload.Assess<br/>pods and rollouts]
    Q[requests.Read<br/>pod metrics]
    C[changes store + webhook<br/>internal/changes]
    S[settings<br/>Flagsmith Go SDK]
    F[Flagsmith client<br/>internal/flagsmith]
    M[Prometheus metrics<br/>internal/metrics]
  end
  A -->|creates FlagGuards| R
  C --> R
  S --> R
  W --> R
  Q --> R
  R --> D
  D -->|decision| R
  R --> F
  R --> M
```

| Package | Role |
|---|---|
| [`api/v1alpha1`](api/v1alpha1/flagguard_types.go) | The `FlagGuard` types; the CRD is generated from them with controller-gen |
| [`internal/breaker`](internal/breaker/decide.go) | `Decide`: from the guard's state, the workload's state, the flag, the mode and the time, returns what to do. No I/O |
| [`internal/workload`](internal/workload/assess.go) | Counts failing pods (crashes, not ready, CrashLoopBackOff), ignoring slow starts and evictions; detects rollouts from ReplicaSets and ControllerRevisions |
| [`internal/requests`](internal/requests/requests.go) | Reads each pod's Prometheus counter, sums 5xx against the total |
| [`internal/changes`](internal/changes/webhook.go) | Receives signed `FLAG_UPDATED` webhooks and keeps the latest switch and value change per environment and feature |
| [`internal/settings`](internal/settings/settings.go) | Reads `flagbreaker_*` from Flagsmith and resolves the mode |
| [`internal/flagsmith`](internal/flagsmith/client.go) | The Admin API and Feature Health client |
| [`internal/controller`](internal/controller/flagguard_controller.go) | Glues it together: reads, calls `Decide`, acts, writes status, Events and metrics |
| [`internal/metrics`](internal/metrics/metrics.go) | Prometheus collectors |
| [`internal/dashboard`](internal/dashboard/dashboard.go) | Optional read-only web page and `/api/guards` JSON of every FlagGuard, from the controller's cache |

## One check

Each guard is checked on every pod change, every webhook, and every `--sync-period` (5 s).

```mermaid
sequenceDiagram
  participant R as Reconciler
  participant FS as Flagsmith
  participant K as Kubernetes
  participant D as breaker.Decide
  R->>FS: read flag (and settings, health events)
  R->>K: list pods, ReplicaSets
  R->>K: read pod metrics (spec.requests only)
  R->>D: state + observations + now
  D-->>R: decision: trip / switch off / put value back / restart / recover / nothing
  alt act mode and trip
    R->>FS: PATCH versioned change, then GET to confirm
    R->>FS: POST Feature Health Unhealthy
    R->>K: delete crashed pods
  end
  R->>K: update status, timeline, conditions, Events
```

## States

```mermaid
stateDiagram-v2
  [*] --> Armed
  Armed --> Tripped: pods or requests fail after a switch-on or a new value, or another provider's alert fires
  Tripped --> Recovered: all pods ready, no new crash for stableFor, requests fine, no alert firing
  Tripped --> Armed: a person turns the flag back on, or dismisses the incident in Flagsmith
  Recovered --> Armed: the flag is on again, it gets a new value, or at once after a value-only incident
```

## Data model

All state lives in the `FlagGuard`'s `status`, so the controller is stateless across restarts apart from the in-memory webhook store, which polling backs up. See [API.md](API.md#status) for the fields. The `snapshot` records exactly which segment overrides were switched off, so a restore turns back on only those that still exist.

## Trust boundaries

```mermaid
flowchart LR
  U[Namespace users] -->|FlagGuard, annotations| K[(Kubernetes API)]
  Admin[Cluster admins] -->|allowed-environments| K
  K --> FB[Flagbreaker]
  FB -->|org API key| FS[Flagsmith]
  FS -->|signed webhook| FB
  FB -->|plain HTTP, bounded| P[Guarded pods' /metrics]
```

Controls on each arrow are in [SECURITY.md](SECURITY.md#trust-boundaries-and-controls).

## Key decisions

| Decision | Why | Trade-off |
|---|---|---|
| One pure `Decide` function | Every rule can be tested without a cluster or Flagsmith; 95.8% statement coverage | The reconciler must gather everything first |
| Watch by default, most cautious mode wins | A breaker that switches the wrong flag off is an outage | Teams must opt in to act |
| Track the environment default only | It is what a switch-on changes; segment overrides are switched off with it | A segment-only rollout isn't tracked |
| Read pod metrics directly, no Prometheus | Works on any cluster, no query language to configure | Only 5xx in a Prometheus text counter counts |
| Polling plus webhooks | Webhooks give exact times; polling covers lost ones | Up to 5 s later without the webhook |
| One replica with leader election | Only one process ever changes flags | No horizontal scaling; one controller handles a cluster's guards sequentially |
| Restart crashed pods after a switch-off | The kubelet's back-off can reach five minutes | Deletes pods, which needs `delete` on pods |

## Scalability and performance

- Pods, ReplicaSets and workloads are cached cluster-wide with managed fields stripped, to keep memory down (64 Mi request, 256 Mi limit in the chart).
- Guards are checked one at a time. A guard whose pods don't answer on the metrics port can delay each check by up to 3 s; `RequestsRead` reports it.
- Measured in the full e2e run of 29 November: detection 3–8 s after the change; switch-off 0 s after detection; verified recovery 24–30 s after the switch-off with the demo's `stableFor: 20s`. These are from a kind cluster on one laptop and in CI, not from a load test. No load test has been run.
