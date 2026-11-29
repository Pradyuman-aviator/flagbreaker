# Testing

Two layers: Go tests that run whole incidents against fakes in seconds, and end-to-end scripts that run the same incidents against a real kind cluster with real, self-hosted Flagsmith.

## Results

Recorded on **29 November 2026** on a Linux laptop (Arch, kernel 7.3.6, Docker, Go 1.26), from the `main` branch. Copied from the command output.

| Check | Command | Result |
|---|---|---|
| Unit and controller tests, race detector | `go test -race -count=1 ./...` | all packages `ok` |
| Test functions | `grep -rh '^func Test' --include='*_test.go' . \| wc -l` | 174 |
| Vet | `go vet ./...` | clean |
| Formatting | `gofmt -l .` | no files |
| Shell scripts | `shellcheck hack/*.sh hack/demo/*.sh` | clean |
| Helm chart | `helm lint charts/flagbreaker` | `1 chart(s) linted, 0 chart(s) failed` |
| End to end, all 5 scenarios | `bash hack/demo/e2e-all.sh` | `all end-to-end checks passed`, 226 s |

### Coverage (`go test -cover ./...`)

| Package | Test functions | Statements covered |
|---|---|---|
| `internal/breaker` | 44 | 95.8% |
| `internal/requests` | 17 | 97.9% |
| `internal/controller` | 77 | 83.5% |
| `internal/changes` | 6 | 83.3% |
| `internal/workload` | 8 | 79.5% |
| `internal/flagsmith` | 13 | 77.7% |
| `internal/settings` | 7 | 63.4% |
| `internal/metrics` | 0 | 0.0%: only collector declarations, with no logic to test |

`cmd/flagbreaker`, `api/v1alpha1` (generated deep-copy code) and `demo/checkout` have no tests.

### End-to-end timings, local run of 29 November 2026

| Scenario | Script | Detected after the change | Recovered |
|---|---|---|---|
| Pods crash, act mode, then restore re-trips | `e2e.sh` | 3 s | 26 s after the switch-off |
| Watch mode set in Flagsmith; a person switches off | `e2e-watch.sh` | 3 s | 26 s after the person's switch-off |
| Grafana alert through Feature Health | `e2e-alert.sh` | 5 s after Flagsmith stored the alert | 30 s after the switch-off, after the alert resolved |
| Bad remote config value | `e2e-value.sh` | 4 s | 25 s after the value was put back |
| Failing requests, every pod up | `e2e-errors.sh` | 8 s (38 of 47 requests failed, 80.9%) | 24 s after the switch-off, 2 of 118 requests failed |

A first full run on the same day failed once in `e2e-watch.sh`, straight after the restore scenario; the scenario passed on its own and the full suite then passed end to end. It is recorded here as a possible flake, not yet explained.

CI runs the same suite on every push and pull request ([`ci.yml`](.github/workflows/ci.yml)); a green CI run on 27 November took about 4 minutes for `e2e-all.sh`.

## What the tests cover

| Suite | Covers |
|---|---|
| [`breaker`](internal/breaker/decide_test.go) | Every decision rule: blame windows, the minute-before check, rollouts at the same time, acknowledgement, value changes, alerts, request thresholds, recovery holds |
| [`controller`](internal/controller/controller_test.go) | Whole incidents through `Reconcile`, against a fake Kubernetes API and a fake Flagsmith that speaks the same HTTP API: switch-off, read-back, restore, change requests (409), the namespace fence, annotations, partial failures, regressions found in review |
| [`requests`](internal/requests/requests_test.go) | Parsing Prometheus counters, histograms and summaries; turning readings into a history; refusing what it can't count; timeouts and size limits against real HTTP servers |
| [`flagsmith`](internal/flagsmith/client_test.go) | Request shapes, versioned PATCH, fallback, redirect refusal, path redaction, change-request detection |
| [`changes`](internal/changes/webhook_test.go) | Signature verification, method and body checks, value edits kept apart from switches |
| [`settings`](internal/settings/settings_test.go) | Mode resolution and `flagbreaker_policy` parsing |
| [`workload`](internal/workload/assess_test.go) | Failing pods, slow starts, evictions, CrashLoopBackOff |
| `hack/demo/e2e-*.sh` | The five stories above, on kind with Flagsmith 2.295.2 from its official chart |

## Run them

```sh
go test -race ./...
go test -cover ./...
bash hack/demo/up.sh                # first time ~8 min; 15 min here on 29 November with cold image pulls
bash hack/demo/e2e-all.sh           # about 4 minutes
```

## Not tested

- macOS and Apple Silicon end to end (Linux and Windows 11 with Git Bash only).
- Load: many guards or very large clusters.
- Flagsmith versions other than 2.295.2.
- Security scanners (`govulncheck`, `gosec`, image scan): not run; see [SECURITY.md](SECURITY.md).
