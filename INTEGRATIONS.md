# Integrations

Every external system Flagbreaker talks to, what for, how it authenticates and what happens when it fails. All of them are live in the demo; none is mocked.

**Not applicable:** this project has no blockchain, NEAR, smart-contract, wallet or payment integration, and no hackathon sponsor SDK other than Flagsmith.

## Flagsmith (open source, self-hosted)

Version used in the demo and CI: **Flagsmith 2.295.2**, Helm chart 0.85.0 ([`hack/demo/flagsmith-values.yaml`](hack/demo/flagsmith-values.yaml)). Client: [`internal/flagsmith/client.go`](internal/flagsmith/client.go).

| Call | Endpoint | Auth | Purpose |
|---|---|---|---|
| Look up environment | `GET /api/v1/environments/{key}/` | `Authorization: Api-Key <org key>` | Name, ID and project of the guarded environment |
| Find feature | `GET /api/v1/projects/{id}/features/?search={name}` | org key | Feature ID from its name |
| Read flag | `GET /api/__future__/environments/{key}/features/{id}/` | org key | Default state, value, segment overrides |
| Switch off / restore / set value | `PATCH /api/__future__/environments/{key}/features/{id}/` | org key | One versioned change for the default and the overrides; read back afterwards |
| Report health | `POST /api/v1/feature-health/<secret path>` | the secret path itself | Unhealthy / Healthy with text and URL blocks |
| Read health events | `GET /api/v1/projects/{id}/feature-health/events/` | org key | Other providers' alerts and a person's Dismiss |
| Receive changes | `POST /webhooks/flagsmith` on Flagbreaker | HMAC-SHA256 in `X-Flagsmith-Signature` | Exact time and author of `FLAG_UPDATED` |
| Own settings | Flagsmith Go SDK `github.com/Flagsmith/flagsmith-go-client/v5` v5.7.0 | client-side environment key | `flagbreaker_enabled`, `flagbreaker_mode`, `flagbreaker_policy` |

**Failure behaviour**

| Failure | What Flagbreaker does |
|---|---|
| Flagsmith unreachable or 5xx | The check fails, `flagbreaker_check_errors_total` goes up, `Ready` turns false, the incident state is kept and retried on the next check |
| Settings can't be read | Falls back to watch, which never changes a flag |
| 409 from a PATCH (change requests required) | Drops to watch with `BlockedByChangeRequests`; reports and leaves the flag to a person |
| Versioned PATCH refused | Falls back to one change per override |
| Webhook missing or late | Polling every `--sync-period` (5 s) finds the change; the time is then the poll time, marked as unknown when it can't be placed |
| Redirect on a PATCH or POST | Returned as an error instead of followed, because Go would turn it into a GET and a switch-off would quietly do nothing |

**Stability note:** Feature Health is a beta in Flagsmith and `/api/__future__` is marked experimental. The demo pins 2.295.2; other versions are untested.

## Kubernetes

Through controller-runtime with the chart's ClusterRole ([`rbac.yaml`](charts/flagbreaker/templates/rbac.yaml)).

| Resource | Verbs | Purpose |
|---|---|---|
| Pods | get, list, watch, delete | Assess health; restart crashed pods after a switch-off |
| Deployments, StatefulSets, DaemonSets, ReplicaSets, ControllerRevisions | get, list, watch | Tell a flag change from a rollout; read annotations |
| Namespaces | get, list, watch | The `allowed-environments` fence |
| FlagGuards, FlagGuards/status | full | The custom resource |
| Leases | full | Leader election |
| Events | create, patch | Incident Events on the guard and workload |

## Workload metrics (optional)

With `spec.requests`, Flagbreaker reads `http://<pod IP>:<port><path>` on each running pod of the guarded workload: Prometheus text format, no Prometheus server needed. Timeouts 2 s per pod and 3 s per read, body cap 8 MiB. When pods don't answer, `RequestsRead` says why and the guard keeps watching the pods. With default-deny NetworkPolicies, allow ingress from Flagbreaker to that port.

## Grafana / Prometheus Alertmanager (through Flagsmith)

Not called directly. A Grafana or Alertmanager alert labelled `flagsmith_feature=<flag>` goes to Flagsmith's Grafana Feature Health provider ([Flagsmith docs](https://docs.flagsmith.com/third-party-integrations/observability-and-monitoring/grafana)); Flagbreaker reads the resulting event. In the demo, `hack/demo/alert.sh` posts an Alertmanager-format alert, since there is no Prometheus.

## GitHub Actions and GHCR

[`ci.yml`](.github/workflows/ci.yml) runs tests and the kind e2e on every push. [`release.yml`](.github/workflows/release.yml) runs on `v*` tags and pushes `ghcr.io/<owner>/flagbreaker` (amd64, arm64), `ghcr.io/<owner>/checkout-demo` and the OCI chart, with the workflow's `GITHUB_TOKEN`.

## Cloudflare Workers (project site only)

The landing page in [`site/`](site/) is static and served from Cloudflare Workers static assets ([`site/wrangler.jsonc`](site/wrangler.jsonc)). It has no backend and holds no secrets. It is not part of the product. See [DEPLOYMENT.md](DEPLOYMENT.md#project-site).
