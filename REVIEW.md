# Review checklist

What a reviewer checks on a branch, against its merge-base with `main`. Dev
checks its own diff against the same list before handing off.

- A review counts only from a session or person that did not write the diff.
- Two axes, **Standards** and **Spec**, reported separately and never ranked
  together: a change can follow every standard and build the wrong thing, or
  the reverse.
- Each finding is one line:
  `<severity> <ID or smell> path:line — what is wrong → fix`. No quoted hunk,
  no praise, no list of what is fine. Severities:
  - **blocker** — the branch does not go on to the gates until it is fixed;
  - **should fix** — fixed before merge, unless the user waives it with a reason;
  - **minor** — the author may decline.
- The gates — `/verify` and the tester's black-box run — come after review and
  are not repeated here.

## Standards

### Invariants

| ID | Rule | e.g. a violation | Severity |
|----|------|------------------|----------|
| S1 | `core` has zero external runtime dependencies and no transport | `core/go.mod` gains a `require`; `core` imports `net/http` | blocker |
| S2 | Store failures wrap `core.ErrStore`; cancellation does not ([ADR 0015](docs/adr/0015-cancellation-is-not-a-store-failure.md)) | a backend returns the vendor's error bare; `ctx.Err()` wrapped in `ErrStore` | blocker |
| S3 | Every store passes `core/storetest.Run` against its real vendor in a container — the proof of provider-swap (AC-46) | a new store tested only by its own `_test.go`; a storetest case skipped for one backend | blocker |
| S4 | `examples/` stays un-abstracted: one `main` per backend, no shared package | `examples/internal/httpx` used by two examples | blocker |
| S5 | Code a test controls never calls `time.Now()`: `WithClock` on distributed paths, `newLocalBucketClock` on the local one | `time.Now()` inside a store or in `core/ops.go` | blocker |
| S6 | v1 is a single bandwidth per bucket; nothing from the deferred list (multi-bandwidth, async API, verbose diagnostics, batching, config replacement/versioning, grid integrations) | a `Bandwidths []Bandwidth` field; a `ConsumeAsync` | blocker |
| S7 | A `go.mod` directive is the floor its own dependencies force, no `toolchain` line ([ADR 0024](docs/adr/0024-go-directive-is-per-module.md)); the CI pin is a separate knob ([ADR 0023](docs/adr/0023-ci-toolchain-pin-tracks-a-supported-release-line.md)) | `go 1.26` raised with no dependency forcing it; directive and CI pin bumped together | blocker |
| S8 | Glossary terms from [CONTEXT.md](CONTEXT.md); "provider" only in "provider-swap" | "the Redis provider"; "driver" for a store | should fix |

### Tests

Seams, test quality and what may be faked are defined by the
[tdd skill](.claude/skills/tdd/SKILL.md).

| ID | Rule | e.g. a violation | Severity |
|----|------|------------------|----------|
| S9 | Tests go through a seam: `core.Bucket`, `*core.ProxyManager`, `storetest.Run`, an example's HTTP handler | a test decodes store bytes to check a token count | blocker |
| S10 | Expected values come from an independent source — a literal or a worked example | the expected value recomputed with the formula `state.go` uses | blocker |
| S11 | Only time and the vendor are faked; the vendor only where a container cannot reproduce the case, saying why | a mock `core.CASStore` in a backend test | blocker |
| S12 | A test for an acceptance criterion is named `TestAC<id>_<Behaviour>` | `TestRefill` covering AC-12 | should fix |
| S13 | Test code stays in `_test.go`; a non-test package importing `testing` says why in its package doc | a `testutil` package with no package doc | should fix |

### Comments and dead code

| ID | Rule | e.g. a violation | Severity |
|----|------|------------------|----------|
| S14 | Godoc on every exported symbol | an exported `Option` with no comment | should fix |
| S15 | Any other comment explains a *why* the code cannot; a deliberate trade-off names its limit and what would justify revisiting it | `// increment the counter` above `n++` | should fix |
| S16 | No tutorial narrative, history of how the code got here, essays in config files, or tags naming a tool, agent, session or plan | `// TODO(claude)`; a 20-line comment in `docker-compose.yml` | should fix |
| S17 | Comment ratio stays well under ~30% of a file; rationale longer than the code it guards goes to `docs/` or an ADR | a 40-line function under a 30-line comment | minor |
| S18 | A spike or benchmark that answered its question is deleted; its conclusion stays as one line where the decision lives | `bench_test.go` left behind after the choice was made | should fix |

### Docs, tooling, API

| ID | Rule | e.g. a violation | Severity |
|----|------|------------------|----------|
| S19 | Consumer docs live in `docs/client/`: configuration, semantics, gotchas — not run steps (those go in the program's doc comment) | `docker compose up` in `docs/client/redis.md` | should fix |
| S20 | Prose never tracks what git or the issue tracker answers | a "status" column; a hand-kept list of files — a routing map such as the CLAUDE.md Map is not one | should fix |
| S21 | A cross-reference points at a file that exists and is visible to the reader | a godoc link to a gitignored path | should fix |
| S22 | Commands and scripts discover their inputs instead of hardcoding them | a script listing modules instead of reading `go.work` | should fix |
| S23 | What the library applies at boot (schema, migrations) is also exposed as data, from the same source | DDL only reachable by calling `Init` | minor |

## Smells

A smell is a *possible* problem; the severity is a default the reviewer may
lower with a reason.

| Smell | Looks like | Severity |
|-------|-----------|----------|
| Speculative Generality | An interface with one implementation, an option nobody asked for, a hook for a deferred feature | should fix |
| Duplicated Code | The same logic shape in two hunks or files | should fix |
| Mysterious Name | A name that does not say what it does or holds | minor |
| Feature Envy | A function working mostly on another type's data | minor |
| Data Clumps | The same few fields or parameters always travelling together | minor |
| Primitive Obsession | A bare string or int standing in for a domain concept | minor |
| Repeated Switches | The same `switch` on the same type in several places | minor |
| Shotgun Surgery | One logical change scattered across many files | minor |
| Divergent Change | One file edited for several unrelated reasons | minor |
| Message Chains | Long `a.B().C().D()` walks the caller should not depend on | minor |
| Middle Man | A type that mostly delegates onward — not a backend's `Option`/`WithProxyOption` forwarding, which is intended | minor |

## Spec

The source is the ticket: What to build, Acceptance criteria, Test scenarios,
Closed questions. Each finding quotes the ticket line it rests on (one line).

| ID | Check | Severity |
|----|-------|----------|
| P1 | Every acceptance criterion is implemented, none partially | blocker |
| P2 | Each one has a `TestAC<id>_…`; a new AC id is unique against open branches and tickets (`grep -rn 'AC-'`) | blocker |
| P3 | Nothing implemented in a way that contradicts the ticket's wording | blocker |
| P4 | An observable difference from [bucket4j](https://github.com/bucket4j/bucket4j) has an ADR ([0018](docs/adr/0018-deliberate-deviations-from-bucket4j.md) or a new one) | blocker |
| P5 | One concern, no scope creep. Past ~20 files or 1000 changed lines (excluding generated files, `go.sum`, renames) it is split into stacked branches, or the description says what makes it atomic | blocker past the threshold, else should fix |
| P6 | Commits are split by concern; each message says what changed and why it was wrong before | should fix |
| P7 | A closed question in the ticket is not reopened without saying so | should fix |
