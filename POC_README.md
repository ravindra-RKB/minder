# Local Remediation Proof of Concept (`feat/poc-local-remediation`)

Exploratory prototype for decoupled rule remediation rendering and local CLI dry-run/apply previews in Minder.

## What Changed

- `pkg/remediation/plan/plan.go`: `RemediationPlan`, `FileActionType`, `FileAction`, `RestAction`, and `HasMutations()`.
- `internal/engine/actions/remediate/pull_request/local_remediate.go`: `GenerateLocalRemediationPlan` and `ApplyLocalRemediationPlan` over `go-billy/v5` and `go-difflib`.
- `internal/engine/actions/remediate/pull_request/local_remediate_test.go`: In-memory `billy.Filesystem` unit test (`TestLocalRemediationPlan_Content`).
- `cmd/dev/app/rule_type/rttst.go`: `--remediate`, `--apply`, and `--worktree` flags for `mindev ruletype test`.
- `examples/local-remediation/`: Runnable `rule.yaml`, `profile.yaml`, and `entity.yaml` fixtures for local dry-run/apply testing.

## Run Verification Tests (Verified on Windows 11 & Ubuntu Linux)

```sh
# In-memory RemediationPlan diff test
go test -v -count=1 ./internal/engine/actions/remediate/pull_request/... -run TestLocalRemediationPlan

# Full pull_request, rest, and mindev ruletype suites (Linux)
go test -count=1 ./internal/engine/actions/remediate/pull_request/...
go test -count=1 ./internal/engine/actions/remediate/rest/...
go test -count=1 ./cmd/dev/app/rule_type/...
```

## Run CLI Dry-Run & Apply

```sh
# Build mindev
go build -o ./bin/mindev ./cmd/dev

# Dry-run unified diff preview (no disk writes)
./bin/mindev ruletype test \
  -r examples/local-remediation/rule.yaml \
  -p examples/local-remediation/profile.yaml \
  -e examples/local-remediation/entity.yaml \
  --remediate --worktree .

# Apply previewed changes to the local worktree
./bin/mindev ruletype test \
  -r examples/local-remediation/rule.yaml \
  -p examples/local-remediation/profile.yaml \
  -e examples/local-remediation/entity.yaml \
  --remediate --worktree . --apply
```
