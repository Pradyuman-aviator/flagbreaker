# Users, value and sustainability

Flagbreaker is an open-source (Apache-2.0) project built for the Toggle Wars hackathon. It has **no users, customers, revenue or partnerships yet**, and nothing on this page should be read as traction. What follows is who it is for, why it matters to them, what they use today, and how the project could be sustained.

## The problem, with sources

- "SRE has found that roughly 70% of outages are due to changes in a live system." ([Google, *Site Reliability Engineering*, chapter 1](https://sre.google/sre-book/introduction/))
- On 12 June 2025, a policy change sent Google Cloud's Service Control into a global crash loop; Google wrote that the code path "did not have appropriate error handling nor was it feature flag protected", and the off switch took about 40 minutes to roll out fully. ([Google Cloud incident report](https://status.cloud.google.com/incidents/ow5i3PPK96RduMcb1SsW))
- On 18 November 2025, a configuration file that doubled in size made Cloudflare's network return 5xx errors until an earlier version of the file was put back. ([Cloudflare post-mortem](https://blog.cloudflare.com/18-november-2025-outage/))

Feature flags make changes reversible, but someone still has to notice the breakage and flip the flag back. Flagbreaker does that part, for flags.

## Who it is for

| User | Their situation | What Flagbreaker gives them |
|---|---|---|
| Platform / SRE team self-hosting Flagsmith on Kubernetes | Product teams ship behind flags; incidents from a flag flip are found by on-call, then someone finds the flag | A flag that breaks a workload goes off in seconds, with a timeline in Flagsmith and Kubernetes |
| Product engineer | Wants to ship behind a flag without being the one paged | Two annotations on the Deployment; watch first, act when trusted |
| Engineering manager / compliance | Needs a record of who changed what and what was undone | The timeline, Events, metrics and Feature Health history; change requests are never bypassed |

## What they use today

| Option | Gap Flagbreaker fills |
|---|---|
| On-call and a runbook | Depends on a person noticing, finding the flag and flipping it; Flagbreaker detected in 3–8 s and switched off in 0 s in our full e2e run |
| Argo Rollouts, Flagger | They watch deploys; a flag flip creates no new ReplicaSet |
| Grafana / Alertmanager → Flagsmith Feature Health | Marks the flag Unhealthy; nothing switches it off. Flagbreaker acts on those alerts too |
| Flagsmith Release Pipelines | Closed beta; turn a flag off on Unhealthy only while it waits in a pipeline stage; no recovery check on the workload |
| LaunchDarkly [guarded rollouts](https://launchdarkly.com/docs/home/releases/guarded-rollouts) | Automatic rollback on metric regressions, in a commercial SaaS; not available to self-hosted Flagsmith users |

## Why open source

Teams self-host Flagsmith to keep control of their infrastructure and data. A tool that holds an organisation API key and can switch flags off in production has to be readable and auditable by the team that runs it. Apache-2.0 lets companies run and change it without a contract.

## Adoption path

1. `helm install`, watch mode, no risk: it only reports.
2. Read a few incident timelines; tune `window`, `stableFor` and `maxErrorPercent`.
3. Switch the flags that matter to act through `flagbreaker_policy` in Flagsmith.

## Sustaining the project

These are options, not plans in motion:

- **Upstream it.** Offer it to the Flagsmith project as an official Kubernetes integration, or as the reference actuator for Feature Health.
- **Sponsorship** through GitHub Sponsors by teams that depend on it.
- **Support and hosting** for companies that want a maintained build, help tuning guards, or integration with their alerting, while the code stays open.

## Measures of success to track

GitHub stars and forks, Helm chart pulls from GHCR, issues from real clusters, and, for users, `flagbreaker_trips_total` against incidents found by people. None of these has been measured yet.
