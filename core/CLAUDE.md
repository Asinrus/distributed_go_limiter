# core

- Zero external runtime deps; transport-agnostic: no `net/http`, gRPC or middleware.
- Store failures surface as `core.ErrStore`; the caller picks fail-open vs fail-closed.
- `core/storetest` is stdlib `testing` only.
- v1 = single bandwidth per bucket. Deferred: multi-bandwidth, async, verbose
  diagnostics, optimization/batching, config replacement + versioning, grid providers.
- Time source: local buckets use a monotonic clock; distributed use wall-clock epoch
  (shared across nodes). The distributed clock is injectable via `WithClock`
  (a `core.ProxyOption`); `NewLocalBucket` takes no options — the local path
  injects through the unexported `newLocalBucketClock`, for tests in `core` only.
- Gotcha: `LocalBucket` ignores ctx and returns only argument/config errors
  (`ErrInvalidConfig`, consume-argument validation), never `ErrStore`
  (`core/bucket.go` Bucket doc, `core/local.go`).
