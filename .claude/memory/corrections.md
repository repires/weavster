# Corrections

Durable record of corrections to earlier assumptions, claims, and guidance.
The schema and the rules for adding, amending, and retiring entries are in
[`README.md`](README.md) in this directory. Newest first.

The first entry backfills a correction already recorded in
[`CHANGELOG.md`](../../CHANGELOG.md); it is the seed entry, not a new finding.

## 2026-09-26 — `golangci-lint run` was not green at the P0 scaffold

- **Incorrect assumption:** The P0 scaffold entry in `CHANGELOG.md` claimed
  `go build ./...`, `go test ./...`, `go vet ./...`, and `golangci-lint run`
  were all green. The lint gate was in fact not green at that point
  (correction #107).
- **Correction:** `golangci-lint run` did not pass until #143 ("Phase 0: CI
  quality gates, lint fixes, and 90% coverage", merged 2026-09-26) landed the
  lint fixes and made the gate real.
- **Affected path or decision:** `.golangci.yml` and the CI gate set
  (`gofmt`, `go vet`, `golangci-lint run`, `go test -race`) named in
  `AGENTS.md` and `CONTRIBUTING.md`.
- **Root cause:** A status claim was written from the intended gate set
  before the lint configuration had been run clean against the scaffold.
- **Durable rule:** A gate may be called green in `CHANGELOG.md`, a PR body,
  or a status note only after the gate command itself has been run and
  observed passing on the tree being described. Intended gates are described
  as intended, not as passing.
- **Verification:** `CHANGELOG.md` P0 scaffold entry carries the correction
  note citing #107 and #143; #143 merged 2026-09-26 with the lint fixes.
