# Correction capture

This directory holds the durable record of corrections made to earlier
assumptions, claims, and guidance in this repository. Its purpose is one
thing: a mistake that was found and fixed once must not be made again because
the reason for the fix was lost.

The log itself is [`corrections.md`](corrections.md), in this directory.
Read it before repeating a claim it covers.

## When to add an entry

Add an entry in the same change that lands the correction, when any of these
happens:

- A test, a reviewer, or a user shows that an assumption, a status claim, or a
  documented rule in this repository is wrong.
- A document in this repository turns out to describe code or behaviour that
  no longer exists, or never existed.
- A change fixes a defect whose root cause was a wrong belief about a path,
  a decision, or a contract, and the next person to touch that area would
  reasonably make the same wrong belief again.

Do not add entries for session scratch notes, throwaway experiments, or
preferences nobody acted on. Routine bug fixes with a purely local cause do
not need an entry.

## Entry schema

One entry per correction, newest first. Keep the entry compact: each field
gets one short paragraph or a few short lines.

| Field | Meaning |
|---|---|
| Date | `YYYY-MM-DD` the correction was made. |
| Incorrect assumption | What was believed, and where (file, claim, or decision). |
| Correction | What is true instead. |
| Affected path or decision | The file path, module, or decision record the correction applies to. |
| Root cause | Why the wrong belief formed or survived (stale doc, unchecked claim, renamed path). |
| Durable rule | The prevention rule a future agent or maintainer must follow. |
| Verification | How the correction was checked: test name, command, or file inspected. |

Example shape (illustrative only, not a real entry):

```markdown
## YYYY-MM-DD — short title

- **Incorrect assumption:** …
- **Correction:** …
- **Affected path or decision:** …
- **Root cause:** …
- **Durable rule:** …
- **Verification:** …
```

## What must never go in an entry

- Credentials, tokens, password hashes, private keys, or connection strings.
- PHI, message content, or patient-identifying data of any kind.
- Incident data, production hostnames, or data copied from a production
  system.

Refer to a secret or a system by its role or file name when it must be named
at all. If a correction cannot be described without such data, describe only
the rule it produced and leave the detail out.

## Amending and retiring entries

Entries are append-mostly. When later evidence supersedes an entry, amend
that entry in place: add a dated supersession note naming the newer evidence.
Never silently rewrite an entry's date, assumption, or correction text, and
never delete an entry outright — a deleted entry leaves no trace that the
wrong belief ever existed, which is the failure this log exists to prevent.

An entry whose durable rule no longer applies is marked retired in place:
append one line, `Retired YYYY-MM-DD: superseded by <pointer to the new rule
or entry>`. The rest of the entry stays as written.

## Relationship to other records

- `CHANGELOG.md` records what changed in each release. This log records why
  an earlier belief was wrong. An entry may point at a changelog line or a
  PR that carries the fix; it does not replace either.
- Decision records and specs remain the source of truth for what the system
  should do. When a correction contradicts one, surface the conflict (see
  `CONTRIBUTING.md`) instead of resolving it in this log.
