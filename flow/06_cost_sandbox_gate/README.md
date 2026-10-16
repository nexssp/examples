# Flow + Cost Gate + Sandbox

This example is a workflow-only integration. No Go host, `go.mod`, or `go.sum` is required.

## Run

From a checkout with the `nflow` CLI installed:

```bash
nflow run workflow.nflow
```

The CLI automatically provides Flow's native bundles. The two external adapters are resolved from the `@require` declarations in `workflow.nflow` and loaded into the generated harness.

## What the workflow demonstrates

1. Cost creates a memory ledger with a `1_000_000` micro-USD budget.
2. The Cost Gate reserves `250_000` micros before the protected action.
3. Sandbox validates the named `quality` profile and the `go` executable.
4. The mock engine executes the deterministic `go test ./...` command.
5. The reservation is committed on success and released on denial, cancellation, or failure.

The workflow uses `engine: "mock"`, so Docker and Podman are not required. The mock engine is intended for deterministic examples and tests.

## Why the `nexssflow` suffix is present

`cost` and `sandbox` are separate optional modules, not Flow native bundles. Their root packages contain domain contracts and engines; their `nexssflow` subpackages are the Flow adapters that export `Bundle` and register the `.nflow` actions/modifiers. Therefore the correct targets are:

```nflow
@require github.com/nexssp/cost/nexssflow v0.4.0 { ... }
@require github.com/nexssp/sandbox/nexssflow v0.2.0 { ... }
```

The suffix is not an extra runtime feature and is not related to native bundle loading; it selects the adapter package.

## Production variant

Replace the Cost backend with `postgres` and the Sandbox engine with `docker` or `podman`, then provide the corresponding credentials and runtime configuration. Do not use `inprocess` for untrusted commands.
