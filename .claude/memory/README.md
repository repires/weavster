# Correction Capture

This directory stores durable correction records for Weavster. Each record documents a specific incorrect assumption or guidance that was corrected.

**Entry Schema (for .claude/memory/corrections.md):**
- **date**: ISO 8601 date when correction was made
- **incorrect_assumption**: brief description of the wrong guidance/assumption
- **correction**: clear correct guidance
- **evidence**: source reference (issue, commit, document)
- **prevention_rule**: how to avoid repeating the error
- **verified**: true/false indicating if verified in production

**Guidelines:**
- Do not include credentials, tokens, or PHI
- Resolved/obsolete guidance should be amended, not silently overwritten
- Entries must be useful without inventing project history