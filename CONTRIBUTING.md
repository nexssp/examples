# Contributing Examples

- Keep examples small, deterministic, and runnable from the repository root.
- Use `.nflow` plus `nflow run` for workflow demonstrations whenever a Go host is not part of the contract.
- Keep host code only when it demonstrates host-owned state, transport wiring, or a Go-only API.
- Pin released dependency versions in standalone Go modules.
- Add or update the README next to a non-obvious example.
- Run `task check` before committing and `task ci` before pushing.
- Do not make product repositories import this repository.
