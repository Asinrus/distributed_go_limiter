---
name: review
description: Review a branch against REVIEW.md — the Standards and Spec axes in two parallel subagents, reported side by side. Use from a session that did not write the diff, after dev reports done and before /verify and the tester.
---

# Review

The checklist is `REVIEW.md`. This skill is only the procedure; it adds no rule.

## 1. Fixed point
Argument: a ref. Default: `git merge-base main HEAD`.
- `git rev-parse --verify <ref>^{commit}` fails → stop, name the bad ref.
- `git diff --stat <ref> HEAD` empty → stop: nothing to review.
- Only committed changes are reviewed. Uncommitted ones → say so in the report.
- This session wrote a commit in `<ref>..HEAD` → stop; see the top of `REVIEW.md`.

## 2. Spec
- `git log --format=%B <ref>..HEAD`, look for `#<n>`; read it with
  `gh issue view <n> --comments`.
- In local mode the ticket is `.scratch/<topic>/issues/NN-slug.md`.
- None found, or several → ask the user which. If there is none, the Spec axis
  is reported as skipped, with that reason.

## 3. Two subagents, in parallel
Each gets the fixed point, the diff command (`git diff <ref> HEAD`), and its
section of `REVIEW.md`:
- **Standards** — § Standards and § Smells. Diff only.
- **Spec** — § Spec, the ticket text, and `git log <ref>..HEAD`.

Each returns findings only, one per entry:
- the ID or smell name;
- the severity `REVIEW.md` gives it (a smell lowered: the reason);
- `path:line` and the quoted hunk;
- Spec only: the quoted ticket line it rests on;
- one line on what is wrong.

Neither fixes anything. A problem with no ID or smell is not a finding: list it
under "Outside the checklist", without a severity.

## 4. Report
Two sections, **Standards** and **Spec**, side by side. Each finding as
returned, grouped by severity within its axis. Never merge the axes into one
ranking or one verdict. An axis with no findings says "none"; a skipped one
says why.
