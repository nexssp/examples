# Nexss Ecosystem Examples

Central, runnable examples for the Nexss ecosystem.

This repository is intentionally separate from the implementation repositories. It may depend on `kernel`, `flow`, `ai`, `transport`, `cost`, `sandbox`, `validation`, and `observability`, but none of those repositories depend on this repository.

## Layout

| Directory | Scope |
|---|---|
| `kernel/` | Kernel actions, resilience, composition, DAG, locking, and streams |
| `flow/` | NFlow language, compiler, runner, and CLI workflows |
| `ai/` | AI workflows, typed tool specifications, and structured output |
| `transport/` | HTTP, CLI, worker, cron, NATS, and multi-transport examples |
| `cost/` | Cost ledger and backend examples |
| `sandbox/` | Sandbox engines, policies, and Flow integration |
| `validation/` | Validation package examples |
| `observability/` | Runtime and LLM telemetry examples |

## Principles

Examples are added only after the underlying contract and end-to-end test work. Workflow demonstrations should use `.nflow` plus `nflow run` whenever a Go host is not part of the contract. Go hosts remain only where they demonstrate host-owned state, transport wiring, or a Go-only API. External module versions must be pinned in standalone examples, and product repositories must never depend on this repository.

## Running examples

Install the Flow CLI when running `.nflow` workflows:

```bash
go install github.com/nexssp/flow/cmd/nflow@latest
```

Then run a workflow directly:

```bash
nflow run flow/00_flow_basics/01_logs_and_debug.nflow
nflow run flow/06_cost_sandbox_gate/workflow.nflow
nflow run ai/01_tool_specs.nflow
```

For Go examples, follow the README in the relevant directory or run the module-local command from that directory. Adapter-specific Flow sources live directly under `nflows/`, for example `cost/nflows/` and `observability/nflows/`; there is no nested `examples/` directory inside this repository.

## Verification

```bash
task lint
task test
task examples:nflow
```

The central repository is an integration surface. Product repositories remain responsible for unit tests, contract tests, and self-tests for their own packages.
