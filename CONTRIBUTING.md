# Contributing

Thanks for helping. Bug reports from real clusters, and runs of the demo on macOS and Apple Silicon, are the most useful contributions right now.

## Set up

You need Go 1.26, Docker, bash, curl and jq. `make tools` downloads pinned kind, kubectl and helm into `./bin`, checked against SHA-256 values in [`hack/tools.sh`](hack/tools.sh).

```sh
make test          # go test ./...
make generate      # after changing api/v1alpha1: deepcopy code and the CRD
make demo          # kind + self-hosted Flagsmith + Flagbreaker + the demo shop
make demo-test     # every end-to-end scenario
make demo-down
```

## Where things live

[ARCHITECTURE.md](ARCHITECTURE.md) maps the packages. Decision rules belong in [`internal/breaker/decide.go`](internal/breaker/decide.go), which is a pure function: add a case to `decide_test.go` for every rule you add or change. Whole-incident behaviour is tested in [`internal/controller`](internal/controller/controller_test.go) against a fake Flagsmith.

## Before you open a pull request

- `go test -race ./...`, `go vet ./...` and `gofmt -l .` are clean.
- `make generate` was run if the API changed, and the CRD in `charts/flagbreaker/crds/` is committed (CI checks the diff).
- `shellcheck` passes for changed scripts.
- Docs are updated where behaviour, settings, annotations or metrics changed, with a CHANGELOG entry under Unreleased.
- No secrets, environment keys, kubeconfigs or `.demo/` contents in the diff.

Commit messages follow the existing style: `area: what changed, in plain words` (for example `breaker: trip on failing requests after a flag change`).

## Safety rules for changes

Flagbreaker switches flags off in production, so changes keep these properties, and tests prove them:

- Watch stays the default, and the most cautious mode wins.
- Change requests are never bypassed.
- The namespace fence is never weakened by default.
- Identity overrides and experiments are never changed.

## Security issues

Don't open a public issue; see [SECURITY.md](SECURITY.md).

## Licence

By contributing you agree your contributions are licensed under [Apache-2.0](LICENSE).
