# Prompts catalog

Reusable prompts for AI-assisted work in this Go service. Prompts are advisory: they tell an assistant what to do, never what the code actually does. `AGENTS.md` at the repository root is the canonical source for contributor rules, validation commands, and branch policy. When a prompt and `AGENTS.md` disagree, `AGENTS.md` wins.

## Intended users

Contributors using an AI coding assistant (Copilot, ChatGPT, Claude, or similar) inside this repository. The prompts fit the workflows this project actually uses: Go changes gated by `go vet` and tests, documentation that must match the code, and runtime paths that cross multiple components.

## How to select a prompt

Pick the prompt whose scope matches the task:

| Task | Prompt |
|---|---|
| Change Go code and prove it passes | [go-quality-gate.md](go-quality-gate.md) |
| Write or review documentation | [documentation-review.md](documentation-review.md) |
| Trace a flow through several components | [runtime-path-review.md](runtime-path-review.md) |

Read the prompt file, then paste it to the assistant with the task-specific inputs filled in. Keep the paste short: name the affected paths, the validation you expect, and the constraints below. Do not paste secrets, credentials, tokens, or patient data into any prompt.

## Constraints for every prompt

- No secrets, credentials, API keys, or PHI in prompts, commits, logs, or test fixtures.
- Prompts are advisory. Generated output is a draft until a human checks it against the code and the validation commands pass.
- Prompts point at `AGENTS.md` for canonical rules instead of duplicating CI configuration. If a command changes, update `AGENTS.md` first, then the prompt.
- Keep prompts specific to this Go service. Do not import prompts from other projects without adapting paths, commands, and runtime claims to what this repository actually does.
- Do not claim behavior the code does not have. If a path is not implemented, say so in the output instead of filling the gap with plausible text.

## Keeping the catalog current

When a validation command or a contributor rule changes, update `AGENTS.md` and then every prompt that repeats it. When a prompt stops matching the codebase, delete it rather than leaving stale guidance. Add a new prompt only when a workflow repeats often enough to justify one.
