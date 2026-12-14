# CLAUDE.md

## What this is
A distributed **token-bucket** rate limiter for Go, rewritten from
[bucket4j](https://github.com/bucket4j/bucket4j) — its semantics carried across,
not its code transliterated, so a difference from the Java is not by itself a bug
(see `docs/adr/0018-deliberate-deviations-from-bucket4j.md`). The design goal is
provider-swap: change the store (local, Redis, Postgres, MongoDB, etcd) and the
`core.Bucket` API and all calling code stay identical; only the constructor
differs.

## Map
| Path | What | Read first / skip |
|------|------|-------------------|
| `REVIEW.md` | Every rule a change is checked against | Read first, before writing or reviewing code |
| `CONTEXT.md` | Glossary | Read first |
| `ai-context/README.md` | Roles, process, ticket shape | Read first when orchestrating |
| `core/` | Algorithm, `Bucket` API, store interfaces, in-memory store | Read first for any library change |
| `core/storetest/` | Conformance suite every store runs | Read when touching a store |
| `redisstore/`, `pgstore/`, `mongostore/`, `etcdstore/` | One backend each | Read only the one you touch |
| `examples/` | One HTTP `main` per backend | Read for HTTP-facing changes |
| `e2e/k6/` | Tester's black-box sandbox | Skip unless testing |
| `docs/adr/` | Ratified decisions | Read the ones the ticket cites |
| `docs/client/` | Consumer docs, one per backend | Read when user-visible behaviour changes |
| `docs/agents/` | Tracker, label and domain settings for skills | Skip; the skills load them |
| `ai-context/done/` | Task files from the retired file tracker | Skip |
| `.claude/agents/` | Role definitions | Read your own role |

## Task routing
| Task | Go to |
|------|-------|
| Idea to tickets | `/grill-with-docs` → `/to-spec` → `/to-tickets`, then `.claude/agents/architect.md` |
| Implement a ticket | `.claude/agents/dev.md`, then `.claude/skills/review/SKILL.md` from a separate session, then `.claude/agents/tester.md` |
| Bug or failing test | `.claude/agents/investigator.md` |
| Run the suite | `/verify` (`.claude/commands/verify.md`) |
| Write code | `.claude/agents/dev.md` + `.claude/skills/tdd/SKILL.md` + `REVIEW.md` |
| Review a branch | `.claude/skills/review/SKILL.md`, from a session that did not write the diff |

## Build gotchas
Run `/verify`. For running `go` by hand:

- Go is userspace. A stale `GOROOT`/`GOBIN` from a version manager fails every
  build with an error that does not name itself as the cause, so prefix commands
  with `unset GOROOT GOBIN && export PATH="$HOME/.local/go/bin:$PATH" GOTOOLCHAIN=local`.
- The root is a `go.work` workspace, not a module: build **per module**
  (`cd core && go build ./...`), not `go build ./...` from root.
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
