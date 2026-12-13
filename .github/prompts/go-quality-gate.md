# go-quality-gate.md

## Purpose
Guide contributors using an AI assistant to verify Go code changes pass the repository's quality gate before committing.

## Scope
- Go source files (`.go`)
- All changes that modify Go code
- Must pass the gate in `AGENTS.md` before committing
## Inputs needed from contributor
- Paths to changed Go files or directories
- Specific validation commands to run (e.g., `go test ./cmd/...`)
- Any expected output from validation commands

## Constraints
- `gofmt -l .` prints nothing, `go vet ./...` passes clean, `golangci-lint run` passes (fix findings, do not add `//nolint` to silence them), and `go test -race ./...` passes — the canonical gate in `AGENTS.md`; narrow test runs to affected packages while iterating, then run the full gate once before committing
- Documentation must be updated to match code changes
- No secrets, credentials, or PHI in prompts or generated output
- Prompt output is draft only; human must verify before commit
## Validation steps
1. Run the gate from `AGENTS.md` (narrow `go test -race` to affected packages while iterating):

   ```bash
   gofmt -l .          # MUST print nothing
   go vet ./...        # MUST pass clean
   golangci-lint run   # MUST pass (fix, don't //nolint)
   go test -race ./... # MUST pass
   ```
2. Verify documentation matches code changes
3. Check that runtime paths are correct if applicable

## Expected output
- `gofmt -l .` prints nothing; `go vet ./...` and `golangci-lint run` exit 0 with no findings
- `go test -race ./...` shows all tests passing
- Documentation diff is minimal and accurate

## References
- `AGENTS.md` for contributor rules
- Repository CI configuration for test matrix
- `go.mod` for module name