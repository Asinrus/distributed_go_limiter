# Distributed Go Limiter

A distributed token-bucket rate limiter for Go, rewritten from bucket4j. Buckets share state through a pluggable store.

## Language

**Vendor**:
The external system a backend talks to (Redis, Postgres, MongoDB, etcd).
_Avoid_: provider

**Store**:
Our adapter over a vendor, implementing `core.CASStore` or `core.LockStore`.
_Avoid_: provider, driver

**Backend**:
The Go module that ships one store (e.g. `redisstore/`).
_Avoid_: provider

**Provider-swap**:
Changing the store behind a bucket without changing any rate-limiting logic (AC-46). Frozen wording; "provider" is retired everywhere else.
