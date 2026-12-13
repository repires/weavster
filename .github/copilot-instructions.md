# Copilot Instructions

Weavster is a Go, single-binary, message-oriented integration platform.

## Quick start

- **Go version:** 1.22 (see `go.mod`)
- **Build:** `go build -o bin/weavster ./cmd/weavster`
- **Server entrypoint:** `cmd/weavster`
- **Layout:** `cmd/weavster` (entrypoint) · `internal/<module>` (private) · `pkg/` (exported libraries only)

Read `AGENTS.md` for the full coding guidelines and `CONTRIBUTING.md` for the development workflow. When they conflict with this file, `AGENTS.md` and `CONTRIBUTING.md` take precedence.

## Code style

- **No CGo.** The binary must cross-compile to `linux/amd64`, `linux/arm64`, and `darwin/arm64` as a single static binary. `import "C"` is a build failure.
- **Hexagonal (ports & adapters).** A component depends only on a Go interface (port), never another component's concrete type. Interface definitions live in the consuming package.
- **Simplicity first.** Minimum code that solves the problem. No speculative abstractions, no flexibility/configurability that wasn't requested.
- **Surgical changes.** Touch only what the task requires. Match existing style; don't refactor unrelated code.

## Validation

Run these gates before opening a PR:

```bash
gofmt -l .               # MUST print nothing
go vet ./...             # MUST pass clean
golangci-lint run        # MUST pass (fix, don't //nolint)
go test -race ./...      # MUST pass
scripts/check-coverage.sh  # MUST pass (every package >= 90%)
```

For focused work, prefer `go test ./path/to/pkg -race` first, then the full suite.

## Testing

- Tests use the Go `testing` package, table-driven.
- Unit and composed tests never require PostgreSQL: use the in-memory store or SQLite `:memory:`.
- Tests that restart the server need a durable store (PostgreSQL only, D-55); they run when `WEAVSTER_TEST_POSTGRES_DSN` is set and are skipped otherwise.
- When behavior changes, add or update tests covering the acceptance criteria, and update documentation.

## Documentation

- **User-facing docs live in `docs/`** (MkDocs). They explain how a user/operator uses Weavster — CLI flags, config keys, API endpoints, UI workflows — never how the code is structured.
- **Each feature needs:** a concrete example (command-line invocation, config snippet, or API call), expected output/behavior, and notes on common pitfalls.
- **Docs live alongside code changes.** A PR that adds a CLI flag also adds the flag's doc entry.
- **`README.md` reflects what exists now** — never aspirational. No roadmap/"coming soon" in the README.
- **Distinguish composed vs. package-only capabilities.** Do not claim a feature in docs or README unless it is wired into the `cmd/weavster` server. Package-only or stubbed capabilities exist under `internal/` but are not necessarily exposed through the composed binary; use the current README and CLI behavior as the user-facing source of truth.

## Contracts

Published contracts are generated from embedded sources. Edit the source, then run `go generate ./...` to refresh `agent-docs/`:

| Contract | Edit | Published copy |
|---|---|---|
| REST API | `internal/gateway/openapi.yaml` | `agent-docs/openapi.yaml` |
| Flow definition schema | `internal/flowdef/flow.schema.json` | `agent-docs/schemas/flow.schema.json` |

A new API route must be added to `openapi.yaml`. CLI output is pinned by golden files in `cmd/weavster/testdata/golden/`; a new CLI command needs a case in `cmd/weavster/golden_test.go` (run `go test ./cmd/weavster -run TestCLIGolden -update` after an intended output change).

## Security and privacy

- **Preserve auth and authorization boundaries.** Do not weaken or bypass authentication/authorization checks.
- **No secrets in source.** Do not add credentials, tokens, API keys, or PHI (protected health information) to source code, test fixtures, or documentation. Use environment variables or config files outside the repo.
- **No PHI in logs or examples.** Synthetic example data only; never paste real patient data.

## Changelog

Each commit adds an entry to `CHANGELOG.md` under `[Unreleased]` (Added/Changed/Fixed/Removed), and `README.md` is updated to reflect what exists now.

## Principles

From `AGENTS.md`:

1. **Think before coding.** State assumptions explicitly. If uncertain, ask. Surface tradeoffs.
2. **Simplicity first.** Minimum code that solves the problem.
3. **Surgical changes.** Touch only what you must.
4. **Goal-driven execution.** Define success criteria and verify with tests.
