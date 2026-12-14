# ai-context

Entry point for AI agents / contributors working on this repo: the process, roles,
and progress. This folder is **committed**, alongside `docs/adr/` (ratified
decisions) — see below for why that replaced the old local-only `docs/internal/`.

## Project in one line
A distributed **token-bucket** rate limiter, rewritten from bucket4j. `core` owns
the algorithm + `Bucket` API; storage providers (local, Redis, Postgres, MongoDB,
etcd) implement a tiny `Store`. **Primary goal: swap the provider without
changing rate-limiting logic** — the same conformance suite (`core/storetest`)
passes against all five.

## What lives where
| Path | Contents |
|------|----------|
| `ai-context/README.md` | This guide. |
| GitHub Issues | Every open work item (dev or investigation), one issue per ticket, with triage labels and native "blocked by" edges — see "Tickets" below and `docs/adr/0025-work-items-live-in-github-issues.md`. |
| `ai-context/done/` | History: task files gated under the retired file tracker. Nothing new is added. |
| `docs/adr/` | One file per ratified decision that's hard to reverse, surprising without context, and the result of a real trade-off — see `docs/adr/0025-work-items-live-in-github-issues.md`. |
| `docs/client/` | User-facing backend docs (`redis.md`, `postgres.md`, `mongodb.md`, `etcd.md`). |
| `.claude/agents/` | `architect.md`, `dev.md`, `investigator.md`, `tester.md` — the roles below, in executable form. |
| `.claude/commands/` | `/verify` — full suite across every workspace module; dispatches the investigator on failure. |
| `CLAUDE.md` | Layer-1 map: what this is, where things are, which role or skill a task goes to, build gotchas. **Ownership is split by section, because the file is two documents:** Map and Build gotchas follow the code, so **Dev** updates them in the same change that moves the code; What this is and Task routing record ratified process, so **the Architect** owns them. Either role fixes a plainly false claim in the other's section rather than leaving it to rot. |
| `REVIEW.md` | Every rule a change is checked against, by Dev before handing off and by the reviewer after. |
| `.claude/skills/` | `tdd` and `review` — how a change is written and how it is reviewed. |

`docs/internal/` no longer exists — it was gitignored, local-only, and absent
from this workspace entirely. Its role is split between `docs/adr/`
(committed decisions) and GitHub Issues (work items, including what used to be
`problem_reports/`).

## Roles & process
The four roles are dispatchable subagents; **their agent files are the
authoritative definition** — read those, not a paraphrase here.

| Role | Model | Definition | Owns |
|------|-------|-----------|------|
| Architect | opus | `.claude/agents/architect.md` | `docs/adr/`, ticket specs (AC ids, Test scenarios), `CLAUDE.md`'s What this is and Task routing |
| Dev | sonnet | `.claude/agents/dev.md` | Go source, tests, `CLAUDE.md`'s Map and Build gotchas |
| Investigator | sonnet | `.claude/agents/investigator.md` | Posts findings as a comment on the issue it's given |
| Tester | haiku | `.claude/agents/tester.md` | Closes the issue once both gates pass — the only role that does |

**Review** — Dev reports done → review → findings back to Dev → `/verify`
and the tester. The review runs in a session that did not write the diff,
with the review skill (`.claude/skills/review/SKILL.md`) against the
merge-base with `main`; the spec is the GitHub issue, or the `.scratch`
ticket in local mode. A blocker stops the branch before the gates; "should
fix" is fixed before merge unless the user waives it with a reason; "minor"
is the author's call. The checklist is [`REVIEW.md`](../REVIEW.md).

**Failure-handling loop** (the part no single agent file encodes) — on any
verification failure (build error, failing test, unmet criterion): the
Architect opens (or points at) an issue; the Investigator comments its
findings on it (symptom, failing AC id, root cause, defect-vs-spec-gap) and
that routing triggers Dev (code fix) or Architect (spec/design fix). Loop
until the criteria pass, then the Tester independently reruns `/verify` plus a
small end-to-end scenario and only then closes the issue.
`/verify` (`.claude/commands/verify.md`) runs the suite and dispatches the
Investigator on failure automatically, so the loop starts without anyone
remembering to start it.

## Key decisions (v1)
- **Single bandwidth per bucket.** Deferred: multi-bandwidth, async API, verbose
  diagnostics, optimization/batching, config replacement + versioning, grid providers.
- `Bucket` methods take `ctx` and return `error` (local ignores ctx and returns
  only argument/config errors; distributed surfaces I/O + cancellation) — calling
  code stays identical across backends.
- Config is supplied at bucket-build time and **not stored**; nodes sharing a key
  must use matching config.
- **`core` is protocol-agnostic.** No HTTP (or gRPC, or any transport) inside the
  library — an adapter belongs in the caller. Store failures are made *identifiable*
  instead: they wrap `core.ErrStore`, and the caller decides fail-open vs
  fail-closed with `errors.Is(err, core.ErrStore)`. Core never picks a status code,
  a response shape, or a degradation policy.
- Postgres v1: `SELECT … FOR UPDATE` only (advisory-lock strategy deferred).

## Tickets
An issue body follows the to-tickets shape (What to build, Acceptance criteria,
Blocked by) plus two sections this repo requires:

- **Test scenarios** (`docs/adr/0013-architect-scopes-test-coverage.md`) —
  **black-box (tester, Gate 2):** what `e2e/k6/run-sandbox.sh <backend>` must
  show (request sequence, accept/reject counts); the tester runs these and
  invents none. **Unit / integration (Dev):** the behaviours Dev must pin, by
  AC id. Describe behaviour, not test mechanics. No black-box surface? Say so
  in one line rather than dropping the section.
- **Closed questions** — each ruling with its reason and what was rejected, so
  it is not reopened.

Cite the symbol, not `path:line`, unless the line itself is the point — a wrong
line number reads as correct. Only `ready-for-agent` issues are picked up by an
implementing agent; a blocked one is not started until its blockers close.

## Status
What changed and why: `git log` on `main` plus `docs/adr/`. What's done: closed
issues (and `ai-context/done/` for earlier work). What's queued: open issues.
Build/test quick reference is in `../CLAUDE.md`; `/verify` runs the suite.
