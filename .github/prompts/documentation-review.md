# documentation-review.md

## Purpose
Guide contributors using an AI assistant to write or review documentation that matches the actual codebase.

## Scope
- Markdown documentation under `docs/`
- README files
- In-code comments that serve as documentation
- CHANGELOG entries

## Inputs needed from contributor
- Documentation files to review or create
- Corresponding code files the documentation describes
- Expected user-facing behavior from the code

## Constraints
- Documentation must reflect actual code behavior, not aspirational behavior
- If a path or feature does not exist, state that explicitly rather than documenting it as if it does
- No secrets, credentials, or PHI in documentation
- Prompt output is draft only; human must verify against running code
- Follow repository style (see `AGENTS.md`)

## Validation steps
1. Read the code files the documentation references
2. Compare documented behavior to actual code behavior
3. Flag any discrepancies (missing features, changed signatures, removed paths)
4. Verify cross-references resolve to existing files/headings
5. Check that CHANGELOG entry under `[Unreleased] > Added` describes the user-facing change

## Expected output
- List of discrepancies between documentation and code
- Corrected documentation draft with accurate paths and behavior
- CHANGELOG entry draft if applicable

## References
- `AGENTS.md` for contributor rules
- `docs/agent-onboarding.md` for onboarding content expectations
- Repository root README for project overview