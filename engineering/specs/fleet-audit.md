# Fleet audit

**Date**: 2026-12-18

**Status**: accepted

---

## Overview

`contrib/fleet-audit` is the read-only audit of the whole tool family. This page also defines the status lines of the per-tool notes that it counts.

**Related Documents**:

- [TOOLS.md](../../TOOLS.md): the fleet register.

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

`contrib/fleet-audit` is the read-only audit of the whole family: one row per
tool, read from each default branch, with the release, installer, vendoring,
stable and unstable features, the C3.10 result and the notes counts by
status. It finds tools from the TOOLS.md register, from the sibling checkouts
that hold per-tool notes, and from `fleet.tools` in
`${XDG_CONFIG_HOME:-~/.config}/toolsmith/config.yaml` (T49). It needs bash 4+
and GNU coreutils, so run it in the dev shell. Run `contrib/fleet-audit --help`.

### The audit and the notes status lines

Former ID: T49.

`contrib/fleet-audit` audits every tool in the family, read-only, from one tool list that three sources build, register-only — no new C-clause and no checker extension (*fleet-audit*). The list is the union, de-duplicated by resolved real path, of: the table in this repo's TOOLS.md (the Tool and Repo cells); every sibling directory of the toolsmith checkout that is a git repo and holds per-tool notes (`.toolsmith/backport.md`, `.toolsmith/feedback.md` or `.toolsmith/evidence/`); and `fleet.tools`, a list of paths, in the user's `config.yaml`. A `.toolsmith/` that holds only `assets/` does not count, because that is the project-local asset directory (T38) and any project may have one. Each row names its sources (`register`, `scan`, `config`), and a tool found by two sources appears once. A private tool is registered only by the scan or by the config key, never in this repo, so the public register names no private tool and the audit still sees it. The config key has one documented form, a block list under `fleet:` and `tools:`; the script reads that form with bash and refuses any other, because the dev shell has no `yq`. The script reads each tool's default-branch ref (`origin/HEAD`) with `git show`, `git cat-file` and `git archive`, never a working tree, and it fetches only with `--fetch`, which updates remote-tracking refs and nothing else. When `origin/HEAD` is unset or dangling, the default branch falls back to `origin/main`, then `origin/master`. The C3.10 column runs `toolsmith check` on a `git archive` export of each default branch, which builds and runs that tool's own manifest code, so the audit executes the code of every tool on the list; it uses the toolsmith built from this checkout, so the column judges against this checkout's CONTRACT.md. A linked worktree of a repo is not a second tool. It exits 0 when the audit ran, even if tools lack features; a missing or non-git repo is an error row. The per-tool notes get one more rule: the first non-blank line after an item heading (`**N. Title (Cx.y).**`, which may wrap; lines in fenced code blocks are ignored) is `Status: open`, `Status: landed <commit>` or `Status: declined — <reason>`, optionally followed by `; backlog <entry-id>`. An item with no status line is `unmarked`, so an existing notes file stays valid, and the audit counts items per status. Why: the backport audit list (T17) said what to look for but gave no way to see, across the family, which tool lacks which feature or which notes are still open, and each audit was a one-off script. Existing tools adopt the status lines through their own notes (T17). Rejected: listing private tools in TOOLS.md (the repo is public); a scan-only list (it misses a tool with no notes yet); reading the working tree (a dirty checkout would change the answer); a `yq` dependency.
