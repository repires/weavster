# go-quality-gate.md

## Purpose
Guide contributors using an AI assistant to verify Go code changes pass the repository's quality gate before committing.

## Scope
- Go source files (`.go`)
- All changes that modify Go code
- Must pass `go vet`, `go test`, and documentation review

## Inputs needed from contributor
- Paths to changed Go files or directories
- Specific validation commands to run (e.g., `go test ./cmd/...`)
- Any expected output from validation commands

## Constraints
- All Go changes must pass `go vet` without errors
- `go test` must pass all tests with no failures
- Documentation must be updated to match code changes
- No secrets or credentials in prompts or generated output
- Prompt output is draft only; human must verify before commit

## Validation steps
1. Run `go vet` on all changed Go files
2. Run `go test` on all affected packages with coverage
3. Verify documentation matches code changes
4. Check that runtime paths are correct if applicable

## Expected output
- `go vet` returns no output (exit code 0)
- `go test` shows all tests passing with coverage summary
- Documentation diff is minimal and accurate

## References
- `AGENTS.md` for contributor rules
- Repository CI configuration for test matrix
- `go.mod` for module name