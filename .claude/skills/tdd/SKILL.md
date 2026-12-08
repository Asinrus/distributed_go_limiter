---
name: tdd
description: Test-first loop for this repo — red before green, one vertical slice at a time, tests at agreed seams. Use when adding or changing behaviour in any module.
---

# TDD

## Seams — where tests go
Test only through public seams, never internals:
- `core.Bucket` / `*core.ProxyManager` — behaviour of the algorithm.
- `core/storetest.Run` — store contract; every backend runs the same suite.
- An example's HTTP handler — the response a caller sees.
The ticket names the seams under test. If it doesn't, ask the orchestrator; do
not invent one.

## The loop
One behaviour per cycle, named `TestAC<id>_<Behaviour>`:
1. Write the test at the seam. Run it: `go test -run TestAC<id> ./...`.
2. It must fail for the expected reason. Wrong reason = fix the test first.
3. Minimal code to green. Nothing for the next test.
4. Next slice.
Never write all tests up front: bulk tests check imagined behaviour and go
insensitive to real changes. Refactoring is not part of the loop — it belongs
to review.

A test green on first run is wrong, or the behaviour already exists. Say which;
never ship a test that was never red.

## Good tests
- Expected values come from an independent source: a literal, a worked example
  from the spec or bucket4j. Never recompute them the way `state.go` does — that
  test passes by construction.
- Verify through the seam. No reading store bytes or `memstore` internals to
  check a result the API can show.
- One logical assertion; the name says WHAT, not HOW.

## Mocks
Fake only system boundaries:
- Time — `core.WithClock(now)` for distributed paths, `newLocalBucketClock`
  for local tests inside `core`; `storetest.Run` hands the factory a `now`.
- Vendor — never mocked when the real one can run: use real containers via
  testcontainers. A fake is allowed only for a case the real vendor cannot
  reproduce, and the test says why.
Never mock `core` types or your own collaborators. In `core`,
`NewInMemoryProxyManager` is the real reference store, not a mock.

## Evidence
The report quotes, per AC, the red run (command, failing test, failure line)
and the green run. No red evidence = not done.
Exception: pure refactors / mechanical changes with no new behaviour — say so,
existing tests stay green.
