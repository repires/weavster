# runtime-path-review.md

## Purpose
Guide contributors using an AI assistant to review a request or code path end-to-end through composed components before changing it.

## Scope
- End-to-end flows that cross multiple packages or services
- Runtime paths involving HTTP handlers, business logic, and data layers
- Composed behavior (not single-function logic)

## Inputs needed from contributor
- Entry point (HTTP route, CLI command, function)
- Components involved in the path
- Expected behavior at each step
- Any known edge cases or failure modes

## Constraints
- Trace the actual code path; do not assume behavior from names alone
- Do not claim existing behavior exceeds what the code implements — if a hop is stubbed, missing, or planned, say so
- No secrets, credentials, or PHI in prompts or generated output
- Prompt output is advisory; a human must confirm each hop against the source
- Canonical contributor rules live in `AGENTS.md`; do not duplicate them here

## Review steps
1. Identify the entry point and follow the call chain through each component
2. For each hop, note: inputs received, transformation applied, outputs produced, errors returned
3. Check error propagation: does each layer surface failures or swallow them?
4. Check for missing hops: where does the path end, and what happens there?
5. Note any place where the documentation or a test claims behavior the code does not have

## Validation commands
Run the tests that exercise this path (from `AGENTS.md`), narrow to affected packages while iterating, then full gate before commit:

```bash
go test -race ./internal/<pkg>/...  # narrow while iterating
go test -race ./...                 # full gate in AGENTS.md
```

## Expected output
- Ordered map of the path: entry → component → component → exit, with file:line for each hop
- List of gaps between claimed and actual behavior
- List of error paths and how each is handled
- Minimal change proposal (if the contributor asked for one), scoped to the affected hops

## References
- `AGENTS.md` for contributor rules and validation commands
- `docs/agent-onboarding.md` for the runtime map and package layout
