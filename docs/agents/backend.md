# Backend context

Shared by `redisstore`, `pgstore`, `mongostore`, `etcdstore`.

- New backend: implement `core.CASStore` **or** `core.LockStore`, then
  `core.NewCASProxyManager` / `core.NewLockProxyManager`, then run `storetest.Run` against it.
- A backend with store-level settings of its own defines an `Option` type and a
  `WithProxyOption` to forward core's (redisstore, pgstore, etcdstore); one with none
  takes `core.ProxyOption` directly (mongostore). Both shapes are correct.
- `testcontainers-go` v0.33.0 has no `TerminateContainer` helper — use `ctr.Terminate(ctx)`.
- Container suites need the user's podman socket
  (`systemctl --user enable --now podman.socket`); a "Cannot connect … podman.sock"
  error means the socket is down. Setup details: `.claude/commands/verify.md`.
