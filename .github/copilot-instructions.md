# .github/copilot-instructions.md

## Repository-wide Copilot guidance for Weavster

Weavster is a single-binary, message-oriented integration platform written in Go. The following guidelines describe how Copilot should approach this codebase:

### Build & Validation Flow

1. **Format**: Run `gofmt -l .` first - must print nothing
2. **Vet**: Run `go vet ./...` - must pass clean
3. **Lint**: Run `golangci-lint run` - must pass (fix issues, don't use `//nolint`)
4. **Test**: Run `go test -race ./...` - must pass
5. **Build**: Run `go build ./...` - must succeed

### Architecture Boundaries

- **Hexagonal (ports & adapters)**: Components depend only on Go interfaces (ports), never on concrete types from other packages
- **Layout**:
  - `cmd/weavster` - entrypoint binary
  - `internal/<module>` - private implementation
  - No `pkg/` tree; keep new code in `internal/` unless a public API is required
- **No CGo**: Must cross-compile to `linux/amd64`, `linux/arm64`, `darwin/arm64` as static binaries (`CGO_ENABLED=0`)

### Documentation & Claims

- **README.md** must reflect actual functionality - no aspirational statements
- **Copilot should verify claims** against:
  - Actual CLI behavior
  - Current README content
  - `specs/` requirements
  - `agent-docs/` documentation

### Security Boundaries

- **Auth & Authorization**: Preserve boundaries - do not add credentials, tokens, or PHI to source
- **Fixtures**: Never put real credentials or private data in test data
- **Documentation**: Do not claim features that don't exist in the composed runtime

### Testing Requirements

- **Unit/Integration**: Use the in-memory store (`:memory:`) or temp files
- **Black-box Tests**: Only restart the server if `WEAVSTER_TEST_POSTGRES_DSN` is set (CI `postgres` job)
- **Golden Files**: CLI output is pinned in `cmd/weavster/testdata/golden/` - update both source and golden files together

### Change Log

- Each commit must add a `CHANGELOG.md` entry under `[Unreleased]` with type (Added/Changed/Fixed/Removed)
- PR description must contain `Fixes #N` to close the related issue