<div align="center">

<img src="docs/img/logo.svg" width="72" alt="Flagbreaker logo">

# Flagbreaker

**A circuit breaker for Flagsmith flags on Kubernetes.**

When a workload breaks right after a flag is switched on or given a new remote config value, Flagbreaker reports it to Flagsmith Feature Health, switches the flag off (or puts the previous value back), restarts the crashed pods and confirms on the cluster that the workload recovered. It is an open-source operator for teams that self-host Flagsmith, and it closes the gap between "Flagsmith knows the flag is unhealthy" and "someone actually turned it off".

<img src="docs/img/banner.png" width="100%" alt="Flagbreaker: a circuit breaker for Flagsmith flags, on Kubernetes. Built on open-source Flagsmith.">

[![ci](https://github.com/Pradyuman-aviator/flagbreaker/actions/workflows/ci.yml/badge.svg)](https://github.com/Pradyuman-aviator/flagbreaker/actions/workflows/ci.yml)
[![release](https://github.com/Pradyuman-aviator/flagbreaker/actions/workflows/release.yml/badge.svg)](https://github.com/Pradyuman-aviator/flagbreaker/actions/workflows/release.yml)
[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
![Go 1.26](https://img.shields.io/badge/Go-1.26-00ADD8?logo=go&logoColor=white)
![Helm chart 0.2.0](https://img.shields.io/badge/Helm_chart-0.2.0-0F1689?logo=helm&logoColor=white)
![Flagsmith 2.295.2 self-hosted](https://img.shields.io/badge/Flagsmith-2.295.2%2C%20self--hosted-6633ff)

[Site](https://flagbreaker.adoranto737.workers.dev) · Demo video (link added when uploaded) · [Try it](#try-it-in-8-minutes) · [Architecture](ARCHITECTURE.md) · [For judges](JUDGES.md) · [Full guide](docs/guide.md)

</div>

---

**At a glance**

| What it does | The work behind it | How you can check it |
|---|---|---|
| A bad flag switched **off 0 s after detection**, detected **3–8 s** after the change | One pure decision function, [`breaker.Decide`](internal/breaker/decide.go), driving a controller-runtime operator | `bash hack/demo/up.sh && bash hack/demo/break.sh` |
| **Recovery verified** on the pods (and on the requests), not assumed from a 200 | Pod, ReplicaSet and request-counter assessment in [`internal/workload`](internal/workload/assess.go) and [`internal/requests`](internal/requests/requests.go) | The `Verified recovery` line in every timeline below |
| Catches **failing requests while every pod stays up** | Reads each pod's Prometheus counter directly, with no Prometheus server | `bash hack/demo/break.sh new_payments` |
| A bad **remote config value is put back**, the flag stays on | One versioned change through Flagsmith's `__future__` API | `bash hack/demo/break.sh checkout_config` |
| **174** Go test functions, race detector on | Whole incidents run through `Reconcile` against a fake Flagsmith | `go test -race ./...` |
| **5** end-to-end scenarios on a fresh kind cluster with self-hosted Flagsmith, on every push | [`ci.yml`](.github/workflows/ci.yml) | [CI runs](https://github.com/Pradyuman-aviator/flagbreaker/actions/workflows/ci.yml), or `bash hack/demo/e2e-all.sh` |

## Seen in real Flagsmith

These are screenshots, not mock-ups. They were captured on 29 November 2026 from the demo cluster (kind, self-hosted Flagsmith 2.295.2) while the incidents ran. `bash hack/demo/up.sh` builds the same setup on your machine.

**1. A flag that crashes pods.** An engineer switches `new_pricing` on in Flagsmith. The shop goes down, Flagbreaker trips, switches the flag off, restarts the crashed pods and verifies the recovery.

| Switched on in Flagsmith | The shop, seconds later |
|---|---|
| <img src="docs/img/flagsmith-toggle.png" alt="Flagsmith's Toggle Feature dialog turning new_pricing on for Production"> | <img src="docs/img/shop-down.png" alt="The browser can't reach the demo shop: the connection was reset"> |

| Flagbreaker trips | Recovery verified, 26 s later |
|---|---|
| <img src="docs/img/dashboard-tripped.png" alt="Flagbreaker dashboard: new_pricing Tripped, 2 of 2 pods started failing 1s after the switch-on, flag switched off, pods restarted"> | <img src="docs/img/dashboard-recovered.png" alt="Flagbreaker dashboard: new_pricing Recovered, all 2 pods ready with no new crashes for 24s"> |

**2. Requests fail while every pod stays up.** `new_payments` makes every payment return HTTP 500. No pod crashes, so a readiness check sees nothing. Flagbreaker reads each pod's request counter, trips, and reports to Flagsmith Feature Health, where the flag shows as Unhealthy with Flagbreaker's report.

| The shop | Flagsmith's Health tab for the flag |
|---|---|
| <img src="docs/img/shop-payment-failed.png" alt="Demo shop: Payment failed, HTTP 500, payment provider new (new_payments)"> | <img src="docs/img/flagsmith-feature-health.png" alt="Flagsmith Health tab for new_payments: an unhealthy event from Flagbreaker saying requests to the workload started failing after this flag changed, so Flagbreaker switched the flag off"> |

**3. A bad remote config value.** `checkout_config` gets a tax rate the shop can't parse. Flagbreaker leaves the flag on and puts the previous value back.

| The bad value, typed into Flagsmith | Afterwards: `{"tax_rate": 0.08}` again, flag still on |
|---|---|
| <img src="docs/img/flagsmith-bad-value.png" alt="Flagsmith's Edit Feature panel for checkout_config with the value tax_rate 8%"> | <img src="docs/img/flagsmith-value-restored.png" alt="Flagsmith's Features page: checkout_config is on with the value tax_rate 0.08"> |

The full timelines for these and two more incidents are under [Real incidents](#real-incidents).

## Contents

- [Seen in real Flagsmith](#seen-in-real-flagsmith)
- [For judges](#for-judges)
- [The problem](#the-problem)
- [What Flagbreaker does](#what-flagbreaker-does)
- [Real incidents](#real-incidents)
- [How Flagsmith is used](#how-flagsmith-is-used)
- [How it works](#how-it-works)
- [Architecture](#architecture)
- [Try it in 8 minutes](#try-it-in-8-minutes)
- [Install in your cluster](#install-in-your-cluster)
- [Why not Argo Rollouts, Flagger or an alert rule?](#why-not-argo-rollouts-flagger-or-an-alert-rule)
- [Safety and security](#safety-and-security)
- [Tests and evidence](#tests-and-evidence)
- [Who it is for](#who-it-is-for)
- [Documentation](#documentation)

## For judges

Entered in **Track 03, Build on Open Source Flagsmith**. Every claim below links to code and to a command that checks it; [JUDGES.md](JUDGES.md) has the full claim-to-evidence matrix.

| Track 03 criterion | What Flagbreaker does | Evidence |
|---|---|---|
| Self-hosted Flagsmith | The demo installs open-source Flagsmith 2.295.2 from its official Helm chart and builds the whole setup through its API: organisation, project, environment, flags, a segment, two Feature Health providers and a signed webhook. No clicks. | [`hack/demo/up.sh`](hack/demo/up.sh), [`hack/demo/bootstrap.sh`](hack/demo/bootstrap.sh), [`flagsmith-values.yaml`](hack/demo/flagsmith-values.yaml) |
| Integrations and plugins | A Feature Health **provider** (reports workload health) and an **actuator** (acts on Unhealthy from any provider, including Grafana / Alertmanager). Reads signed `FLAG_UPDATED` webhooks. | [`internal/flagsmith/client.go`](internal/flagsmith/client.go), [`internal/changes/webhook.go`](internal/changes/webhook.go) |
| Developer tools | A Kubernetes operator with a `FlagGuard` custom resource, a two-annotation opt-in, a restore annotation, Prometheus metrics, Kubernetes Events and a live terminal view. | [`api/v1alpha1`](api/v1alpha1/flagguard_types.go), [`hack/demo/watch.sh`](hack/demo/watch.sh), [docs/runbook.md](docs/runbook.md) |
| Easy for others to reuse | One `helm install` from GHCR (multi-arch image and OCI chart, released by CI), and one command for the whole demo with pinned, checksummed tools. | [Install](#install-in-your-cluster), [`release.yml`](.github/workflows/release.yml), [`hack/tools.sh`](hack/tools.sh) |
| Use of Flagsmith (scorecard) | Flagsmith is where every decision starts and ends: flags, remote config, Feature Health, webhooks, and the breaker's own settings as flags. | [How Flagsmith is used](#how-flagsmith-is-used) |
| Impact (scorecard) | Most outages come from changes, and a flag flip is a change no rollout tool sees. | [The problem](#the-problem) |
| Creativity (scorecard) | Turns Feature Health from a status display into a closed loop, verified on the cluster, with Flagsmith remote config steering the breaker itself. | [What Flagbreaker does](#what-flagbreaker-does) |
| Demo video (scorecard) | Link added when uploaded. | |

## The problem

- **Most outages come from changes.** Google's SRE book: "SRE has found that roughly 70% of outages are due to changes in a live system", and the remedy it names is automation that rolls out progressively, detects problems quickly and rolls back safely ([Site Reliability Engineering, chapter 1](https://sre.google/sre-book/introduction/)).
- **Config changes take down big systems too.** On 12 June 2025, a policy change with blank fields sent Google Cloud's Service Control binaries "into a crash loop" globally; the off switch was ready about 25 minutes in and fully rolled out at about 40 minutes ([Google Cloud incident report](https://status.cloud.google.com/incidents/ow5i3PPK96RduMcb1SsW)). On 18 November 2025, a feature file that doubled in size made Cloudflare's proxy return 5xx until the previous file was put back ([Cloudflare post-mortem](https://blog.cloudflare.com/18-november-2025-outage/)).
- **A flag flip is a change without a deploy.** Argo Rollouts and Flagger watch new ReplicaSets, and a flag flip creates none, so they never see it.
- **Flagsmith records, but acts only inside a pipeline.** [Feature Health](https://docs.flagsmith.com/managing-flags/feature-health-metrics) marks a flag Unhealthy when a provider reports it. The only thing that switches it off is a [Release Pipeline](https://docs.flagsmith.com/managing-flags/release-pipeline) stage with "Abort if unhealthy", which is a closed beta and works only while a flag waits in a pipeline stage. A flag switched on by hand is left on.

Commercial platforms do close this loop: LaunchDarkly's [guarded rollouts](https://launchdarkly.com/docs/home/releases/guarded-rollouts) roll a release back when a metric regresses. Flagbreaker brings the same idea to self-hosted, open-source Flagsmith, and checks recovery on the workload itself.

## What Flagbreaker does

Flagbreaker is both halves Flagsmith is missing:

- **A provider:** it sends Kubernetes workload health to Feature Health, with the incident timeline, the failing pods, failed-request counts and runbook links.
- **An actuator:** it turns Unhealthy, from any provider, into a switch-off that it checks on the cluster.

| A workload breaks after... | Flagbreaker, in act mode |
|---|---|
| a flag is switched on, and pods crash or stop being ready | switches off the environment default and every segment override that is on, in one versioned change; restarts the crashed pods; verifies recovery |
| a flag is switched on, and requests fail while every pod stays up | switches the flag off; verifies recovery on the pods **and** on the requests |
| a remote config value changes | puts the previous value back and leaves the flag on, because the SDK returns a value whether or not the flag is on |
| another provider (Grafana, Alertmanager) reports the flag Unhealthy | switches it off; waits for the alert to clear before calling it recovered |

Out of the box it only **watches**: it reports and changes nothing. A flag is switched off only when something says `act` and nothing says `watch`, across the guard's `spec.mode`, `flagbreaker_policy` and `flagbreaker_mode` in Flagsmith. `flagbreaker_enabled` off pauses it everywhere. Turning a flag back on is always left to a person, or to the `flagbreaker.dev/restore` annotation.

## Real incidents

All five come from one passing run of `bash hack/demo/e2e-all.sh` on a laptop (kind, self-hosted Flagsmith 2.295.2) on 29 November 2026, copied from its output, not typed; times are UTC. The same scenarios pass in [CI](https://github.com/Pradyuman-aviator/flagbreaker/actions/workflows/ci.yml) on every push. Each is the guard's `status.timeline`, which Flagsmith's Health tab also shows.

<img src="docs/img/diagram-timing.png" width="100%" alt="Measured in that run: pods crash, detected in 3 s, recovered 26 s after the switch-off; bad config value, 4 s and 25 s; requests fail while pods stay up, 8 s and 24 s; another provider's alert, 5 s and 30 s. The fix itself took 0 s after detection in all four.">

<details open>
<summary><b>Pods crash</b>: <code>new_pricing</code> makes the shop exit</summary>

```
09:34:22  new_pricing was switched on in Production by admin@flagbreaker.local
09:34:25  Deployment shop/checkout: 2 of 2 pods started failing 3s after the flag was switched on by admin@flagbreaker.local at 09:34:22 UTC
09:34:25  Switched new_pricing off in Production (its environment default and 1 segment override). Identity overrides and experiments are not changed.
09:34:25  Restarted 2 crashed pods, so the workload reads the flag again now instead of after the kubelet's back-off
09:34:51  Verified recovery: all 2 pods ready with no new crashes for 23s. Detected 3s after the change, switched off 0s after that, recovered 26s after the switch-off.
09:34:51  Once the cause is fixed, restore the flag with its 1 segment override, as it was with: kubectl annotate flagguard -n shop checkout-new-pricing flagbreaker.dev/restore=$(date +%s) --overwrite
```
</details>

<details>
<summary><b>A bad remote config value</b>: <code>checkout_config</code> gets a tax rate the shop can't parse</summary>

```
09:37:00  checkout_config's value was changed in Production, from "{\"tax_rate\": 0.08}" to "{\"tax_rate\": \"8%\"}"
09:37:04  Deployment shop/checkout: 2 of 2 pods started failing 3s after the flag's value was changed at 09:37:00 UTC
09:37:04  Put checkout_config's previous value back in Production: "{\"tax_rate\": 0.08}" instead of "{\"tax_rate\": \"8%\"}".
09:37:04  Restarted 2 crashed pods, so the workload reads the flag again now instead of after the kubelet's back-off
09:37:29  Verified recovery: all 2 pods ready with no new crashes for 24s. Detected 4s after the change, previous value put back 0s after that, recovered 25s after the value was put back.
09:37:34  The workload recovered with the value changed back, so Flagbreaker is watching the flag again
```
</details>

<details>
<summary><b>Requests fail, every pod stays up</b>: <code>new_payments</code> fails every payment</summary>

```
09:37:36  new_payments was switched on in Production by admin@flagbreaker.local
09:37:44  Deployment shop/checkout: 38 of 47 requests failed (80.9%, over the 5% limit) in the 9s after the flag was switched on by admin@flagbreaker.local at 09:37:36 UTC, against 0 of 245 in the minute before; 2 of 2 pods ready
09:37:44  Switched new_payments off in Production (its environment default). Identity overrides and experiments are not changed.
09:38:08  Verified recovery: all 2 pods ready with no new crashes for 21s, and 2 of 118 requests failed in that time. Detected 8s after the change, switched off 0s after that, recovered 24s after the switch-off.
```
</details>

<details>
<summary><b>Another provider's alert</b>: Grafana reports <code>CheckoutErrorRateHigh</code> for <code>express_checkout</code> while the pods stay healthy</summary>

```
09:36:20  Grafana reported "CheckoutErrorRateHigh" for express_checkout in Production
09:36:25  Tripped for Deployment shop/checkout: Grafana reported "CheckoutErrorRateHigh" in Flagsmith Feature Health at 09:36:20 UTC
09:36:25  Switched express_checkout off in Production (its environment default). Identity overrides and experiments are not changed.
09:36:55  Verified recovery: all 2 pods ready with no new crashes for 27s. Detected 5s after the alert, switched off 0s after that, recovered 30s after the switch-off.
09:36:55  Once the cause is fixed, restore the flag as it was with: kubectl annotate flagguard -n shop checkout-express-checkout flagbreaker.dev/restore=$(date +%s) --overwrite
```
</details>

<details>
<summary><b>Watch mode, set from Flagsmith</b>: the flag is left on and a person switches it off</summary>

```
09:35:27  new_pricing was switched on in Production by admin@flagbreaker.local
09:35:30  Deployment shop/checkout: 2 of 2 pods started failing 2s after the flag was switched on by admin@flagbreaker.local at 09:35:27 UTC
09:35:30  Watch mode (flagbreaker_policy for new_pricing says watch): the flag was left on. Switch new_pricing off in Flagsmith to recover.
09:35:40  new_pricing was switched off in Production by admin@flagbreaker.local
09:35:41  Restarted 2 crashed pods, so the workload reads the flag again now instead of after the kubelet's back-off
09:36:05  Verified recovery: all 2 pods ready with no new crashes for 24s. Detected 3s after the change, switched off by admin@flagbreaker.local 10s after that, recovered 26s after the switch-off.
09:36:05  Once the cause is fixed, turn back on the 1 segment override Flagbreaker switched off with: kubectl annotate flagguard -n shop checkout-new-pricing flagbreaker.dev/restore=$(date +%s) --overwrite
```
</details>

## How Flagsmith is used

Flagsmith is where every decision starts and ends. Take Flagsmith away and Flagbreaker has nothing to watch, nothing to switch and nowhere to report.

| Flagsmith feature | What Flagbreaker does with it | Where in the code |
|---|---|---|
| Flags, through `/api/__future__/environments/{key}/features/{id}/` | Reads the flag. Switches off the environment default and every segment override that is on, in one versioned change; if Flagsmith refuses that, one change per override. A restore turns them back on. | [`internal/flagsmith/client.go`](internal/flagsmith/client.go) |
| Remote config (flag values) | Notices a new value on the environment default. If the workload breaks, puts the previous value back and leaves the flag on. | [`internal/breaker/decide.go`](internal/breaker/decide.go) |
| Feature Health, Webhook provider | Reports Unhealthy and Healthy with the timeline, the failing pods, request counts and runbook links; shows as the Unhealthy tag and in the Health tab. | [`internal/flagsmith/client.go`](internal/flagsmith/client.go) |
| Feature Health events from other providers | Trips on another provider's alert (Grafana / Alertmanager). Waits for it to clear before calling recovery. Treats a person's **Dismiss** as an acknowledgement. | [`internal/controller/flagguard_controller.go`](internal/controller/flagguard_controller.go) |
| Environment webhooks, `FLAG_UPDATED`, HMAC-SHA256 | Learns exactly when a flag changed and who changed it. | [`internal/changes/webhook.go`](internal/changes/webhook.go) |
| Remote config, read with the official Go SDK | The breaker's own settings: `flagbreaker_enabled`, `flagbreaker_mode`, and `flagbreaker_policy` (a mode and a `maxErrorPercent` per flag, as JSON). | [`internal/settings/settings.go`](internal/settings/settings.go) |
| Change requests | Never gets around them. When an environment needs approval, Flagsmith answers 409 and Flagbreaker drops to watch with a `BlockedByChangeRequests` condition. | [`internal/controller/flagguard_controller.go`](internal/controller/flagguard_controller.go) |
| Self-hosting | Flagsmith from its official Helm chart, set up through the API, with the dashboard's Feature Health screens turned on through a local Flagsmith-on-Flagsmith project. | [`hack/demo/bootstrap.sh`](hack/demo/bootstrap.sh) |

Every endpoint, its purpose and its auth is listed in [INTEGRATIONS.md](INTEGRATIONS.md).

## How it works

<img src="docs/img/diagram-loop.png" width="100%" alt="The loop, every few seconds: notice a signed Flagsmith webhook, watch pods, rollouts and request counters, decide, act by switching the flag off and reading it back, verify that pods are ready and requests healthy, then report Healthy.">

1. **A person changes a flag** in the Flagsmith dashboard: switches `new_pricing` on, or edits `checkout_config`.
2. **Flagbreaker notices.** A signed `FLAG_UPDATED` webhook says when and by whom; polling every 5 s catches it if the webhook doesn't arrive.
3. **It watches the workload** the flag is guarded on: each pod's state, its ReplicaSet (to tell a flag change from a deploy), and, with `spec.requests`, each pod's request counter.
4. **It decides**, in one pure function: was the workload fine in the minute before, did it break within `window` after the change, was there a rollout at the same time, did a person already acknowledge it, which mode applies.
5. **It acts**, in act mode: switches the flag off or puts the value back, in one versioned change, then reads the flag back to confirm. It reports Unhealthy to Feature Health and restarts the crashed pods so they read the flag now, not after the kubelet's back-off.
6. **It verifies recovery** on the cluster: every pod ready with no new crash for `stableFor`, no failing requests, no alert still firing. Then it reports Healthy.
7. **A person turns the flag back on** when the cause is fixed, in Flagsmith or with the restore annotation. If it breaks again, the breaker trips again.

Every step is written to the `FlagGuard`'s `status.timeline`, to Kubernetes Events, to Prometheus metrics and to Flagsmith's Health tab.

## Architecture

<img src="docs/img/diagram-architecture.png" width="100%" alt="Architecture: the Flagbreaker controller sits between self-hosted Flagsmith (flags and remote config, signed FLAG_UPDATED webhooks, Feature Health, flagbreaker_* settings) and Kubernetes (FlagGuard, workload pods, each pod's /metrics). It reads from all of them, switches a bad flag off or puts the previous value back, reports to Feature Health, restarts crashed pods and writes a timeline.">

```mermaid
sequenceDiagram
  actor Person
  participant FS as Flagsmith
  participant FB as Flagbreaker
  participant K8s as Workload pods
  Person->>FS: switch new_pricing on
  FS-->>FB: FLAG_UPDATED (signed)
  K8s-->>FB: 2 of 2 pods failing
  FB->>FB: breaker.Decide: blame the change, mode is act
  FB->>FS: switch off default and segment overrides (one versioned change)
  FB->>FS: read back: default is off
  FB->>FS: Feature Health: Unhealthy, with the timeline
  FB->>K8s: restart the crashed pods
  K8s-->>FB: all pods ready, no crashes for stableFor
  FB->>FS: Feature Health: Healthy, recovery verified
```

Design, states, trust boundaries and trade-offs: [ARCHITECTURE.md](ARCHITECTURE.md) and [docs/design.md](docs/design.md).

## Try it in 8 minutes

You need Docker (with about 3 GB of memory free), bash, curl and jq. On Windows, use Git Bash. The scripts download their own pinned kind, kubectl and helm into `./bin`, checked against SHA-256 values in the repo, and never touch your `~/.kube/config`.

```sh
git clone https://github.com/Pradyuman-aviator/flagbreaker && cd flagbreaker
bash hack/demo/up.sh        # kind + self-hosted Flagsmith + Flagbreaker + a demo shop; ~8 min the first time
bash hack/demo/watch.sh     # in a second terminal: flags, pods, guards and Feature Health, live
bash hack/demo/dashboard.sh # or in the browser: every guard at http://localhost:8091
bash hack/demo/break.sh     # switch new_pricing on, the way a person would
bash hack/demo/break.sh checkout_config   # give checkout_config a value the shop can't parse
bash hack/demo/break.sh new_payments      # payments fail; every pod stays up
bash hack/demo/down.sh      # delete it all
```

Open three things side by side: the Flagsmith dashboard at http://localhost:8080 (`up.sh` prints the login), the shop at http://localhost:8090, and `watch.sh`.

<details>
<summary>Every demo script</summary>

| Script | What it does |
|---|---|
| `hack/demo/up.sh` | Brings up everything. Safe to re-run. |
| `hack/demo/watch.sh` | Live terminal view: what Flagsmith serves, the shop, the pods, each guard's phase and last step, and Feature Health. |
| `hack/demo/break.sh [flag] [on\|off]` | Switches a flag the way a person would, with the admin's token, so Flagsmith records who did it. `break.sh checkout_config good` puts the good value back. |
| `hack/demo/dashboard.sh` | Opens Flagbreaker's read-only web dashboard at http://localhost:8091: every guard, whether its flag is on, its phase, request readings and timeline, refreshed every 2 s. |
| `hack/demo/alert.sh fire\|resolve` | Sends a Grafana / Alertmanager alert for `express_checkout` to Flagsmith. |
| `hack/demo/restore.sh` | Asks Flagbreaker to put the flag back as it was. |
| `hack/demo/e2e-all.sh` | Every scenario, checked end to end: act mode with a restore, watch mode set from Flagsmith, a Grafana alert, a bad remote config value put back, and failing requests while every pod stays up. About 4 minutes (3 min 46 s on a laptop). |
| `hack/demo/down.sh` | Deletes the cluster and the local state. |

If ports 8000, 8080 or 8090 are taken: `API_PORT=18000 UI_PORT=18080 APP_PORT=18090 bash hack/demo/up.sh`.

</details>

<details>
<summary>What's real in the demo and what's staged</summary>

- **Real:** Flagsmith 2.295.2 with its API, webhooks, Feature Health and dashboard; the Kubernetes cluster and the pods crashing; the switch-off, the pod restarts and the recovery check; the shop's request counter, read from each pod, and the requests that fail.
- **Staged:** the demo app's bugs (`checkout` exits while `new_pricing` is on, can't parse a bad `checkout_config`, fails payments while `new_payments` is on); the shoppers, a loop that checks out 5 times a second; the Grafana alert, which `alert.sh` posts in Alertmanager's format, since there's no Prometheus in the demo.

</details>

## Install in your cluster

Each release publishes the chart and a multi-arch image (amd64 and arm64) to GHCR through [release.yml](.github/workflows/release.yml).

> **Note:** release 0.2.0 covers crashing pods, bad remote config values and other providers' alerts. Tripping on failing requests (`spec.requests`) was merged after it and is on `main` only until the next release; `hack/demo/up.sh` builds from source, so the demo has it.

```sh
helm install flagbreaker oci://ghcr.io/pradyuman-aviator/charts/flagbreaker --version 0.2.0 \
  -n flagbreaker-system --create-namespace \
  --set flagsmith.url=http://flagsmith-api.flagsmith:8000 \
  --set flagsmith.apiKey=<organisation API key> \
  --set flagsmith.healthWebhookPath=/api/v1/feature-health/<path> \
  --set flagsmith.settingsEnvironmentKey=<environment holding the flagbreaker_* flags>
kubectl annotate namespace <namespace> flagbreaker.dev/allowed-environments=<client-side environment key>
```

Then guard a workload with two annotations:

```sh
kubectl annotate deployment checkout -n shop \
  flagbreaker.dev/flags=new_pricing,express_checkout \
  flagbreaker.dev/environment-key=<client-side environment key>
```

### The dashboard

Flagbreaker can serve a read-only web page of every guard (off by default, no login, so reach it through a port-forward):

```sh
helm upgrade flagbreaker ... --set dashboard.enabled=true
kubectl port-forward -n flagbreaker-system deploy/flagbreaker 8091:8083   # http://localhost:8091
```

![Flagbreaker's dashboard on the demo cluster](site/dashboard.png)

The dashboard is on `main` and not in release 0.2.0.

### With the Flagsmith CLI and Experimentation

Flagbreaker reacts to any change Flagsmith records, wherever it comes from: the dashboard, the API, or the [Flagsmith CLI](https://docs.flagsmith.com/). Switching a flag on with the CLI against the demo (`flagsmith flag enable new_pricing --api-url http://localhost:8000`, per the CLI docs) is the same incident as `break.sh`. We haven't run the CLI against the demo ourselves; `break.sh` is the tested path.

Flagsmith's Experimentation runs A/B tests on multivariate flags through experiment segments. Flagbreaker never changes an experiment: when a switch-off includes an experiment's override, Flagsmith refuses it, so Flagbreaker switches off the environment default and every other override one by one and records `SegmentsLeftOn` naming what still serves the flag ([`flagguard_controller.go`](internal/controller/flagguard_controller.go)). Stop the experiment in Flagsmith to switch it off.

The `FlagGuard` resource, request checking, upgrades, webhooks and every setting are in [docs/guide.md](docs/guide.md) and [DEPLOYMENT.md](DEPLOYMENT.md); after a trip, follow [docs/runbook.md](docs/runbook.md).

## Why not Argo Rollouts, Flagger or an alert rule?

| | Sees a flag flip | Acts on it | Checks recovery on the workload | Open source, works with self-hosted Flagsmith |
|---|---|---|---|---|
| Argo Rollouts, Flagger | No: they watch new ReplicaSets | Roll back deploys only | Yes, for deploys | Yes |
| Alertmanager rule + Flagsmith's Grafana provider | Only through a rule per flag | No: marks Unhealthy only | No | Yes |
| Flagsmith Release Pipelines | Only flags in a pipeline, during a wait stage | Turns the flag off and aborts the pipeline | No | Closed beta |
| LaunchDarkly guarded rollouts | Yes | Roll back on a metric regression | On the metrics it monitors | No: commercial SaaS |
| **Flagbreaker** | **Yes: switches, value changes, other providers' alerts** | **Switches off, or puts the value back** | **Yes: pods and requests, for `stableFor`** | **Yes** |

If the workload rolled out any time from 30 s before a flag change onward, Flagbreaker doesn't blame the flag; it only reports.

## Safety and security

- **Watch by default.** It changes nothing until Flagsmith or the guard says `act`; if Flagsmith can't be read, it watches.
- **Namespace fence.** It acts with an organisation API key, so a guard may act only on environments a cluster admin has allowed for its namespace.
- **Never around four-eyes.** Environments that require change requests make it drop to watch.
- **Never touches** identity overrides or experiments, and says so in the timeline.
- **Hardened pod:** distroless non-root image, read-only root filesystem, all capabilities dropped, seccomp `RuntimeDefault`. Credentials live in a Secret; the API key is only ever sent as a header, and the Feature Health webhook path (itself a secret) is redacted from errors.
- **Bounded reads:** webhook bodies capped at 1 MiB and verified with a constant-time HMAC compare; metrics answers capped at 8 MiB with 2–3 s timeouts, only from the guarded workload's own pods.

The threat model, review method, findings and remaining risks are in [SECURITY.md](SECURITY.md).

## Tests and evidence

| Check | Result on 29 November 2026 | Command |
|---|---|---|
| Unit and controller tests, race detector | 174 test functions, all packages pass | `go test -race ./...` |
| Statement coverage | breaker 95.8%, requests 97.9%, controller 83.5%, changes 83.3%, workload 79.5%, flagsmith 77.7%, settings 63.4% | `go test -cover ./...` |
| `go vet`, `gofmt`, `shellcheck`, `helm lint` | clean | see [TESTING.md](TESTING.md) |
| End to end on kind with self-hosted Flagsmith | 5 of 5 scenarios pass, locally and in CI (one earlier local run failed once in `e2e-watch`; see [TESTING.md](TESTING.md)) | `bash hack/demo/e2e-all.sh` |

Every number above is reproduced in [TESTING.md](TESTING.md) with the command that produced it.

## Who it is for

Platform and SRE teams that self-host Flagsmith on Kubernetes and want a flag that breaks production to turn itself off, with a record of what happened, without buying a commercial feature-management suite. Adoption is one Helm release and two annotations per workload. [BUSINESS.md](BUSINESS.md) covers the users, the alternatives and a path to sustaining the project; [ROADMAP.md](ROADMAP.md) covers what comes next.

## Documentation

| Document | What's in it |
|---|---|
| [JUDGES.md](JUDGES.md) | Every claim, the code behind it and a command to check it |
| [ARCHITECTURE.md](ARCHITECTURE.md) | Components, data model, sequence flows, trust boundaries, trade-offs |
| [docs/design.md](docs/design.md) | The decision rules in full, the states, the mode resolution, the metrics |
| [docs/guide.md](docs/guide.md) | Guarding a workload, request checking, installing, upgrading, every limitation |
| [docs/runbook.md](docs/runbook.md) | What to do when Flagbreaker trips |
| [INTEGRATIONS.md](INTEGRATIONS.md) | Every Flagsmith endpoint, Kubernetes API and external tool, with config and failure behaviour |
| [API.md](API.md) | The `FlagGuard` resource, the annotations, the webhook endpoint and the metrics |
| [DEPLOYMENT.md](DEPLOYMENT.md) | Production install, settings, upgrades, release pipeline, the project site |
| [TESTING.md](TESTING.md) | Test strategy, commands and the recorded results |
| [SECURITY.md](SECURITY.md) | Threat model, review method, findings and remaining risks |
| [BUSINESS.md](BUSINESS.md) | Users, alternatives, adoption and sustainability |
| [ROADMAP.md](ROADMAP.md) | What comes after the hackathon |
| [CONTRIBUTING.md](CONTRIBUTING.md), [CHANGELOG.md](CHANGELOG.md) | How to contribute, and what changed in each release |

Feedback is welcome, especially from macOS and Apple Silicon. If something doesn't work, open an [issue](https://github.com/Pradyuman-aviator/flagbreaker/issues) with your OS, your Docker version and the last lines `up.sh` printed.

## License

[Apache-2.0](LICENSE)
