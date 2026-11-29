# Changelog

All notable changes. Versions follow [Semantic Versioning](https://semver.org/); the chart and the image share a version.

## Unreleased

### Added
- **Read-only web dashboard.** `--dashboard-bind-address` (chart `dashboard.enabled`, off by default) serves every guard: whether Flagsmith serves its flag on, its phase and mode, request readings and timeline, refreshed every 2 s. Demo: `hack/demo/dashboard.sh`.
- Project site redesigned, with a dashboard section.
- **Trip on failing requests while every pod stays up.** `spec.requests` reads the workload's own Prometheus request counter from each pod (no Prometheus server) and trips when more than `maxErrorPercent` of requests fail with 5xx after a flag change. Recovery then also waits for requests to stop failing. Annotations `flagbreaker.dev/requests-port`, `requests-path`, `requests-metric`, `requests-status-label`.
- `flagbreaker_policy` can set `maxErrorPercent` per flag.
- `RequestsRead` condition and `status.requests`.
- Demo: shoppers making 5 checkouts a second, `new_payments` that fails payments, and `e2e-errors.sh`.

### Fixed
- An alert's recovery and a pods incident's recovery wait on failing requests only when requests were fine before the change.
- The minute before a change starts at the last verified recovery.
- Request limits set on a generated guard are kept.

### Docs
- README redesigned; added JUDGES, ARCHITECTURE, API, INTEGRATIONS, DEPLOYMENT, SECURITY, TESTING, BUSINESS, ROADMAP, CONTRIBUTING; the long README sections moved to `docs/guide.md`.
- Project site in `site/`, served from Cloudflare Workers.

## 0.2.0 (27 November 2026)

### Added
- **Put a bad remote config value back.** A new value on the environment default is blamed like a switch-on; act mode writes the previous value back and leaves the flag on.
- Incidents with both a switch-on and a new value undo both.
- `status.flagValue`, value changes in `lastFlagChange` and `trigger`; `flagbreaker_value_reverts_total`.
- Webhook value edits are kept apart from switches.
- Demo: `checkout_config` and `e2e-value.sh`.

### Fixed
- A fix that only half went through is finished on the next check.
- The guard re-arms at once after a value incident.
- Demo retries Flagsmith calls while Flagsmith is still starting.

## 0.1.0 (27 November 2026)

First release.

- `FlagGuard` custom resource and controller; decisions in the pure function `breaker.Decide`.
- Switches off the environment default and every enabled segment override in one versioned change, confirms it, restarts crashed pods and verifies recovery.
- Reports to Flagsmith Feature Health; trips on other providers' alerts and waits for them to clear; treats Dismiss as an acknowledgement.
- Signed `FLAG_UPDATED` webhooks; settings `flagbreaker_enabled`, `flagbreaker_mode`, `flagbreaker_policy` read with the Flagsmith Go SDK.
- Watch by default; change requests drop to watch; namespace fence `flagbreaker.dev/allowed-environments`.
- Guards from workload annotations; restore with `flagbreaker.dev/restore`.
- Helm chart, multi-arch image on GHCR, CI with a kind e2e.
- One-command demo on kind with self-hosted Flagsmith and pinned, checksummed tools.
