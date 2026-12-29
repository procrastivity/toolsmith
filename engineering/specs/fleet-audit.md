# Fleet audit

**Date**: 2026-12-18

**Status**: accepted

---

## Overview

`contrib/fleet-audit` is the read-only audit of the whole tool family. This page also defines the status lines of the per-tool notes that it counts.

**Related Documents**:

- [TOOLS.md](../../TOOLS.md): the fleet register.
- [Review the fleet](../../assets/playbook/fleet-review.md): the prompt and the procedure that use the audit.

---

## Behavior

### Per-tool notes

Per-tool notes live in each tool's own repo, not in toolsmith. A tool's
`.toolsmith/backport.md` holds the fixes that flow from toolsmith into the
tool, and its `.toolsmith/feedback.md` holds the gaps the tool found in
toolsmith's contract, skeleton, playbook or checker. This repo holds
neither file for any other tool. `.toolsmith/assets/` is also toolsmith's
project-local asset directory (T38), so the notes share the `.toolsmith/`
directory. Each item heading (`**N. Title (Cx.y).**`) may carry a status
line on the first non-blank line after it: `Status: open`, `Status: landed <commit>` or
`Status: declined — <reason>`, optionally followed by `; backlog <entry-id>`;
an item without one is `unmarked` (T49).

An item is removed when its fix lands, because git history keeps it and a file
of finished items hides the open ones. The audit still reads
`Status: landed <commit>`: a count of landed items above zero is work to
clean up. A declined item stays, because its reason stops a second proposal.
Item numbers never change and are never used again, because other files cite
them.

`contrib/fleet-audit` is the read-only audit of the whole family: one row per
tool, read from each default branch, with the release, installer, vendoring,
stable and unstable features, the C3.10 result and the notes counts by
status. One column, `checkout`, describes the local checkout. The audit finds
tools from the TOOLS.md register, from the sibling checkouts that hold
per-tool notes or declare the contract, and from `fleet.tools` in
`${XDG_CONFIG_HOME:-~/.config}/toolsmith/config.yaml` (T49). It needs bash 4+,
GNU coreutils and go, so run it in the dev shell. Run `contrib/fleet-audit --help`.

### The audit and the notes status lines

Former ID: T49.

`contrib/fleet-audit` audits every tool in the family, read-only, from one tool list that three sources build, register-only — no new C-clause and no checker extension (*fleet-audit*). The list is the union, de-duplicated by resolved real path, of: the table in this repo's TOOLS.md (the Tool and Repo cells); every sibling directory of the toolsmith checkout that is a git repo and holds per-tool notes (`.toolsmith/backport.md`, `.toolsmith/feedback.md` or `.toolsmith/evidence/`) or declares the contract (see [Detection by the contract string](#detection-by-the-contract-string)); and `fleet.tools`, a list of paths, in the user's `config.yaml`. A `.toolsmith/` that holds only `assets/` does not count, because that is the project-local asset directory (T38) and any project may have one. Each row names its sources (`register`, `scan`, `config`), and a tool found by two sources appears once. A private tool is registered only by the scan or by the config key, never in this repo, so the public register names no private tool and the audit still sees it. The config key has one documented form, a block list under `fleet:` and `tools:`; the script reads that form with bash and refuses any other, because the dev shell has no `yq`. The script reads every feature fact from each tool's default-branch ref (`origin/HEAD`) with `git show`, `git cat-file` and `git archive`, never from a working tree (the `checkout` column is the one that describes the working tree), and it fetches only with `--fetch`, which updates remote-tracking refs and nothing else. When `origin/HEAD` is unset or dangling, the default branch falls back to `origin/main`, then `origin/master`. The C3.10 column runs `toolsmith check` on a `git archive` export of each default branch, which builds and runs that tool's own manifest code, so the audit executes the code of every tool on the list; it uses the toolsmith built from this checkout, so the column judges against this checkout's CONTRACT.md. A linked worktree of a repo is not a second tool. It exits 0 when the audit ran, even if tools lack features; a missing or non-git repo is an error row. The per-tool notes get one more rule: the first non-blank line after an item heading (`**N. Title (Cx.y).**`, which may wrap; lines in fenced code blocks are ignored) is `Status: open`, `Status: landed <commit>` or `Status: declined — <reason>`, optionally followed by `; backlog <entry-id>`. An item with no status line is `unmarked`, so an existing notes file stays valid, and the audit counts items per status. Why: the backport audit list (T17) said what to look for but gave no way to see, across the family, which tool lacks which feature or which notes are still open, and each audit was a one-off script. Existing tools adopt the status lines through their own notes (T17). Rejected: listing private tools in TOOLS.md (the repo is public); a scan-only list (it misses a tool with no notes yet); reading the features from the working tree (a dirty checkout would change the answer); a `yq` dependency.

### Detection by the contract string

The scan also accepts a sibling whose default branch has the Go string literal
`"toolsmith/v<N>"` in a root `internal/manifest/*.go` file. A tool made with
`toolsmith new` has that literal from its first commit, so the audit finds a
private tool that has no notes and no register row. The scan reads the ref with
`git grep` and a pathspec of that one directory, so a large repo stays fast.
It resolves the default branch the same way as the audit. The exclusion of
linked worktrees applies to both tests.

The scan runs before `--fetch`, because a fetch of every sibling would contact
remotes that have nothing to do with toolsmith. A tool that adopted the contract
after its last fetch is found after the next fetch.

`fleet.ignore` in the same `config.yaml` is a block list of paths with the
parser and the refusals of `fleet.tools`. It drops an abandoned checkout, by
real path, from the scan. It does not drop a register row or a `fleet.tools`
entry: those are explicit statements that the tool belongs to the fleet, and a
hidden row there would make the audit disagree with the register. To drop such
a tool, remove its row or its entry.

### The checkout column

The `checkout` column compares the checkout on disk with the remote default
branch:

| Part | Meaning |
|---|---|
| `main`, `feat/x`, `detached` | The current branch, or a detached HEAD. |
| `+N`, `-N` | Commits ahead of and behind the remote default branch. |
| `(main +N -N)` | The same counts for the local default branch, when another branch is checked out and the counts are not zero. |
| `mN` | Changed tracked files, staged or not. |
| `?N` | Untracked entries. An untracked directory counts as one. |

A branch name alone means even and clean. `--verbose` prints the full evidence.
`--json` has a `checkout` object with `value` and `detail`, as the other columns
have, and with `branch` (null when detached), `ahead`, `behind`, `localDefault`
(null when the default branch is checked out or has no local branch), `changed`
and `untracked`. An error row has no `checkout` object.

The counts are only as fresh as the last fetch of the repo, and the evidence
says whether this run fetched. The script runs
`git --no-optional-locks status --porcelain`, because a plain `git status`
refreshes the index, and the audit must not write to a repo.

### Without go

`toolsmith check` builds each tool's manifest with go. When go is not on PATH,
every tool gets a C3.1 finding, and C3.10 reads `n/a`. The audit prints one line
on stderr that names the cause, and it puts the cause in the C3.10 evidence.
