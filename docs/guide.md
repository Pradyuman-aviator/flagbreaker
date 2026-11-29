# The full guide

Everything about running and configuring Flagbreaker, in detail. The [README](../README.md) is the short version.

## Guard a workload

The one-line way is a pair of annotations. Flagbreaker creates a FlagGuard per
flag, owned by the workload:

```sh
kubectl annotate deployment checkout -n shop \
  flagbreaker.dev/flags=new_pricing,express_checkout \
  flagbreaker.dev/environment-key=<client-side environment key>
```

This works on Deployments, StatefulSets and DaemonSets. For every setting,
write the FlagGuard yourself:

```yaml
apiVersion: flagbreaker.dev/v1alpha1
kind: FlagGuard
metadata:
  name: checkout-new-pricing
  namespace: shop
spec:
  flag: new_pricing
  environmentKey: "<client-side environment key>"
  workload: {kind: Deployment, name: checkout}
  window: 10m        # how long after a switch-on a breakage is blamed on it
  failingPods: 1     # how many pods must fail
  stableFor: 30s     # how long the pods must stay healthy to count as recovered (the demo uses 20s)
  links:
    - {title: Runbook, url: "https://example.com/runbook"}
```

A namespace may act only on environments a cluster admin has allowed for it.
Flagbreaker uses an organisation API key, so this keeps one team from
switching off another team's flags:

```sh
kubectl annotate namespace shop flagbreaker.dev/allowed-environments=<key>
```

**Watch or act.** Flagbreaker asks three places:
- the guard's `spec.mode`;
- `flagbreaker_policy` for that flag;
- `flagbreaker_mode`.

The most cautious answer wins. It switches a flag off only when something says
`act` and nothing says `watch`. Out of the box, and whenever Flagsmith can't
be read, it watches: it reports and changes nothing. `flagbreaker_enabled`
off pauses it everywhere.

**Turning the flag back on is up to a person.** Fix the cause, then either:
- switch the flag on in Flagsmith;
- or restore it exactly as it was, including the segment overrides
  Flagbreaker switched off:

  ```sh
  kubectl annotate flagguard -n shop checkout-new-pricing flagbreaker.dev/restore=$(date +%s) --overwrite
  ```

  In the demo, `bash hack/demo/restore.sh` runs this for you.

Either way the flag is watched again, and a second breakage trips the breaker
again. The [runbook](runbook.md) covers each step.

## Catch failing requests, not just crashes

Kubernetes only knows whether a pod is alive. A bad flag often keeps every
pod alive and makes requests fail instead: the checkout page says "Payment
failed" while `/healthz` still says ok. Most web apps already count their
requests by status code. Give a FlagGuard `spec.requests`, and Flagbreaker
reads that counter straight from each of the workload's pods, as Prometheus
would scrape it, with no Prometheus server:

```yaml
spec:
  flag: new_payments
  environmentKey: "<client-side environment key>"
  workload: {kind: Deployment, name: checkout}
  requests:
    port: 8080                    # each pod's metrics port
    path: /metrics                # the default
    metric: http_requests_total   # the default: a counter, or a histogram's or summary's _count
    statusLabel: code             # the default: the label with the HTTP status
    maxErrorPercent: 5            # the default: more failed requests than this is failing
    minRequests: 20               # the default: fewer requests are too few to judge
```

For a guard made from annotations, one more annotation does it, with
`flagbreaker.dev/requests-path`, `requests-metric` and
`requests-status-label` for the rest:

```sh
kubectl annotate deployment checkout -n shop flagbreaker.dev/requests-port=8080
```

- **What counts as failed.** Every series of the metric counts toward the
  total; a series whose status label starts with 5 counts as failed. 4xx
  counts as handled, not failed.
- **The rule.** After a switch-on or a new value, once at least
  `minRequests` requests arrived and more than `maxErrorPercent` of them
  failed, the change is blamed, even with every pod up and ready. That holds
  only if the minute before the change was fine: at least `minRequests`
  requests, with no more than `maxErrorPercent` failing. That minute never
  reaches back past the last verified recovery, so a restore just after an
  incident is compared with the requests since, not with the incident's.
- **The rest is as for pods.** The same `window`, rollout and
  already-failing rules apply. Act mode switches the flag off, or puts the
  previous value back; it restarts nothing, since nothing crashed. Feature
  Health gets the counts.
- **Recovery is checked on the requests too.** Requests failing in the last
  minute mean the workload isn't healthy yet, after an incident an alert or
  failing requests caused. After one the pods caused, they count only if the
  minute before the change was fine, as the rule needs: if more than the
  limit failed then, that is normal for that workload, and with fewer than
  `minRequests` requests, nothing shows it isn't. After an incident failing
  requests caused, at least `minRequests` requests must go through over
  `stableFor`, with no more than the limit failing; without traffic, the
  guard stays tripped.
- **Tune the limit from Flagsmith.** `{"new_payments": {"mode": "act",
  "maxErrorPercent": 2}}` in `flagbreaker_policy` replaces the guard's limit
  for that flag, decimals allowed. It never turns request reading on by
  itself.
- **NetworkPolicies.** Flagbreaker reads each pod's metrics port from its own
  pod. Where NetworkPolicies deny ingress by default, allow it:

  ```yaml
  apiVersion: networking.k8s.io/v1
  kind: NetworkPolicy
  metadata:
    name: allow-flagbreaker-metrics
    namespace: shop
  spec:
    podSelector:
      matchLabels: {app: checkout}
    policyTypes: [Ingress]
    ingress:
      - from:
          - namespaceSelector:
              matchLabels: {kubernetes.io/metadata.name: flagbreaker-system}
            podSelector:
              matchLabels: {app.kubernetes.io/name: flagbreaker}
        ports:
          - {port: 8080, protocol: TCP}
  ```

In the demo, `bash hack/demo/break.sh new_payments` switches on a payment
provider that fails every payment. The incident timeline says how many
requests failed, against how many in the minute before, and that every pod
stayed ready; the recovery entry says how many went through. If another
scenario just crashed the shop's pods, give it a minute first: a crash in
the minute before the switch-on means the shop was already failing, so the
flag isn't blamed.

<!-- Paste here the timeline that hack/demo/e2e-errors.sh prints ("passed. Timeline:") in the first green CI run, as a code block like the new_pricing one above. Copy it; don't type numbers. -->

## Install in your cluster

Each release publishes the chart and a multi-arch image (amd64 and arm64) to
GHCR, through [release.yml](../.github/workflows/release.yml). To install the
latest one:

```sh
helm install flagbreaker oci://ghcr.io/pradyuman-aviator/charts/flagbreaker --version 0.2.0 \
  -n flagbreaker-system --create-namespace \
  --set flagsmith.url=http://flagsmith-api.flagsmith:8000 \
  --set flagsmith.apiKey=<organisation API key> \
  --set flagsmith.healthWebhookPath=/api/v1/feature-health/<path> \
  --set flagsmith.settingsEnvironmentKey=<environment holding the flagbreaker_* flags>
kubectl annotate namespace <namespace> flagbreaker.dev/allowed-environments=<client-side environment key>
```

To upgrade, apply the new CRD first, because `helm upgrade` never updates
CRDs. Without it, the API server drops the status fields the new version
writes, such as the flag's value.

```sh
kubectl apply --server-side --force-conflicts -f https://raw.githubusercontent.com/Pradyuman-aviator/flagbreaker/v0.2.0/charts/flagbreaker/crds/flagbreaker.dev_flagguards.yaml
helm upgrade flagbreaker oci://ghcr.io/pradyuman-aviator/charts/flagbreaker --version 0.2.0 \
  -n flagbreaker-system --reuse-values
```

To run your own build instead, push the image to a registry your cluster
pulls from (on kind, use `kind load docker-image`), then install the chart
from this repo with the same `flagsmith.*` settings:

```sh
docker build -t <registry>/flagbreaker:dev . && docker push <registry>/flagbreaker:dev
kubectl apply --server-side -f charts/flagbreaker/crds/
helm install flagbreaker ./charts/flagbreaker -n flagbreaker-system --create-namespace \
  --set image.repository=<registry>/flagbreaker --set image.tag=dev  # plus the flagsmith.* settings above
```

- **`healthWebhookPath`.** Create a Webhook provider under Project Settings
  → Feature Health, or call `POST /api/v1/projects/{id}/feature-health/providers/`
  with `{"name": "Webhook"}`. Keep only the path of the `webhook_url` it
  returns; the path is the credential.
- **Webhooks (optional, for exact change times and authors).**
  - Point an environment webhook at `http://flagbreaker-webhook.flagbreaker-system.svc:8082/webhooks/flagsmith`.
  - Give it a secret, and pass the same secret as `flagsmith.webhookSecret`.
  - Add that host to Flagsmith's `SSRF_ALLOWED_HOSTS`.
- **More settings.** See [values.yaml](../charts/flagbreaker/values.yaml).

## What's real and what's staged

- **Real:**
  - Flagsmith 2.295.2, with its API, webhooks, Feature Health and dashboard;
  - the Kubernetes cluster and the pods crashing;
  - the switch-off, the pod restarts and the recovery check;
  - the shop's request counter, Flagbreaker reading it from each pod, and the
    requests that fail.
- **Staged:**
  - The demo app's bugs: `checkout` exits while `new_pricing` is on, and when
    `checkout_config` holds a value it can't parse, and its payments fail
    while `new_payments` is on.
  - The shoppers: a loop that checks out 5 times a second.
  - The Grafana alert, which `hack/demo/alert.sh` posts to Flagsmith's
    Grafana provider in the format Alertmanager uses. There's no Prometheus
    in the demo.

## Why not Argo Rollouts, Flagger, or an Alertmanager rule?

- **Argo Rollouts and Flagger** roll back deploys. A flag flip is not a deploy,
  so they never see it.
  - If the workload rolled out any time from 30 s before a flag change
    onward, Flagbreaker doesn't blame the flag; it only reports.
- **An Alertmanager rule** can already mark a flag Unhealthy through
  Flagsmith's Grafana provider, but nothing in open-source Flagsmith then
  switches the flag off. Flagbreaker acts on those alerts too. For failing
  requests, it needs neither a Prometheus server nor a rule per flag: it
  reads the app's own counter, and it knows which flag changed.
- **Flagsmith's Release Pipelines** can abort on an unhealthy flag, but they
  are a closed beta. Flagbreaker is open source and guards any flag at any
  time, and it checks recovery on the workload itself, because an API call
  that succeeds proves nothing about the pods.

## Under the hood

```mermaid
stateDiagram-v2
  [*] --> Armed
  Armed --> Tripped: pods fail or requests fail after a switch-on or a new value, or another provider's alert fires
  Tripped --> Recovered: pods healthy and requests not failing for stableFor, and no alert firing
  Tripped --> Armed: a person re-enables the flag or dismisses the incident
  Recovered --> Armed: the flag is on again, it gets a new value, or at once after an incident a new value alone caused
```

- **The decisions** live in one pure function,
  [`breaker.Decide`](../internal/breaker/decide.go).
- **The controller** is built on controller-runtime, with leader election,
  Kubernetes Events and Prometheus metrics, such as
  `flagbreaker_detection_seconds` and `flagbreaker_recovery_seconds`.
- **The design notes,** in [docs/design.md](design.md), cover the full
  rules, every Flagsmith endpoint, the safety measures and the metrics.
- **Tests.** 174 Go tests cover the rules, the client, webhook verification,
  reading request counters, and whole incidents run through `Reconcile`
  against a fake Flagsmith, including one per bug that two independent code
  reviews found. On every
  push to main and every pull request, CI runs them, plus an end-to-end job
  that brings up the demo on a fresh kind cluster and runs every scenario.
- **Where it has run.**
  - It has run end to end on Windows 11 (Git Bash, Docker Desktop) and on
    Ubuntu in CI.
  - On macOS, the scripts are checked under its bash 3.2 and every image is
    multi-arch, but it hasn't been run end to end there yet.

## Limitations

- **Only the environment default is tracked: switching it, and changing its
  value.** A rollout through a segment override alone, such as a `% Split`
  segment, isn't tracked, and other providers' alerts trip a guard only while
  the environment default is on. Values of segment overrides and multivariate
  weights aren't tracked either.
- **Identity overrides and experiments are never switched off.** The timeline
  says so.
- **Who made a change can be missing.** Flagsmith sends `FLAG_UPDATED` with
  the state at send time, a few seconds after the change. If Flagbreaker
  switches the flag off within those seconds, the timeline may give the
  person's change without a name.
- **Feature Health is a beta, and `/api/__future__` is marked experimental.**
  The demo pins Flagsmith 2.295.2.
- **Unlicensed self-hosted Flagsmith allows one project and one seat per
  organisation.** So the demo uses an organisation API key, not a
  least-privilege user.
- **Request checking needs a counter Flagbreaker can reach.** The workload
  must serve a Prometheus text-format counter on a port of each pod that the
  controller can reach: no TLS, no auth, no protobuf, no named ports.
- **The request history lives in memory.** A change seen before a
  controller restart isn't blamed for failing requests; the pods rule still
  applies to it. After a restart, the minute before a change holds only what
  the pods counted since.
- **It takes traffic.** `minRequests` requests are needed in the minute
  before a change and in the time after it, or failing requests aren't
  blamed. With fewer before it, they don't hold the recovery when the pods
  trip on that change either.
- **The limit must be above the workload's usual error rate.** Where more
  than `maxErrorPercent` of the requests fail anyway, no change is blamed for
  failing requests, and they don't hold the recovery when the pods trip. An
  incident an alert caused doesn't recover while they fail; dismiss it in
  Flagsmith.
- **Pods are read during the check, and the controller checks one guard at
  a time.** Pods that don't answer on the metrics port, for example behind a
  NetworkPolicy that drops the traffic, delay every guard's checks by up to
  3 s each time they are read, at most every 4 s per guard. `RequestsRead`
  says why; allow the port, or remove `spec.requests` from that guard until
  they answer.
- **Only 5xx counts.** A wrong page served with 200, or a change that stops
  requests from arriving at all, isn't seen.
- **An outage elsewhere can be blamed.** If a downstream service starts
  failing within the window of a change, the change gets the blame. Watch
  mode, the minute-before check and Dismiss limit the damage.
- **Segment-only rollouts are still untracked,** as above, for requests too.

