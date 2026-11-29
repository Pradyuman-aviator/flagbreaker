# For judges: every claim, and how to check it

Flagbreaker is entered in **Toggle Wars, Track 03: Build on Open Source Flagsmith**. This page lets you check each claim the [README](README.md) makes in under a minute, either by reading the code it points to or by running one command.

## Summary

- **The problem.** Most outages come from changes ([Google SRE book](https://sre.google/sre-book/introduction/): "roughly 70% of outages are due to changes in a live system"). A feature flag flip is a change that creates no deploy, so rollout tools such as Argo Rollouts and Flagger never see it. Flagsmith's Feature Health marks a flag Unhealthy; only a Release Pipeline (closed beta) can then switch it off, and only while the flag waits in a pipeline stage.
- **The solution.** A Kubernetes operator that watches the workloads a flag affects. When one breaks right after the flag changes, it reports to Feature Health, switches the flag off (or puts a bad remote config value back), restarts the crashed pods and checks on the cluster that the workload recovered.
- **Why it's hard to do right.** Blaming the right change takes care: a workload that was already failing, a deploy at the same time, a person who already acknowledged it, the breaker's own fix, and a value change versus a switch-on all need different answers. Those rules live in one pure, tested function, [`breaker.Decide`](internal/breaker/decide.go), with 95.8% statement coverage.
- **Why it's safe to run.** It watches by default, acts only when Flagsmith or the guard says so, never gets around change requests, and is fenced per namespace by a cluster admin. See [SECURITY.md](SECURITY.md).

## Claims and evidence

| # | Claim | How it works | Code | Check it |
|---|---|---|---|---|
| 1 | It switches a flag off when the workload's pods crash after a switch-on | Pods assessed per check; `Decide` blames the change if the workload was fine in the minute before and broke within `window`; one versioned `PATCH` switches off the default and every enabled segment override | [`internal/workload/assess.go`](internal/workload/assess.go), [`internal/breaker/decide.go`](internal/breaker/decide.go), [`internal/flagsmith/client.go`](internal/flagsmith/client.go) | `bash hack/demo/e2e.sh` (or `break.sh`), and [the timeline in the README](README.md#real-incidents) |
| 2 | It puts a bad remote config value back and leaves the flag on | A value change on the environment default is tracked like a switch-on; act mode writes the previous value back in one versioned change | [`internal/breaker/decide.go`](internal/breaker/decide.go), [`internal/controller/flagguard_controller.go`](internal/controller/flagguard_controller.go) | `bash hack/demo/e2e-value.sh` |
| 3 | It catches failing requests while every pod stays up | Reads each pod's Prometheus text counter (no Prometheus server), sums 5xx against the total, compares with the minute before the change | [`internal/requests/requests.go`](internal/requests/requests.go), [`internal/controller/requests.go`](internal/controller/requests.go) | `bash hack/demo/e2e-errors.sh` |
| 4 | It acts on other Feature Health providers' alerts, such as Grafana | Polls the project's Feature Health events; an Unhealthy event for the flag that started after the switch-on trips the guard; recovery waits for it to clear | [`internal/flagsmith/client.go`](internal/flagsmith/client.go), [`internal/breaker/decide.go`](internal/breaker/decide.go) | `bash hack/demo/e2e-alert.sh` |
| 5 | Recovery is verified on the cluster, not assumed | Every pod ready with no new crash for `stableFor`, requests not failing, no alert firing; the switch-off is also read back from Flagsmith | [`internal/breaker/decide.go`](internal/breaker/decide.go) | Every `Verified recovery` line in the timelines |
| 6 | It reports to Flagsmith Feature Health, with the timeline | `POST` to the Webhook provider's signed path with text and URL blocks | [`internal/flagsmith/client.go`](internal/flagsmith/client.go) | The flag's Health tab and Unhealthy tag at http://localhost:8080 after `break.sh` |
| 7 | Its own settings are Flagsmith flags | `flagbreaker_enabled`, `flagbreaker_mode`, `flagbreaker_policy` read with the official Go SDK; the most cautious answer wins | [`internal/settings/settings.go`](internal/settings/settings.go) | `bash hack/demo/e2e-watch.sh` sets `flagbreaker_policy` to watch for one flag |
| 8 | It knows who changed the flag, and when | HMAC-SHA256-verified `FLAG_UPDATED` webhooks, compared in constant time | [`internal/changes/webhook.go`](internal/changes/webhook.go), [`webhook_test.go`](internal/changes/webhook_test.go) | `go test ./internal/changes/` |
| 9 | A person can restore the flag exactly as it was | The `flagbreaker.dev/restore` annotation turns back on the default and only the overrides Flagbreaker switched off that still exist | [`internal/controller/flagguard_controller.go`](internal/controller/flagguard_controller.go) | `bash hack/demo/e2e.sh` step 4 |
| 10 | It never gets around change requests | A 409 from Flagsmith drops the guard to watch with `BlockedByChangeRequests` | [`internal/controller/flagguard_controller.go`](internal/controller/flagguard_controller.go), [`controller_test.go`](internal/controller/controller_test.go) | `go test ./internal/controller/ -run ChangeRequests -v` |
| 11 | Self-hosted Flagsmith, set up with no clicks | Official Helm chart, then everything through the API | [`hack/demo/up.sh`](hack/demo/up.sh), [`hack/demo/bootstrap.sh`](hack/demo/bootstrap.sh) | `bash hack/demo/up.sh` |
| 12 | Easy to reuse | Multi-arch image and OCI Helm chart on GHCR, released by CI on tags | [`.github/workflows/release.yml`](.github/workflows/release.yml), [`charts/flagbreaker`](charts/flagbreaker/Chart.yaml) | `helm show chart oci://ghcr.io/pradyuman-aviator/charts/flagbreaker --version 0.2.0` |
| 13 | Tested | 174 Go test functions, race detector on; 5 end-to-end scenarios on every push | [`internal/`](internal/), [`hack/demo/e2e-*.sh`](hack/demo/e2e-all.sh), [`ci.yml`](.github/workflows/ci.yml) | `go test -race ./...`, [TESTING.md](TESTING.md) |
| 14 | Hardened | Distroless non-root image, read-only root filesystem, all capabilities dropped, credentials in a Secret, the secret webhook path redacted from errors, bounded HTTP reads | [`Dockerfile`](Dockerfile), [`deployment.yaml`](charts/flagbreaker/templates/deployment.yaml), [SECURITY.md](SECURITY.md) | `helm template charts/flagbreaker --set flagsmith.apiKey=x --set flagsmith.healthWebhookPath=/api/v1/feature-health/x` |

## A user journey to watch

1. `bash hack/demo/up.sh`, then open the Flagsmith dashboard (http://localhost:8080), the shop (http://localhost:8090) and `bash hack/demo/watch.sh`.
2. `bash hack/demo/break.sh`: `new_pricing` goes on as `admin@flagbreaker.local`. The shop stops answering.
3. Within seconds `watch.sh` shows the guard Tripped, `new_pricing` goes off in the dashboard, and the flag gets the Unhealthy tag with the timeline in its Health tab.
4. About 25 s later the shop answers again and the guard says Recovered.
5. `bash hack/demo/break.sh new_payments`: the shop shows "Payment failed" while every pod stays ready; the flag is switched off on the failed-request count alone.

## Scorecard

| Criterion | Where to look |
|---|---|
| Use of Flagsmith | [How Flagsmith is used](README.md#how-flagsmith-is-used), [INTEGRATIONS.md](INTEGRATIONS.md) |
| Impact | [The problem](README.md#the-problem), [BUSINESS.md](BUSINESS.md) |
| Creativity | [What Flagbreaker does](README.md#what-flagbreaker-does), [the comparison](README.md#why-not-argo-rollouts-flagger-or-an-alert-rule) |
| Demo video | Link added to the README when uploaded |
| Track 03: self-hosted, integrations, developer tools, easy to reuse | [For judges](README.md#for-judges) |

## What it doesn't do

So that nothing above reads as more than it is: it tracks only the environment default (not segment-only rollouts), never touches identity overrides or experiments, counts only 5xx as a failed request, and hasn't run end to end on macOS. All limits are in [docs/guide.md](docs/guide.md#limitations).
