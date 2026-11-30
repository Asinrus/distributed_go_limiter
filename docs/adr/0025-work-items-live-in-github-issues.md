# Work items live in GitHub Issues, not `ai-context/tasks/`

Supersedes `docs/adr/0007-tasks-done-workflow.md`, and the clause of
`docs/adr/0016-retire-plans-md.md` that kept `ai-context/tasks/next-roadmap.md`
as the standing queue index.

Open work is a GitHub issue on `Asinrus/distributed_go_limiter`, one issue per
ticket. A ticket is sized for one fresh-context implementation and lands as
one PR. Order is expressed as GitHub's native issue dependencies ("blocked
by"); an issue whose blockers are all closed is on the frontier, and a
blocked ticket's PR stacks on its blocker's branch. Triage state is a label:
`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`
(`docs/agents/triage-labels.md`). Grilling, spec and breakdown into tickets
happen with the owner in the main session; an implementing agent picks up only
`ready-for-agent` issues.

Why: the file tracker was hand-maintained twice over. `next-roadmap.md` restated
every task file's status and ranking in prose, its `path:line` evidence went
stale with every merge, and blocking edges lived in sentences no tool could
query. The repo is public now, so the tracker the host already provides costs
nothing, shows state without reading a file, and makes "what can start now" a
query instead of a re-read.

What stays:

- **The tester gate.** A ticket is done only when the tester agent has rerun
  `/verify` and the k6 end-to-end sandbox itself. The tester closes the issue;
  nobody else does, and a PR merge alone does not.
- **Test scenarios** (ADR 0013) are a section of the issue body, with the same
  black-box / unit split.
- **AC ids** stay the contract: minted by the Architect, named in the issue,
  cited by `TestAC<id>_...`. `grep -rn 'AC-'` stays the index.
- **The ADR bar** is unchanged: an ADR records a decision that is hard to
  reverse, surprising without context, and the result of a real trade-off.
  Smaller rulings go in the issue as closed questions with their reason.
- `ai-context/done/` stays as the history of work done under the file tracker.
  Nothing new is added to it.

Rejected: **keeping task files and mirroring them to issues.** Two trackers is
the drift this replaces.
