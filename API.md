# API reference

Flagbreaker's interfaces: the `FlagGuard` custom resource, the annotations, the webhook endpoint, the metrics and the controller's flags. The Go types are the source of truth: [`api/v1alpha1/flagguard_types.go`](api/v1alpha1/flagguard_types.go); the generated CRD is [`charts/flagbreaker/crds/flagbreaker.dev_flagguards.yaml`](charts/flagbreaker/crds/flagbreaker.dev_flagguards.yaml).

## FlagGuard (`flagbreaker.dev/v1alpha1`)

```yaml
apiVersion: flagbreaker.dev/v1alpha1
kind: FlagGuard
metadata:
  name: checkout-new-pricing
  namespace: shop
spec:
  flag: new_pricing
  environmentKey: <client-side key>
  workload: { kind: Deployment, name: checkout }
  mode: act
  window: 10m
  stableFor: 30s
  requests:            # optional: also trip on failing requests
    port: 8080
```

### spec

| Field | Type | Default | Meaning |
|---|---|---|---|
| `flag` | string, required | | Name of the Flagsmith feature the workload depends on |
| `environmentKey` | string, required | | Client-side key of the environment the workload reads flags from |
| `workload.kind` | `Deployment`, `StatefulSet`, `DaemonSet` | `Deployment` | The workload, in the guard's namespace |
| `workload.name` | string, required | | |
| `mode` | `watch` or `act` | none | This guard's say in the mode; `flagbreaker_policy` and `flagbreaker_mode` also have one, and the most cautious wins |
| `window` | duration | `10m` | How long after a change a breakage is blamed on it |
| `failingPods` | int ≥ 1 | `1` | Failing pods needed to trip |
| `stableFor` | duration | `30s` | How long every pod must stay ready, with no new crash, to count as recovered |
| `restartCrashingPods` | bool | `true` | Delete pods that crashed after the change once the flag is off, so they restart without the kubelet's back-off |
| `followHealthEvents` | bool | `true` | Trip on other Feature Health providers' Unhealthy events for this flag, and wait for them to clear |
| `links` | list of `{title, url}`, max 5 | | Added to every Feature Health event |
| `requests.port` | 1–65535, required if `requests` is set | | Port each pod serves its metrics on |
| `requests.path` | string starting with `/` | `/metrics` | |
| `requests.metric` | Prometheus metric name | `http_requests_total` | A counter, or a histogram's or summary's `_count` |
| `requests.statusLabel` | label name | `code` | Label holding the HTTP status; values starting with 5 count as failed |
| `requests.maxErrorPercent` | 1–100 | `5` | More failures than this is failing; `flagbreaker_policy` can override per flag |
| `requests.minRequests` | int ≥ 1 | `20` | Requests needed before and after a change to blame failures on it |

### status

| Field | Meaning |
|---|---|
| `phase` | `Armed`, `Tripped` or `Recovered` |
| `mode`, `modeReason` | The mode in force and which setting decided it |
| `environment`, `environmentID`, `projectID`, `featureID` | Resolved from Flagsmith |
| `flagEnabled`, `flagValue` | What Flagsmith serves now |
| `lastFlagChange`, `trigger` | The latest change, and the one that tripped the guard (time, who, on/value, previous value) |
| `alert` | The other provider's Feature Health event that tripped it |
| `requests` | The last request reading: pods read, total, failed, error rate |
| `trippedAt`, `flagDisabledAt`, `flagDisabledBy`, `healthySince`, `recoveredAt` | Incident times |
| `snapshot` | What was switched off (default, segment overrides), used by restore |
| `timeline` | Every step of the incident, newest last |
| `conditions` | `Ready`, `SettingsValid`, `BlockedByChangeRequests`, `RequestsRead` |

`kubectl get flagguards -A` prints flag, on/off, environment, workload, mode, phase and errors.

## Annotations

On a Deployment, StatefulSet or DaemonSet (Flagbreaker creates one `FlagGuard` per flag, owned by the workload):

| Annotation | Meaning |
|---|---|
| `flagbreaker.dev/flags` | Comma-separated flag names. Required |
| `flagbreaker.dev/environment-key` | Environment key; defaults to `--default-environment-key` |
| `flagbreaker.dev/mode` | `watch` or `act` |
| `flagbreaker.dev/stable-for` | Duration, as `spec.stableFor` |
| `flagbreaker.dev/runbook-url` | Added as a link to every Feature Health event |
| `flagbreaker.dev/requests-port` | Turns on request checking (`spec.requests.port`) |
| `flagbreaker.dev/requests-path`, `requests-metric`, `requests-status-label` | As the `spec.requests` fields |

On a Namespace (cluster admins only):

| Annotation | Meaning |
|---|---|
| `flagbreaker.dev/allowed-environments` | Client-side environment keys, comma separated, or `*`, that guards in this namespace may act on |

On a FlagGuard:

| Annotation | Meaning |
|---|---|
| `flagbreaker.dev/restore` | Any new value (e.g. `$(date +%s)`) asks Flagbreaker to turn the flag back on as it was before the incident |

Flagbreaker sets `flagbreaker.dev/generated` on guards it creates from annotations, and the finalizer `flagbreaker.dev/clear-feature-health` so that deleting a guard mid-incident clears its Feature Health.

## Settings in Flagsmith

Read with the Flagsmith Go SDK from the environment given by `--settings-environment-key`:

| Flag | Type | Meaning |
|---|---|---|
| `flagbreaker_enabled` | on/off | Off pauses every guard |
| `flagbreaker_mode` | value `watch` or `act` | Global say in the mode |
| `flagbreaker_policy` | JSON value | Per flag: a mode (`watch`, `act`, or `off` to pause Flagbreaker for that flag) and, for guards that read requests, `maxErrorPercent`: `{"new_pricing": {"mode": "watch"}, "new_payments": {"mode": "act", "maxErrorPercent": 2}}` |

## Webhook endpoint

`POST /webhooks/flagsmith` on `--webhook-bind-address` (`:8082`). Point a Flagsmith environment webhook at it with a secret.

| Response | When |
|---|---|
| `204` | Accepted, or ignored because it isn't a change to the environment default |
| `400` | Body unreadable or not JSON |
| `401` | `X-Flagsmith-Signature` missing or not the HMAC-SHA256 of the body |
| `405` | Not POST |

Bodies are read up to 1 MiB. Without `FLAGSMITH_WEBHOOK_SECRET` the receiver doesn't start; changes are still found by polling.

## Dashboard

Off unless `--dashboard-bind-address` is set (chart: `dashboard.enabled`, `dashboard.port` 8083). GET only; other methods get `405`. No authentication: reach it through `kubectl port-forward`.

| Path | Returns |
|---|---|
| `GET /` | The page, with a Content-Security-Policy that allows only same-origin requests and Google Fonts |
| `GET /api/guards` | JSON array, sorted by namespace and name: `namespace`, `name`, `flag`, `workload`, `requests` (whether `spec.requests` is set) and the whole `status`. `spec.environmentKey` is left out. `500` if FlagGuards can't be listed |

## Metrics

Served on `--metrics-bind-address` (`:8080`) at `/metrics`.

| Metric | Type | Labels |
|---|---|---|
| `flagbreaker_trips_total` | counter | namespace, guard, flag, environment, mode, cause |
| `flagbreaker_switch_offs_total` | counter | namespace, guard, flag, environment, by |
| `flagbreaker_value_reverts_total` | counter | namespace, guard, flag, environment, by |
| `flagbreaker_recoveries_total` | counter | namespace, guard, flag, environment |
| `flagbreaker_restores_total` | counter | namespace, guard, flag, environment |
| `flagbreaker_check_errors_total` | counter | namespace, guard |
| `flagbreaker_detection_seconds` | histogram | flag, environment |
| `flagbreaker_switch_off_seconds` | histogram | flag, environment |
| `flagbreaker_recovery_seconds` | histogram | flag, environment |
| `flagbreaker_guard_phase` | gauge, 1 for the current phase | namespace, guard, flag, phase |

Health probes: `/healthz` and `/readyz` on `--health-probe-bind-address` (`:8081`).

## Controller flags and environment

| Flag | Default | |
|---|---|---|
| `--flagsmith-url` | `$FLAGSMITH_URL` or `http://flagsmith-api.flagsmith:8000` | Without `/api/v1` |
| `--settings-environment-key` | `$FLAGSMITH_SETTINGS_ENVIRONMENT_KEY` | Where the `flagbreaker_*` flags live |
| `--default-environment-key` | `$FLAGSMITH_DEFAULT_ENVIRONMENT_KEY` | For annotated workloads without one |
| `--workload-link-template` | empty | Go template with `.Namespace`, `.Kind`, `.Name`, `.Guard` |
| `--annotations` | `true` | Create guards from workload annotations |
| `--require-namespace-opt-in` | `true` | The namespace fence |
| `--sync-period` | `5s` | How often each guard is checked |
| `--webhook-bind-address` | `:8082` | |
| `--dashboard-bind-address` | empty | The read-only dashboard, such as `:8083`; empty turns it off |
| `--metrics-bind-address` | `:8080` | |
| `--health-probe-bind-address` | `:8081` | |
| `--leader-elect` | `true` | |

| Variable | Meaning |
|---|---|
| `FLAGSMITH_API_KEY` | Organisation API key. Required: the controller exits without it |
| `FLAGSMITH_HEALTH_WEBHOOK_PATH` | Feature Health Webhook provider path, `/api/v1/feature-health/...`. Required |
| `FLAGSMITH_WEBHOOK_SECRET` | Environment webhook secret. Optional |

The chart sets all three from a Secret.
