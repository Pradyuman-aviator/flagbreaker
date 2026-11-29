# Security

Flagbreaker holds a Flagsmith organisation API key and can switch flags off in production, so it is a privileged component. This page describes what it trusts, what protects each boundary, how it was reviewed and what risk remains.

**Flagbreaker has not had a professional security audit.** The review below was done by the authors, with the tools listed. Nothing here claims the project is free of vulnerabilities.

## Reporting a vulnerability

Please don't open a public issue. Use GitHub's private vulnerability reporting on this repository (Security tab, "Report a vulnerability"), with the version, the steps and the impact. We aim to answer within 7 days.

## Assets

| Asset | Where it lives | Why it matters |
|---|---|---|
| Flagsmith organisation API key | Kubernetes Secret, read through `secretKeyRef` | Can change any flag in the organisation |
| Feature Health webhook path | Same Secret | Anyone holding it can mark flags Unhealthy or Healthy |
| Environment webhook secret | Same Secret | Lets a caller forge `FLAG_UPDATED` events |
| The flags themselves | Flagsmith | Switching the wrong flag off is an outage of its own |

## Trust boundaries and controls

| Boundary | Threat | Control | Code |
|---|---|---|---|
| Namespace users → Flagbreaker | Someone who can create a `FlagGuard` or annotate a Deployment in any namespace makes Flagbreaker switch off a flag they don't own | `--require-namespace-opt-in` (on by default): a guard acts only on environments its namespace lists in `flagbreaker.dev/allowed-environments`, which only cluster admins can set | [`flagguard_controller.go`](internal/controller/flagguard_controller.go), chart `security.requireNamespaceOptIn` |
| Flagbreaker → Flagsmith approvals | The breaker gets around four-eyes rules | Environments that require change requests answer 409; Flagbreaker drops to watch and sets `BlockedByChangeRequests` | [`controller_test.go`](internal/controller/controller_test.go) `TestChangeRequestsKeepFlagbreakerToWatching` |
| Anything → act mode | A misconfiguration starts switching flags off | Watch is the default. It acts only when something says `act` and nothing says `watch`; when Flagsmith's settings can't be read, it watches. `flagbreaker_enabled` off pauses it | [`settings.go`](internal/settings/settings.go) |
| Network → webhook receiver (`:8082/webhooks/flagsmith`) | Forged or oversized `FLAG_UPDATED` events | POST only; body capped at 1 MiB; HMAC-SHA256 of the body checked against `X-Flagsmith-Signature` with `hmac.Equal` (constant time); without a secret the receiver doesn't start | [`webhook.go`](internal/changes/webhook.go), [`webhook_test.go`](internal/changes/webhook_test.go) |
| Flagbreaker → pods' metrics ports | A hostile or broken pod stalls the controller or exhausts its memory | Only pods of the guarded workload are read; 2 s per-pod and 3 s overall timeouts; body capped at 8 MiB and lines at 1 MiB | [`requests.go`](internal/requests/requests.go) |
| Network → dashboard (`:8083`, off by default) | Anyone who reaches the port reads every guard's flag, workload, status and timeline (who changed which flag) | Off unless `dashboard.enabled`; GET only; reads the controller's cache and changes nothing; `spec.environmentKey` is left out; strict CSP, `nosniff`, `frame-ancestors 'none'`. No authentication, so expose it only through `kubectl port-forward`, never a Service or Ingress | [`dashboard.go`](internal/dashboard/dashboard.go), [`dashboard_test.go`](internal/dashboard/dashboard_test.go) |
| Flagsmith → Flagbreaker | Huge responses | Responses capped at 32 MiB | [`client.go`](internal/flagsmith/client.go) |
| Logs and status | Secrets leak into logs, Events or `status` | The API key is sent only as the `Authorization` header; the Feature Health path is replaced by `/api/v1/feature-health/<redacted>` in every error | [`client.go`](internal/flagsmith/client.go) `redact` |
| Container | Escape or tampering | Distroless static image, user 65532, `runAsNonRoot`, `readOnlyRootFilesystem`, `allowPrivilegeEscalation: false`, all capabilities dropped, seccomp `RuntimeDefault`, `-trimpath` build | [`Dockerfile`](Dockerfile), [`deployment.yaml`](charts/flagbreaker/templates/deployment.yaml) |
| Kubernetes API | Over-broad permissions | ClusterRole limited to: read pods, namespaces, workloads, ReplicaSets and ControllerRevisions; delete pods (to restart crashed ones); manage FlagGuards and their status; leases for leader election; create Events. No Secrets access beyond its own pod's env | [`rbac.yaml`](charts/flagbreaker/templates/rbac.yaml) |
| Two replicas | Both act at once | Leader election on by default; one replica changes flags | `--leader-elect` in [`main.go`](cmd/flagbreaker/main.go) |

## Review method

Done on 29 November 2026 against the code on `main`.

| Check | Tool | Result |
|---|---|---|
| Static analysis | `go vet ./...` | clean |
| Race conditions | `go test -race -count=1 ./...` | all packages pass |
| Formatting | `gofmt -l .` | clean |
| Shell scripts | `shellcheck hack/*.sh hack/demo/*.sh` | clean |
| Chart | `helm lint charts/flagbreaker` | 1 chart linted, 0 failed |
| Secrets in git | `git ls-files` checked for `.env`, keys and kubeconfigs; `.demo/` (holds the local demo's generated passwords and keys) is git-ignored | none committed |
| Manual review | The boundaries in the table above, read in the code | the controls listed are present |

**Not run:** `govulncheck`, `gosec` and `trivy` are not installed on the review machine and were not run. Running them is the first item under remaining work.

## Findings

No exploitable issue was found in this review. Points worth knowing:

1. **The demo uses demo-grade credentials.** `hack/demo/up.sh` generates an admin password and keys into `.demo/`, which is git-ignored. The demo cluster is local and kind binds its ports to 127.0.0.1 only ([`up.sh`](hack/demo/up.sh)); don't expose it.
2. **Metrics are read over plain HTTP** from each pod, inside the cluster, because that is how Prometheus text endpoints are usually served. A pod can lie about its own counter; the worst it can do is make its own guard trip or not trip.
3. **The Flagsmith API URL is trusted.** Use an in-cluster URL or HTTPS.

## Remaining risks

- One organisation API key can change any flag in the organisation; Flagsmith doesn't offer a narrower key for this. The namespace fence limits who can steer it, not what the key can do.
- An outage outside the workload that starts within a change's `window` can be blamed on the change. Watch mode and the minute-before check limit this.
- The dashboard has no authentication. With `dashboard.enabled`, anyone who can reach the pod's port 8083 sees every guard's timeline.
- `govulncheck`, `gosec` and an image scan have not been run (see above).

## Recommended next steps

1. Run `govulncheck ./...`, `gosec ./...` and `trivy image ghcr.io/pradyuman-aviator/flagbreaker:0.2.0`, and add them to CI.
2. Sign release images (cosign) and publish an SBOM.
3. A NetworkPolicy template in the chart limiting Flagbreaker's egress to Flagsmith, the API server and guarded pods' metrics ports.
