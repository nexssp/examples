# Kernel Examples

Runnable, self-contained lessons for `github.com/nexssp/kernel` v1.0.0.
Each directory is one `package main` with one idea, runs in under a second,
exits `0`, and prints deterministic output. Copy any `main.go` into your
editor as a starting point -- that is the point.

This directory is a single Go module (`github.com/nexssp/examples/kernel`)
that pins `nexssp/kernel v1.0.0`, so `task go:test` compiles every example
and runs the tests of `11`–`13` without extra setup.

## Run one

```sh
cd kernel
go run ./00_hello_action
```

## The ladder

| # | Example | Teaches |
|---|---|---|
| 00 | `hello_action` | The 30-second path: one typed action, one `Do`, one typed error |
| 01 | `ai_dag_pipeline` | Deterministic DAG: parallel layers, namespaced outputs |
| 02 | `resilient_action` | One chain, five middleware: timeout, retry, cache, dedup, hooks |
| 03 | `composition_and_fanout` | Composing actions as pipes and typed fan-out |
| 04 | `fenced_distributed_lock_failover` | Fenced lock: a stale lease cannot authorize a write |
| 05 | `parallel_scatter_gather_recovery` | Bounded-concurrency fan-out with partial-failure recovery |
| 06 | `pure_streaming_pipeline` | O(1)-memory streaming end to end |
| 07 | `hierarchical_nested_dag` | A compiled DAG embedded as a node of a parent DAG |
| 08 | `thundering_herd_coalescing` | Singleflight dedup: 50 calls, 1 hit |
| 09 | `retry_policies` | Retry-safe vs retry-SDK vs idempotent, side by side |
| 10 | `observe_lifecycle` | Observation events: retry, cache hit/miss, success, error |
| 11 | `lazy_etl_stream` | Lazy ETL: filter a firehose with O(1) memory |
| 12 | `stream_action_crossover` | Streaming interception calling back into unary actions |
| 13 | `resilient_mod_host` | Saga rollback + panic guard around a crashing plugin |
| 14 | `state_machine_guard` | `Allow(from, to...)` transitions; invalid moves leave the entity untouched |
| 15 | `ringbuf_lockfree` | Lock-free MPMC ring: 64B cache-line slots, exactly-once, memory-budget guard |
| 16 | `atomic_write_secret` | `xfs.WriteFileAtomic` + `secret.Value`: redacted everywhere, plaintext once |
| 17 | `broadcast_topic` | Snapshot broadcast: private cursors, fast-forward on overrun |

## Reading order

`00` first, then `02` (the middleware workhorse), then `01`/`07` (DAG),
then whichever resilience lesson fits your problem. Streams (`06`, `11`, `12`)
form their own thread. `14`–`17` cover the primitives under the actions:
state, hot-path queues, disk, and fan-out.

## Principles

- One example, one concept; if two ideas are shown, the second is in a comment.
- No example exceeds ~150 lines; narrative is in the output, not in prose.
- Every example is checked by `go build ./...`, `go vet ./...`, and `go test ./...`
  (the repo's `task go:test` picks this module up automatically).
- Examples lag the kernel only when kernel's own README already documents the
  feature -- file an issue against `nexssp/examples` rather than vendoring a
  partial copy of kernel docs.
