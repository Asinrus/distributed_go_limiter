# examples

- `net/http` lives here, not in `core`.
- One deliberately un-abstracted `main` per backend, no shared package, so the library
  call is never one hop from `main()`. A behaviour change is applied to every example.
- Error responses use fixed strings (`internal error`, `rate limiter unavailable`,
  `rate limit exceeded`); the underlying error is logged, never sent (it carries the
  client IP). 429 sets `Retry-After` (AC-65/66; `examples/*/main_test.go`).
- `e2e/k6/run-sandbox.sh` is the `tester`'s black-box run.
