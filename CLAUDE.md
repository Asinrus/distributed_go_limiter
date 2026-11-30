# CLAUDE.md

Guidance for working in this repository.

## What this is
A distributed **token-bucket** rate limiter for Go, rewritten from
[bucket4j](https://github.com/bucket4j/bucket4j) — its semantics carried across,
not its code transliterated, so a difference from the Java is not by itself a bug
(see `docs/adr/0018-deliberate-deviations-from-bucket4j.md`). **Primary design
goal: swap the store (local ↔ Redis ↔ Postgres ↔ MongoDB ↔ etcd) without changing
any rate-limiting logic** — the `core.Bucket` API and all calling code stay
identical; only the constructor differs.

Key idea inherited from bucket4j: **the token math never runs in the store.** The
store is a dumb byte-blob KV with one concurrency primitive (compare-and-swap, or a
row lock). The client reads bytes → runs the math in `core` → writes bytes back
atomically. So the algorithm lives once, in `core`.

## Process & context
Work items are GitHub issues (see `docs/agents/issue-tracker.md`); ratified
decisions are ADRs in `docs/adr/`; the glossary is `CONTEXT.md`. User-facing
backend docs are in `docs/client/`.

Idea to ship: `/grill-with-docs` → `/to-spec` → `/to-tickets` → implement per
ticket.

## Invariants the layout must keep
The root is a `go.work` workspace, **not** a module — build/test per module.

- `core` has **zero external runtime deps** and is **transport-agnostic**: no
  `net/http`, no gRPC, no middleware. Store failures surface as `core.ErrStore`
  and the caller picks fail-open vs fail-closed.
- `core/storetest` is stdlib `testing` only. Every backend runs the SAME suite;
  this is how provider-swap (AC-46) is proven.
- `examples/` has one `main` per backend and is where `net/http` lives. It is
  deliberately un-abstracted — no shared package between them — so the library
  call is never one hop away from `main()`.

## Conventions
- **TDD, tests first.** The acceptance criteria are the contract; each has a
  stable ID referenced from the test name (`TestAC12_...`). There is no standing
  AC registry — `grep -rn 'AC-'` is the index (and the way to find the next free
  ID; check open PRs too) — and the shared `core/storetest` suite is their
  executable form.
- **Comments earn their place.** Godoc on every exported symbol, plus comments that
  explain a *why* the code cannot. No restating the code, no tutorial narrative.
  A deliberate trade-off gets a comment naming its limit and what would justify
  revisiting it.
- **v1 = single bandwidth per bucket.** Deferred: multi-bandwidth, async, verbose
  diagnostics, optimization/batching, config replacement + versioning, grid providers.
- New distributed backend = implement `core.CASStore` **or** `core.LockStore`, then
  `core.NewCASProxyManager` / `core.NewLockProxyManager`, then run `storetest.Run` against it.
  A backend with store-level settings of its own defines an `Option` type and a
  `WithProxyOption` to forward core's (redisstore, pgstore, etcdstore); one with none
  takes `core.ProxyOption` directly (mongostore). Both shapes are correct.
- Time source: local buckets use a monotonic clock; distributed use wall-clock epoch
  (shared across nodes). The distributed clock is injectable via `WithClock`
  (a `core.ProxyOption`); `NewLocalBucket` takes no options — the local path
  injects through the unexported `newLocalBucketClock`, for tests in `core` only.

## Go version
The `go` directive is per module: each `go.mod` states the floor its own
dependencies force and nothing higher; `go.work` is the highest member. No
`toolchain` directive. The floor is derived, never chosen: raise a module only
when a named dependency version forces it. Measure with `GOWORK=off`, and never
`go mod tidy` to find out. See `docs/adr/0024-go-directive-is-per-module.md`.

The CI `setup-go` pin is a separate knob: the newest patch of the oldest Go line
still receiving security fixes, never below the highest directive. Do not move
it with a directive or the reverse. See
`docs/adr/0023-ci-toolchain-pin-tracks-a-supported-release-line.md`.

## Build & test
Run `/verify` — it discovers the workspace modules, runs the suite, and routes
failures to the investigator. Gotchas for running `go` by hand:

- Go is userspace. A stale `GOROOT`/`GOBIN` from a version manager fails every
  build with an error that does not name itself as the cause, so prefix commands
  with `unset GOROOT GOBIN && export PATH="$HOME/.local/go/bin:$PATH" GOTOOLCHAIN=local`.
- Build **per module** (`cd core && go build ./...`), not `go build ./...` from root.
- Do NOT set `GOFLAGS=-mod=mod` inside the workspace (it errors).
- The four container-backed modules need a Docker-compatible runtime; podman
  setup is in `.claude/commands/verify.md`.
- `testcontainers-go` v0.33.0 has no `TerminateContainer` helper — use `ctr.Terminate(ctx)`.

## Agent skills

### Issue tracker

GitHub Issues on `Asinrus/distributed_go_limiter`, via `gh`. See `docs/agents/issue-tracker.md`.

### Triage labels

Default vocabulary (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: `CONTEXT.md` at the root plus `docs/adr/`. See `docs/agents/domain.md`.
