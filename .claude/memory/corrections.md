# Corrections Log

This file contains durable correction records for Weavster. Each entry documents a specific incorrect assumption or guidance that was corrected.

**Entry Schema:**
- **date**: ISO 8601 date when correction was made (e.g., 2026-12-13)
- **incorrect_assumption**: brief description of the wrong guidance/assumption
- **correction**: clear correct guidance
- **evidence**: source reference (issue, commit, document)
- **prevention_rule**: how to avoid repeating the error
- **verified**: true/false indicating if verified in production

**Example:**
- **date**: 2026-12-13
- **incorrect_assumption**: "Always use `git stash` for temporary changes"
- **correction**: "Use `git worktree` for temporary work; `git stash` is for stashing changes, not for preserving work in progress"
- **evidence**: Issue #78, CONTRIBUTING.md section 3.5
- **prevention_rule**: "Never use `git stash` for work-in-progress; use `git worktree` instead"
- **verified**: true

**Guidelines:**
- Do not include credentials, tokens, or PHI
- Resolved/obsolete guidance should be amended, not silently overwritten
- Entries must be useful without inventing project history