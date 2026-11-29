# Deployment

Three things can be deployed: **Flagbreaker** itself, into a Kubernetes cluster that can reach a Flagsmith instance; the **local demo**, on kind; and the **project site**, a static page. Only the first is the product.

## Flagbreaker in a cluster

### Prerequisites

- Kubernetes with Helm 3.
- Flagsmith the cluster can reach. Developed and tested against self-hosted Flagsmith 2.295.2; Feature Health must be available.
- In Flagsmith:
  1. An **organisation API key** (Organisation settings, API keys).
  2. A **Feature Health provider** of type Webhook (Project settings, Feature Health); keep its path, which starts with `/api/v1/feature-health/`.
  3. Optional: an environment holding the breaker's own flags `flagbreaker_enabled` (on), `flagbreaker_mode` and `flagbreaker_policy`.
  4. Optional: an **environment webhook** with a secret, pointing at `http://<release>-webhook.<namespace>.svc:8082/webhooks/flagsmith`. Add that host to Flagsmith's `SSRF_ALLOWED_HOSTS`.

### Secrets

Keep credentials out of `--set` and shell history: create the Secret yourself and pass `flagsmith.existingSecret`.

```sh
kubectl create namespace flagbreaker-system
kubectl create secret generic flagbreaker-flagsmith -n flagbreaker-system \
  --from-literal=apiKey="$FLAGSMITH_API_KEY" \
  --from-literal=healthWebhookPath="$FLAGSMITH_HEALTH_WEBHOOK_PATH" \
  --from-literal=webhookSecret="$FLAGSMITH_WEBHOOK_SECRET"
```

### Install

```sh
helm install flagbreaker oci://ghcr.io/pradyuman-aviator/charts/flagbreaker --version 0.2.0 \
  -n flagbreaker-system \
  --set flagsmith.url=http://flagsmith-api.flagsmith:8000 \
  --set flagsmith.existingSecret=flagbreaker-flagsmith \
  --set flagsmith.settingsEnvironmentKey=<environment holding the flagbreaker_* flags>
kubectl annotate namespace <namespace> flagbreaker.dev/allowed-environments=<client-side environment key>
kubectl annotate deployment <name> -n <namespace> \
  flagbreaker.dev/flags=<flag> flagbreaker.dev/environment-key=<client-side environment key>
kubectl get flagguards -A
```

Published versions on GHCR: chart and image `0.1.0` and `0.2.0` (image also `latest`), amd64 and arm64. Request checking (`spec.requests`) is on `main` and not yet in a release; until it is, build the image from source to use it.

### Going live safely

1. Start in **watch** (the default): leave `flagbreaker_mode` unset or `watch`. Check the timelines and Feature Health reports for a while.
2. Switch individual flags to act with `flagbreaker_policy`, e.g. `{"new_pricing": {"mode": "act"}}`, or a guard with `spec.mode: act`. Any `watch` anywhere still wins.
3. If something goes wrong, switch `flagbreaker_enabled` off in Flagsmith: every guard pauses at once.

### Settings

All chart values are commented in [`charts/flagbreaker/values.yaml`](charts/flagbreaker/values.yaml). The main ones:

| Value | Default | |
|---|---|---|
| `flagsmith.url` | `http://flagsmith-api.flagsmith:8000` | Flagsmith API, without `/api/v1` |
| `flagsmith.existingSecret` | empty | Secret with `apiKey`, `healthWebhookPath`, optional `webhookSecret` |
| `flagsmith.settingsEnvironmentKey` | empty | Empty means each guard's `spec.mode`, else watch |
| `flagsmith.defaultEnvironmentKey` | empty | For annotated workloads without `environment-key` |
| `security.requireNamespaceOptIn` | `true` | The namespace fence; keep it on |
| `syncPeriod` | `5s` | |
| `annotations.enabled` | `true` | Guards from workload annotations |
| `webhook.enabled`, `webhook.port` | `true`, `8082` | The receiver starts only with a secret |
| `dashboard.enabled`, `dashboard.port` | `false`, `8083` | Read-only web dashboard, no login; reach it with `kubectl port-forward -n <namespace> deploy/<release> 8091:8083` |
| `workloadLinkTemplate` | empty | Link to the workload in every Feature Health event |
| `replicaCount` | `1` | Keep 1; leader election makes extra replicas standbys |
| `resources` | 10m CPU, 64Mi request, 256Mi limit | |

With default-deny NetworkPolicies, allow ingress from Flagbreaker to guarded pods' metrics ports when using `spec.requests`.

### Upgrade

Helm installs CRDs once and never upgrades them. Apply the new CRD first:

```sh
kubectl apply --server-side --force-conflicts -f https://raw.githubusercontent.com/Pradyuman-aviator/flagbreaker/v0.2.0/charts/flagbreaker/crds/flagbreaker.dev_flagguards.yaml
helm upgrade flagbreaker oci://ghcr.io/pradyuman-aviator/charts/flagbreaker --version 0.2.0 -n flagbreaker-system --reuse-values
```

### Uninstall

Delete the FlagGuards first, while Flagbreaker still runs, so it clears their Feature Health and removes its finalizer; then `helm uninstall`. Guards left behind keep the finalizer until it's removed with `kubectl patch flagguard <name> -n <namespace> --type=merge -p '{"metadata":{"finalizers":null}}'`.

### Rollback

`helm rollback flagbreaker <revision> -n flagbreaker-system`. Flags Flagbreaker switched off stay off; restore them with the restore annotation or in Flagsmith.

### Monitoring

Scrape `:8080/metrics` (set `podAnnotations` for your Prometheus). Alert on `flagbreaker_trips_total` increases, and on `flagbreaker_check_errors_total`, which rises when Flagsmith can't be reached. Metric list: [API.md](API.md#metrics).

## Release pipeline

Pushing a `v*` tag runs [`release.yml`](.github/workflows/release.yml): builds and pushes `ghcr.io/<owner>/flagbreaker:<version>` and `:latest` (amd64, arm64), `ghcr.io/<owner>/checkout-demo:<version>`, and packages and pushes the chart to `oci://ghcr.io/<owner>/charts`. It uses the workflow's `GITHUB_TOKEN`; no other secret is needed. Cutting a release is a maintainer decision and isn't automated beyond the tag.

## Local demo

`bash hack/demo/up.sh` on any machine with Docker: see [README](README.md#try-it-in-8-minutes). It creates a kind cluster `flagbreaker-demo`, installs Flagsmith from its official chart, builds Flagbreaker and the demo app from source, and writes credentials to `.demo/` (git-ignored). Ports are bound to 127.0.0.1. `bash hack/demo/down.sh` removes it all.

## Project site

The landing page is [`site/index.html`](site/index.html), served as static assets from Cloudflare Workers ([`site/wrangler.jsonc`](site/wrangler.jsonc)), with security headers in [`site/_headers`](site/_headers). It is live at https://flagbreaker.adoranto737.workers.dev.

```sh
cd site
wrangler deploy        # needs `wrangler login` to the Cloudflare account
```

To show the demo video on the page, set `VIDEO_URL` near the bottom of `site/index.html` to a `https://www.youtube-nocookie.com/embed/<id>` URL and deploy again.
