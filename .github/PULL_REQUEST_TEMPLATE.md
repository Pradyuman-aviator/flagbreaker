## What and why

## How it was tested
- [ ] `go test -race ./...`
- [ ] `go vet ./...` and `gofmt -l .` clean
- [ ] `make generate` run if `api/v1alpha1` changed, and the CRD committed
- [ ] `shellcheck` clean if scripts changed
- [ ] `bash hack/demo/e2e-all.sh` if the controller's behaviour changed (CI runs it too)

## Docs
- [ ] README, docs/ or API.md updated where behaviour, settings or annotations changed
- [ ] CHANGELOG.md entry under Unreleased
