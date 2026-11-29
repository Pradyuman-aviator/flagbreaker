# Roadmap

What could come next, roughly in order. Nothing here is built yet; [CHANGELOG.md](CHANGELOG.md) lists what is.

## Next release (0.3.0)

- Release request checking (`spec.requests`), already on `main`.
- Run `govulncheck`, `gosec` and an image scan in CI; sign images with cosign; publish an SBOM.
- An optional NetworkPolicy in the chart.
- End-to-end run on macOS and Apple Silicon.

## After that

- **Segment rollouts.** Track changes to segment overrides, such as a `% Split` segment, not only the environment default.
- **Metrics from Prometheus.** Read error rates and latency with a PromQL query, as an alternative to reading pods directly; count latency, not only 5xx.
- **Progressive re-enable.** After a fix, turn the flag back on for one segment first and widen it while the workload stays healthy.
- **Notifications.** Slack or PagerDuty on a trip, beside Feature Health.
- **Multi-cluster.** One flag guarded by workloads in several clusters, with one switch-off.
- **More Flagsmith versions** tested in CI, as Feature Health and `/api/__future__` leave beta.

## Ideas we're not sure about

- Running outside Kubernetes (VMs, serverless), reading health from an HTTP endpoint.
- Upstreaming into Flagsmith as an official integration.

Want one of these, or something else? Open a [feature request](https://github.com/Pradyuman-aviator/flagbreaker/issues/new?template=feature_request.md).
